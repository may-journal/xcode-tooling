// Draws a branded frame: the app's icon and name, the headline, then the device.
// Every frame of one size shares one layout, so their headlines and devices line up.
import AppKit
import CoreText
import Foundation

/// One step of the type scale: its size beside the other steps, weight and tracking.
struct TypeStep {
  var size: CGFloat
  var weight = "700"
  /// Extra space after each letter, as a share of the type size.
  var tracking: CGFloat = 0

  /// Reads a `.type-<step>` rule of the tokens, such as `font-size: 64px; letter-spacing: -.02em`.
  init(named name: String, in tokens: Tokens?) {
    guard let rule = tokens?.step(name), let pixels = rule["font-size"] else {
      fail("the tokens hold no type step \(name)")
    }
    guard pixels.hasSuffix("px"), let size = Double(pixels.dropLast(2)) else {
      fail("the type step \(name) sizes its type as \(pixels), not in px")
    }
    self.size = CGFloat(size)
    weight = rule["font-weight"] ?? weight
    if let space = rule["letter-spacing"], space.hasSuffix("em"), let share = Double(space.dropLast(2)) {
      tracking = CGFloat(share)
    }
  }

  init(size: CGFloat) { self.size = size }
}

/// The look every frame shares, with each color, font file and the icon read once.
struct Look {
  let background: CGColor
  var glow, tile, bezel: CGColor?
  var ink = CGColor(red: 1, green: 1, blue: 1, alpha: 1)
  var quiet: CGColor
  var icon: CGImage?
  var name: String?
  var headline = TypeStep(size: 1)
  var heading = TypeStep(size: 1)
  /// The name's type size beside the headline's: the steps' own, when the brand names both.
  var nameScale: CGFloat = 0.42
  private var design: NSFontDescriptor.SystemDesign?
  private var faces: [String: CTFontDescriptor] = [:]

  init(_ brand: Brand, background: CGColor, tokens: Tokens?) {
    self.background = background
    (glow, tile, bezel) = (brand.glow?.color(tokens), brand.tile?.color(tokens), brand.bezel?.color(tokens))
    ink = brand.ink?.color(tokens) ?? ink
    quiet = brand.quiet?.color(tokens) ?? ink
    (icon, name) = (brand.icon.map(drawnIcon(at:)), brand.name)
    if let step = brand.headline { headline = TypeStep(named: step, in: tokens) }
    if let step = brand.heading { heading = TypeStep(named: step, in: tokens) }
    if brand.headline != nil, brand.heading != nil { nameScale = heading.size / headline.size }
    let designs = ["monospaced": NSFontDescriptor.SystemDesign.monospaced, "serif": .serif, "rounded": .rounded]
    if let named = brand.design {
      guard let known = designs[named] else {
        fail("brand.design is \(named), not one of \(designs.keys.sorted().joined(separator: ", "))")
      }
      design = known
    }
    for (weight, file) in brand.fonts ?? [:] {
      let found = CTFontManagerCreateFontDescriptorsFromData(file.read() as CFData) as? [CTFontDescriptor]
      guard let face = found?.first else { fail("the font for weight \(weight) is no font file") }
      faces[weight] = face
    }
  }

  /// A step's font at a size: the brand's file for its weight, or the system font.
  func font(_ step: TypeStep, size: CGFloat) -> CTFont {
    if let face = faces[step.weight] { return CTFontCreateWithFontDescriptor(face, size, nil) }
    let plain = NSFont.systemFont(ofSize: size, weight: (Int(step.weight) ?? 700) < 600 ? .regular : .bold)
    guard let design else { return plain }
    return plain.fontDescriptor.withDesign(design).flatMap { NSFont(descriptor: $0, size: size) } ?? plain
  }

