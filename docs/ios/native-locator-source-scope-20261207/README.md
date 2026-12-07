# Source-scoped native editor discovery

Original E03 UI10 failed after 66.581 seconds on the unchanged Definition assertion. Its complete bounded trace contains two identical diagnostic observations: the nearest hosting ancestor has 82 visited views and two selectable text views, the original CodeView and a different VerticalTextView. The generic locator rejected them as ambiguous before the caller could apply its existing exact source requirement. The precise unrelated field instance is not identified by its UIKit class alone.

The candidate search now applies that existing exact UTF-16 source requirement before testing uniqueness. Every production caller supplies the source it already authenticates; the fallback supplies its existing navigation source. The default unscoped search remains unchanged. Original window, owner, immutable editor identity, selection and uniqueness checks remain. Two candidates with the same source are still ambiguous; no class-name heuristics or unconditional observed-editor selection is used.

The new native test places the original CodeEditor beside a real multiline SwiftUI TextField, proves that the additional selectable UITextView exists, and retains the original reveal, banner, visible range and source assertions. All fourteen existing standalone test bodies and the full original E03 UI test file are byte-exact.

Planned qualification is the one new native fixture, the three affected original ambiguity/replacement/UTF-16 controls, and the original E03 UI case. Previous accepted Enum, collections and unrelated unit tests are not replayed.

Independent source review: cef7ed2390759103320f720ba9db7a675892ed27e34add836d9edbeb475a3a58.
UI10 trace: d12167e814f9a5aa426eec30e4366e955f5cdbd014eb073bc0fcd8c38e3598d3.
This source commit does not claim native UI acceptance.
