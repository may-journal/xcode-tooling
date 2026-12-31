// Puts each captured screen under its headline at the exact App Store size, in the app's brand.
// It fails on a capture of the wrong size or a blank one, and screenshots-compose.sh runs it.
import CoreGraphics
import CoreText
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// The share of changed pixels that two runs of the same app reach; below it a file stays.
let keepsBelow = 0.0002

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
/// A test names a picture once its screen is still, so only a numbered one can be blank by mistake.
func screen(in capture: CGImage, for size: Size, name: String, isNumbered: Bool) -> CGImage {
  let expected = size.capture ?? Pixels(width: size.width, height: size.height)
  guard capture.width == expected.width, capture.height == expected.height else {
    fail("\(name) is \(capture.width)x\(capture.height), expected \(expected)")
  }
  let corner = size.screen ?? Pixels(width: size.width, height: size.height)
  let crop = CGRect(x: 0, y: 0, width: corner.width, height: corner.height)
  guard let shown = capture.cropping(to: crop) else { fail("\(name) won't crop") }
  if isNumbered { requireContent(shown, name: name) }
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
  else { fail(noCanvas) }
  context.draw(shot, in: CGRect(x: 0, y: 0, width: width, height: height))
  context.draw(row, in: CGRect(x: 0, y: height - CGFloat(bar), width: width, height: CGFloat(bar)))
  guard let image = context.makeImage() else { fail(noImage) }
  return image
}

/// Draws the plain frame: a white headline, then the screen below it with rounded corners.
func composePlain(_ shot: CGImage, headline: String, size: Size, background: CGColor) -> CGImage {
  let width = CGFloat(size.width)
  let height = CGFloat(size.height)
  guard
    let context = CGContext(
      data: nil, width: size.width, height: size.height, bitsPerComponent: 8, bytesPerRow: 0,
      space: CGColorSpace(name: CGColorSpace.sRGB)!,
      bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
  else { fail(noCanvas) }
  context.setFillColor(background)
  context.fill(CGRect(x: 0, y: 0, width: width, height: height))

  let margin = width * 0.07
  let top = height * 0.21
  let fontSize = min(width * 0.085, height * 0.05)
  let font = CTFontCreateUIFontForLanguage(.system, fontSize, nil)
  let bold = font.flatMap { CTFontCreateCopyWithSymbolicTraits($0, fontSize, nil, .boldTrait, .boldTrait) }
  let words = NSAttributedString(
    string: headline,
    attributes: [
      kCTFontAttributeName as NSAttributedString.Key: bold ?? font as Any,
      kCTForegroundColorAttributeName as NSAttributedString.Key:
        CGColor(red: 1, green: 1, blue: 1, alpha: 1)
    ])
  let box = CGRect(x: margin, y: height - top, width: width - margin * 2, height: top - margin / 2)
  let setter = CTFramesetterCreateWithAttributedString(words)
  CTFrameDraw(
    CTFramesetterCreateFrame(setter, CFRange(), CGPath(rect: box, transform: nil), nil), context)

  let room = CGSize(width: width - margin * 2, height: height - top - margin / 2)
  let scale = min(
    room.width / CGFloat(shot.width), room.height / CGFloat(shot.height))
  let drawn = CGSize(width: CGFloat(shot.width) * scale, height: CGFloat(shot.height) * scale)
  let place = CGRect(
    x: (width - drawn.width) / 2, y: margin / 2 + (room.height - drawn.height), width: drawn.width,
    height: drawn.height)
  let radius = drawn.width * 0.06
  context.addPath(CGPath(roundedRect: place, cornerWidth: radius, cornerHeight: radius, transform: nil))
  context.clip()
  context.interpolationQuality = .high
  context.draw(shot, in: place)
  guard let image = context.makeImage() else { fail(noImage) }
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
let tokens = config.tokens.map(Tokens.init(at:))
let background = config.background.color(tokens)
let look = config.brand.map { Look($0, background: background, tokens: tokens) }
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
  /// The frame's place in the set, which picks its colors.
  let index: Int
}
var jobs: [Job] = []
/// Each size's layout on a branded run, which every frame of the size shares.
var layouts: [String: Layout] = [:]
for name in (look?.keywords.keys).map(Array.init) ?? [] where !frames.contains(where: { $0[1] == name }) {
  fail("brand.keywords names \(name), which is no frame")
}
for size in config.sizes {
  let layout = size.layout ?? look?.layout
  if let layout {
    guard ["fill", "bleed"].contains(layout) else { fail("\(size.folder) has the layout \(layout), not fill or bleed") }
    guard look != nil else { fail("\(size.folder) has the \(layout) layout, which needs a brand") }
  }
  let folder = output.appending(path: size.folder)
  let frames = size.shows(frames)
  try files.createDirectory(at: folder, withIntermediateDirectories: true)
  let names = Set(frames.map { "\($0[1]).png" })
  for file in try files.contentsOfDirectory(atPath: folder.path()) where !names.contains(file) {
    try files.removeItem(at: folder.appending(path: file))
  }
  for (index, frame) in frames.enumerated() { jobs.append(Job(size: size, folder: folder, frame: frame, index: index)) }
  if let look { layouts[size.folder] = Layout(size, layout: layout, frames: frames, look: look) }
}
// Every frame of every size stands alone, so they run across the cores at once.
let (queue, placed) = (jobs, layouts)
DispatchQueue.concurrentPerform(iterations: queue.count) { index in
  let job = queue[index]
  let frame = job.frame
  let capture = load(captures.appending(path: "\(job.size.folder)/\(frame[0]).png"))
  let shown = screen(
    in: capture, for: job.size, name: "\(job.size.folder)/\(frame[1])", isNumbered: Int(frame[0]) != nil)
  let image =
    if let look, let layout = placed[job.size.folder] {
      composeBranded(shown, frame: frame, index: job.index, look: look, layout: layout)
    } else {
      composePlain(shown, headline: frame[2], size: job.size, background: background)
    }
  save(image, to: job.folder.appending(path: "\(frame[1]).png"))
}
