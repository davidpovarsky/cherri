import XCTest
@testable import Cherri

final class NativeCompactStructureRegionTests: XCTestCase {
    private func check(_ source: String, _ expected: [String], file: StaticString = #filePath, line: UInt = #line) {
        let bytes = Array(source.utf8)
        let regions = NativeStructureSourceRegion.scan(bytes).sorted {
            $0.range.lowerBound == $1.range.lowerBound ? $0.range.upperBound > $1.range.upperBound : $0.range.lowerBound < $1.range.lowerBound
        }
        XCTAssertEqual(regions.count, expected.count, file: file, line: line)
        XCTAssertEqual(regions.map { String(decoding: bytes[$0.range], as: UTF8.self) }, expected, file: file, line: line)
        for region in regions {
            XCTAssertTrue(region.range.lowerBound >= 0 && region.range.upperBound <= bytes.count, file: file, line: line)
            XCTAssertTrue(region.indent.allSatisfy { $0 == 32 || $0 == 9 }, file: file, line: line)
        }
    }
    func testInlineIf() { check("// Preserve this comment\nwait(9)\nif true { wait(11) }\nwait(7)\n", ["if true { wait(11) }\n"]) }
    func testInlineIfElse() { check("if true { wait(11) } else { wait(12) }\n", ["if true { wait(11) } else { wait(12) }\n"]) }
    func testElseIfChain() { check("if true { wait(11) } else if false { wait(12) } else { wait(13) }\n", ["if true { wait(11) } else if false { wait(12) } else { wait(13) }\n"]) }
    func testNextLineBranches() { check("\tif true { wait(11) }\n\t// branch comment\n\telse if false { wait(12) }\n\telse { wait(13) }\n", ["\tif true { wait(11) }\n\t// branch comment\n\telse if false { wait(12) }\n\telse { wait(13) }\n"]) }
    func testMixedOpening() { check("if true { wait(11)\n}\n", ["if true { wait(11)\n}\n"]) }
    func testMixedClosing() { check("if true {\n\twait(11) }\n", ["if true {\n\twait(11) }\n"]) }
    func testInlineRepeat() { check("repeat 2 { if true { wait(11) } else { wait(12) } }\n", ["repeat 2 { if true { wait(11) } else { wait(12) } }\n"]) }
    func testInlineFor() { check("for item in [\"a\", \"b\"] { text(item) }\n", ["for item in [\"a\", \"b\"] { text(item) }\n"]) }
    func testInlineMenu() { check("menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\n", ["menu(\"Pick\") { case \"A\" { wait(11) } case \"B\" { wait(12) } }\n"]) }
    func testNestedOwnLine() { check("repeat 2 {\n\tif true { wait(11) }\n}\n", ["repeat 2 {\n\tif true { wait(11) }\n}\n", "\tif true { wait(11) }\n"]) }
    func testUnicodeCRLF() { check("// שלום 🍒\r\n\tif true { text(\"שלום { } 🍒\") } // preserve\r\nwait(7)\r\n", ["\tif true { text(\"שלום { } 🍒\") } // preserve\r\n"]) }
    func testOriginalMultiline() { check("if true {\n\twait(11)\n} else {\n\twait(12)\n}\n", ["if true {\n\twait(11)\n} else {\n\twait(12)\n}\n"]) }
    func testOriginalDictionaryHeader() { check("for item in [{\"n\": 1}] {\n\ttext(item)\n}\n", ["for item in [{\"n\": 1}] {\n\ttext(item)\n}\n"]) }
    func testBindingStaysReadOnly() { check("let chosen = if true { yield 1 } else { yield 2 }\n", []) }
    func testTrailingStatementStaysReadOnly() { check("if true { wait(11) }; wait(12)\n", []) }
    func testTwoGroupsOneLineStayReadOnly() { check("if true { wait(11) } if false { wait(12) }\n", []) }
    func testQuotedAndCommentedStayReadOnly() { check("text(\"if true { wait(11) }\")\n// repeat 2 { wait(12) }\n", []) }
    func testUnbalancedStaysReadOnly() { check("if true { text(\"broken)\n}\n", []) }
    func testCopyInlineStaysReadOnly() { check("copy repeated { if true { wait(11) } }\npaste repeated\n", []) }
}
