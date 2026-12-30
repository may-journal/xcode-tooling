// How the icon tool stops, and the text rules its layers, messages and manifest follow.
// Text is compared by scalar, since two spellings of one accented letter name two different files.
import Foundation

/// A value a person got wrong. The layer's check names the file, and anywhere else the usage shows.
struct BadValue: Error {
  let message: String
  init(_ message: String) { self.message = message }
}

func warn(_ message: String) {
  FileHandle.standardError.write(Data((message + "\n").utf8))
}

func stop(_ message: String) -> Never {
  warn(message)
  exit(1)
}

extension Unicode.Scalar {
  /// Whether the scalar is blank, counting the four ASCII separators Unicode leaves out.
  var isBlank: Bool { properties.isWhitespace || (0x1C...0x1F).contains(value) }

  var breaksLine: Bool {
    (0x0A...0x0D).contains(value) || (0x1C...0x1E).contains(value) || [0x85, 0x2028, 0x2029].contains(value)
  }

  /// The digit's value in any script, or nil for any other scalar.
  var digit: Int? {
    properties.numericType == .decimal ? properties.numericValue.map { Int($0) } : nil
  }

  /// Whether a message can show the scalar as it is.
  var isPrintable: Bool {
    switch properties.generalCategory {
    case .control, .format, .surrogate, .privateUse, .unassigned, .lineSeparator, .paragraphSeparator: return false
    case .spaceSeparator: return self == " "
    default: return true
    }
  }
}

extension Sequence<UInt8> {
  /// The bytes as UTF-8 text, with a replacement character for each part that isn't.
  var text: String {
    var (bytes, decoder, scalars) = (makeIterator(), UTF8(), String.UnicodeScalarView())
    while true {
      switch decoder.decode(&bytes) {
      case .scalarValue(let scalar): scalars.append(scalar)
      case .error: scalars.append("\u{FFFD}")
      case .emptyInput: return String(scalars)
      }
    }
  }
}

extension String {
  init(scalars: some Sequence<Unicode.Scalar>) {
    self.init(String.UnicodeScalarView(scalars))
  }

  /// The text without the blanks around it.
  var stripped: String {
    let start = unicodeScalars.drop(while: \.isBlank)
    return String(scalars: start.reversed().drop(while: \.isBlank).reversed())
  }

  var lines: [String] {
    unicodeScalars.split(whereSeparator: \.breaksLine).map { String(scalars: $0) }
  }

  /// The text on each side of the first colon, or nil without one.
  var atColon: (before: String, after: String)? {
    guard let colon = unicodeScalars.firstIndex(of: ":") else { return nil }
    return (String(scalars: unicodeScalars[..<colon]), String(scalars: unicodeScalars[colon...].dropFirst()))
  }

  func ends(with suffix: String) -> Bool {
    utf8.reversed().starts(with: suffix.utf8.reversed())
  }

  /// The last part of a path.
  var fileName: String {
    String(scalars: unicodeScalars.reversed().prefix { $0 != "/" }.reversed())
  }

  /// A file name split before its extension. A name whose only dots come first has none.
  var splitName: (stem: String, dotted: String) {
    let start = unicodeScalars.firstIndex { $0 != "." } ?? unicodeScalars.endIndex
    guard let dot = unicodeScalars[start...].lastIndex(of: ".") else { return (self, "") }
    return (String(scalars: unicodeScalars[..<dot]), String(scalars: unicodeScalars[dot...]))
  }

  /// The text in quotes for a message, with each hidden character spelled out.
  var quoted: String {
    let quote: Unicode.Scalar = unicodeScalars.contains("'") && !unicodeScalars.contains("\"") ? "\"" : "'"
    let named: [Unicode.Scalar: String] = ["\\": "\\\\", "\n": "\\n", "\r": "\\r", "\t": "\\t", quote: "\\\(quote)"]
    let shown = unicodeScalars.map { scalar -> String in
      if let name = named[scalar] { return name }
      if scalar.isPrintable { return String(scalar) }
      let format = scalar.value < 0x100 ? "\\x%02x" : scalar.value < 0x10000 ? "\\u%04x" : "\\U%08x"
      return String(format: format, scalar.value)
    }
    return "\(quote)\(shown.joined())\(quote)"
  }

  /// The number the text spells, in digits of any script, with single underscores between digits.
  func number() throws -> Double {
    let plain = String(
      scalars: stripped.unicodeScalars.map { scalar in
        scalar.digit.flatMap { Unicode.Scalar(UInt32(48 + $0)) } ?? scalar
      })
    let digits = "[0-9]+(?:_[0-9]+)*"
    let decimal = "(?:\(digits)\\.?(?:\(digits))?|\\.\(digits))(?:[eE][+-]?\(digits))?"
    let isNumber = plain.range(of: "^[+-]?(?:\(decimal)|(?i:inf|infinity|nan))\\z", options: .regularExpression) != nil
    guard isNumber, let value = Double(plain.replacingOccurrences(of: "_", with: "")) else {
      throw BadValue("could not convert string to float: \(quoted)")
    }
    return value
  }
}
