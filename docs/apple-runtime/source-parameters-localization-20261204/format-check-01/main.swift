import Foundation

let root = CommandLine.arguments[1]
let english = Bundle(path: root + "/ios/CherriApp/Resources/en.lproj")!
let hebrew = Bundle(path: root + "/ios/CherriApp/Resources/he.lproj")!
var count = 0
func check(_ condition: @autoclosure () -> Bool, _ name: String) {
    guard condition() else { fatalError("FAIL: " + name) }
    count += 1
    print("PASS: " + name)
}
check(NativeSourceParameterText.text("Done", bundle: english) == "Done", "original English button")
check(NativeSourceParameterText.text("Done", bundle: hebrew) == "סיום", "actual Hebrew table")
check(NativeSourceParameterText.text("Source Expression", bundle: hebrew) == "ביטוי בקוד המקור", "Hebrew expression title")
check(NativeSourceParameterText.location(context: "let %ld שלום", line: 87, bundle: hebrew)
      == "let %ld שלום · שורה 87", "format arguments remain literal")
check(NativeSourceParameterText.field(title: "Value", value: "[\"first\", \"second\"]", bundle: english)
      == "Value: [\"first\", \"second\"]", "existing native UI selector remains exact")
let composed = "café שלום 🌍 %2$@"
let decomposed = "cafe\u{301} שלום 🌍 %2$@"
check(!composed.utf8.elementsEqual(decomposed.utf8), "Unicode control has distinct source bytes")
check(NativeSourceParameterText.field(title: "ערך", value: decomposed, bundle: hebrew).utf8
      .elementsEqual(("ערך: " + decomposed).utf8), "formatted Unicode value stays byte exact")
check(NativeSourceParameterText.text("Untranslated fallback", bundle: hebrew) == "Untranslated fallback",
      "unavailable interface key has readable fallback")
print("FORMAT_CHECKS_PASSED=\(count)")
