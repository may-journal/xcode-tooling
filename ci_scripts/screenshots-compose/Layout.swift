// Where each part of a branded frame goes, which every frame of one size shares.
import CoreText
import Foundation

/// Where the parts of a branded frame go, the same for every frame of one size.
struct Layout {
  let width, height: CGFloat
  /// Whether the lockup and headline share one slim row, so the device fills the rest of the frame.
  let fill: Bool
  /// Whether the headline sits top left over a wide device that runs off the bottom edge.
  let bleed: Bool
  /// The one spacing unit: the margin on every side is two, and the gaps are one and one and a half.
  /// A fill or bleed layout's margin is one unit, and its unit is smaller.
  let unit: CGFloat
  var margin: CGFloat { fill || bleed ? unit : unit * 2 }
  /// The headline's type size, and the lines its tallest headline takes.
  var fontSize: CGFloat
  var lines = 1
  /// The lines of the first frame's headline, which a bleed layout's lockup sits above.
  var firstLines = 1
  var lineHeight: CGFloat { fontSize * 1.1 }
  /// The side of the icon, which sets the height of the row above the headline.
  /// A stacked layout keeps it at the starting type size; a fill or bleed layout's follows its headline.
  var iconSide: CGFloat
  /// Whether the screen is a Mac app's window, which comes with its own corners.
  let isWindow: Bool
  /// Whether the device has a bezel, which a fill layout's row lines up with.
  let bezel: Bool
  /// The share of the width a bleed layout's device takes.
  static let bleedWidth: CGFloat = 0.84
  /// The gap between the headline and the device.
  var gap: CGFloat { unit * (fill ? 1 : bleed ? 1.2 : 1.5) }
  /// The height a bleed layout's first frame gives its lockup, above the headline; none without a lockup.
  var lockupRow: CGFloat = 0
  var deviceTop: CGFloat {
    guard bleed else { return headlineTop(lines: lines) + CGFloat(lines) * lineHeight + gap }
    let words = max(CGFloat(lines) * lineHeight, CGFloat(firstLines) * lineHeight + lockupRow)
    return margin + words + gap
  }
  /// The screen's shape, which a fill layout's row lines up with.
  let shape: CGSize
  /// The width of the lockup and the gap after it, ahead of a fill layout's headline.
  private var lockupWidth: CGFloat = 0
  /// The most lines one headline may take.
  private var most: Int { fill ? 1 : bleed ? 3 : 2 }

  /// Sizes the type so each headline fits its lines: two, one beside a fill lockup, or three over a bleed device.
  /// A bleed layout's capitals must also stay readable in a search result.
  init(_ size: Size, layout: String?, frames: [[String]], look: Look) {
    (width, height) = (CGFloat(size.width), CGFloat(size.height))
    fill = layout == "fill"
    bleed = layout == "bleed"
    isWindow = size.platform == "mac"
    bezel = look.bezel != nil
    let short = min(width, height)
    unit = short * (isWindow ? 0.042 : fill ? 0.025 : bleed ? 0.05 : 0.035)
    fontSize = bleed ? short * 0.097 : min(width * 0.085, height * 0.05) * (isWindow ? 1.15 : fill ? 0.9 : 1)
    let shown = size.screen ?? Pixels(width: size.width, height: size.height)
    shape = CGSize(width: shown.width, height: shown.height)
    iconSide = fontSize * 0.8
    let floor = fontSize / 3
    while true {
      if fill { iconSide = fontSize * 0.8 }
      if bleed { iconSide = fontSize * look.nameScale * 1.35 }
      let lockup = fill ? Layout.lockupWidth(look, fontSize: fontSize) : 0
      // An empty lockup leaves no gap ahead of the headline.
      lockupWidth = lockup > 0 ? lockup + unit : 0
      let split = frames.map { broken($0[2], keyword: look.keyword(of: $0[1], in: $0[2]), look: look) }
      guard let long = split.firstIndex(of: nil) else {
        lines = split.compactMap { $0?.count }.max() ?? 1
        firstLines = split.first??.count ?? 1
        if bleed {
          let first = look.slugline ?? look.name
          lockupRow = look.icon == nil && first == nil ? 0 : iconSide + unit * 0.5
          readable(look, folder: size.folder)
        }
        return
      }
      fontSize *= 0.97
      if bleed, capitals(look) < height * 0.025 {
        fail("the headline \"\(frames[long][2])\" needs type too small to read at 120 px wide on \(size.folder)")
      }
      guard fontSize > floor else {
        let room = fill ? "one line beside the lockup" : bleed ? "three lines" : "two lines"
        fail("the headline \"\(frames[long][2])\" is too long to fit on \(room) of \(size.folder)")
      }
    }
  }

