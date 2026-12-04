# JSON numeric fidelity — 2026-12-04

## Change

The shared unsigned Shortcut JSON decoder now rejects numbers that cannot retain
their native numeric kind and supported range. Both native-document import and
raw plist decoding use the same recursive normalizer and return an error with
the dictionary key and list index when normalization fails.

Integer tokens remain integers in the supported int64/uint64 range. Previously,
an out-of-range integer could fall back to float64 and lose precision. A real
overflow could instead become a string, while a nonzero real underflow could
silently become zero. These conversions now fail before a native document is
returned.

Decimal and exponent tokens retain the existing float64 semantics. This is not
arbitrary-precision decimal support. Supported subnormal values, integer values
above 2^53, signed and unsigned boundaries, and the sign bit of real zero remain
preserved. A genuine zero with a large exponent remains valid.

## Verification

All inputs added by this change are explicitly synthetic JSON boundary cases.
They do not invent action identifiers, UUIDs, bundle identifiers, or descriptors.

- On base 0ad88122d5ad35cd939f5e1a47fcedaae460a819, all 16 negative
  cases reproduced silent acceptance: eight invalid numeric forms through two
  public decoding paths.
- Fourteen supported numeric values retained their types and bits through both
  decoders. The existing Legacy and V2 lossless renderers and compiler retained
  the supported numeric header values.
- After the implementation and independent source review, the final focused gate
  passed 51 named test identities with zero failures or skips. This includes the
  new numeric tests and the existing exact native action envelope tests.
- The final command was:
  `go test -json -p 2 -count=1 -run '^(TestJSONShortcut|TestP15NativeActionEnvelope)' -timeout 120s .`
  using Go 1.24.13 on Linux. Source hashes remained unchanged during the run.
- Final original JSON test stream SHA256:
  `9597371bdd964ce2547984bccdb42b5cdee1bbb039c0f8806d3a275ae714d963`.
- Implementation source SHA256:
  `cbc4e5e517a9b80991ee9f4825b5e23d470395ee7b9287246c6015029a7f9ead`.
- Test source SHA256:
  `5f299c92fd8bb5ccadc00135680982377aa59d7133eaf1e04e546f4291e202b9`.

The check exercises the original import, plist, and compiler code. It does not
establish Apple signing, import, action execution, provider installation, or
device acceptance. It does not rerun or replace the previously accepted private
38-shortcut corpus evidence.
