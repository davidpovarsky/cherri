# Cherri native Date correction

This is the existing howett.net/plist dependency at v1.0.1, used as one local
module replacement for every Cherri consumer. The upstream license and complete
source/test snapshot are retained. UPSTREAM_SHA256.json identifies every
unmodified upstream file; the shared module cache is not changed.

The experimental plait command targets js/wasm only. Its JavaScript bridge
copies Uint8Array bytes using CopyBytesToGo and CopyBytesToJS because Go
removed TypedArrayOf. This does not change the plist library.

Two production changes are isolated to binary Date conversion:

- Encode integer seconds relative to Apple's 2001 epoch separately from the
  fractional second. Converting UnixNano through float64 both rounds ordinary
  Dates and overflows outside Go's UnixNano range.
- Decode the fractional second before adding the integer Unix epoch offset,
  rounding to the nearest nanosecond representable by Go's time.Time.

Malformed nonfinite and integer-overflow Date payloads are rejected before any
float-to-integer conversion. Epoch subtraction/addition is checked for overflow.

XML behavior, all other plist types, and the public module API stay upstream.
Cherri's shared serializer additionally checks the actual binary Date round trip
and rejects an authored instant that the finite binary representation cannot
preserve. No tolerance or approximate equality is used by that admission check.

Actual Foundation 27.0 evidence is tracked under
docs/apple-runtime/triggers-27/native-foundation-date-wire-witness.jsonl: Apple's XML parser rejects
fractional Date text and its XML writer removes the fraction; native binary
serialization preserves the witnessed fraction. See the source-specific receipt
for exact versions and hashes. Whole-second XML Dates remain valid.

Run the preserved upstream suite with the root module's replacement:

    go test howett.net/plist

Cherri integration controls are TestNativeTriggerDateProductionSerialization,
TestNativeDateSerializedPrivateCarriers, TestNativeDateCanonicalComparison and
TestNativeDateUnsupportedBinaryPrecision.
