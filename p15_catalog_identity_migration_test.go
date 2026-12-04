package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// This records a reviewed correction to one historical native wire target.
// The fixture is a public provider metadata projection. It does not establish
// custody of the complete provider dump, signing, import or Apple execution.
type p15CatalogNativeIdentityCorrection struct {
	ArchivedIdentifier    string `json:"archivedIdentifier"`
	CurrentIdentifier     string `json:"currentIdentifier"`
	MetadataFixture       string `json:"metadataFixture"`
	MetadataFixtureSHA256 string `json:"metadataFixtureSha256"`
	EvidenceScope         string `json:"evidenceScope"`
}

const p15RemindersMetadataPath = "tests/apple-builtin-metadata-20261204.json"
const p15RemindersMetadataSHA256 = "231e1840d4fb146015a1221dad329543148ce5a2bffa2d06f4982f7f40387f8d"

func p15ReviewCatalogNativeIdentity(previous, current catalogActionInfo) (*p15CatalogNativeIdentityCorrection, error) {
	rejected := func() (*p15CatalogNativeIdentityCorrection, error) {
		return nil, fmt.Errorf("baseline identity %s was retargeted", current.Name)
	}
	if previous.Name != current.Name {
		return rejected()
	}
	if previous.Name == "openRemindersList" && previous.ShortcutIdentifier == "is.workflow.actions.showlist" {
		if current.ShortcutIdentifier != "is.workflow.actions.reminders.showlist" ||
			previous.CompilerConstruct || current.CompilerConstruct ||
			len(previous.Parameters) != 1 || previous.Parameters[0].Name != "list" ||
			previous.Parameters[0].Key != "WFList" || previous.Parameters[0].Type != "variable" ||
			!reflect.DeepEqual(previous.Parameters, current.Parameters) {
			return rejected()
		}
		data, err := os.ReadFile(filepath.FromSlash(p15RemindersMetadataPath))
		if err != nil {
			return nil, fmt.Errorf("reviewed Reminders metadata: %w", err)
		}
		if p15CatalogDigest(data) != p15RemindersMetadataSHA256 {
			return nil, fmt.Errorf("reviewed Reminders metadata projection changed")
		}
		return &p15CatalogNativeIdentityCorrection{
			ArchivedIdentifier:    previous.ShortcutIdentifier,
			CurrentIdentifier:     current.ShortcutIdentifier,
			MetadataFixture:       p15RemindersMetadataPath,
			MetadataFixtureSHA256: p15RemindersMetadataSHA256,
			EvidenceScope:         "REVIEWED_PROVIDER_METADATA_PROJECTION_ONLY",
		}, nil
	}
	if previous.ShortcutIdentifier != current.ShortcutIdentifier {
		return rejected()
	}
	return nil, nil
}

func TestP15B02ReviewedNativeIdentityCorrectionReport(t *testing.T) {
	current, reg := p15CurrentCatalog(t)
	baseline, baselineBytes := p15BaselineCatalog(t)
	if p15CatalogDigest(baselineBytes) != "2b0d7a1475e1353409cc1d69f2d360c49582aa21323ad0fb0bfa0613b0103949" {
		t.Fatal("the archived baseline was rewritten")
	}
	rows, _, err := p15ReconcileCatalogs(baseline, current, reg)
	if err != nil {
		t.Fatal(err)
	}
	corrections := 0
	for _, row := range rows {
		correction := row.NativeIdentityCorrection
		if correction == nil {
			if row.Disposition == "RETAINED_CALLABLE_WITH_REVIEWED_NATIVE_IDENTITY_CORRECTION" {
				t.Fatal("correction disposition has no exact evidence")
			}
			continue
		}
		corrections++
		if row.Name != "openRemindersList" || row.CompilerConstruct ||
			row.Disposition != "RETAINED_CALLABLE_WITH_REVIEWED_NATIVE_IDENTITY_CORRECTION" ||
			correction.ArchivedIdentifier != "is.workflow.actions.showlist" ||
			correction.CurrentIdentifier != "is.workflow.actions.reminders.showlist" ||
			row.AppleIdentifier != correction.CurrentIdentifier ||
			correction.MetadataFixture != p15RemindersMetadataPath ||
			correction.MetadataFixtureSHA256 != p15RemindersMetadataSHA256 ||
			correction.EvidenceScope != "REVIEWED_PROVIDER_METADATA_PROJECTION_ONLY" {
			t.Fatalf("unreviewed native identity correction: %+v", row)
		}
		identityChanges := 0
		for _, delta := range row.Changes {
			if delta.Field == "shortcutIdentifier" {
				identityChanges++
				if delta.Before != correction.ArchivedIdentifier || delta.After != correction.CurrentIdentifier {
					t.Fatal("identity delta differs from the retained archived/current values")
				}
			}
		}
		if identityChanges != 1 || len(row.Parameters) != 1 ||
			row.Parameters[0].Disposition != "RETAINED_UNCHANGED" {
			t.Fatal("the correction lost its exact native delta or changed the retained parameter")
		}
	}
	if corrections != 1 {
		t.Fatalf("expected one explicitly recorded historical correction, got %d", corrections)
	}
}

