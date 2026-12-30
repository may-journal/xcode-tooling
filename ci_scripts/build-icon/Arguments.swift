// Reads the command line. A long flag may be cut short while it still names one flag.
import Foundation

/// The flags a run takes. A message lists them in this order.
enum Flag: String, CaseIterable {
  case help = "-h"
  case longHelp = "--help"
  case sync = "--sync"
  case layer = "--layer"
  case background = "--background"
  case layerFill = "--layer-fill"
  case noGlass = "--no-glass"
  case noSpecular = "--no-specular"
  case translucency = "--translucency"
  case platforms = "--platforms"
  case noValidate = "--no-validate"

  var takesValue: Bool { [.sync, .layer, .background, .layerFill, .platforms].contains(self) }
}

struct Options {
  var output: String?
  var sync: String?
  var layers: [String] = []
  var background: String?
  var layerFill: String?
  var platforms: String?
  var hasNoGlass = false
  var hasNoSpecular = false
  var isTranslucent = false
  var hasNoValidation = false

  /// Sets a flag that takes no value. Any other one asks for help, which ends the run.
  mutating func turnOn(_ flag: Flag) {
    switch flag {
    case .noGlass: hasNoGlass = true
    case .noSpecular: hasNoSpecular = true
    case .translucency: isTranslucent = true
    case .noValidate: hasNoValidation = true
    default:
      print(usage + "\n\n" + help)
      exit(0)
    }
  }

  mutating func set(_ flag: Flag, to value: String) {
    switch flag {
    case .sync: sync = value
    case .layer: layers.append(value)
    case .background: background = value
    case .layerFill: layerFill = value
    default: platforms = value
    }
  }
}

func stopWithUsage(_ message: String) -> Never {
  warn("\(usage)\nbuild_icon.sh: error: \(message)")
  exit(2)
}

private enum Argument {
  case plain(String)
  /// The `--` that ends the flags.
  case end
  case flag(Flag, value: String?)
  case unknown(String)
}

/// What the argument is, from its own spelling.
private func classify(_ text: String) -> Argument {
  guard text.utf8.first == UInt8(ascii: "-"), text.utf8.count > 1 else { return .plain(text) }
  if let flag = Flag(rawValue: text) { return .flag(flag, value: nil) }
  let parts = text.split(separator: "=", maxSplits: 1, omittingEmptySubsequences: false).map(String.init)
  let value = parts.count > 1 ? parts[1] : nil
  if let flag = Flag(rawValue: parts[0]) { return .flag(flag, value: value) }
  if text.hasPrefix("--") {
    let matches = Flag.allCases.filter { $0.rawValue.hasPrefix(parts[0]) }
    if matches.count > 1 {
      let names = matches.map(\.rawValue).joined(separator: ", ")
      stopWithUsage("ambiguous option: \(text) could match \(names)")
    }
    if let match = matches.first { return .flag(match, value: value) }
  } else if text.hasPrefix(Flag.help.rawValue) {
    return .flag(.help, value: String(text.dropFirst(2)))
  }
  let isNumber = text.range(of: "^-(?:\\d+|\\d*\\.\\d+)\\z", options: .regularExpression) != nil
  return isNumber || text.unicodeScalars.contains(" ") ? .plain(text) : .unknown(text)
}

private struct Reader {
  var options = Options()
  private var extras: [String] = []
  private var hasOutput = false
  private var arguments: [Argument]

  init(_ words: [String]) {
    let flags = words.prefix { $0 != "--" }
    arguments = flags.map(classify)
    if flags.count < words.count {
      arguments += [.end] + words.dropFirst(flags.count + 1).map(Argument.plain)
    }
  }

  mutating func read() -> Options {
    while let argument = arguments.first {
      switch argument {
      case .plain, .end: takeOutput()
      case .unknown(let text):
        extras.append(text)
        arguments.removeFirst()
      case .flag(let flag, let value):
        arguments.removeFirst()
        take(flag, value)
      }
    }
    if !extras.isEmpty { stopWithUsage("unrecognized arguments: \(extras.joined(separator: " "))") }
    return options
  }

  /// Takes the next word as the output unless there is one, with a `--` on either side of it.
  private mutating func takeOutput() {
    if !hasOutput {
      hasOutput = true
      dropEnd()
      if case .plain(let text)? = arguments.first {
        options.output = text
        arguments.removeFirst()
        dropEnd()
      }
      return
    }
    if case .plain(let text) = arguments.removeFirst() { extras.append(text) } else { extras.append("--") }
  }

  private mutating func dropEnd() {
    if case .end? = arguments.first { arguments.removeFirst() }
  }

  private mutating func take(_ flag: Flag, _ value: String?) {
    if flag.takesValue {
      if let value { return options.set(flag, to: value) }
      guard case .plain(let next)? = arguments.first else {
        stopWithUsage("argument \(flag.rawValue): expected one argument")
      }
      arguments.removeFirst()
      return options.set(flag, to: next)
    }
    // -hh is -h twice.
    let rest = flag == .help ? value.map { String($0.drop { $0 == "h" }) } : value
    if let rest, flag != .help || !rest.isEmpty {
      let isHelp = [.help, .longHelp].contains(flag)
      stopWithUsage("argument \(isHelp ? "-h/--help" : flag.rawValue): ignored explicit argument \(rest.quoted)")
    }
    options.turnOn(flag)
  }
}

func readArguments(_ words: [String]) -> Options {
  var reader = Reader(words)
  return reader.read()
}
