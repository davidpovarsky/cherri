package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	one "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

type recipeCase struct {
	file, scenario                       string
	output, shown                        string
	effect                               string
	details                              []string
	trigger, parameters, question, twice string
	surface, inputClass                  string
	cancelled                            bool
}

func TestOneRecipes(t *testing.T) {
	// Scenario JSON can be passed directly to cherri debug --scenarios.
	cases := []recipeCase{
		// Clean, extract and translate text
		{file: "invoice", scenario: `{"answers":{"Invoice mail":"Paid INV-27 and INV-30"}}`, effect: "setClipboard", details: []string{"INV-27"}},
		{file: "invoice", scenario: `{"answers":{"Invoice mail":"pending"}}`, shown: "Show: No invoice number"},
		{file: "tags", scenario: `{"answers":{"Topics":"art, craft"}}`, output: "#art #craft"},
		{file: "ticket-count", scenario: `{"answers":{"Booking":"7C 16A 42Z"}}`, shown: "Show: Seats found: 2"},
		{file: "clean-title", scenario: `{"answers":{"Headline":" Field Notes "}}`, output: "field-notes"},
		{file: "initials", scenario: `{"answers":{"Title":"Wild Coast"}}`, output: "WC"},
		{file: "dedupe-spaces", scenario: `{"clipboard":"map    key"}`, output: "map key"},
		{file: "extension", scenario: `{"answers":{"Filename":"plan.PDF"}}`, output: "Documents"},
		{file: "hebrew-welcome", scenario: `{"answers":{"שם":""}}`, output: "שלום, אורח!"},
		{file: "hebrew-list", scenario: `{"answers":{"מוצרים":"חלב,לחם"}}`, output: "1. חלב\n2. לחם"},
		{file: "hebrew-lookup", scenario: `{"answers":{"אות":"ב"}}`, output: "שני"},
		// Lists, rows and totals
		{file: "roster", scenario: `{}`, output: "Lia at A1 / Nir at B2"},
		{file: "stock", scenario: `{}`, output: "20"},
		{file: "order-line", scenario: `{}`, output: "Line 2 costs 28"},
		{file: "packing", scenario: `{}`, effect: "setClipboard", details: []string{"☐ Tent", "☐ Mat", "☐ Torch"}},
		{file: "csv-city", scenario: `{"answers":{"Name,city":"Rose"}}`, output: "Unspecified"},
		{file: "shift", scenario: `{"answers":{"Name|shift":"Dan|"}}`, output: "Assigned: "},
		{file: "shift", scenario: `{"answers":{"Name|shift":"Dan"}}`, output: "Not assigned"},
		{file: "dot-key", scenario: `{}`, output: "12"},
		{file: "labels", scenario: `{}`, output: "Box 1 of 4\nBox 2 of 4\nBox 3 of 4\nBox 4 of 4"},
		{file: "average", scenario: `{}`, output: "20"},
		{file: "budget", scenario: `{}`, output: "Over by 5"},
		// Menus, prompts and clipboard
		{file: "coffee", scenario: `{"choices":{"Brew":"Press"}}`, effect: "startTimer", details: []string{"Duration=4 min"}},
		{file: "reply", scenario: `{"choices":{"Availability":"Free"}}`, effect: "setClipboard", details: []string{"Call now"}},
		{file: "reply", scenario: `{"choices":{"Availability":"Busy"}}`, effect: "setClipboard", details: []string{"In a meeting"}},
		{file: "read-or-copy", scenario: `{"answers":{"Line":"boarding"},"choices":{"Use line":"Read"}}`, shown: "Speak: boarding"},
		{file: "tip", scenario: `{"choices":{"Tip":"15%"}}`, output: "92"},
		{file: "office", scenario: `{"choices":{"Where":"Lab"}}`, output: "4"},
		{file: "quote", scenario: `{"clipboard":"go"}`, output: "“go”"},
		{file: "clip-backup", scenario: `{"clipboard":"draft"}`, effect: "saveFilePrompt", details: []string{"draft"}},
		{file: "domain", scenario: `{"clipboard":"Visit https://example.org/faq"}`, output: "https://example.org"},
		{file: "signature", scenario: `{"clipboard":"Thanks","answers":{"Signature":""}}`, effect: "setClipboard", details: []string{"Thanks", "Team"}},
		{file: "check-in", scenario: `{"clipboard":"","answers":{"Location":"Pier"}}`, output: "Arrived at Pier"},
		// Web, JSON and links
		{file: "service-status", scenario: `{"samples":[{"action":"downloadURL","output":{"error":"offline"}}]}`, output: "Service error: offline"},
		{file: "service-status", scenario: `{"samples":[{"action":"downloadURL","output":{"title":"Ready"}}]}`, output: "Ready"},
		{file: "service-status", scenario: `{"samples":[{"action":"downloadURL","output":{"version":"1"}}]}`, output: "Missing title"},
		{file: "flight", scenario: `{"answers":{"Flight JSON":"{\"gate\":\"8\"}"}}`, output: "Gate 8"},
		{file: "json-template", scenario: `{}`, output: "Welcome {guest}"},
		{file: "web-count", scenario: `{"samples":[{"action":"downloadURL","output":{"red":1,"green":2,"blue":3}}]}`, output: "3"},
		{file: "search-link", scenario: `{"answers":{"Keywords":"a&b"}}`, output: "https://example.org/search?q=a%26b"},
		{file: "decode", scenario: `{"answers":{"Encoded name":"new%20map.pdf"}}`, output: "new map.pdf"},
		{file: "base-url", scenario: `{"answers":{"Link":"https://example.org/a?ref=123"}}`, output: "https://example.org/a"},
		{file: "scan-link", scenario: `{"answers":{"Address":"https://example.org"}}`, effect: "openURL", details: []string{"https://example.org"}},
		{file: "reading", scenario: `{"answers":{"Article URL":"https://example.org/guide"}}`, effect: "addToReadingList", details: []string{"example.org/guide"}},
		{file: "wifi-card", scenario: `{"answers":{"Guest page URL":"https://example.org/guest"},"samples":[{"action":"generatebarcode","output":"qr-image"}]}`, effect: "makeQRCode", details: []string{"https://example.org/guest"}},
		// Dates, time zones and Calendar
		{file: "tomorrow", scenario: `{}`, output: "2027-01-01"},
		{file: "deadline", scenario: `{}`, output: "Return by 2028-03-01"},
		{file: "lead-time", scenario: `{}`, output: "Leave at 07:45"},
		{file: "elapsed", scenario: `{}`, output: "45 minutes"},
		{file: "office-hours", scenario: `{}`, output: "Old office"},
		{file: "time-zone", scenario: `{"samples":[{"action":"converttimezone","output":"18:00"}]}`, shown: "Show: 18:00", effect: "convertTimeZone", details: []string{"Europe/London", "Asia/Tokyo"}},
		{file: "daily-file", scenario: `{"timeZone":"Asia/Tokyo","answers":{"Entry":"Test"}}`, output: "2027-01-01", effect: "saveFile", details: []string{"log-2027-01-01.txt", "Test"}},
		{file: "meeting", scenario: `{"answers":{"Meeting":"Planning"}}`, effect: "addEvent", details: []string{"Planning", "18:00", "19:00"}},
		{file: "visit", scenario: `{"answers":{"Site":"Depot"}}`, effect: "addEvent", details: []string{"Depot", "Use side door"}},
		{file: "agenda", scenario: `{"samples":[{"action":"getupcomingevents","output":["Lab","Tea","Gym"]}]}`, shown: "Quick Look: [\"Lab\",\"Tea\",\"Gym\"]"},
		// Reminders, Notes and messages
		{file: "errand", scenario: `{"answers":{"Errand":" Buy rice "}}`, effect: "addReminder", details: []string{"Buy rice"}},
		{file: "errand", scenario: `{"cancelAt":"Errand"}`, cancelled: true},
		{file: "grocery", scenario: `{"answers":{"List":"tea, milk"}}`, effect: "addReminder", details: []string{"Buy tea"}, twice: "addReminder"},
		{file: "flagged", scenario: `{"answers":{"Follow up":"Quote","Background":"Supplier"}}`, effect: "addReminder", details: []string{"Quote", "Supplier", "Flag=Yes"}},
		{file: "reminder-preview", scenario: `{"samples":[{"action":"getupcomingreminders","output":["Water","Pack"]}]}`, shown: "Show: 2 upcoming"},
		{file: "journal", scenario: `{"answers":{"Journal entry":"Cloudy"}}`, effect: "appendNote", details: []string{"2026-12-31", "Cloudy", "Journal"}},
		{file: "minutes", scenario: `{"answers":{"Topic":"Design","Decision":"Go"}}`, effect: "makeNote", details: []string{"Design", "Decision: Go"}},
		{file: "find-note", scenario: `{"samples":[{"action":"filter.notes","output":[]}]}`, shown: "Show: No itinerary"},
		{file: "arrival", scenario: `{"answers":{"Where":"Gate C"},"samples":[{"action":"selectcontacts","output":"Sam"}]}`, effect: "sendMessage", details: []string{"Just reached Gate C", "Sam"}},
		{file: "late", scenario: `{"choices":{"Delay":"Long"},"answers":{"Recipient":"Jo"}}`, effect: "sendMessage", details: []string{"half an hour", "Jo"}},
		{file: "draft", scenario: `{"choices":{"Send":"Keep"},"answers":{"Message":"Review"}}`, effect: "setClipboard", details: []string{"Review"}},
		{file: "draft", scenario: `{"answers":{"Message":"Review","To":"Kim"},"choices":{"Send":"Yes"}}`, effect: "sendMessage", details: []string{"Review", "Kim"}},
		// Files, folders and share sheet
		{file: "save-report", scenario: `{"answers":{"Report":"Sales","Details":"Stable"}}`, effect: "saveFile", details: []string{"report.txt", "Sales", "Stable"}},
		{file: "inspect-files", scenario: `{"samples":[{"action":"selectFile","output":["a.pdf","b.pdf"]}]}`, shown: "Quick Look: b.pdf"},
		{file: "file-size", scenario: `{"samples":[{"action":"selectFile","output":"a.txt"},{"action":"getFileDetail","output":72}]}`, shown: "Show: Size: 72"},
		{file: "folder", scenario: `{"answers":{"Project":"Posters"},"samples":[{"action":"selectFolder","output":"Studio"}]}`, effect: "createFolder", details: []string{"Studio", "Posters"}},
		{file: "browse", scenario: `{"samples":[{"action":"selectFolder","output":"Desk"},{"action":"getFolderContents","output":["a","b"]}]}`, shown: "Quick Look: [\"a\",\"b\"]"},
		{file: "archive", scenario: `{"samples":[{"action":"selectFile","output":["a","b"]},{"action":"makeArchive","output":"Brief.zip"}]}`, effect: "share", details: []string{"Brief.zip"}},
		{file: "shared-text", scenario: `{"input":"Forest"}`, output: "“Forest”", surface: "ActionExtension", inputClass: "WFStringContentItem"},
		{file: "shared-note", scenario: `{"input":"Oak"}`, effect: "appendNote", details: []string{"Reading", "Oak"}, surface: "ActionExtension", inputClass: "WFStringContentItem"},
		{file: "shared-file", scenario: `{"input":"plan.pdf"}`, effect: "saveFilePrompt", details: []string{"plan.pdf"}, surface: "ActionExtension", inputClass: "WFGenericFileContentItem"},
		{file: "finder", scenario: `{"input":"tree"}`, effect: "setClipboard", details: []string{"TREE"}, surface: "QuickActions", inputClass: "WFStringContentItem"},
		// Photos, audio and media
		{file: "resize-send", scenario: `{"samples":[{"action":"selectphoto","output":["A","B"]},{"action":"image.resize","outputs":["small-A","small-B"]}]}`, effect: "airdrop", details: []string{"small-A", "small-B"}, twice: "resizeImage"},
		{file: "ocr", scenario: `{"samples":[{"action":"selectphoto","output":"sign"},{"action":"extracttextfromimage","output":"Exit"}]}`, effect: "setClipboard", details: []string{"Exit"}},
		{file: "panels", scenario: `{"samples":[{"action":"selectphoto","output":["lake","sky"]},{"action":"combineImages","output":"strip"}]}`, effect: "savePhoto", details: []string{"strip"}},
		{file: "profile", scenario: `{"samples":[{"action":"selectphoto","output":"portrait"},{"action":"cropImage","output":"crop"}]}`, effect: "share", details: []string{"crop"}},
		{file: "cutout", scenario: `{"samples":[{"action":"selectphoto","output":"cat"},{"action":"removeBackground","output":"cutout"}]}`, effect: "saveFilePrompt", details: []string{"cutout"}},
		{file: "jpeg", scenario: `{"samples":[{"action":"selectphoto","output":"photo"},{"action":"image.convert","output":"converted"}]}`, effect: "share", details: []string{"converted"}},
		{file: "screenshots", scenario: `{"samples":[{"action":"getlastscreenshot","output":["screen1","screen2"]}]}`, effect: "airdrop", details: []string{"screen1", "screen2"}},
		{file: "voice", scenario: `{"samples":[{"action":"recordAudio","output":"memo"}]}`, effect: "saveFilePrompt", details: []string{"memo"}},
		{file: "audio-only", scenario: `{"samples":[{"action":"selectFile","output":"video"},{"action":"encodemedia","output":"track"}]}`, effect: "saveFilePrompt", details: []string{"track"}},
		{file: "queue", scenario: `{"choices":{"Position":"Next"},"samples":[{"action":"exportsong","output":["June","July"]}]}`, effect: "playNext", details: []string{"June", "July"}},
		// Health routines and automations
		{file: "workout-start", scenario: `{}`, shown: "Notification: Warm up", trigger: "WFWorkoutTrigger", parameters: `{"WFWorkoutEvent":"start"}`},
		{file: "workout-log", scenario: `{"answers":{"How did it go":"Steady"}}`, effect: "appendNote", details: []string{"Training", "Steady"}, trigger: "WFWorkoutTrigger", parameters: `{"WFWorkoutEvent":"end"}`},
		{file: "wind-down", scenario: `{}`, shown: "Notification: Time to unwind", trigger: "WFSleepTrigger", parameters: `{"WFSleepMode":"wind_down"}`},
		{file: "water", scenario: `{"choices":{"Drink":"Bottle"}}`, effect: "appendNote", details: []string{"Water log", "500 mL"}},
		{file: "stretch", scenario: `{}`, effect: "startTimer", details: []string{"Duration=2 min"}, trigger: "WFTimeOfDayTrigger", parameters: `{"WFRecurrence":{"frequency":3,"interval":1},"WFTimeComponents":{"hour":10,"minute":30},"WFTimeEvent":"time"}`},
		{file: "walk", scenario: `{"choices":{"Break":"Walk"}}`, effect: "startTimer", details: []string{"Duration=10 min"}},
		{file: "battery", scenario: `{}`, shown: "Notification: Pack a charger", trigger: "WFBatteryLevelTrigger", parameters: `{"WFBatteryLevel":25,"WFBatteryLevelComparison":"falls_below"}`},
		{file: "charging", scenario: `{}`, shown: "Speak: Power connected", trigger: "WFPlugInTrigger", parameters: `{"WFConnectionType":"connect"}`},
		{file: "unplug", scenario: `{}`, shown: "Notification: Take the cable", trigger: "WFPlugInTrigger", parameters: `{"WFConnectionType":"disconnect"}`},
		{file: "evening", scenario: `{}`, effect: "addReminder", details: []string{"tomorrow"}, trigger: "WFTimeOfDayTrigger", parameters: `{"WFRecurrence":{"frequency":3,"interval":1},"WFTimeComponents":{"hour":20,"minute":15},"WFTimeEvent":"time"}`},
		// Setup, functions and modules
		{file: "setup-branch", scenario: `{"answers":{"Report":"Orders"}}`, output: "East / Orders", question: "East"},
		{file: "setup-contact", scenario: `{}`, effect: "sendMessage", details: []string{"On site", "Team"}, question: "Team"},
		{file: "setup-prompt", scenario: `{"answers":{"What worked?":"Practice"}}`, effect: "appendNote", details: []string{"Daily", "Practice"}, question: "What worked?"},
		{file: "setup-language", scenario: `{"answers":{"Visitor":"Yu"}}`, output: "Shalom, Yu", question: "Shalom"},
		{file: "discount", scenario: `{}`, output: "60"},
		{file: "prefix", scenario: `{}`, output: "Help-42 / IT-7"},
		{file: "mileage", scenario: `{}`, output: "Route: 2500 m"},
		{file: "validate", scenario: `{"answers":{"URL":"file:///a"}}`, output: "Other"},
		{file: "shelf", scenario: `{}`, output: "BAY-1, BAY-2, BAY-3"},
		{file: "delivery", scenario: `{"answers":{"Section":"b"}}`, output: "Deliver B-1 to B-8"},
	}

	const dir = "docs/language-one/recipes"
	index, err := os.ReadFile(dir + ".md")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(dir + "/*.cherri")
	if err != nil || len(files) == 0 {
		t.Fatalf("recipe files: %v", err)
	}
	byFile := map[string][]recipeCase{}
	for _, tc := range cases {
		byFile[tc.file] = append(byFile[tc.file], tc)
	}
	catalog := newDebugCatalog()
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".cherri")
		t.Run(name, func(t *testing.T) {
			tests := byFile[name]
			if len(tests) == 0 || !strings.Contains(string(index), "(recipes/"+name+".cherri)") {
				t.Fatal("missing scenario or index link")
			}
			code, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(string(code), "\n"), "\n")
			if len(lines) < 5 || len(lines) > 40 || !strings.HasPrefix(lines[0], "// ") {
				t.Fatal("expected a goal and 5 to 40 lines")
			}
			// Keep the real URI so module imports resolve beside the recipe.
			tree := one.Parse(source.NewFile(source.DocumentID(path), path, 1, string(code)))
			data, origins, issues := compileOne(tree, BuildProfileRelease)
			if len(issues) != 0 {
				t.Fatal(issues)
			}
			doc, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			scenarios := make([]shortcutdebug.Scenario, len(tests))
			for i, tc := range tests {
				sc := shortcutdebug.Scenario{Name: fmt.Sprint(i), Now: "2026-12-31T18:00:00Z", TimeZone: "UTC"}
				decoder := json.NewDecoder(strings.NewReader(tc.scenario))
				decoder.DisallowUnknownFields()
				if err := decoder.Decode(&sc); err != nil {
					t.Fatal(err)
				}
				scenarios[i] = sc
			}
			r, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Lines: origins.lines, Catalog: catalog, Scenarios: scenarios, Release: true})
			if err != nil || !r.OK || len(r.Runs) < len(tests) {
				t.Fatalf("%v %v %v", err, r.Findings, r.Runs)
			}
			for i, tc := range tests {
				run := r.Runs[i]
				if run.Automatic || !run.OK || run.Cancelled != tc.cancelled || run.Name != scenarios[i].Name {
					t.Fatalf("scenario %d: %+v", i, run)
				}
				if tc.cancelled && (run.Output != "" || len(run.Effects) > 0) {
					t.Errorf("effects or output after cancellation: %+v", run)
				}
				if tc.output == "" && tc.shown == "" && tc.effect == "" && !tc.cancelled {
					t.Fatal("missing result or effect assertion")
				}
				if tc.output != "" && run.Output != tc.output {
					t.Errorf("scenario %d output %q, want %q", i, run.Output, tc.output)
				}
				if tc.shown != "" && !slices.Contains(run.Shown, tc.shown) {
					t.Errorf("shown %q, want %q", run.Shown, tc.shown)
				}
				if tc.effect != "" {
					found := slices.ContainsFunc(run.Effects, func(effect shortcutdebug.Effect) bool {
						if effect.Do != tc.effect {
							return false
						}
						for _, part := range tc.details {
							if !strings.Contains(effect.Details, part) {
								return false
							}
						}
						return true
					})
					if !found {
						t.Errorf("want %s %q in %+v", tc.effect, tc.details, run.Effects)
					}
				}
				if tc.twice != "" && !slices.ContainsFunc(run.Steps, func(step *shortcutdebug.Step) bool {
					return step.Do == tc.twice && step.Times == 2
				}) {
					t.Errorf("expected two visits to %s", tc.twice)
				}
				if tc.surface != "" {
					surfaces, _ := doc.Header["WFWorkflowTypes"].([]any)
					inputs, _ := doc.Header["WFWorkflowInputContentItemClasses"].([]any)
					if len(surfaces) != 1 || surfaces[0] != tc.surface || len(inputs) != 1 || inputs[0] != tc.inputClass {
						t.Errorf("unexpected launch contract %v %v", surfaces, inputs)
					}
				}
				if tc.trigger != "" {
					rows, _ := doc.Header["WFWorkflowTriggers"].([]any)
					if len(rows) != 1 {
						t.Fatalf("expected one trigger: %v", rows)
					}
					trigger, _ := rows[0].(map[string]any)
					params, err := json.Marshal(trigger["WFTriggerSerializedParameters"])
					if err != nil || trigger["WFTriggerIdentifier"] != tc.trigger || string(params) != tc.parameters {
						t.Errorf("want %s %s, got %v", tc.trigger, tc.parameters, rows)
					}
				}
				if tc.question != "" {
					rows, _ := doc.Header["WFWorkflowImportQuestions"].([]any)
					if len(rows) != 1 {
						t.Fatalf("expected one question: %v", rows)
					}
					q, _ := rows[0].(map[string]any)
					if q["DefaultValue"] != tc.question || q["ParameterKey"] != "WFTextActionText" || fmt.Sprint(q["ActionIndex"]) != "0" {
						t.Errorf("unexpected setup target: %v", q)
					}
				}
			}
		})
		delete(byFile, name)
	}
	for name := range byFile {
		t.Errorf("missing recipe %s", name)
	}
}

func TestOneSkillBlocks(t *testing.T) {
	data, err := os.ReadFile("skills/one-shortcuts/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Count(text, "\n") > 150 {
		t.Fatal("keep the skill within 150 lines")
	}
	blocks := regexp.MustCompile("(?ms)^```one\n(.*?)\n```$").FindAllStringSubmatch(text, -1)
	if len(blocks) == 0 || strings.Count(text, "```") != 2*len(blocks) || strings.Contains(text, "~~~") {
		t.Fatal("missing or untested skill block")
	}
	for i, block := range blocks {
		t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			oneRun(t, block[1], shortcutdebug.Scenario{Input: json.RawMessage(`"Excerpt"`), Answers: map[string]json.RawMessage{"Receipt": []byte(`"A42"`), "Entry": []byte(`"Water"`)}})
		})
	}
}
