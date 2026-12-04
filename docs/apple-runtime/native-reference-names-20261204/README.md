# Native authored reference names — 4 December 2026

Implementation `eb47c870e245a2643a7666739ebc7a0d0a2eea67`, branch `supplementary/native-reference-names-67096aab`, based on `06bc39dd245e7fafb4f641d6eb8035bec01b23cb`.

## Behavior

A named Variable or ActionOutput could have its authored name replaced when the string happened to match a global type name such as Ask, CurrentDate, DeviceDetails or ShortcutInput. The decoder now resolves a global display label only from the proven wire `Type`. The single name-based lookup line is removed.

All other decoder behavior is unchanged: strict wire validation, UTF16 token ranges, UUID and producer ownership, prompts, modifiers, navigation metadata and conservative fallback for opaque or ambiguous data. The change preserves the original native rich-value components and does not modify source transactions or compiler output.

The source patch contains the existing decoder and six new focused tests. The six historical rich-value tests remain byte-identical and were not rerun by this qualification.

## Actual baseline and candidate qualification

The primary Apple owner executed the exact frozen recipe at 13:05:40–13:05:51 UTC. The same six new XCTest identities ran in both lanes:

| Decoder lane | Unique methods | Pass | Fail | Skip |
| --- | ---: | ---: | ---: | ---: |
| Original decoder | 6 | 2 | 4 | 0 |
| Corrected decoder | 6 | 6 | 0 | 0 |

These are six unique methods evaluated twice, not twelve distinct new tests. The original failing baseline receipt is retained inside the combined qualification. Both lanes used the same complete real action model and original bundled variable metadata. The only test projection removed one `@testable import Cherri` line; test bodies and assertions were retained.

The original receipt is `12fc36e2a1690db20d263870e3c45b1f219efe33d5a49e497f4a3bc8ce1da332`. Eleven commands produced twenty-two retained streams and forty-nine core original files. The expected original-decoder test command exited1; both Swift compiles, the candidate test command and the installed SDK typecheck succeeded. All eight input hashes remained exact. Both actual Mach-O test executables remain in private custody.

The SDK typecheck used iPhoneSimulator27.0 with deployment target `arm64-apple-ios17.0-simulator`. It did not run a simulator, render SwiftUI or use an iOS17 SDK.

## Explicit model dependency

Although this isolated source patch is based on06bc, the focused recipe explicitly stages the approved original `NativeShortcutPresentation.swift` model from `5175d7fb890b93b56af49b4cc0dffa833812f582` (evidence tip `6cbbb9432005a42a869fcee5db985cda04d90103`), SHA256 `79def06bcb543e8054cf2d4e264ed131deffe409bc331091b8f3d8f1f7968ea4`. The exact same whole model is used in both lanes. Original variable metadata has SHA256 `989eab4cc4f4325554bfe90de2c8e41d72bfbe301e24ef71b586bff0ebd0234e`.

The model and metadata are not replaced by this patch. Adoption should retain those approved dependency bytes. This qualification is for the exact staged component; it does not claim a successful build or acceptance of the untouched full06bc tree, the full metadata/catalog rendering chain or the integrated app.

## Verification and scope

Independent pre-execution source/driver peers `35e867f0…` and `86015a55…` are retained. Owner readback `5d276b74…` independently bound the primary's actual original bytes to our frozen recipe. Across the two adjacent native components it read 129 files, all 98 core originals, 44 command streams and three actual executables without replaying a test or importing candidate code. The earlier own Mac1 pre-spawn NOT_RUN attempts remain historical records.

The owner separately read back both published source bodies, the canonical parent/ref/tree and all 8,772 Git leaves. The confirmed private 230-member archive `7fcec0624e433cced6971daf6efaa8adfc5145306d29b39ab8313b4aa6700bdd` preserves the full originals and blocked attempts. Custody and Git verification are owner checks, distinct from the component runtime result.

There is no new Cherri app, SwiftUI, VoiceOver, iPhone/iPad, compiler, source editor, finalC, TestFlight or integration acceptance. The active primary Legacy source-preservation work remains separate and unchanged.
