// What the compose tool reads: the app's config, its colors and the tokens stylesheet they name.
import AppKit
import CryptoKit
import Foundation

func fail(_ message: String) -> Never {
  FileHandle.standardError.write(Data("compose-screenshots: \(message)\n".utf8))
  exit(1)
}

/// Why a drawing stops when CoreGraphics gives no context, or no image of one.
let noCanvas = "no canvas"
let noImage = "no image"

/// Pixels across and down.
struct Pixels: Decodable {
  let width: Int
  let height: Int
}

/// A store size from the app's config: its folder, and the pixels of the final image.
struct Size: Decodable {
  let folder: String
  let width: Int
  let height: Int
  /// "mac" for the window of a Mac app, and a simulator's screen unless set.
  var platform: String?
  /// Whether the status bar shows today's date, which simctl can't fix, so it comes off.
  var datedStatusBar: Bool?
  /// The capture's pixels, and the top-left corner the screen fills, when they aren't the size's.
  var capture: Pixels?
  var screen: Pixels?
  /// "fill" puts the lockup and headline in one slim row, and "bleed" runs a wide device off the bottom edge.
  /// A size without one takes the brand's.
  var layout: String?
  /// The frames this size leaves out, each by its number, or by its requirement and moment.
  var skip: [FrameName]?

  /// The frames this size shows, each as its number, file name and headline.
  func shows(_ frames: [[String]]) -> [[String]] {
    frames.filter { frame in !(skip ?? []).contains { $0.text == frame[0] } }
  }
}

/// A frame's number, such as 3, or its requirement and moment, such as "0102.1-open".
struct FrameName: Decodable {
  let text: String

  init(from decoder: Decoder) throws {
    let value = try decoder.singleValueContainer()
    if let number = try? value.decode(Int.self) {
      text = String(number)
    } else {
      text = try value.decode(String.self)
    }
  }
}

/// A file the config names by path, or by an https URL with the SHA-256 its bytes must have.
struct Source: Decodable {
  var path: String?
  var url: String?
  var sha256: String?

  /// The file's bytes; a URL's are checked against the hash and kept in the user's caches.
  func read() -> Data {
    if let path {
      guard let data = FileManager.default.contents(atPath: path) else { fail("no file at \(path)") }
      return data
    }
    guard let url, url.hasPrefix("https://"), let remote = URL(string: url),
      let sha256 = sha256?.lowercased(), sha256.count == 64, sha256.allSatisfy(\.isHexDigit)
    else { fail("a file needs a path, or an https url with its sha256 as 64 hex digits") }
    let caches = FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask)[0]
    let folder = caches.appending(path: "org.may-journal.screenshots/files")
    let kept = folder.appending(path: sha256)
    if let data = try? Data(contentsOf: kept), Source.hash(data) == sha256 { return data }
    guard let data = try? Data(contentsOf: remote) else { fail("can't download \(url)") }
    guard Source.hash(data) == sha256 else {
      fail("\(url) has the SHA-256 \(Source.hash(data)), not the \(sha256) the config pins")
    }
    try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
    try? data.write(to: kept, options: .atomic)
    return data
  }

  static func hash(_ data: Data) -> String {
    SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
  }
}

/// A design tokens stylesheet: custom properties per appearance, and one `.type-<step>` rule
/// per step of the type scale.
struct Tokens {
  /// Each rule's declarations, by its selector.
  private var rules: [String: [String: String]] = [:]

  /// Reads the stylesheet at a path or an https URL.
  init(at place: String) {
    let text: String?
    if place.hasPrefix("https://"), let url = URL(string: place) {
      text = try? String(contentsOf: url, encoding: .utf8)
    } else {
      text = try? String(contentsOfFile: place, encoding: .utf8)
    }
    guard let text else { fail("no tokens stylesheet at \(place)") }
    let comment = "/\\*[^*]*\\*+([^/*][^*]*\\*+)*/"
    let rulesOnly = text.replacingOccurrences(of: comment, with: "", options: .regularExpression)
    for chunk in rulesOnly.components(separatedBy: "}") {
      guard let brace = chunk.range(of: "{", options: .backwards) else { continue }
      // A statement such as @charset ends in a semicolon ahead of the first selector.
      let selectors = chunk[..<brace.lowerBound].components(separatedBy: ";").last ?? ""
      // A rule inside a media query still holds the query's brace, so it is left out.
      guard !selectors.contains("{"), !selectors.contains("@") else { continue }
      var declarations: [String: String] = [:]
      for line in chunk[brace.upperBound...].components(separatedBy: ";") {
        guard let colon = line.firstIndex(of: ":") else { continue }
        let name = line[..<colon].trimmingCharacters(in: .whitespacesAndNewlines)
        let after = line[line.index(after: colon)...]
        declarations[name] = after.trimmingCharacters(in: .whitespacesAndNewlines)
      }
      // Each selector of a list holds the rule, and either quote names a theme.
      for selector in selectors.components(separatedBy: ",") {
        let name = selector.trimmingCharacters(in: .whitespacesAndNewlines)
        rules[name.replacingOccurrences(of: "\"", with: "'"), default: [:]]
          .merge(declarations) { _, new in new }
      }
    }
  }

  /// A custom property's value in one appearance, or the value it holds in both.
  func value(_ name: String, appearance: String) -> String? {
    rules["[data-theme='\(appearance)']"]?["--\(name)"] ?? rules[":root"]?["--\(name)"]
  }

