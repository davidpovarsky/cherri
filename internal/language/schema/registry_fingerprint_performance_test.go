package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strconv"
	"testing"
)

// Frozen original source S fingerprint algorithm: differential wire-format oracle.
func (r *Registry) p15OriginalFingerprint(actions []*ActionSchema) string {
	// Sort actions by CallableName + AppleIdentifier to ensure deterministic order
	sorted := make([]*ActionSchema, len(actions))
	copy(sorted, actions)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].CallableName != sorted[j].CallableName {
			return sorted[i].CallableName < sorted[j].CallableName
		}
		return sorted[i].AppleIdentifier < sorted[j].AppleIdentifier
	})

	h := sha256.New()
	for _, a := range sorted {
		fmt.Fprintf(h, "ACT:%q:%q:%q:%q:%q:%t:%t:%t:%g:%g:%q\n",
			a.CallableName, a.AppleIdentifier, a.Variant, a.OutputTypeName, a.PrimaryParameterID,
			a.CompilerConstruct, a.MacOnly, a.NonMacOnly, a.MinVersion, a.MaxVersion, a.EvidenceStatus)
		if a.ScopedBlock || a.ScopedBlockOptional || a.BlockSignature != nil {
			fmt.Fprintf(h, "  BLOCK:%t:%t:%s\n", a.ScopedBlock, a.ScopedBlockOptional, fingerprintJSON(a.BlockSignature))
		}
		if len(a.PlatformVersions) > 0 {
			platforms := make([]string, 0, len(a.PlatformVersions))
			for platform := range a.PlatformVersions {
				platforms = append(platforms, platform)
			}
			sort.Strings(platforms)
			for _, platform := range platforms {
				bounds := a.PlatformVersions[platform]
				fmt.Fprintf(h, "  PLATFORM:%q:%q:%q\n", platform, bounds.MinVersion, bounds.MaxVersion)
			}
		}
		if a.AppIntent != nil {
			fmt.Fprintf(h, "  INTENT:%q:%q:%q:%q\n", a.AppIntent.Name, a.AppIntent.BundleIdentifier, a.AppIntent.AppIntentIdentifier, a.AppIntent.TeamIdentifier)
		}
		if len(a.StaticParameters) > 0 {
			statKeys := make([]string, 0, len(a.StaticParameters))
			for k := range a.StaticParameters {
				statKeys = append(statKeys, k)
			}
			sort.Strings(statKeys)
			for _, k := range statKeys {
				fmt.Fprintf(h, "  STAT:%q=%s\n", k, fingerprintJSON(a.StaticParameters[k]))
			}
		}
		for _, p := range a.Parameters {
			fmt.Fprintf(h, "  P:%q:%q:%q:%t:%q:%q:%s:%t:%q:%q:%q\n",
				p.ID, p.Label, p.TypeName, p.Optional, p.WireKey, p.Codec, fingerprintDefault(p.DefaultValue), p.Variadic, p.OmissionPolicy, p.EnumName, p.EvidenceStatus)
			if len(p.AcceptedForms) > 0 {
				forms := make([]string, len(p.AcceptedForms))
				copy(forms, p.AcceptedForms)
				sort.Strings(forms)
				fmt.Fprintf(h, "    FORMS:%q\n", forms)
			}
			for _, ev := range p.EnumValues {
				fmt.Fprintf(h, "    E:%q\n", ev)
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestP15FingerprintOriginalWireParity(t *testing.T) {
	registry := DefaultRegistry()
	check := func(name string, actions []*ActionSchema) {
		t.Helper()
		if got, want := registry.computeFingerprint(actions), registry.p15OriginalFingerprint(actions); got != want {
			t.Fatalf("%s: catalog identity changed: got %s want %s", name, got, want)
		}
	}
	check("nil", nil)
	all := registry.AllActions()
	check("complete current catalog", all)
	for _, action := range all {
		check(action.CallableName, []*ActionSchema{action})
	}
	for left, right := 0, len(all)-1; left < right; left, right = left+1, right-1 {
		all[left], all[right] = all[right], all[left]
	}
	check("reversed catalog input", all)
	// Include every encoded field and its separators. These are synthetic
	// metadata values for hashing only, never claimed Apple identifiers.
	for index, value := range []string{"", "plain", "quote\"colon:equals=", "\x00\t\r\n", "שלום 🍒 café", "invalid\xff\xfe", "\u2028\u2029\ufeff"} {
		for _, version := range []float64{0, math.Copysign(0, -1), 0.0000001, 27.125, 1e23, math.SmallestNonzeroFloat64, math.MaxFloat64, math.NaN(), math.Inf(-1), math.Inf(1)} {
			action := &ActionSchema{
				CallableName: value, AppleIdentifier: value + "native", Variant: value, OutputTypeName: value,
				PrimaryParameterID: value, CompilerConstruct: true, MacOnly: index%2 == 0, NonMacOnly: index%2 != 0,
				MinVersion: version, MaxVersion: -version, EvidenceStatus: EvidenceStatus(value),
				ScopedBlock: true, ScopedBlockOptional: true,
				PlatformVersions: map[string]PlatformVersionBounds{"z" + value: {MinVersion: value, MaxVersion: value}, "a": {MinVersion: "1", MaxVersion: "27.10"}},
				AppIntent:        &AppIntentDescriptor{Name: value, BundleIdentifier: value, AppIntentIdentifier: value, TeamIdentifier: value},
				StaticParameters: map[string]any{"z" + value: []any{value, false, []byte{0, 255}, map[string]any{"nested": value}}, "a": nil},
			}
			for _, defaultValue := range []*string{nil, StringDefault(""), StringDefault(value)} {
				action.Parameters = append(action.Parameters, ParameterSchema{
					ID: value, Label: value, TypeName: value, Optional: true, WireKey: value, Codec: value,
					DefaultValue: defaultValue, Variadic: true, OmissionPolicy: OmissionPolicy(value), EnumName: value,
					EvidenceStatus: EvidenceStatus(value), AcceptedForms: []string{"z", value, "a", value}, EnumValues: []string{value, "a", value},
				})
			}
			check(fmt.Sprintf("all fields %d/%g", index, version), []*ActionSchema{action})
		}
	}
}

// A non-null block-signature struct is outside the original native catalog
// metadata encoder. Both algorithms must keep its exact refusal; do not turn a
// synthetic hashing fixture into new catalog authority.
func TestP15FingerprintUnsupportedBlockSignatureParity(t *testing.T) {
	registry := DefaultRegistry()
	action := &ActionSchema{CallableName: "synthetic", ScopedBlock: true, BlockSignature: &ScopedBlockSignature{Invocation: "once"}}
	capture := func(run func()) (failure any) {
		defer func() { failure = recover() }()
		run()
		return nil
	}
	original := capture(func() { registry.p15OriginalFingerprint([]*ActionSchema{action}) })
	current := capture(func() { registry.computeFingerprint([]*ActionSchema{action}) })
	const expected = "schema fingerprint: unsupported semantic metadata type schema.ScopedBlockSignature"
	if fmt.Sprint(original) != expected || fmt.Sprint(current) != expected {
		t.Fatalf("unsupported metadata refusal changed: original=%v current=%v", original, current)
	}
}

func TestP15FingerprintCloneObservesChangedMetadata(t *testing.T) {
	action := &ActionSchema{CallableName: "local", AppleIdentifier: "com.example.original", StaticParameters: map[string]any{"nested": []any{"before"}}}
	base := NewRegistry([]*ActionSchema{action}, nil)
	original := base.Fingerprint()
	action.StaticParameters["nested"].([]any)[0] = "after"
	clone := base.Clone()
	if clone.Fingerprint() == original || clone.Fingerprint() != base.p15OriginalFingerprint(base.AllActions()) {
		t.Fatal("clone reused a stale fingerprint after exposed metadata changed")
	}
	copied, _ := clone.LookupAction("local")
	copied.StaticParameters["nested"].([]any)[0] = "clone only"
	if action.StaticParameters["nested"].([]any)[0] != "after" {
		t.Fatal("fingerprint optimization shared mutable cloned metadata")
	}
	action.StaticParameters["invalid"] = func() {}
	defer func() {
		if recover() == nil {
			t.Error("clone failed to reject newly unencodable metadata")
		}
	}()
	base.Clone()
}

func TestFingerprintQuoteBytes(t *testing.T) {
	for i := 0; i <= 255; i++ {
		var value = "prefix" + string([]byte{byte(i)}) + "suffix"
		var got = appendFingerprintQuote([]byte("field:"), value)
		if string(got) != "field:"+strconv.Quote(value) {
			t.Fatalf("bad wire encoding for byte %d: %q", i, got)
		}
	}
}
