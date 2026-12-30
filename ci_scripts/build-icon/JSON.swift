// Reads and writes the manifest's JSON. It keeps each key's place and each number's spelling, which Foundation's drops.
import Foundation

/// A string as UTF-16, the units JSON escapes, so half of a pair survives a rewrite.
typealias Units = [UInt16]

enum JSON {
  case null
  case flag(Bool)
  /// A number as the manifest spells it.
  case number(String)
  case text(Units)
  case list([JSON])
  case object([(key: Units, value: JSON)])

  static let notNumber = "NaN"
  static let infinity = "Infinity"
  static let minusInfinity = "-Infinity"

  static func text(_ text: String) -> JSON { .text(Units(text.utf16)) }

  static func number(_ value: Double) -> JSON {
    if value.isNaN { return .number(notNumber) }
    if value.isInfinite { return .number(value < 0 ? minusInfinity : infinity) }
    let spelled = value.description
    // Some Swift releases spell these few in full, where a manifest holds the short form.
    guard value.magnitude >= 1e16, !spelled.contains("e") else { return .number(spelled) }
    let isNegative = value < 0
    var digits = spelled.dropFirst(isNegative ? 1 : 0).dropLast(2)
    while digits.last == "0" { digits.removeLast() }
    let rest = digits.dropFirst()
    return .number("\(isNegative ? "-" : "")\(digits.prefix(1))\(rest.isEmpty ? "" : "." + rest)e+16")
  }

  static func make(_ pairs: [(String, JSON)]) -> JSON {
    .object(pairs.map { (key: Units($0.0.utf16), value: $0.1) })
  }

  /// The value under a key, or nil when there is none or this is no object.
  subscript(key: String) -> JSON? {
    guard case .object(let pairs) = self else { return nil }
    return pairs.first { $0.key.elementsEqual(key.utf16) }?.value
  }

  subscript(setting: Setting) -> JSON? { self[setting.rawValue] }

  /// Whether the value counts as set: no null, false, zero or empty one does.
  var isSet: Bool {
    switch self {
    case .null: return false
    case .flag(let value): return value
    case .number(let spelled): return Double(spelled) != 0
    case .text(let units): return !units.isEmpty
    case .list(let items): return !items.isEmpty
    case .object(let pairs): return !pairs.isEmpty
    }
  }

  /// The value as text, two spaces a level, with everything past ASCII escaped.
  func spelled(_ margin: String = "\n") -> String {
    let inner = margin + "  "
    switch self {
    case .null: return "null"
    case .flag(let value): return "\(value)"
    case .number(let spelled): return spelled
    case .text(let units): return JSON.escaped(units)
    case .list(let items):
      let lines = items.map { inner + $0.spelled(inner) }
      return items.isEmpty ? "[]" : "[\(lines.joined(separator: ","))\(margin)]"
    case .object(let pairs):
      let lines = pairs.map { inner + JSON.escaped($0.key) + ": " + $0.value.spelled(inner) }
      return pairs.isEmpty ? "{}" : "{\(lines.joined(separator: ","))\(margin)}"
    }
  }

  private static func escaped(_ units: Units) -> String {
    let short: [UInt16: String] = [
      0x22: "\\\"", 0x5C: "\\\\", 0x0A: "\\n", 0x0D: "\\r", 0x09: "\\t", 0x0C: "\\f", 0x08: "\\b"
    ]
    let body = units.map { unit -> String in
      if let name = short[unit] { return name }
      if (0x20..<0x7F).contains(unit) { return String(UnicodeScalar(UInt8(unit))) }
      return String(format: "\\u%04x", UInt32(unit))
    }
    return "\"\(body.joined())\""
  }
}

/// Reads one JSON value from bytes. It throws for anything JSON doesn't allow, other than NaN and the infinities.
struct JSONReader {
  private struct Fault: Error {}
  private let bytes: [UInt8]
  private var index = 0

