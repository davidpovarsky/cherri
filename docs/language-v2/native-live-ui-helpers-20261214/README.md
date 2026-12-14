# Native recovery UI control observations

The unchanged Live Preview ON Show/Wrap scenario now completes its original
source, compilation, Undo and Redo assertions. This change updates its shared
control helpers to interact with the controls measured in the original failures.

A full swipe overshot an already observed row in the short Both-mode viewport.
The helper now moves toward the one observed control with a bounded real gesture
inside the measured scroll view. It retains the original six attempts and
interaction checks. Screen coordinates are converted relative to app.frame.origin.

The original Wrap failure captured one real UIKit menu row named Wrap in If.
Its Button-only query found the row, then failed an identity rebind at tap because
legacy and modern automation types differed. The helper keeps the same observed
exact-label row from the any-type query. Existing visible() frame/label
uniqueness is preserved, enabled/hittable checks remain, and the original
eight-second bound also receives a strict deadline check. It still performs the
actual menu tap and the original Wrap scenario.

## Actual acceptance

Base 459890ae5f6d03cd27b30d148fe5f817a9ccbc4e plus the helper:
testRecoveryShowWrapWithoutFinalNewlineEnglish passed 1/1 with zero failures/skips
on 2026-12-14,20:11:46–20:14:33 UTC, diagnostics OFF, Xcode27.2/iOS27.2.
All 11230 source records matched before/after. The identical Core ddd0f5 was
reused because this phase changes no Go source. The full receipt is beside this
document; original xcresult/logs/source manifest are archived with 81 verified
members.

No scenario body, source expectation, assertion, deadline, product Swift source
or global Simulator setting changes here. The broader scalar/code/persistence
scenario still has a later code-focus failure and remains open; its original
failure is retained. Diagnostic work on that failure is separate.
