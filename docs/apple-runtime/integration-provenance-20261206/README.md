# Reachable action provenance for the integrated product

The canonical provenance registry must identify the introducing implementation in
the current branch ancestry. The original full R26 and A18 gates require that
relationship. Two qualified component deliveries entered the integrated branch
through ordinary cherry-picks, leaving 26 entries bound to their separate source
branches.

This metadata correction records the actual reachable introductions. It preserves
the original delivered registry byte for byte in
`delivered-registry.original.json`, and records both origins in
`lineage-bindings.json`. Each pair has the same complete stable Git patch ID and
identical new factory bytes. The introducing factory is absent from its integrated
parent; all registered action names are present in the introducing implementation.
The existing cherry-pick trailers independently identify the original deliveries.

Only the `firstForkCommit` value changes in the 24 Safari entries and the two
Dropbox/Imgur entries. The other 124 entries, order, metadata and original
qualification records remain exact. No compiler, runtime, test or gate code is
changed. The provenance JSON is read only by repository tests and is not embedded
in the compiler; the frozen S binary, K2 manifest, D2 docs and Apple C ABI inputs
therefore remain unchanged.

This establishes provenance custody and current ancestry. It does not grant new
compiler, native runtime, UI, signing or release acceptance. The original complete
gate runner remains responsible for final acceptance.
