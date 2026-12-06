# Native nested source editing: actual full-app UI acceptance

This component publishes the actual XCTest source and original, qualified evidence for the native group duplication and nested parameter editing delivered by PR31, PR34 and PR42. It changes two new acceptance files only; production behavior comes from those component parents. Integration into the primary application and release remain with their existing owners.

## Source and product identity

The test source commit is `e26b81f3548b1d9f493f0b101d98f245f118c323`, a child of PR42 delivery `e867b56ed76cc3f625f4120c9b3eb2d7bb3ac98c`. The actual builds used `2599ccbab568658c967d34046efefab5a1228b71` plus precisely the source-region scanner and nested header proof from production commit `94497dda0da778dc3c0e702ac7242cbc5147db03`. Their SHA-256 values are recorded in both original producer receipts and qualification.json. The publication parent has these identical production bytes.

The complete app used its original C compiler archive (SHA-256 `12aeb6f6a7f9b56437c6f9ff94d44c37f335778e51dab706c074dd569ce772c6`, 48,606,936 bytes), original generated resources and pinned CodeEditorView and SwiftShortcuts dependencies. The original required CodeEditorView patch was retained. No compiler mock, WebView editor, Plist-derived replacement script, source-file injection or test-only source-edit control was used.

The source fixture was typed into the actual editor:

```cherri
// Preserve this comment
wait(9)
if true { wait(11) }
wait(7)
```

## Actual accepted results

| Complete method | Original attempt | Test source SHA-256 | Actual result |
| --- | --- | --- | --- |
| English group duplication and source history | UI11 | `c3111a4d094b2e2e8a7327945eaa4860e144bb2b9c745cc76f4c3bae4c88fceb` | PASS, 81.636 seconds |
| Hebrew nested card parameter and source history | UI15 | `a67612454f5b5a1d814c519a002eafa1a80447e3d4cec9ab474c2036c1a749c6` | PASS, 140.074 seconds |

These are two accepted complete methods from separate original runs and test revisions, on identical production bytes. UI11 itself exited 65 with one PASS and one FAIL. UI15 ran only the failed Hebrew method and exited 0 with one PASS, zero FAIL and zero SKIP. This is not a single green run of the final two-method harness. The English method body and Hebrew method body remained identical between these revisions; the new helper's real document navigation was corrected from observed AX evidence.

English acceptance covers actual native compact-group duplication, exact UTF-16 source preservation including the comment, compiler invalidation, Undo, Redo, rebuild and the absence of a WebView in the native editor. Hebrew acceptance covers the ordinary document lifecycle, reopening the exact saved document, actual native nested parameter editing from 11 to 23, exact UTF-16 source, Undo, Redo, invalidation, rebuild and the original localized action label. Both used the root-owned iPhone 18 Pro simulator with iOS 27. No iPad, physical device, whole CI, primary native330, original 56/179 matrix or release acceptance is inferred.

## Navigation correction and retained failures

The new test initially made incorrect assumptions about the real system document browser and overflow menu. Actual retained AX and screenshots showed that a filename tap could enter Rename, an image could lack independent hittability, and an overflow item could first reveal the real toolbar menu. The final helper derives the thumbnail center from the observed image frame inside exactly one identified, enabled and hittable File View cell. It uses no hardcoded device coordinate. The original LocalDocumentBrowserStartup.swift is byte-identical and remains required.

The original 28-second startup/reopen limits, 180-second method limit, exact source and history assertions, real enabled/hittable menu checks and original localized labels were preserved. Original --uitesting mode exposes existing QA controls; these tests do not activate the QA edit buttons. This does not claim that all QA UI has been removed from the product.

qualification.json records the actual retained outcome of all 15 attempts. Missing completed methods are never counted as PASS. Earlier compile, environment, dependency-preflight, navigation and product failures remain failures. The original missing package patch, EAGAIN abort, missing managed dependency checkout, compact-source scanner defect and successive observed navigation failures remain in the original evidence. Only the documented optional system sysdiagnose collection was omitted on later runs; original XCTest logs, results, AX, screenshots and available attachments were retained.

## Evidence and independent review

The two original producer receipts include the exact commands, source pins and original log hashes. Original xcresult summaries and the UI11 test source are included unchanged. The final UI15 test and optional XcodeGen overlay are the two new acceptance source files in this component.

The independent compiler reviewer read the complete final test, original startup helper, overlay, earlier test diff, both original accepted/failing logs and actual AX, and verified 11 evidence pins. The unchanged original review is `independent-peer.original.json`, SHA-256 `f0dc89244e1bc41fe3b5a20b5039db2f66db0edaaf7af0dba61c43678c8335c4`. The reviewer did not replay the tests.

The complete private original archive contains 16,118 source/evidence members plus its manifest: 16,119 members total, 1,236,271,148 compressed bytes, SHA-256 `10981ec11ba19b21df4cfeced91bde6c49ff3877f5f940cef15f246c7c7ff72a`. Every member's bytes, mode or symlink target was read back, and original sources remained unchanged. It includes all 15 original attempt directories, original dependencies, compiler archive and actual built products. Raw screenshots, recordings and full xcresults remain with that original custody rather than this public evidence packet.

The first encrypted archive upload failed at the existing authenticated Google Drive remote with quota 403. `encrypted-archive-status.json` records that actual failure and its original stderr hash. Local originals and the fully verified archive remain intact; successful remote custody has not been claimed. A subsequent successful receipt, if obtained, must be added explicitly without replacing this original failure.

No merge, signing, TestFlight upload, primary test ownership transfer or original product-wide completion is part of this handoff.
