// Tells whether a layer is well-formed XML, with the expat library that macOS ships.
// expat has no Swift module, so its functions load by name.
import Foundation

/// The C functions the check calls, from expat and from the text converter beside it.
enum Library {
  typealias Parser = OpaquePointer
  typealias Raw = UnsafeMutableRawPointer
  typealias Name = UnsafePointer<CChar>
  typealias OnOther = @convention(c) (Raw?, Name?, Int32) -> Void
  typealias OnEncoding = @convention(c) (Raw?, Name?, Raw?) -> Int32
  typealias Bytes = UnsafeMutablePointer<Raw?>
  typealias Count = UnsafeMutablePointer<Int>
  typealias Convert = @convention(c) (Raw, Bytes, Count, Bytes, Count) -> Int

  #if canImport(Darwin)
    static let expat = dlopen("/usr/lib/libexpat.1.dylib", RTLD_NOW)
    static let iconv = dlopen("/usr/lib/libiconv.2.dylib", RTLD_NOW)
  #else
    static let expat = dlopen("libexpat.so.1", RTLD_NOW)
    static let iconv = dlopen(nil, RTLD_NOW)
  #endif

  static let create: @convention(c) (Name?, CChar) -> Parser? = load("XML_ParserCreateNS", from: expat)
  static let setData: @convention(c) (Parser, Raw?) -> Void = load("XML_SetUserData", from: expat)
  static let setOnOther: @convention(c) (Parser, OnOther) -> Void = load("XML_SetDefaultHandlerExpand", from: expat)
  static let setOnEncoding: @convention(c) (Parser, OnEncoding, Raw?) -> Void =
    load("XML_SetUnknownEncodingHandler", from: expat)
  static let parse: @convention(c) (Parser, Name?, Int32, Int32) -> Int32 = load("XML_Parse", from: expat)
  static let code: @convention(c) (Parser) -> Int32 = load("XML_GetErrorCode", from: expat)
  static let explain: @convention(c) (Int32) -> Name? = load("XML_ErrorString", from: expat)
  static let line: @convention(c) (Parser) -> UInt = load("XML_GetCurrentLineNumber", from: expat)
  static let column: @convention(c) (Parser) -> UInt = load("XML_GetCurrentColumnNumber", from: expat)
  static let free: @convention(c) (Parser) -> Void = load("XML_ParserFree", from: expat)

  static let openConverter: @convention(c) (Name, Name) -> Raw? = load("iconv_open", from: iconv)
  static let convert: Convert = load("iconv", from: iconv)
  static let closeConverter: @convention(c) (Raw) -> Int32 = load("iconv_close", from: iconv)

  private static func load<Function>(_ name: String, from library: Raw?) -> Function {
    guard let library, let found = dlsym(library, name) else { stop("icon: this system has no \(name)") }
    return unsafeBitCast(found, to: Function.self)
  }
}

/// One file's parse, and the faults in it that expat itself lets pass.
private final class Parse {
  let parser: Library.Parser
  var unknownEntity: String?
  var isMultiByte = false

  init() {
    // A name's namespace comes before this mark, as expat asks for one to check prefixes.
    guard let parser = Library.create(nil, CChar(UInt8(ascii: "}"))) else { stop("icon: expat has no memory") }
    self.parser = parser
  }

  deinit { Library.free(parser) }

  static func from(_ raw: UnsafeMutableRawPointer?) -> Parse? {
    raw.map { Unmanaged<Parse>.fromOpaque($0).takeUnretainedValue() }
  }

  func placed(_ message: String) -> String {
    "\(message): line \(Library.line(parser)), column \(Library.column(parser))"
  }
}

/// Fails for an entity that a file with a DOCTYPE uses without declaring, which expat passes over.
private let noteEntity: Library.OnOther = { raw, text, count in
  guard let parse = Parse.from(raw), let text, parse.unknownEntity == nil, count > 1 else { return }
  let bytes = UnsafeRawBufferPointer(start: text, count: Int(count))
  if bytes.first == UInt8(ascii: "&") {
    parse.unknownEntity = parse.placed("undefined entity \(bytes.text)")
  }
}

/// Maps each byte of an encoding expat doesn't know to its scalar, and refuses one that needs more bytes.
/// expat reads the map as 256 numbers, then three pointers this leaves empty.
private let mapEncoding: Library.OnEncoding = { raw, name, info in
  guard let parse = Parse.from(raw), let name, let info,
    let converter = Library.openConverter("UTF-32LE", name), converter != Library.Raw(bitPattern: -1)
  else { return 0 }
  defer { _ = Library.closeConverter(converter) }
  let map = info.bindMemory(to: Int32.self, capacity: 256)
  (info + 1024).initializeMemory(as: Int.self, repeating: 0, count: 3)
  for byte in 0..<256 {
    var (source, scalar) = (UInt8(byte), Int32(-1))
    var (sourceLeft, scalarLeft) = (1, 4)
    let result = withUnsafeMutableBytes(of: &source) { source in
      withUnsafeMutableBytes(of: &scalar) { scalar in
        var (from, into) = (source.baseAddress, scalar.baseAddress)
        return Library.convert(converter, &from, &sourceLeft, &into, &scalarLeft)
      }
    }
    if result == -1, errno == EINVAL {
      parse.isMultiByte = true
      return 0
    }
    map[byte] = scalar
  }
  return 1
}

/// Why the data is no XML, with its line and column, or nil when it is.
func xmlFault(in data: Data) throws -> String? {
  let parse = Parse()
  let raw = Unmanaged.passUnretained(parse).toOpaque()
  Library.setData(parse.parser, raw)
  Library.setOnOther(parse.parser, noteEntity)
  Library.setOnEncoding(parse.parser, mapEncoding, raw)
  let isParsed = data.withUnsafeBytes { bytes in
    Library.parse(parse.parser, bytes.bindMemory(to: CChar.self).baseAddress, Int32(bytes.count), 1) == 1
  }
  if parse.isMultiByte { throw BadValue("multi-byte encodings are not supported") }
  if let fault = parse.unknownEntity { return fault }
  let reason = Library.explain(Library.code(parse.parser)).map { String(cString: $0) }
  return isParsed ? nil : parse.placed(reason ?? "unknown fault")
}
