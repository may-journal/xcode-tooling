// Runs screenshots-compose.sh with the same arguments, for an app that still names this file.
import Foundation

let wrapper = URL(filePath: #filePath).deletingLastPathComponent().appending(path: "screenshots-compose.sh")
let task = Process()
task.executableURL = URL(filePath: "/bin/sh")
task.arguments = [wrapper.path(percentEncoded: false)] + CommandLine.arguments.dropFirst()
do {
  try task.run()
} catch {
  FileHandle.standardError.write(Data("compose-screenshots: can't run \(wrapper.path())\n".utf8))
  exit(1)
}
task.waitUntilExit()
exit(task.terminationStatus)