  /// The declarations of one step of the type scale, such as `display`.
  func step(_ name: String) -> [String: String]? { rules[".type-\(name)"] }
}

/// A color the config gives: three numbers from 0 to 1, "#RRGGBB", an asset catalog's color set or a token.
struct Tint: Decodable {
  private let parts: [CGFloat]?
  private let hex: String?
  private let named: [String: String]?

  init(from decoder: Decoder) throws {
    let value = try decoder.singleValueContainer()
    parts = try? value.decode([CGFloat].self)
    hex = try? value.decode(String.self)
    named = try? value.decode([String: String].self)
  }

  /// The sRGB color, read from the tokens when it names one.
  func color(_ tokens: Tokens?) -> CGColor {
    if let parts, parts.count == 3 {
      return CGColor(srgbRed: parts[0], green: parts[1], blue: parts[2], alpha: 1)
    }
    if let hex { return Tint.parsed(hex, from: hex) }
    let appearance = named?["appearance"] ?? "light"
    if let token = named?["token"] {
      guard let tokens else { fail("the color \(token) needs the config to name its tokens") }
      guard let value = tokens.value(token, appearance: appearance) else {
        fail("the tokens hold no \(token)")
      }
      return Tint.parsed(value, from: "the token \(token)")
    }
    guard let set = named?["colorset"] else { fail("a color needs red, green and blue") }
    return Tint.read(set: set, appearance: appearance)
  }

  private static func parsed(_ hex: String, from place: String) -> CGColor {
    guard hex.count == 7, hex.hasPrefix("#"), let number = UInt32(hex.dropFirst(), radix: 16) else {
      fail("\(place) is \(hex), which is no #RRGGBB color")
    }
    let part = { (shift: UInt32) in CGFloat((number >> shift) & 0xFF) / 255 }
    return CGColor(srgbRed: part(16), green: part(8), blue: part(0), alpha: 1)
  }

  /// One appearance of a `.colorset` in the app's asset catalog, as an sRGB color.
  private static func read(set path: String, appearance: String) -> CGColor {
    let file = URL(filePath: path).appending(path: "Contents.json")
    guard let data = try? Data(contentsOf: file),
      let set = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
      let colors = set["colors"] as? [[String: Any]]
    else { fail("no color set at \(path)") }
    let look = { (entry: [String: Any]) in (entry["appearances"] as? [[String: String]])?.first?["value"] }
    let entry = colors.first { (look($0) ?? "light") == appearance }?["color"] as? [String: Any]
    let channels = entry?["components"] as? [String: String]
    // Xcode writes a channel as 0xC4, as 196 or as 0.769.
    let parts = ["red", "green", "blue"].compactMap { name -> CGFloat? in
      guard let text = channels?[name] else { return nil }
      if text.hasPrefix("0x") { return UInt8(text.dropFirst(2), radix: 16).map { CGFloat($0) / 255 } }
      return Int(text).map { CGFloat($0) / 255 } ?? Double(text).map { CGFloat($0) }
    }
    let spaces = [
      "srgb": CGColorSpace.sRGB, "extended-srgb": CGColorSpace.extendedSRGB, "display-p3": CGColorSpace.displayP3
    ]
    guard parts.count == 3, let space = spaces[entry?["color-space"] as? String ?? "srgb"],
      let from = CGColorSpace(name: space), let target = CGColorSpace(name: CGColorSpace.sRGB),
      let color = CGColor(colorSpace: from, components: parts + [1])?
        .converted(to: target, intent: .defaultIntent, options: nil)
    else { fail("\(path) has no \(appearance) color in sRGB or Display P3") }
    return color
  }
}

/// How the app dresses each frame; a config with no brand keeps the plain frame.
struct Brand: Decodable {
  /// The color the background fades to at the bottom, and the color of the headline, white unless set.
  var glow, ink: Tint?
  /// The color of the name beside the icon, the headline's unless set.
  var quiet: Tint?
  /// The tile behind the icon, and the device bezel around the screen; neither is drawn unless set.
  var tile, bezel: Tint?
  /// The app icon above the headline, a PNG, an SVG or an Icon Composer `.icon`, and the app's name.
  var icon, name: String?
  /// The system font's design, "monospaced", "serif" or "rounded", where no font file sets a weight.
  var design: String?
  /// The type steps, from the tokens, that set the headline and the name.
  var headline, heading: String?
  /// The font file for each weight a step names, such as "700"; the system font sets the rest.
  var fonts: [String: Source]?
  /// The layout of every size that names none.
  var layout: String?
  /// The color of each frame's keyword, and of the block caret after its last word; neither is drawn unless set.
  var keyword, caret: Tint?
  /// The words each frame shows in the keyword color, by the frame's file name, such as "01-day-view".
  var keywords: [String: String]?
  /// The words beside the icon on a bleed set's first frame, in place of the name.
  var slugline: String?
  /// The colors of each frame in turn: the first frame takes the first, and the list repeats.
  var rhythm: [Palette]?
}

/// One frame's colors; each one it leaves out is the brand's.
struct Palette: Decodable {
  var background, ink, quiet, keyword, caret: Tint?
}

/// What this tool reads from the app's config.
struct Config: Decodable {
  /// The color behind the headline.
  let background: Tint
  /// The tokens stylesheet that token colors and type steps come from, by path or https URL.
  var tokens: String?
  var brand: Brand?
  let sizes: [Size]
}
