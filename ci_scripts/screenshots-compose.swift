// Puts each captured screen under its headline at the exact App Store size, in the app's brand.
// It fails on a capture of the wrong size or a blank one, and screenshots.sh runs it.
import AppKit
import CoreGraphics
import CoreText
import Foundation
import ImageIO
import UniformTypeIdentifiers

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
  /// Whether the status bar shows today's date, which simctl can't fix, so it comes off.
  var datedStatusBar: Bool?
  /// The capture's pixels, and the top-left corner the screen fills, when they aren't the size's.
  var capture: Pixels?
  var screen: Pixels?
}

/// A color from the config: `[red, green, blue]` from 0 to 1, "#RRGGBB", or a color set.
struct Tint: Decodable {
  let color: CGColor

  init(from decoder: Decoder) throws {
    let value = try decoder.singleValueContainer()
    if let parts = try? value.decode([CGFloat].self), parts.count == 3 {
      color = CGColor(srgbRed: parts[0], green: parts[1], blue: parts[2], alpha: 1)
    } else if let hex = try? value.decode(String.self) {
      guard hex.count == 7, hex.hasPrefix("#"), let number = UInt32(hex.dropFirst(), radix: 16) else {
        fail("\(hex) is no color; write it as #RRGGBB")
      }
      let parts = [16, 8, 0].map { CGFloat((number >> $0) & 0xFF) / 255 }
      color = CGColor(srgbRed: parts[0], green: parts[1], blue: parts[2], alpha: 1)
    } else {
      let named = try value.decode([String: String].self)
      color = Tint.read(set: named["colorset"] ?? "", appearance: named["appearance"] ?? "light")
    }
  }

  /// One appearance of a `.colorset` in the app's asset catalog, as an sRGB color.
  static func read(set path: String, appearance: String) -> CGColor {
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
  /// The color the background fades to at the bottom, and the color of the words, white unless set.
  var glow, ink: Tint?
  /// The system font's design: "monospaced", "serif" or "rounded".
  var design: String?
  /// The app icon above the headline, a PNG or an Icon Composer `.icon`, and the name beside it.
  var icon, name: String?
}

/// What this tool reads from the app's config.
struct Config: Decodable {
  /// The color behind the headline.
  let background: Tint
  var brand: Brand?
  let sizes: [Size]
}

/// The look every frame shares: the background, the brand, and its icon drawn once.
struct Look {
  let background: CGColor
  let brand: Brand?
  let icon: CGImage?
  var ink: CGColor { brand?.ink?.color ?? CGColor(red: 1, green: 1, blue: 1, alpha: 1) }
}

/// Where the parts of one size's frame go.
struct Layout {
  /// `top` is how far down the screen starts.
  let width, height, margin, top, fontSize: CGFloat