  static func read(_ data: Data) throws -> JSON {
    let isMarked = data.starts(with: [0xEF, 0xBB, 0xBF])
    guard !isMarked, String(data: data, encoding: .utf8) != nil else { throw Fault() }
    var reader = JSONReader(bytes: Array(data))
    let value = try reader.value()
    guard reader.next() == nil else { throw Fault() }
    return value
  }

  private init(bytes: [UInt8]) { self.bytes = bytes }

  /// The next byte that isn't blank, left in place.
  private mutating func next() -> UnicodeScalar? {
    while index < bytes.count, [0x20, 0x09, 0x0A, 0x0D].contains(bytes[index]) { index += 1 }
    return index < bytes.count ? UnicodeScalar(bytes[index]) : nil
  }

  private mutating func take(_ word: String) -> Bool {
    guard bytes[index...].starts(with: word.utf8) else { return false }
    index += word.utf8.count
    return true
  }

  private mutating func value() throws -> JSON {
    switch next() {
    case "{": return .object(try object())
    case "[": return .list(try list())
    case "\"": return .text(try string())
    default: break
    }
    if take("null") { return .null }
    for word in [true, false] where take("\(word)") { return .flag(word) }
    for word in [JSON.notNumber, JSON.infinity, JSON.minusInfinity] where take(word) { return .number(word) }
    return try number()
  }

  private mutating func list() throws -> [JSON] {
    var items: [JSON] = []
    index += 1
    if next() == "]" { return finish(items) }
    while true {
      items.append(try value())
      if next() == "]" { return finish(items) }
      guard take(",") else { throw Fault() }
    }
  }

  private mutating func object() throws -> [(key: Units, value: JSON)] {
    var pairs: [(key: Units, value: JSON)] = []
    index += 1
    if next() == "}" { return finish(pairs) }
    while true {
      guard next() == "\"" else { throw Fault() }
      let key = try string()
      guard next() == ":", take(":") else { throw Fault() }
      let value = try value()
      // A key's first place and its last value win.
      if let place = pairs.firstIndex(where: { $0.key == key }) {
        pairs[place].value = value
      } else {
        pairs.append((key: key, value: value))
      }
      if next() == "}" { return finish(pairs) }
      guard take(",") else { throw Fault() }
    }
  }

  private mutating func finish<Items>(_ items: Items) -> Items {
    index += 1
    return items
  }

  private mutating func string() throws -> Units {
    var units = Units()
    index += 1
    while index < bytes.count, bytes[index] >= 0x20 {
      let start = index
      while index < bytes.count, bytes[index] >= 0x20, bytes[index] != 0x22, bytes[index] != 0x5C { index += 1 }
      units += Units(bytes[start..<index].text.utf16)
      if take("\"") { return units }
      if take("\\") { units.append(try escape()) }
    }
    throw Fault()
  }

  private mutating func escape() throws -> UInt16 {
    if take("u") {
      let digits = bytes[index...].prefix(4)
      guard digits.count == 4, digits.allSatisfy({ isxdigit(Int32($0)) != 0 }),
        let unit = UInt16(digits.text, radix: 16)
      else { throw Fault() }
      index += 4
      return unit
    }
    let named: [(String, UInt16)] = [
      ("\"", 0x22), ("\\", 0x5C), ("/", 0x2F), ("b", 0x08), ("f", 0x0C), ("n", 0x0A), ("r", 0x0D), ("t", 0x09)
    ]
    for (name, unit) in named where take(name) { return unit }
    throw Fault()
  }

  private mutating func number() throws -> JSON {
    let rest = bytes[index...].prefix { "+-.eE0123456789".utf8.contains($0) }.text
    let whole = "^-?(?:0|[1-9][0-9]*)"
    guard let integer = rest.range(of: whole, options: .regularExpression),
      let all = rest.range(of: whole + "(?:\\.[0-9]+)?(?:[eE][+-]?[0-9]+)?", options: .regularExpression)
    else { throw Fault() }
    let spelled = String(rest[all])
    index += spelled.utf8.count
    if integer == all { return .number(spelled == "-0" ? "0" : spelled) }
    guard let value = Double(spelled) else { throw Fault() }
    return .number(value)
  }
}