  /// One line of words in a step, ready to measure and draw, exactly as the config or doc gives them.
  func line(_ text: String, step: TypeStep, size: CGFloat, color: CGColor) -> CTLine {
    let look =
      [
        kCTFontAttributeName: font(step, size: size), kCTForegroundColorAttributeName: color,
        kCTKernAttributeName: step.tracking * size
      ] as CFDictionary
    return CTLineCreateWithAttributedString(CFAttributedStringCreate(nil, text as CFString, look))
  }
}

/// The brand's icon as an image: a PNG or SVG as it is, or a `.icon` as Icon Composer's `ictool` draws it.
func drawnIcon(at path: String) -> CGImage {
  if path.hasSuffix(".svg") {
    var whole = CGRect(x: 0, y: 0, width: 1024, height: 1024)
    guard let image = NSImage(contentsOfFile: path)?.cgImage(forProposedRect: &whole, context: nil, hints: nil)
    else { fail("no icon at \(path)") }
    return image
  }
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

/// Where the parts of a branded frame go, the same for every frame of one size.
struct Layout {
  let width, height: CGFloat
  /// Whether the lockup and headline share one slim row, so the device fills the rest of the frame.
  let fill: Bool
  /// The one spacing unit: the margin on every side is two, and the gaps are one and one and a half.
  /// A fill layout's margin and gap below its row are one unit, and its unit is smaller.
  let unit: CGFloat
  var margin: CGFloat { fill ? unit : unit * 2 }
  /// The headline's type size, and the lines its tallest headline takes.
  var fontSize: CGFloat
  var lines = 1
  var lineHeight: CGFloat { fontSize * 1.1 }
  /// The side of the icon, which sets the height of the row above the headline.
  /// A stacked layout keeps it at the starting type size; a fill layout's follows its headline.
  var iconSide: CGFloat
  /// Whether the device has a bezel, which a fill layout's row lines up with.
  let bezel: Bool
  var headlineTop: CGFloat { fill ? margin : margin + iconSide + unit }
  var deviceTop: CGFloat { headlineTop + CGFloat(lines) * lineHeight + unit * (fill ? 1 : 1.5) }
  /// The screen's shape, which a fill layout's row lines up with.
  let shape: CGSize
  /// The width of the lockup and the gap after it, ahead of a fill layout's headline.
  private var lockupWidth: CGFloat = 0

  /// Sizes the type so each headline of the set fits its lines, and counts them.
  /// That is two lines, or one beside a fill layout's lockup.
  init(_ size: Size, headlines: [String], look: Look) {
    (width, height) = (CGFloat(size.width), CGFloat(size.height))
    fill = size.layout == "fill"
    bezel = look.bezel != nil
    unit = min(width, height) * (fill ? 0.025 : 0.035)
    fontSize = min(width * 0.085, height * 0.05) * (fill ? 0.9 : 1)
    let shown = size.screen ?? Pixels(width: size.width, height: size.height)
    shape = CGSize(width: shown.width, height: shown.height)
    iconSide = fontSize * 0.8
    let floor = fontSize / 3
    while true {
      if fill { iconSide = fontSize * 0.8 }
      let lockup = fill ? Layout.lockupWidth(look, fontSize: fontSize) : 0
      // An empty lockup leaves no gap ahead of the headline.
      lockupWidth = lockup > 0 ? lockup + unit : 0
      let split = headlines.map { broken($0, look: look) }
      guard let long = split.firstIndex(of: nil) else {
        lines = split.compactMap { $0?.count }.max() ?? 1
        return
      }
      fontSize *= 0.97
      guard fontSize > floor else {
        let room = fill ? "one line beside the lockup" : "two lines"
        fail("the headline \"\(headlines[long])\" is too long to fit on \(room) of \(size.folder)")
      }
    }
  }

  /// The width the icon and the name take at a headline type size.
  static func lockupWidth(_ look: Look, fontSize: CGFloat) -> CGFloat {
    let icon = look.icon == nil ? 0 : fontSize * 0.8 * 1.3
    guard let name = look.name else { return icon }
    let line = look.line(name, step: look.heading, size: fontSize * look.nameScale, color: look.quiet)
    return icon + CTLineGetTypographicBounds(line, nil, nil, nil)
  }

  /// Where the lockup starts: the margin, or a fill layout's device edge, so the row lines up with it.
  var rowLeft: CGFloat { fill ? device().outer.minX : margin }
  /// Where the headline starts: the margin, or past a fill layout's lockup.
  var headlineLeft: CGFloat { rowLeft + lockupWidth }

  /// A headline as one line, or as the two lines nearest in width, or nothing when neither fits.
  /// A fill layout's headline takes one line, between its lockup and the device's right edge.
  func broken(_ text: String, look: Look) -> [String]? {
    let room = width - rowLeft * 2 - lockupWidth
    let wide = { (words: String) in
      CTLineGetTypographicBounds(
        look.line(words, step: look.headline, size: fontSize, color: look.ink), nil, nil, nil)
    }
    if wide(text) <= room { return [text] }
    guard !fill else { return nil }
    // Each pair is the headline cut at one of its own spaces, so no letter of it changes.
    let pairs = text.indices.filter { text[$0] == " " }.map { cut in
      [String(text[..<cut]), String(text[text.index(after: cut)...])]
    }
    let best = pairs.min { max(wide($0[0]), wide($0[1])) < max(wide($1[0]), wide($1[1])) }
    guard let best, max(wide(best[0]), wide(best[1])) <= room else { return nil }
    return best
  }

  /// The device's outline, as tall as the room under the headline and centered, and its bezel's width.
  func device() -> (outer: CGRect, edge: CGFloat) {
    let room = CGSize(width: width - margin * 2, height: height - deviceTop - margin)
    let fit = { (room: CGSize) in min(room.width / shape.width, room.height / shape.height) }
    // The bezel is as thick beside the device as a site phone's: 8 of its 280 points.
    let edge = bezel ? min(shape.width, shape.height) * fit(room) * 8 / 280 : 0
    let scale = fit(CGSize(width: room.width - edge * 2, height: room.height - edge * 2))
    let screen = CGSize(width: shape.width * scale, height: shape.height * scale)
    let outer = CGRect(
      x: (width - screen.width) / 2 - edge, y: height - deviceTop - screen.height - edge * 2,
      width: screen.width + edge * 2, height: screen.height + edge * 2)
    return (outer, edge)
  }
}

/// A rounded rectangle's path.
func rounded(_ place: CGRect, _ radius: CGFloat) -> CGPath {
  CGPath(roundedRect: place, cornerWidth: radius, cornerHeight: radius, transform: nil)
}

/// Every word the tool draws, written to the file `SCREENSHOTS_DRAWN` names, so a test can read them.
final class DrawnWords: @unchecked Sendable {
  private let lock = NSLock()
  private let file = ProcessInfo.processInfo.environment["SCREENSHOTS_DRAWN"].flatMap { path -> FileHandle? in
    FileManager.default.createFile(atPath: path, contents: nil)
    return FileHandle(forWritingAtPath: path)
  }

  /// Notes the words one frame is about to draw.
  func note(_ words: String, on frame: String) {
    lock.withLock { file?.write(Data("\(frame)\t\(words)\n".utf8)) }
  }
}
let drawnWords = DrawnWords()

/// Draws the icon on its tile, then the app's name as the config writes it.
func drawLockup(_ look: Look, frame: String, in context: CGContext, layout: Layout) {
  let side = layout.iconSide
  // A fill layout's icon sits in the middle of its row, beside the headline.
  let lift = layout.fill ? (layout.lineHeight - side) / 2 : 0
  let top = layout.height - layout.margin - lift - side
  var left = layout.rowLeft
  if let icon = look.icon {
    let place = CGRect(x: left, y: top, width: side, height: side)
    context.saveGState()
    if let tile = look.tile {
      context.addPath(rounded(place, side * 0.22))
      context.clip()
      context.setFillColor(tile)
      context.fill(place)
    }
    context.draw(icon, in: place)
    context.restoreGState()
    left += side * 1.3
  }
  guard let name = look.name else { return }
  let size = layout.fontSize * look.nameScale
  let font = look.font(look.heading, size: size)
  // The heading's capitals sit level with the middle of the icon.
  context.textPosition = CGPoint(x: left, y: top + side / 2 - CTFontGetCapHeight(font) / 2)
  drawnWords.note(name, on: frame)
  CTLineDraw(look.line(name, step: look.heading, size: size, color: look.quiet), context)
}

/// Draws the screen in its device, as tall as the room under the headline, centered.
func drawDevice(_ shot: CGImage, look: Look, in context: CGContext, layout: Layout) {
  let shape = CGSize(width: shot.width, height: shot.height)
  let (outer, edge) = layout.device()
  // A phone's corners are as round as a site phone's, and a wider device's are tighter.
  let short = min(outer.width, outer.height)
  let corner = short * (look.bezel == nil ? 0.06 : shape.height > shape.width * 1.8 ? 44 / 280 : 0.05)
  // Two soft shadows fall below the device, each cast by a shape narrower than it.
  for (drop, blur, inset, strength) in [(40.0, 70.0, 30.0, 0.45), (12.0, 24.0, 12.0, 0.3)] {
    let point = short / 280
    context.saveGState()
    context.setShadow(
      offset: CGSize(width: 0, height: -drop * point), blur: blur * point,
      color: CGColor(gray: 0, alpha: strength))
    context.setFillColor(look.bezel ?? look.background)
    context.addPath(rounded(outer.insetBy(dx: inset * point, dy: inset * point), corner))
    context.fillPath()
    context.restoreGState()
  }
  context.setFillColor(look.bezel ?? look.background)
  context.addPath(rounded(outer, corner))
  context.fillPath()
  context.addPath(rounded(outer.insetBy(dx: edge, dy: edge), max(corner - edge, 0)))
  context.clip()
  context.draw(shot, in: outer.insetBy(dx: edge, dy: edge))
}

/// Draws a branded frame: the background, the lockup, the headline and the device.
func composeBranded(_ shot: CGImage, frame: [String], size: Size, look: Look, layout: Layout) -> CGImage {
  let colors = CGColorSpace(name: CGColorSpace.sRGB)!
  guard
    let context = CGContext(
      data: nil, width: size.width, height: size.height, bitsPerComponent: 8, bytesPerRow: 0,
      space: colors, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
  else { fail("no canvas") }
  context.interpolationQuality = .high
  context.setFillColor(look.background)
  context.fill(CGRect(x: 0, y: 0, width: layout.width, height: layout.height))
  if let glow = look.glow,
    let fade = CGGradient(colorsSpace: colors, colors: [look.background, glow] as CFArray, locations: [0, 1]) {
    context.drawLinearGradient(fade, start: CGPoint(x: 0, y: layout.height), end: .zero, options: [])
  }
  drawLockup(look, frame: frame[1], in: context, layout: layout)
  let font = look.font(look.headline, size: layout.fontSize)
  let (rise, fall) = (CTFontGetAscent(font), CTFontGetDescent(font))
  for (row, words) in (layout.broken(frame[2], look: look) ?? [frame[2]]).enumerated() {
    let top = layout.headlineTop + CGFloat(row) * layout.lineHeight
    context.textPosition = CGPoint(
      x: layout.headlineLeft, y: layout.height - top - (layout.lineHeight - rise - fall) / 2 - rise)
    drawnWords.note(words, on: frame[1])
    CTLineDraw(look.line(words, step: look.headline, size: layout.fontSize, color: look.ink), context)
  }
  drawDevice(shot, look: look, in: context, layout: layout)
  guard let image = context.makeImage() else { fail("no image") }
  return image
}
