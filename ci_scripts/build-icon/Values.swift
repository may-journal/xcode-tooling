// Turns what a directive or a flag says into the manifest's values.
import Foundation

/// What a directive sets, under the name the manifest gives it too.
enum Setting: String {
  case fill, glass, opacity, specular, translucency
}

let defaultBackground = "auto:#0A84FF"

/// The parts of a list with commas, without the blank ones.
private func listed(_ spec: String) -> [String] {
  spec.unicodeScalars.split(separator: ",").map { String(scalars: $0) }.filter { !$0.stripped.isEmpty }
}

/// A color as #RRGGBB, #RRGGBBAA, white or black, in the form Icon Composer writes.
func color(_ spec: String) throws -> JSON {
  let named = ["white": "ffffff", "black": "000000"]
  let bare = String(scalars: spec.stripped.unicodeScalars.drop { $0 == "#" }).lowercased()
  var digits = Array((named[bare] ?? bare).utf8)
  if digits.count == 6 { digits += "ff".utf8 }
  let isHex = digits.allSatisfy { "0123456789abcdef".utf8.contains($0) }
  guard digits.count == 8, isHex, let value = UInt32(digits.text, radix: 16) else {
    throw BadValue("bad color \(spec.quoted) (use #RRGGBB, #RRGGBBAA, white, or black)")
  }
  let parts = [24, 16, 8, 0].map { String(format: "%.5f", Double(value >> $0 & 0xFF) / 255) }
  return .text("extended-srgb:" + parts.joined(separator: ","))
}

/// One color for a whole fill.
func solid(_ spec: String) throws -> JSON { .make([("solid", try color(spec))]) }

/// The fill behind every layer. The system draws the top, dark and tinted colors of an `auto:` one.
func background(_ spec: String) throws -> JSON {
  let parts = spec.atColon ?? (before: spec, after: "")
  let kind = parts.before.stripped.lowercased()
  switch kind {
  case "auto": return .make([("automatic-gradient", try color(parts.after))])
  case "solid": return try solid(parts.after)
  case "linear":
    let stops = listed(parts.after)
    guard stops.count == 2 else {
      throw BadValue("linear background needs exactly two colors: linear:#top,#bottom")
    }
    return .make([("linear-gradient", .list(try stops.map(color)))])
  default: throw BadValue("unknown background kind \(kind.quoted) (use auto:, linear:, or solid:)")
  }
}

let sharedPlatforms = "shared"

/// The platforms from `shared`, or from a list with commas.
func platforms(_ spec: String) throws -> JSON {
  let shared = JSON.make([("squares", .text(sharedPlatforms))])
  let spec = spec.stripped.lowercased()
  if spec == sharedPlatforms { return shared }
  let phone = "iOS"
  let named = ["ios": phone, "ipados": phone, "macos": "macOS", "tvos": "tvOS"]
  var squares: [String] = []
  var circles: [String] = []
  for platform in listed(spec).map(\.stripped) {
    if platform == "watchos" {
      circles.append("watchOS")
    } else if let square = named[platform] {
      if !squares.contains(square) { squares.append(square) }
    } else {
      throw BadValue("unknown platform \(platform.quoted)")
    }
  }
  let shapes = [("squares", squares), ("circles", circles)].filter { !$0.1.isEmpty }
  return shapes.isEmpty ? shared : .make(shapes.map { ($0.0, .list($0.1.map { .text($0) })) })
}

private let trueWords = ["\(true)", "yes", "on", "1"]
private let falseWords = ["\(false)", "no", "off", "0"]

func isTrue(_ word: String) -> Bool { trueWords.contains(word.lowercased()) }

func isTruthWord(_ word: String) -> Bool { isTrue(word) || falseWords.contains(word.lowercased()) }
