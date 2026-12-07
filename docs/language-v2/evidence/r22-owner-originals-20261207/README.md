# R22 owner-side original verification

This is a bounded, read-only verifier for the already-encrypted original packet
from GitHub run 47718583215, source
f925b18a96acbad58fac152f9fd1a2d586605fa3, attempt 1.

The public summary and ciphertext have been accepted separately. This change
does not claim that the private plaintext has been decrypted or verified. It
does not replace the original observer, native script, release gate, encryption
transport, owner-held Windows decryption route, or publication-security intake.

## Independent authority

The fixed protocol is SHA-256
9fd9fed41e7ab4ac07ef8121280d09c6d474d7b55d277dcfcdc8fc1163d3cf6d.
It was generated from the authenticated retained public summary, exact original
public projection, and all immutable Git blobs at the actual run source. Its
10,819 physical inputs total 377,323,847 bytes. The complete physical inventory
has a canonical digest, so the verifier checks every recorded input, not only
the observer's five source dependencies.

The public archive hash is
3a3098f2593491665b07d7483cb125e3fbc3c04ab70f0d61b9c4d40472aa0ee8;
the ciphertext hash is
c56146dec3bf8f6fe031352aae18f16e5c0ab6e4c0d1d4187e1206bceabe0db6.
Both identities remain bound to their original public summary. A different
run or protocol is refused before any private input is read.

## Local execution

Only after the established owner-side decryption mechanism has produced the
original ZIP locally, invoke:

    python3 -B tools/p10r3/verify_r22_private_originals.py PRIVATE_ZIP ORIGINAL_SUMMARY ORIGINAL_CIPHERTEXT docs/language-v2/evidence/r22-owner-originals-20261207/protocol.json

Keep the real arguments and plaintext inside that owner workspace. The helper
does not discover or read keys, decrypt, extract archive members to disk, invoke
subprocesses, access the network, or start native execution. It emits only fixed
checks, counts and digests; exceptions never expose paths or original streams.

The exact 43 originals plus manifest.original.json must verify: eight source
commands and their streams, both full physical source snapshots, two original
child command/intent/start/finish/process records and streams, owner/context,
the original gate result, observer result and public native projection.
Successful child results require complete streams, reaped processes and absent
owned process groups. The original two command routes, reserve and time bounds,
single native terminal, decoded gate-output hash and byte-exact stream hashes
remain distinct checks.

## Qualification and limits

Seven new Python methods exercise the complete synthetic packet, rehashed
source/process/context corruption, forged native terminal streams, ZIP and
manifest substitutions, invalid JSON/UTF-8, protocol admission before private
reads, bounded file reads and quiet failure output. These are parser and custody
controls, not original Apple execution or private-original acceptance.

A real local verification receipt is still required. Even that receipt applies
to this one original simulator R22 gate and its source: it cannot grant physical
device, current native editor UI, other release gates or all 179 requirements.
The separately retained runtime fixtures, formal rows and provider provenance
remain independently required. No accepted Apple execution is repeated here.
