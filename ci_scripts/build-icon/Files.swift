// Reads and writes files by the exact bytes of their paths, which Foundation would respell.
import Foundation

/// Why a file could not be read or written, as the system says it.
struct FileFault: Error {
  let code: Int32
  let path: String
  var message: String { "[Errno \(code)] \(String(cString: strerror(code))): \(path.quoted)" }
  init(_ path: String) {
    code = errno
    self.path = path
  }
}

func isFolder(_ path: String) -> Bool {
  var folder: ObjCBool = false
  return FileManager.default.fileExists(atPath: path, isDirectory: &folder) && folder.boolValue
}

func isFile(_ path: String) -> Bool {
  FileManager.default.fileExists(atPath: path) && !isFolder(path)
}

func readFile(_ path: String) throws -> Data {
  let file = open(path, O_RDONLY)
  guard file >= 0 else { throw FileFault(path) }
  defer { close(file) }
  var data = Data()
  var buffer = [UInt8](repeating: 0, count: 1 << 16)
  while true {
    let count = read(file, &buffer, buffer.count)
    guard count >= 0 else { throw FileFault(path) }
    if count == 0 { return data }
    data.append(contentsOf: buffer[..<count])
  }
}

func writeFile(_ path: String, _ data: Data) throws {
  guard let file = fopen(path, "w") else { throw FileFault(path) }
  let written = data.withUnsafeBytes { bytes in
    bytes.baseAddress.map { fwrite($0, 1, bytes.count, file) } ?? 0
  }
  guard fclose(file) == 0, written == data.count else { throw FileFault(path) }
}

/// Makes the folder and each folder above it.
func makeFolder(_ path: String) throws {
  var made = ""
  for part in path.unicodeScalars.split(separator: "/", omittingEmptySubsequences: false) {
    made += String(scalars: part) + "/"
    guard mkdir(made, 0o777) == 0 || isFolder(made) else { throw FileFault(path) }
  }
}