  /// The height of the headline's capitals at its type size.
  func capitals(_ look: Look) -> CGFloat { CTFontGetCapHeight(look.font(look.headline, size: fontSize)) }

  /// Fails unless the capitals stay 2.5% of the frame's height at 120 px wide, as a search result shows it.
  /// On a phone's 1320 x 2868 that is 6.5 px.
  func readable(_ look: Look, folder: String) {
    let thumbnail = 120 / width
    let (tall, least) = (capitals(look) * thumbnail, height * 0.025 * thumbnail)
    guard tall >= least else {
      fail(String(format: "the headline capitals of %@ are %.1f px at 120 px wide, under %.1f px", folder, tall, least))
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
  /// Where a headline of so many lines starts. A bleed layout's ends one gap above the device.
  func headlineTop(lines count: Int) -> CGFloat {
    if bleed { return deviceTop - gap - CGFloat(count) * lineHeight }
    return fill ? margin : margin + iconSide + unit
  }

  /// The block caret's distance from the last word and its width, at a type size.
  static func caret(_ size: CGFloat) -> (gap: CGFloat, width: CGFloat) { (size * 0.12, size * 0.42) }

  /// A headline in the fewest lines that fit, nearest in width, or nothing when the most lines can't hold it.
  /// Each cut falls at one of its own spaces outside the keyword, so no letter changes.
  func broken(_ text: String, keyword: NSRange? = nil, look: Look) -> [String]? {
    let room = width - rowLeft * 2 - lockupWidth
    let caret = look.caret ? Layout.caret(fontSize).gap + Layout.caret(fontSize).width : 0
    let wide = { (words: String) in
      CTLineGetTypographicBounds(
        look.line(words, step: look.headline, size: fontSize, color: look.ink), nil, nil, nil)
    }
    let whole = text as NSString
    let spaces = (0..<whole.length).filter { spot in
      guard whole.character(at: spot) == 0x20 else { return false }
      guard let keyword else { return true }
      return spot <= keyword.location || spot >= keyword.location + keyword.length
    }
    for count in 1...most {
      // The best split so far: its widest line, then how ragged its lines are.
      var best: (score: CGSize, parts: [String])?
      for cuts in choose(count - 1, from: spaces) {
        let edges = [-1] + cuts + [whole.length]
        let parts = (1..<edges.count).map { whole.substring(with: NSRange(edges[$0 - 1] + 1..<edges[$0])) }
        let widths = parts.indices.map { wide(parts[$0]) + ($0 == parts.count - 1 ? caret : 0) }
        let widest = widths.max() ?? 0
        guard widest <= room else { continue }
        let score = CGSize(width: widest, height: widths.reduce(0) { $0 + (widest - $1) * (widest - $1) })
        if let old = best?.score, widest > old.width - 0.5, widest > old.width + 0.5 || score.height >= old.height {
          continue
        }
        best = (score, parts)
      }
      if let best { return best.parts }
    }
    return nil
  }

  /// A laptop's base, as shares of its lid's width: how far it reaches past each side, and how thick it is.
  static let baseSide: CGFloat = 0.055
  static let baseDepth: CGFloat = 0.022

  /// The lid of the largest laptop whose base fits the room, and the width of the black around its screen.
  private func laptop() -> (outer: CGRect, edge: CGFloat) {
    let edge: CGFloat = 0.014
    let tall = (1 - edge * 2) * shape.height / shape.width + edge * 2
    let wide = min(
      (width - margin * 2) / (1 + Layout.baseSide * 2), (height - deviceTop - margin) / (tall + Layout.baseDepth))
    let lid = CGRect(
      x: (width - wide) / 2, y: height - deviceTop - wide * tall, width: wide, height: wide * tall)
    return (lid, wide * edge)
  }

  /// The device's outline and its bezel's width: a bleed device is a share of the width and runs off the bottom.
  /// Any other is as tall as the room under the headline.
  func device() -> (outer: CGRect, edge: CGFloat) {
    if isWindow { return laptop() }
    if bleed {
      let across = width * Layout.bleedWidth
      // A thin bezel: an eightieth of the device's short side.
      let edge = bezel ? min(across, across * shape.height / shape.width) / 80 : 0
      let scale = (across - edge * 2) / shape.width
      let tall = shape.height * scale + edge * 2
      return (CGRect(x: (width - across) / 2, y: height - deviceTop - tall, width: across, height: tall), edge)
    }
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

/// Every way to pick so many of the items, each in order.
func choose(_ count: Int, from items: [Int]) -> [[Int]] {
  guard count > 0 else { return [[]] }
  guard items.count >= count else { return [] }
  return items.indices.flatMap { spot in
    choose(count - 1, from: Array(items[(spot + 1)...])).map { [items[spot]] + $0 }
  }
}
