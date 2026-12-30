// Compiles the bundle with Apple's actool, so a clean run means the icon is one an app can ship.
import Foundation

/// Runs a command found on PATH. It returns the exit code and everything it wrote, output before errors.
private func run(_ words: [String], in folder: URL) throws -> (code: Int32, text: String) {
  let files = ["output", "errors"].map { folder.appendingPathComponent($0) }
  for file in files { try Data().write(to: file) }
  let task = Process()
  task.executableURL = URL(fileURLWithPath: "/usr/bin/env")
  task.arguments = words
  let handles = try files.map { try FileHandle(forWritingTo: $0) }
  (task.standardOutput, task.standardError) = (handles[0], handles[1])
  try task.run()
  task.waitUntilExit()
  let text = try files.map { try Data(contentsOf: $0).text }.joined()
  return (task.terminationStatus, text)
}

/// Whether the bundle compiles, or can't be compiled here. It builds for the Mac, which needs no simulator.
func compiles(_ bundle: String) throws -> Bool {
  let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
  let built = folder.appendingPathComponent("built")
  try FileManager.default.createDirectory(at: built, withIntermediateDirectories: true)
  defer { try? FileManager.default.removeItem(at: folder) }
  guard try run(["xcrun", "--find", "actool"], in: folder).code == 0 else {
    warn("  skip validation: actool not found (build on macOS with Xcode 26+)")
    return true
  }
  let info = built.appendingPathComponent("partial.plist")
  // actool's helper reads a relative path from a folder of its own.
  let result = try run(
    [
      "xcrun", "actool", URL(fileURLWithPath: bundle).path, "--compile", built.path,
      "--app-icon", bundle.fileName.splitName.stem, "--platform", "macosx", "--minimum-deployment-target", "26.0",
      "--target-device", "mac", "--output-partial-info-plist", info.path,
      "--errors", "--warnings", "--notices", "--output-format", "human-readable-text"
    ], in: folder)
  if result.code == 0, isFile(info.path) {
    print("  actool validation passed")
    return true
  }
  warn("  actool validation FAILED:")
  for line in result.text.lines.map(\.stripped) {
    let isNoise = line.isEmpty || line.hasPrefix("/*") || line.contains("Icon export exited with status")
    if !isNoise { warn("    " + line) }
  }
  return false
}
