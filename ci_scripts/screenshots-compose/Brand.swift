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

/// One frame's colors: the brand's, or its turn of the rhythm's.
struct Shade {
  var background, ink, quiet: CGColor
  var keyword, caret: CGColor?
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
  /// The colors of each frame in turn, which repeat.
  var shades: [Shade] = []
  /// The words each frame shows in its keyword color, by frame name, and the first bleed frame's heading.
  var keywords: [String: String] = [:]
  var slugline: String?
  /// The layout of every size that names none.
  var layout: String?
  private var design: NSFontDescriptor.SystemDesign?
  private var faces: [String: CTFontDescriptor] = [:]

  init(_ brand: Brand, background: CGColor, tokens: Tokens?) {
    self.background = background
    (glow, tile, bezel) = (brand.glow?.color(tokens), brand.tile?.color(tokens), brand.bezel?.color(tokens))
    ink = brand.ink?.color(tokens) ?? ink
    quiet = brand.quiet?.color(tokens) ?? ink
    (icon, name) = (brand.icon.map(drawnIcon(at:)), brand.name)
    (keywords, slugline, layout) = (brand.keywords ?? [:], brand.slugline, brand.layout)
    let base = Shade(
      background: background, ink: ink, quiet: quiet, keyword: brand.keyword?.color(tokens),
      caret: brand.caret?.color(tokens))
    guard brand.rhythm?.isEmpty != true else { fail("brand.rhythm lists no colors") }
    shades = (brand.rhythm ?? [Palette()]).map { turn in
      let ink = turn.ink?.color(tokens) ?? base.ink
      // A brand with no quiet color draws its name in the ink, so a turn with its own ink does too.
      let quiet = turn.quiet?.color(tokens) ?? (brand.quiet == nil ? ink : base.quiet)
      return Shade(
        background: turn.background?.color(tokens) ?? base.background, ink: ink, quiet: quiet,
        keyword: turn.keyword?.color(tokens) ?? base.keyword, caret: turn.caret?.color(tokens) ?? base.caret)
    }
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
  /// The part of it that `marked` covers takes the color `mark`.
  func line(
    _ text: String, step: TypeStep, size: CGFloat, color: CGColor, marked: NSRange? = nil, mark: CGColor? = nil
  ) -> CTLine {
    let look: [NSAttributedString.Key: Any] = [
      kCTFontAttributeName as NSAttributedString.Key: font(step, size: size),
      kCTForegroundColorAttributeName as NSAttributedString.Key: color,
      kCTKernAttributeName as NSAttributedString.Key: step.tracking * size
    ]
    let words = NSMutableAttributedString(string: text, attributes: look)
    if let marked, let mark, marked.length > 0 {
      words.addAttribute(kCTForegroundColorAttributeName as NSAttributedString.Key, value: mark, range: marked)
    }
    return CTLineCreateWithAttributedString(words)
  }

  /// The colors of a frame by its place in the set.
  func shade(_ index: Int) -> Shade { shades[index % shades.count] }

  /// Whether any frame ends its headline on a caret, which the last line makes room for.
  var caret: Bool { shades.contains { $0.caret != nil } }

  /// Where a frame's keyword sits in its headline; a keyword the headline lacks fails by name.
  func keyword(of frame: String, in headline: String) -> NSRange? {
    guard let words = keywords[frame] else { return nil }
    let found = (headline as NSString).range(of: words)
    guard found.location != NSNotFound else {
      fail("the keyword \"\(words)\" of \(frame) is not in its headline \"\(headline)\"")
    }
    return found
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
/// A bleed layout puts the slugline in place of the name.
func drawLockup(_ look: Look, frame: String, shade: Shade, in context: CGContext, layout: Layout) {
  let side = layout.iconSide
  // A fill layout's icon sits in the middle of its row, beside the headline.
  let lift = layout.fill ? (layout.lineHeight - side) / 2 : 0
  let above = layout.bleed ? layout.headlineTop(lines: layout.firstLines) - layout.lockupRow : layout.margin + lift
  let top = layout.height - above - side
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
  guard let name = layout.bleed ? look.slugline ?? look.name : look.name else { return }
  let size = layout.fontSize * look.nameScale
  let font = look.font(look.heading, size: size)
  // The heading's capitals sit level with the middle of the icon.
  context.textPosition = CGPoint(x: left, y: top + side / 2 - CTFontGetCapHeight(font) / 2)
  drawnWords.note(name, on: frame)
  CTLineDraw(look.line(name, step: look.heading, size: size, color: shade.quiet), context)
}

/// Draws a Mac app's window as the whole screen of a laptop: its lid, and the base it stands on.
/// macOS gave the capture its own round corners, so nothing here cuts it.
func drawLaptop(_ shot: CGImage, look: Look, in context: CGContext, layout: Layout) {
  let (lid, edge) = layout.device()
  let side = lid.width * Layout.baseSide
  let deep = lid.width * Layout.baseDepth
  let base = CGRect(x: lid.minX - side, y: lid.minY - deep, width: lid.width + side * 2, height: deep)
  drawBase(base, in: context)
  // A hairline of the lid's metal shows around its black glass.
  let metal = lid.width * 0.0022
  context.setFillColor(CGColor(gray: 0.62, alpha: 1))
  context.addPath(lidShape(lid.insetBy(dx: -metal, dy: -metal), edge * 1.7))
  context.fillPath()
  context.setFillColor(look.bezel ?? CGColor(gray: 0, alpha: 1))
  context.addPath(lidShape(lid, edge * 1.6))
  context.fillPath()
  context.draw(shot, in: lid.insetBy(dx: edge, dy: edge))
}

/// A lid's outline, round at the top and square where it meets the base.
func lidShape(_ place: CGRect, _ corner: CGFloat) -> CGPath {
  let path = CGMutablePath()
  path.move(to: CGPoint(x: place.minX, y: place.minY))
  path.addArc(
    tangent1End: CGPoint(x: place.minX, y: place.maxY), tangent2End: CGPoint(x: place.maxX, y: place.maxY),
    radius: corner)
  path.addArc(
    tangent1End: CGPoint(x: place.maxX, y: place.maxY), tangent2End: CGPoint(x: place.maxX, y: place.minY),
    radius: corner)
  path.addLine(to: CGPoint(x: place.maxX, y: place.minY))
  path.closeSubpath()
  return path
}

/// Draws a laptop's base from the front, over its shadow, with the dip a thumb opens the lid by.
func drawBase(_ place: CGRect, in context: CGContext) {
  let shape = CGMutablePath()
  let round = place.height * 0.8
  shape.move(to: CGPoint(x: place.minX, y: place.maxY))
  shape.addArc(
    tangent1End: CGPoint(x: place.minX, y: place.minY), tangent2End: CGPoint(x: place.maxX, y: place.minY),
    radius: round)
  shape.addArc(
    tangent1End: CGPoint(x: place.maxX, y: place.minY), tangent2End: CGPoint(x: place.maxX, y: place.maxY),
    radius: round)
  shape.addLine(to: CGPoint(x: place.maxX, y: place.maxY))
  shape.closeSubpath()
  context.saveGState()
  context.setShadow(
    offset: CGSize(width: 0, height: -place.height * 0.5), blur: place.height * 1.2,
    color: CGColor(gray: 0, alpha: 0.4))
  context.setFillColor(CGColor(gray: 0.7, alpha: 1))
  context.addPath(shape)
  context.fillPath()
  context.restoreGState()
  context.saveGState()
  context.addPath(shape)
  context.clip()
  let grays = [0.93, 0.8, 0.52].map { CGColor(gray: $0, alpha: 1) }
  let space = CGColorSpaceCreateDeviceGray()
  if let fade = CGGradient(colorsSpace: space, colors: grays as CFArray, locations: [0, 0.55, 1]) {
    context.drawLinearGradient(
      fade, start: CGPoint(x: 0, y: place.maxY), end: CGPoint(x: 0, y: place.minY), options: [])
  }
  let dip = CGRect(
    x: place.midX - place.width * 0.065, y: place.maxY - place.height * 0.38, width: place.width * 0.13,
    height: place.height * 0.76)
  context.setFillColor(CGColor(gray: 0.66, alpha: 1))
  context.addPath(rounded(dip, place.height * 0.36))
  context.fillPath()
  context.restoreGState()
}

/// Draws the screen in its device, placed by the layout.
func drawDevice(_ shot: CGImage, look: Look, shade: Shade, in context: CGContext, layout: Layout) {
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
    context.setFillColor(look.bezel ?? shade.background)
    context.addPath(rounded(outer.insetBy(dx: inset * point, dy: inset * point), corner))
    context.fillPath()
    context.restoreGState()
  }
  context.setFillColor(look.bezel ?? shade.background)
  context.addPath(rounded(outer, corner))
  context.fillPath()
  context.addPath(rounded(outer.insetBy(dx: edge, dy: edge), max(corner - edge, 0)))
  context.clip()
  context.draw(shot, in: outer.insetBy(dx: edge, dy: edge))
}

/// Draws a branded frame: the background, the lockup, the headline and the device.
/// The frame's place in the set picks its colors, and a bleed layout's first frame alone has the lockup.
func composeBranded(_ shot: CGImage, frame: [String], index: Int, look: Look, layout: Layout) -> CGImage {
  let colors = CGColorSpace(name: CGColorSpace.sRGB)!
  guard
    let context = CGContext(
      data: nil, width: Int(layout.width), height: Int(layout.height), bitsPerComponent: 8, bytesPerRow: 0,
      space: colors, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
  else { fail(noCanvas) }
  let shade = look.shade(index)
  context.interpolationQuality = .high
  context.setFillColor(shade.background)
  context.fill(CGRect(x: 0, y: 0, width: layout.width, height: layout.height))
  if let glow = look.glow,
    let fade = CGGradient(colorsSpace: colors, colors: [shade.background, glow] as CFArray, locations: [0, 1]) {
    context.drawLinearGradient(fade, start: CGPoint(x: 0, y: layout.height), end: .zero, options: [])
  }
  if !layout.bleed || index == 0 { drawLockup(look, frame: frame[1], shade: shade, in: context, layout: layout) }
  let font = look.font(look.headline, size: layout.fontSize)
  let (rise, fall) = (CTFontGetAscent(font), CTFontGetDescent(font))
  let keyword = look.keyword(of: frame[1], in: frame[2])
  let rows = layout.broken(frame[2], keyword: keyword, look: look) ?? [frame[2]]
  var start = 0
  var end = CGPoint.zero
  for (row, words) in rows.enumerated() {
    let top = layout.headlineTop(lines: rows.count) + CGFloat(row) * layout.lineHeight
    let baseline = CGPoint(
      x: layout.headlineLeft, y: layout.height - top - (layout.lineHeight - rise - fall) / 2 - rise)
    context.textPosition = baseline
    // The keyword's place in this row, from its place in the whole headline.
    let marked = keyword.map { NSIntersectionRange($0, NSRange(location: start, length: (words as NSString).length)) }
      .map { NSRange(location: $0.location - start, length: $0.length) }
    let line = look.line(
      words, step: look.headline, size: layout.fontSize, color: shade.ink, marked: marked, mark: shade.keyword)
    drawnWords.note(words, on: frame[1])
    CTLineDraw(line, context)
    start += (words as NSString).length + 1
    end = CGPoint(x: baseline.x + CTLineGetTypographicBounds(line, nil, nil, nil), y: baseline.y)
  }
  if let caret = shade.caret {
    // A block as tall as the capitals and a little more, after the last word.
    let (gap, wide) = Layout.caret(layout.fontSize)
    context.setFillColor(caret)
    context.fill(CGRect(x: end.x + gap, y: end.y - layout.fontSize * 0.06, width: wide, height: layout.fontSize * 0.72))
  }
  if layout.isWindow {
    drawLaptop(shot, look: look, in: context, layout: layout)
  } else {
    drawDevice(shot, look: look, shade: shade, in: context, layout: layout)
  }
  guard let image = context.makeImage() else { fail(noImage) }
  return image
}