func TestP15B02ReviewedNativeIdentityCorrectionRejectsNearMatches(t *testing.T) {
	current, reg := p15CurrentCatalog(t)
	baseline, _ := p15BaselineCatalog(t)
	if _, _, err := p15ReconcileCatalogs(baseline, current, reg); err != nil {
		t.Fatalf("clean current source must pass before fault injection: %v", err)
	}
	index := func(entries []catalogActionInfo, name string) int {
		for i, entry := range entries {
			if entry.Name == name {
				return i
			}
		}
		t.Fatalf("missing required definition %s", name)
		return -1
	}
	oldIndex, newIndex := index(baseline, "openRemindersList"), index(current, "openRemindersList")
	faults := []string{
		"historical_target_regression", "foreign_target", "case_changed_target",
		"unreviewed_previous_target", "other_callable_target", "construct_reclassification",
		"changed_parameter_key", "changed_parameter_label", "removed_parameter",
		"appended_parameter", "dropped_corrected_callable",
	}
	for _, fault := range faults {
		t.Run(fault, func(t *testing.T) {
			old := append([]catalogActionInfo(nil), baseline...)
			changed := append([]catalogActionInfo(nil), current...)
			changed[newIndex].Parameters = append([]catalogParameter(nil), current[newIndex].Parameters...)
			want := "baseline identity openRemindersList was retargeted"
			switch fault {
			case "historical_target_regression":
				changed[newIndex].ShortcutIdentifier = "is.workflow.actions.showlist"
			case "foreign_target":
				changed[newIndex].ShortcutIdentifier = "is.workflow.actions.wrong"
			case "case_changed_target":
				changed[newIndex].ShortcutIdentifier = "is.workflow.actions.reminders.showList"
			case "unreviewed_previous_target":
				old[oldIndex].ShortcutIdentifier = "is.workflow.actions.unreviewed"
			case "other_callable_target":
				changed[index(changed, "text")].ShortcutIdentifier = "is.workflow.actions.reminders.showlist"
				want = "baseline identity text was retargeted"
			case "construct_reclassification":
				changed[newIndex].CompilerConstruct = true
			case "changed_parameter_key":
				changed[newIndex].Parameters[0].Key = "WFInput"
			case "changed_parameter_label":
				changed[newIndex].Parameters[0].Name = "otherList"
			case "removed_parameter":
				changed[newIndex].Parameters = nil
			case "appended_parameter":
				changed[newIndex].Parameters = append(changed[newIndex].Parameters, catalogParameter{Name: "extra", Key: "Extra", Type: "text"})
			case "dropped_corrected_callable":
				changed[newIndex].Name = "uncertifiedRemindersAlias"
				want = "baseline identity openRemindersList was dropped"
			}
			if _, _, err := p15ReconcileCatalogs(old, changed, reg); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("%s did not causally reject at its actual identity boundary: %v", fault, err)
			}
		})
	}
}
