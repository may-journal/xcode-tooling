// Reads one layer's file and the icon-composer comment in it, and refuses a bad one by name.
import Foundation

/// The two kinds of file a layer can be.
enum Kind {
  static let drawing = ".svg"
  static let all = [drawing, ".png"]
}

struct Layer {
  /// The file's name in Assets, then the layer's own.
  let asset: String
  let name: String
  let directives: [String: String]

  /// The directive's value, or nil when it has none.
  func directive(_ key: String) -> String? {
    directives[key].flatMap { $0.isEmpty ? nil : $0 }
  }

  func directive(_ setting: Setting) -> String? { directive(setting.rawValue) }

  /// The layer's own fill, under either of its two names.
  var fill: String? { directive("layer-fill") ?? directive(.fill) }
}

extension [Layer] {
  /// The directive of the first layer that sets it.
  func directive(_ key: String) -> String? { lazy.compactMap { $0.directive(key) }.first }

  func directive(_ setting: Setting) -> String? { directive(setting.rawValue) }
}

/// Reads and checks the file at `path`, as the layer with this name in Assets.
func readLayer(_ path: String, asset: String, name: String) throws -> Layer {
  let isDrawing = path.lowercased().ends(with: Kind.drawing)
  var data = Data()
  do { if isDrawing { data = try readFile(path) } } catch let fault as FileFault {
    stop("icon: layer \(path.fileName) is not valid SVG: \(fault.message)")
  }
  let layer = Layer(asset: asset, name: name, directives: directives(in: data))
  if isDrawing, let fault = try xmlFault(in: data) { stop("icon: layer \(path.fileName) is not valid SVG: \(fault)") }
  do { try check(layer) } catch let fault as BadValue {
    stop("icon: layer \(path.fileName) has a bad directive: \(fault.message)")
  }
  if isDrawing { try noteCanvas(path, data) }
  return layer
}

/// Every `key: value` line of the file's icon-composer comments, where a later one wins.
private func directives(in data: Data) -> [String: String] {
  var found: [String: String] = [:]
  var rest = data[...]
  while let open = rest.range(of: Data("<!--".utf8)) {
    rest = rest[open.upperBound...]
    guard let close = rest.range(of: Data("-->".utf8)) else { break }
    let words = rest[..<close.lowerBound].text.unicodeScalars.drop(while: \.isBlank)
    let title = "icon-composer"
    let body = words.dropFirst(title.count)
    let endsWord = body.first.map { !($0.properties.isAlphabetic || $0.properties.numericType != nil || $0 == "_") }
    guard String(scalars: words.prefix(title.count)).lowercased() == title, endsWord ?? true else { continue }
    for line in String(scalars: body).lines {
      if let (key, value) = line.stripped.atColon { found[key.stripped.lowercased()] = value.stripped }
    }
    rest = rest[close.upperBound...]
  }
  return found
}

private func check(_ layer: Layer) throws {
  if let spec = layer.directive("background") { _ = try background(spec) }
  if let spec = layer.directive("platforms") { _ = try platforms(spec) }
  for spec in [layer.directive("layer-fill"), layer.directive(.fill)] {
    if let spec, spec.lowercased() != "none" { _ = try color(spec) }
  }
  if let opacity = layer.directive(.opacity), !(0...1).contains(try opacity.number()) {
    throw BadValue("opacity \(opacity.quoted) is not between 0 and 1")
  }
  for setting in [Setting.glass, .specular, .translucency] {
    if let word = layer.directive(setting), !isTruthWord(word) {
      throw BadValue("\(setting) \(word.quoted) is not true or false")
    }
  }
}

/// Notes a layer whose viewBox is not the canvas that Icon Composer lines layers up on.
private func noteCanvas(_ path: String, _ data: Data) throws {
  // The canvas is named near the top, and a character takes at most four bytes.
  let head = String(scalars: data.prefix(4 * 4000).text.unicodeScalars.prefix(4000))
  let blank = "[\\s\\x0b\\x1c-\\x1f\\x85]*"
  let pattern = "viewBox\(blank)=\(blank)\"[\\d.\\-]+ [\\d.\\-]+ ([\\d.]+) ([\\d.]+)\""
  let whole = NSRange(head.startIndex..., in: head)
  guard let found = try NSRegularExpression(pattern: pattern).firstMatch(in: head, range: whole) else { return }
  let sides = (1...2).map { (head as NSString).substring(with: found.range(at: $0)) }
  if try sides.contains(where: { abs(try $0.number() - 1024) > 0.5 }) {
    warn(
      "  note: \(path.fileName) viewBox is \(sides.joined(separator: "x")), "
        + "not 1024x1024: layers should share a 1024 canvas for alignment")
  }
}
