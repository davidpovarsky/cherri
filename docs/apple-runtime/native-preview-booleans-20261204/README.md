# Native read-only Boolean labels — 4 December 2026

Implementation `672a7f3a27292d6eeed06ae0ee76582a056aff70`, branch `supplementary/native-preview-booleans-67096aab`, based on `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`.

## Behavior

Read-only native preview Booleans previously always displayed English On/Off. `NativePreviewScalar.text` now reads those two labels from the dedicated English and Hebrew `PreviewValues` resource tables. The default bundle remains the application's main bundle, and a missing table retains the original English label.

Only Boolean presentation is localized. Authored strings, integer and real drafts remain byte-exact. The original typed values and property-list conversions remain intact, the native Toggle continues to publish a Bool directly, and parsing a Boolean display label as an editable source value remains disallowed. WorkspaceView, CodeEditorView, compiler behavior and source transactions are unchanged.

The implementation contains four files: the existing helper, two resource tables and five new focused tests. The existing Unicode scalar test remains unchanged.

## Actual focused qualification

The primary Apple owner executed the frozen recipe at 13:03:23–13:03:33 UTC. Six distinct Foundation XCTest methods passed with no failure or skip: the one original Unicode method plus five new resource/type/preservation methods. This was a candidate-only six-method qualification; no Boolean baseline comparison is claimed.

The proof compiled the complete original `ShortcutPlistEditor` model and actual helper, copied the real English and Hebrew resource bytes into the proof Bundle, and removed exactly one `@testable import Cherri` line from each test source for the standalone XCTest executable. Test bodies and assertions were unchanged. A separate typecheck used the installed iPhoneSimulator 27.0 SDK with deployment target `arm64-apple-ios17.0-simulator`; it did not run a simulator or use an iOS17 SDK.

The original receipt is `1337f9ddfa3b4d554ac297479d39f1e1a6aaa421ff93501edbadb41a67acb05c`. All eleven commands completed successfully; all twenty-two command streams, forty-nine core original files, nine exact before/after inputs and the actual Mach-O executable remain retained. Exact test identities and source hashes appear in `summary.json`.

The earlier attempts on our other Mac stopped before spawning the qualification. Those original NOT_RUN records remain separate. The later primary-owned execution is the source of the six PASS results; no test was replayed to create this handoff.

## Verification and scope

Independent pre-execution source/driver peers `e9de9380…` and `97fa2953…` remain preserved. Owner readback `5d276b74…` then checked the primary's actual original qualification against the exact frozen source: across this component and the adjacent names component it read 129 files, all 98 core originals, 44 command streams and three actual proof executables. That readback did not import or run candidate code.

The owner separately verified all four published source bodies, the canonical parent/ref/tree and all 8,774 Git leaves. Original proofs, prior blocked attempts, source peers and actual binaries are retained in the confirmed private 230-member archive `7fcec0624e433cced6971daf6efaa8adfc5145306d29b39ab8313b4aa6700bdd`. These custody and Git checks are owner verification, not a new runtime test.

This qualifies the focused Foundation component and SDK typecheck. It does not accept the Cherri application, rendered SwiftUI, VoiceOver, RTL geometry, iPhone/iPad, the integrated resource bundle, finalC or TestFlight. Integration retains its existing owner and gates; this delivery adds no new waiting condition.