  init(_ size: Size) {
    (width, height) = (CGFloat(size.width), CGFloat(size.height))
    (margin, top, fontSize) = (width * 0.07, height * 0.21, min(width * 0.085, height * 0.05))
  }
}

/// The share of changed pixels that two runs of the same app reach; below it a file stays.
let keepsBelow = 0.0002

func fail(_ message: String) -> Never {
  FileHandle.standardError.write(Data("compose-screenshots: \(message)\n".utf8))
  exit(1)
}

func load(_ url: URL) -> CGImage {
  guard let source = CGImageSourceCreateWithURL(url as CFURL, nil),
    let image = CGImageSourceCreateImageAtIndex(source, 0, nil)
  else { fail("no capture at \(url.path)") }
  return image
}

/// Fails unless a thumbnail of the screen holds many different shades.
func requireContent(_ image: CGImage, name: String) {
  let side = 64
  var pixels = [UInt8](repeating: 0, count: side * side)
  pixels.withUnsafeMutableBytes { bytes in
    let context = CGContext(
      data: bytes.baseAddress, width: side, height: side, bitsPerComponent: 8, bytesPerRow: side,
      space: CGColorSpaceCreateDeviceGray(), bitmapInfo: CGImageAlphaInfo.none.rawValue)
    context?.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
  }
  let mean = pixels.reduce(0) { $0 + Double($1) } / Double(pixels.count)
  let spread = pixels.reduce(0) { $0 + abs(Double($1) - mean) } / Double(pixels.count)
  guard spread > 8 else { fail("\(name) looks blank, spread \(spread)") }
}

/// The screen a capture shows, checked against the size it must have.
func screen(in capture: CGImage, for size: Size, name: String) -> CGImage {
  let expected = size.capture ?? Pixels(width: size.width, height: size.height)
  guard capture.width == expected.width, capture.height == expected.height else {
    fail("\(name) is \(capture.width)x\(capture.height), expected \(expected)")
  }
  let corner = size.screen ?? Pixels(width: size.width, height: size.height)
  let crop = CGRect(x: 0, y: 0, width: corner.width, height: corner.height)
  guard let shown = capture.cropping(to: crop) else { fail("\(name) won't crop") }
  requireContent(shown, name: name)
  return size.datedStatusBar == true ? withoutStatusBar(shown) : shown
}

/// Paints over a dated status bar with the row of pixels just below it, so the images of two
/// days match. Its height in pixels is 24 points at 2x, plus a little.
func withoutStatusBar(_ shot: CGImage) -> CGImage {
  let bar = 52
  let width = CGFloat(shot.width)
  let height = CGFloat(shot.height)
  guard
    let context = CGContext(
      data: nil, width: shot.width, height: shot.height, bitsPerComponent: 8, bytesPerRow: 0,
      space: CGColorSpace(name: CGColorSpace.sRGB)!,
      bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue),
    let row = shot.cropping(to: CGRect(x: 0, y: bar, width: shot.width, height: 1))
  else { fail("no canvas") }
  context.draw(shot, in: CGRect(x: 0, y: 0, width: width, height: height))
  context.draw(row, in: CGRect(x: 0, y: height - CGFloat(bar), width: width, height: CGFloat(bar)))
  guard let image = context.makeImage() else { fail("no image") }
  return image
}

/// The system font at a size, bold, in the brand's design when it names one.
func typeface(_ size: CGFloat, design: String?) -> CTFont {
  let plain = NSFont.systemFont(ofSize: size, weight: .bold)
  let designs = ["monospaced": NSFontDescriptor.SystemDesign.monospaced, "serif": .serif, "rounded": .rounded]
  guard let design else { return plain }
  guard let wanted = designs[design] else {
    fail("brand.design is \(design), not one of \(designs.keys.sorted().joined(separator: ", "))")
  }
  return plain.fontDescriptor.withDesign(wanted).flatMap { NSFont(descriptor: $0, size: size) } ?? plain
}

/// The brand's icon as an image: a PNG as it is, or a `.icon` as Icon Composer's `ictool` draws it.
func icon(at path: String) -> CGImage {
  guard path.hasSuffix(".icon") else { return load(URL(filePath: path)) }
  let drawn = FileManager.default.temporaryDirectory.appending(path: "icon-\(getpid()).png")
  defer { try? FileManager.default.removeItem(at: drawn) }
  // The tool ships inside Xcode, and SCREENSHOTS_ICTOOL names another copy.
  let tool = "${SCREENSHOTS_ICTOOL:-$(xcode-select -p)/../Applications/Icon Composer.app/Contents/Executables/ictool}"
  let task = Process()
  task.executableURL = URL(filePath: "/bin/sh")
  task.arguments = [
    "-c", "exec \"\(tool)\" \"$@\" >/dev/null", "sh", path, "--export-image", "--output-file",
    drawn.path(), "--platform", "iOS", "--rendition", "Default", "--width", "1024", "--height",
    "1024", "--scale", "1"
  ]
  try? task.run()
  task.waitUntilExit()
  // An image reads its file when first drawn, so the bytes are read before the file goes.
  guard task.terminationStatus == 0, let data = try? Data(contentsOf: drawn),
    let source = CGImageSourceCreateWithData(data as CFData, nil),
    let image = CGImageSourceCreateImageAtIndex(source, 0, nil)
  else { fail("ictool can't draw \(path)") }
  return image
}

/// Words in a font and color, ready to draw.
func words(_ text: String, font: CTFont, ink: CGColor) -> CFAttributedString {
  let look = [kCTFontAttributeName: font, kCTForegroundColorAttributeName: ink] as CFDictionary
  return CFAttributedStringCreate(nil, text as CFString, look)
}

/// Draws the brand's icon and name in a row at the top, and returns how far down the row ends.
func drawLockup(_ look: Look, in context: CGContext, layout: Layout) -> CGFloat {
  guard let brand = look.brand, look.icon != nil || brand.name != nil else { return layout.margin / 2 }
  let (side, top) = (layout.fontSize * 0.8, layout.margin * 0.45)
  var left = layout.margin
  if let icon = look.icon {
    context.saveGState()
    context.setShadow(
      offset: CGSize(width: 0, height: -side * 0.04), blur: side * 0.12,
      color: CGColor(gray: 0, alpha: 0.28))
    context.draw(icon, in: CGRect(x: left, y: layout.height - top - side, width: side, height: side))
    context.restoreGState()
    left += side * 1.3
  }
  if let name = brand.name {
    let font = typeface(layout.fontSize * 0.42, design: brand.design)
    // The name's capitals sit level with the middle of the icon.
    context.textPosition = CGPoint(
      x: left, y: layout.height - top - side / 2 - CTFontGetCapHeight(font) / 2)
    CTLineDraw(CTLineCreateWithAttributedString(words(name, font: font, ink: look.ink)), context)
  }
  return top + side + layout.fontSize * 0.28
}

/// The headline set in its box; a branded frame shrinks the type until every line shows.
func headline(_ text: String, look: Look, size: CGFloat, box: CGRect) -> CTFrame {
  var fontSize = size
  while true {
    let font = typeface(fontSize, design: look.brand?.design)
    let setter = CTFramesetterCreateWithAttributedString(words(text, font: font, ink: look.ink))
    let needed = CTFramesetterSuggestFrameSizeWithConstraints(
      setter, CFRange(), nil, CGSize(width: box.width, height: .greatestFiniteMagnitude), nil)
    if look.brand == nil || needed.height <= box.height {
      return CTFramesetterCreateFrame(setter, CFRange(), CGPath(rect: box, transform: nil), nil)
    }
    guard fontSize > size / 3 else { fail("the headline \"\(text)\" is too long to fit") }
    fontSize *= 0.96
  }
}

/// Draws the screen below the headline with rounded corners, over a shadow on a branded frame.
func drawScreen(_ shot: CGImage, in context: CGContext, layout: Layout, shadowOn ground: CGColor?) {
  let margin = layout.margin
  let room = CGSize(width: layout.width - margin * 2, height: layout.height - layout.top - margin / 2)
  let scale = min(room.width / CGFloat(shot.width), room.height / CGFloat(shot.height))
  let drawn = CGSize(width: CGFloat(shot.width) * scale, height: CGFloat(shot.height) * scale)
  let place = CGRect(
    x: (layout.width - drawn.width) / 2, y: margin / 2 + (room.height - drawn.height),
    width: drawn.width, height: drawn.height)
  let radius = drawn.width * 0.06
  let edge = CGPath(roundedRect: place, cornerWidth: radius, cornerHeight: radius, transform: nil)
  if let ground {
    context.saveGState()
    // The screen covers this shape but for its soft edge, which takes the background's color.
    context.setFillColor(ground)
    context.setShadow(
      offset: CGSize(width: 0, height: -margin * 0.12), blur: margin * 0.5,
      color: CGColor(gray: 0, alpha: 0.3))
    context.addPath(edge)
    context.fillPath()
    context.restoreGState()
  }
  context.addPath(edge)
  context.clip()
  context.draw(shot, in: place)
}

/// Draws the background, the brand's icon and name, the headline, then the screen.
func compose(_ shot: CGImage, headline text: String, size: Size, look: Look) -> CGImage {
  let layout = Layout(size)
  let colors = CGColorSpace(name: CGColorSpace.sRGB)!
  guard
    let context = CGContext(
      data: nil, width: size.width, height: size.height, bitsPerComponent: 8, bytesPerRow: 0,
      space: colors, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
  else { fail("no canvas") }
  context.interpolationQuality = .high
  context.setFillColor(look.background)
  context.fill(CGRect(x: 0, y: 0, width: layout.width, height: layout.height))
  if let glow = look.brand?.glow?.color,
    let fade = CGGradient(
      colorsSpace: colors, colors: [look.background, glow] as CFArray, locations: [0, 1]) {
    context.drawLinearGradient(fade, start: CGPoint(x: 0, y: layout.height), end: .zero, options: [])
  }
  let headTop = drawLockup(look, in: context, layout: layout)
  let box = CGRect(
    x: layout.margin, y: layout.height - layout.top, width: layout.width - layout.margin * 2,
    height: layout.top - headTop)
  CTFrameDraw(headline(text, look: look, size: layout.fontSize, box: box), context)
  drawScreen(shot, in: context, layout: layout, shadowOn: look.brand.map { _ in look.background })
  guard let image = context.makeImage() else { fail("no image") }
  return image
}

/// RGBA bytes of an image at its own size.
func pixels(of image: CGImage) -> [UInt8] {
  var bytes = [UInt8](repeating: 0, count: image.width * image.height * 4)
  bytes.withUnsafeMutableBytes { buffer in
    let context = CGContext(
      data: buffer.baseAddress, width: image.width, height: image.height, bitsPerComponent: 8,
      bytesPerRow: image.width * 4, space: CGColorSpace(name: CGColorSpace.sRGB)!,
      bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
    context?.draw(image, in: CGRect(x: 0, y: 0, width: image.width, height: image.height))
  }
  return bytes
}

/// The share of pixels that visibly differ, or 1 when the file is missing or another size.
func change(from url: URL, to image: CGImage) -> Double {
  guard let source = CGImageSourceCreateWithURL(url as CFURL, nil),
    let old = CGImageSourceCreateImageAtIndex(source, 0, nil),
    old.width == image.width, old.height == image.height
  else { return 1 }
  let before = pixels(of: old)
  let after = pixels(of: image)
  if before == after { return 0 }
  var changed = 0
  before.withUnsafeBufferPointer { old in
    after.withUnsafeBufferPointer { new in
      for pixel in stride(from: 0, to: old.count, by: 4) {
        let differs = (0..<3).contains { abs(Int(old[pixel + $0]) - Int(new[pixel + $0])) >= 12 }
        if differs { changed += 1 }
      }
    }
  }
  return Double(changed) / Double(before.count / 4)
}

/// Writes the image unless it only moved a blinking cursor or some glass, as two runs always do.
func save(_ image: CGImage, to url: URL) {
  guard change(from: url, to: image) >= keepsBelow else { return }
  // A failing frame ends the process while others write, so each lands whole by a rename.
  let partial = url.deletingLastPathComponent().appending(path: ".\(url.lastPathComponent).partial")
  guard
    let file = CGImageDestinationCreateWithURL(
      partial as CFURL, UTType.png.identifier as CFString, 1, nil)
  else { fail("can't write \(url.path)") }
  CGImageDestinationAddImage(file, image, nil)
  guard CGImageDestinationFinalize(file), rename(partial.path(), url.path()) == 0 else {
    fail("can't write \(url.path)")
  }
}

let arguments = CommandLine.arguments
guard arguments.count == 5 else { fail("usage: <config> <frames> <captures> <output>") }
let config = try JSONDecoder().decode(
  Config.self, from: Data(contentsOf: URL(filePath: arguments[1])))
let frames = try String(contentsOfFile: arguments[2], encoding: .utf8)
  .split(separator: "\n").map { $0.split(separator: "\t").map(String.init) }
let captures = URL(filePath: arguments[3])
let output = URL(filePath: arguments[4])
let look = Look(
  background: config.background.color, brand: config.brand, icon: config.brand?.icon.map(icon(at:)))
let files = FileManager.default
// A folder or frame the app dropped goes too, so a release can't carry it.
let kept = Set(config.sizes.map(\.folder))
for folder in (try? files.contentsOfDirectory(atPath: output.path())) ?? [] where !kept.contains(folder) {
  try files.removeItem(at: output.appending(path: folder))
}
/// One frame of one size, and the folder it is written to.
struct Job {
  let size: Size
  let folder: URL
  let frame: [String]
}
var jobs: [Job] = []
for size in config.sizes {
  let folder = output.appending(path: size.folder)
  try files.createDirectory(at: folder, withIntermediateDirectories: true)
  let names = Set(frames.map { "\($0[1]).png" })
  for file in try files.contentsOfDirectory(atPath: folder.path()) where !names.contains(file) {
    try files.removeItem(at: folder.appending(path: file))
  }
  for frame in frames { jobs.append(Job(size: size, folder: folder, frame: frame)) }
}
// Every frame of every size stands alone, so they run across the cores at once.
let queue = jobs
DispatchQueue.concurrentPerform(iterations: queue.count) { index in
  let job = queue[index]
  let frame = job.frame
  let capture = load(captures.appending(path: "\(job.size.folder)/\(frame[0]).png"))
  let shown = screen(in: capture, for: job.size, name: "\(job.size.folder)/\(frame[1])")
  let image = compose(shown, headline: frame[2], size: job.size, look: look)
  save(image, to: job.folder.appending(path: "\(frame[1]).png"))
}
