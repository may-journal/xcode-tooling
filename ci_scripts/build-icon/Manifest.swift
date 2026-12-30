// Builds icon.json from the layers. A flag wins over a directive, and a directive over the manifest there now.
import Foundation

/// A manifest whose parts are not the lists and objects Icon Composer writes.
private func stopOddManifest() -> Never { stop("icon: icon.json has a setting of the wrong kind") }

/// What an existing icon.json keeps for anything no flag or directive sets.
struct Existing {
  let icon: JSON
  let firstGroup: JSON
  private var layers: [(name: Units, layer: JSON)] = []

  init(_ icon: JSON) {
    self.icon = icon
    let groups = icon["groups"].flatMap { $0.isSet ? Existing.objects(in: $0) : nil } ?? []
    firstGroup = groups.first ?? .object([])
    for layer in groups.flatMap({ Existing.objects(in: $0["layers"] ?? .list([])) }) {
      if case .text(let name)? = layer["image-name"] { layers.append((name, layer)) }
    }
  }

  func layer(_ asset: String) -> JSON? {
    layers.last { $0.name.elementsEqual(asset.utf16) }?.layer
  }

  private static func objects(in value: JSON) -> [JSON] {
    if case .object = value, !value.isSet { return [] }
    guard case .list(let items) = value else { stopOddManifest() }
    for item in items {
      guard case .object = item else { stopOddManifest() }
    }
    return items
  }
}

private func opacity(_ kept: JSON) throws -> Double {
  switch kept {
  case .number(let spelled): return Double(spelled) ?? 1
  case .flag(let value): return value ? 1 : 0
  case .text(let units): return try String(decoding: units, as: UTF16.self).number()
  case .null, .list, .object: stopOddManifest()
  }
}

/// One layer's entry in the manifest.
private func entry(_ layer: Layer, _ options: Options, _ kept: JSON?) throws -> JSON {
  var pairs: [(String, JSON)] = [("image-name", .text(layer.asset)), ("name", .text(layer.name))]
  if let spec = options.layerFill ?? layer.fill, !spec.isEmpty {
    if spec.stripped.lowercased() != "none" { pairs.append((Setting.fill.rawValue, try solid(spec))) }
  } else if let fill = kept?[.fill], fill.isSet {
    pairs.append((Setting.fill.rawValue, fill))
  }
  let hasGlass = layer.directive(.glass).map(isTrue) ?? kept?[.glass]?.isSet ?? true
  pairs.append((Setting.glass.rawValue, .flag(hasGlass && !options.hasNoGlass)))
  if let spec = layer.directive(.opacity) {
    pairs.append((Setting.opacity.rawValue, .number(try spec.number())))
  } else if let value = kept?[.opacity] {
    pairs.append((Setting.opacity.rawValue, .number(try opacity(value))))
  }
  return .make(pairs)
}

/// Neighbors from bottom to top that name one group, by their places in the list.
private func runs(_ layers: [Layer]) -> [Range<Int>] {
  func name(_ index: Int) -> [Unicode.Scalar] { Array((layers[index].directive("group") ?? "").unicodeScalars) }
  let starts = layers.indices.filter { $0 == 0 || name($0) != name($0 - 1) }
  return zip(starts, starts.dropFirst() + [layers.count]).map { $0..<$1 }
}

/// The manifest for layers listed from bottom to top.
func manifest(_ layers: [Layer], _ options: Options, _ icon: JSON) throws -> JSON {
  let existing = Existing(icon)
  let entries = try layers.map { try entry($0, options, existing.layer($0.asset)) }

  func setting(_ flag: String?, _ key: String, _ stored: String, _ read: (String) throws -> JSON) throws -> JSON? {
    if let spec = flag.flatMap({ $0.isEmpty ? nil : $0 }) ?? layers.directive(key) { return try read(spec) }
    return existing.icon[stored].flatMap { $0.isSet ? $0 : nil }
  }
  let backdrop = try setting(options.background, "background", Setting.fill.rawValue, background)
  let fill = try backdrop ?? background(defaultBackground)
  let shapesKey = "supported-platforms"
  let shapes = try setting(options.platforms, "platforms", shapesKey, platforms) ?? platforms(sharedPlatforms)

  let shines = layers.directive(.specular).map(isTrue) ?? existing.firstGroup[.specular]?.isSet ?? true
  let keptTranslucency = existing.firstGroup[.translucency]?["enabled"]?.isSet ?? false
  let isTranslucent = layers.directive(.translucency).map(isTrue) ?? keptTranslucency

  // icon.json lists the front group and layer first, so both lists turn around.
  let groups = runs(layers).reversed().map { run -> JSON in
    var pairs: [(String, JSON)] = [("layers", .list(entries[run].reversed()))]
    if let name = layers[run.lowerBound].directive("group") { pairs.append(("name", .text(name))) }
    let own = Array(layers[run]).directive(.specular).map(isTrue)
    pairs.append((Setting.specular.rawValue, .flag((own ?? shines) && !options.hasNoSpecular)))
    if !isTranslucent && !options.isTranslucent {
      pairs.append((Setting.translucency.rawValue, .make([("enabled", .flag(false)), ("value", .number(0.5))])))
    }
    return .make(pairs)
  }
  return .make([(Setting.fill.rawValue, fill), ("groups", .list(groups)), (shapesKey, shapes)])
}

/// The manifest in the bundle, or an empty one when it is missing or no JSON object.
func readManifest(_ bundle: String) -> JSON {
  let icon = try? JSONReader.read(readFile(bundle + "/icon.json"))
  guard let icon, case .object = icon else { return .object([]) }
  return icon
}

func writeManifest(_ bundle: String, _ icon: JSON) throws {
  try writeFile(bundle + "/icon.json", Data((icon.spelled() + "\n").utf8))
}
