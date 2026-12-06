# Observe the first rejected native serialization

The original bounded witness now reaches its strict action equality check. The retained phase02 exited 1 in 8.886239 seconds with `native action serialization mismatch`; it did not time out. Its actual live-process sample was captured during dyld startup. Neither that sample nor the rejection establishes an Apple accessibility tree or successful import.

This successor adds one bounded diagnostic before the same rejection. It reports the first rejected action index, real native class and identifier, and binary property lists of the original stored action and actual native serialization. Binary property lists preserve value types. All acceptance, import, database, workflow execution and Apple AX flags remain false. Diagnostic serialization failure cannot bypass the original rejection. No normalization has been added.

The complete original witness source is recovered exactly by removing the diagnostic helper and its two-line call. All original input hashes, record identity checks, device restriction, action/record equality checks and the previously documented Nothing-only representation rule remain byte-identical. The original success output is unchanged.

| Item | SHA-256 |
| --- | --- |
| Original retained witness source | `ce49032981ae426a81082c5b0271613e08d9a998ab5ce139944a04348f35e360` |
| Diagnostic successor source | `be1f7fe7631ad0ab981bedddd2c460e33f3f6e33d2435ae85c1926187b1fb013` |
| Original live-PID observer, unchanged | `d1614833f08a66af04ee0388136f12f988d5b97820debdb442480f164def7447` |
| Original phase02 native stderr | `200989db02080ce0d92b4f870d94ee79462ce7562a63bcb2691acb224ab72179` |
| Original phase02 actual sample | `9992434a12d9c0ed78d82edf703eb4ab574e4acf6806d292ae7f9a33ad5fa678` |

At this source freeze, the diagnostic successor has not been built or invoked. Its binary must receive its own observed hash and distinct output directory; the already-qualified observer still pins the original executable and source. Any later diagnostic phase must bind the successor explicitly while preserving the original 12-second native cap, 16-second whole-operation cap, exact owned device, input hashes, capacity admission and one-shot observation constraints. The additional JSON body is capped at 256 KiB.

The unresolved Inspector task remains open. A successful diagnostic capture would expose the rejected values, not accept their semantics or the full native model.
