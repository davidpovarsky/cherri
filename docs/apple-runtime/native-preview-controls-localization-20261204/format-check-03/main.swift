import Foundation

let root = URL(fileURLWithPath: CommandLine.arguments[1])
let english = Bundle(url: root.appendingPathComponent("ios/CherriApp/Resources/en.lproj"))!
let hebrew = Bundle(url: root.appendingPathComponent("ios/CherriApp/Resources/he.lproj"))!
var count = 0
func check(_ condition: @autoclosure () -> Bool, _ name: String) {
    guard condition() else { fatalError("FAIL: " + name) }
    count += 1
    print("PASS: " + name)
}
func table(_ language: String) throws -> [String: String] {
    let path = root.appendingPathComponent("ios/CherriApp/Resources/\(language).lproj/PreviewControls.strings")
    return try PropertyListSerialization.propertyList(from: Data(contentsOf: path), options: [], format: nil) as! [String: String]
}
let en = try table("en")
let he = try table("he")
check(en.count == 39 && Set(en.keys) == Set(he.keys), "both native resource tables have all 39 interface keys")
check(en.allSatisfy { $0.key.utf8.elementsEqual($0.value.utf8) }, "all original English labels remain byte exact")
check(NativePreviewControlText.text("Workflow Settings", bundle: hebrew) == "הגדרות הקיצור", "actual Hebrew workflow title")
check(NativePreviewControlText.text("Show in Share Sheet", bundle: hebrew) == "הצגה בגיליון השיתוף", "actual Hebrew workflow option")
check(NativePreviewControlText.text("Move Down", bundle: english) == "Move Down", "existing structure UI selector remains exact")
check(NativePreviewControlText.text("Move Down", bundle: hebrew) == "הזזה למטה", "actual Hebrew action menu")
check(NativePreviewControlText.count("Dictionary · %ld entries", 0, bundle: english) == "Dictionary · 0 entries", "empty dictionary English count is unchanged")
check(NativePreviewControlText.count("List · %ld items", 1234, bundle: english) == "List · 1234 items", "large English list count preserves original formatting")
check(NativePreviewControlText.count("Data · %ld bytes", 4096, bundle: hebrew) == "נתונים · 4096 בתים", "Hebrew byte count")
check(NativePreviewControlText.count("+%ld items", 7, bundle: hebrew) == "+7 פריטים", "Hebrew remaining-items count")
check(NativePreviewControlText.edit(label: "settings", bundle: english) == "Edit settings", "existing collection accessibility label remains exact")
let authored = "cafe\u{301} שלום 🌍 %2$@"
check(NativePreviewControlText.edit(label: authored, bundle: hebrew).utf8.elementsEqual(("עריכת " + authored).utf8), "authored decomposed Unicode and percent tokens stay byte exact")
check(NativePreviewControlText.text("Untranslated interface", bundle: hebrew) == "Untranslated interface", "missing interface key has readable fallback")
print("FORMAT_CHECKS_PASSED=\(count)")
