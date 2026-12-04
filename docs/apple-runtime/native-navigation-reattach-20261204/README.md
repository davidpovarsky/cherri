# Native definition reveal after window reattachment

**Status: SOURCE_ONLY.** The implementation and five authored UIKit tests passed independent source review. No Swift compilation, SDK typecheck, XCTest, simulator, native UI, VoiceOver or application acceptance run was performed for this change. All five new test methods remain **NOT_RUN**.

## Source-backed problem and change

The original `CherriSourceNavigationReveal.Anchor.scheduleReveal` stores the pending navigation ID before scheduling a main-queue callback. That callback checked `window` before releasing the pending ID. If the same anchor is detached before callback delivery, the callback returns with the ID still pending. Reattaching that anchor with the same request then suppresses a retry. This is a conditional sequence established from the original source; it was not reproduced in a running app in this lane.

The original callback also did not check whether it still owned the pending request or whether that request had already completed. Queuing A, B and A again could therefore allow two A callbacks to complete. The same small source scope covers this second interleaving.

The callback now checks that its captured ID equals the currently pending ID before clearing it. It then checks the window, current navigation and completed ID. A stale callback cannot clear a different pending request. A matching callback releases its pending ID even when detached, allowing the same request to retry on reattachment; repeated queued callbacks cannot complete an already-consumed request again. The original source/selection checks and UIKit reveal operations follow unchanged.

This changes one guard hunk in `ios/CherriApp/Editor/CherriSourceNavigation.swift` and adds `ios/CherriTests/CherriSourceNavigationLifecycleTests.swift`. The full inverse of that hunk restores the original file byte for byte. UTF-16 resolution, localized messages, the native editor locator, `scheduleResolution`, Session/undo discovery, `layoutIfNeeded` and `scrollRangeToVisible` are preserved.

## Authored native cases

The new `@MainActor` XCTest class uses a real `UIWindow`, `UITextView` and the original Anchor/locator. It schedules actual main-queue interleavings and checks the target against the text view's viewport. The fixture contains Hebrew, emoji, a combining mark and enough lines to begin with the target offscreen. Cleanup restores the prior key window and releases the fixture. These are source properties of the authored tests, not observed test outcomes.

| Method | Intended check | Execution |
| --- | --- | --- |
| `testDetachedPendingRevealRetriesWhenTheSameAnchorReattaches` | Detach before callback delivery, then reattach the same anchor and request; require one successful reveal into the real viewport. | NOT_RUN |
| `testSupersededDetachedCallbackDoesNotInterfereWithTheCurrentRequest` | Supersede request A with B while detached; an older callback must not clear B or permit duplicate completion. | NOT_RUN |
| `testCompletedRevealDoesNotRepeatAfterReattachment` | Reattach after successful completion; the completed request must not reveal or complete again. | NOT_RUN |
| `testReattachedRevealRejectsChangedSourceAndSelection` | After detachment, separately change the source and the selected range; require the existing false completion and preserve source, selection and viewport. | NOT_RUN |
| `testReturningToTheSamePendingRequestCompletesOnlyOnce` | Queue A, B and A again before delivery; require one A completion and no B completion. | NOT_RUN |

All twelve existing methods in the three original navigation test files remain byte-identical and were not replayed. That includes the original CodeEditor integration and definition-navigation UI checks. The new fixture does not replace CodeEditor or claim a new CodeEditor integration result.

## Verification and integration boundary

The independent source/plan peer completed **75 static checks and 23 full-file reads**, with no findings. It compared all **9,334 base / 9,335 declared candidate path, mode, type and Git-object identities**, the exact product inverse, the five new method identities and the twelve existing methods. These identity comparisons are distinct from full-body reads. Its first read helper encountered a provider-envelope `KeyError`; the original failure and the corrected read helper are retained. No product or runtime failure was converted to a pass.

Source commit `601008c92c87dc39cdf7afccb7a44871ec55a177` has tree `73a45665e45397dd6c709d22b2b901940f136894` and parent `fc7953a3bb5af4b4c6f1de449522d5202bbbf981`. The publication owner independently read back all **9,335 canonical leaf identities**, both changed source bodies in full, the parent and branch ref. This is owner publication verification, separate from the source peer.

A later read of the navigation file in public commit `16068fa0fb406f565214f87819b51fddab380b86` matched the original preimage. The isolated change is therefore not credited as adopted by that current application composition. No application-wide or current CI result is inferred.

The unchanged `ios/project.yml` includes `CherriTests` by directory, so the new file follows the existing target's source inclusion. The existing native owner must compile and execute the five listed methods in its admitted source composition and retain actual results. No new execution driver or hosted workflow is added, and static inspection does not satisfy native acceptance.

Apple documents that [`UIView.window`](https://developer.apple.com/documentation/uikit/uiview/window) can be absent and that [`didMoveToWindow()`](https://developer.apple.com/documentation/uikit/uiview/didmovetowindow()) reports window changes. These contracts support the source analysis; they do not demonstrate this timing in the current app.

## Evidence retention

The original source freeze, owner plan, exact public-source provider records, claim chronology, independent peer/helper and its original read failure were retained privately. The source owner's archive verification covered **77 records plus one inventory (78 members)**; the subsequent save acknowledgement succeeded. The earlier pending seal remains unchanged. This custody statement is owner verification, not an additional independent review or runtime result. Raw records, private paths and provider identifiers are excluded from this publication.
