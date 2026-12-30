// Builds an Apple Icon Composer bundle from SVG or PNG layers, or syncs one with the layers in it.
// Usage.swift holds what a person reads about it.
import Foundation

func isBundle(_ path: String) -> Bool { path.ends(with: ".icon") }

/// A layer's name from its file's: small letters and digits, joined by hyphens.
func slug(_ file: String) -> String {
  let stem = file.splitName.stem.lowercased().unicodeScalars
  let words = stem.split { !("a"..."z").contains($0) && !("0"..."9").contains($0) }.map { String(scalars: $0) }
  return words.isEmpty ? "layer" : words.joined(separator: "-")
}

/// Assembles a new bundle from files outside it, copying each into Assets.
func build(_ bundle: String, _ options: Options) throws {
  guard isBundle(bundle) else { stop("output bundle must end in .icon") }
  var layers: [Layer] = []
  // Each file is read before Assets is cleared, since it may sit there.
  var bodies: [Data] = []
  for (index, source) in options.layers.enumerated() {
    guard isFile(source) else { stop("layer not found: \(source)") }
    let dotted = source.fileName.splitName.dotted.lowercased()
    guard Kind.all.contains(dotted) else { stop("layer must be .svg or .png: \(source)") }
    let own = slug(source.fileName).replacingOccurrences(of: "^[0-9]{1,2}-", with: "", options: .regularExpression)
    let name = String(format: "%02d-", index + 1) + own
    layers.append(try readLayer(source, asset: name + dotted, name: name))
    bodies.append(try readFile(source))
  }

  let assets = bundle + "/Assets"
  try makeFolder(assets)
  for file in try FileManager.default.contentsOfDirectory(atPath: assets) where isFile("\(assets)/\(file)") {
    guard unlink("\(assets)/\(file)") == 0 else { throw FileFault("\(assets)/\(file)") }
  }
  for (layer, body) in zip(layers, bodies) { try writeFile("\(assets)/\(layer.asset)", body) }
  try writeManifest(bundle, manifest(layers, options, .object([])))
  print("Wrote \(bundle) (\(layers.count) layer(s))")
}

/// Whether one file sits behind another: by the number each starts with, then by name. One with no number is in front.
func isBehind(_ one: String, _ other: String) -> Bool {
  func number(_ name: String) -> [Int]? {
    let digits = Array(name.unicodeScalars.lazy.map(\.digit).prefix { $0 != nil }.compactMap { $0 })
    return digits.isEmpty ? nil : Array(digits.drop { $0 == 0 })
  }
  switch (number(one), number(other)) {
  case (let left?, let right?) where left != right:
    return left.count == right.count ? left.lexicographicallyPrecedes(right) : left.count < right.count
  case (_?, nil): return true
  case (nil, _?): return false
  default: return one.lowercased().unicodeScalars.lexicographicallyPrecedes(other.lowercased().unicodeScalars)
  }
}

/// Writes the bundle's icon.json again from the layers in its Assets.
func sync(_ bundle: String, _ options: Options) throws {
  guard isBundle(bundle) else { stop("--sync target must be a .icon bundle") }
  let assets = bundle + "/Assets"
  guard isFolder(assets) else { stop("no Assets/ directory in \(bundle)") }
  let files = try FileManager.default.contentsOfDirectory(atPath: assets)
    .filter { file in Kind.all.contains { file.lowercased().ends(with: $0) } }
    .sorted(by: isBehind)
  if files.isEmpty { stop("no .svg/.png layers in \(assets)") }
  let layers = try files.map { try readLayer("\(assets)/\($0)", asset: $0, name: $0.splitName.stem) }
  try writeManifest(bundle, manifest(layers, options, readManifest(bundle)))
  print("Synced \(bundle)/icon.json from \(files.count) layer(s)")
}

let options = readArguments(Array(CommandLine.arguments.dropFirst()))
var bundle = ""
do {
  if let target = options.sync, !target.isEmpty {
    bundle = target
    try sync(bundle, options)
  } else if let output = options.output, !output.isEmpty, !options.layers.isEmpty {
    bundle = output
    try build(bundle, options)
  } else {
    stopWithUsage("provide OUTPUT.icon with at least one --layer, or use --sync BUNDLE.icon")
  }
  if !options.hasNoValidation, try !compiles(bundle) { exit(1) }
} catch let fault as BadValue {
  stopWithUsage(fault.message)
} catch let fault as FileFault {
  stop("icon: \(fault.message)")
} catch {
  stop("icon: \(error)")
}
