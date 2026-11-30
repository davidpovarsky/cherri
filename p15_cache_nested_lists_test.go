package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

type p15CacheNestedCase struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Kind   string `json:"kind"`
}

func p15CacheNestedCases(t *testing.T) []p15CacheNestedCase {
	t.Helper()
	var raw, err = os.ReadFile("testdata/p15-cache-nested-lists/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []p15CacheNestedCase
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 9 {
		t.Fatal("authored nested-list cases", err, len(cases))
	}
	return cases
}

func p15CacheNestedGraphContract(actions []ShortcutAction, kind string, global bool) error {
	var reads, writes, bodies int
	for _, action := range actions {
		var p = action.WFWorkflowActionParameters
		switch strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") {
		case "getstoredcontent", "setstoredcontent":
			if p["WFStoredContentKey"] != p15CacheComplexNamespace(kind, global) || p["WFStoredContentGlobalValue"] != global {
				return fmt.Errorf("private layout lost its namespace/scope: %v", p)
			}
			if strings.HasSuffix(action.WFWorkflowActionIdentifier, "getstoredcontent") {
				reads++
			} else {
				writes++
			}
		case "gettext":
			if p["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
				bodies++
			}
		case "runworkflow":
			return fmt.Errorf("nested cache acquired a separate workflow")
		}
	}
	if reads != 1 || writes != 1 || bodies != 1 {
		return fmt.Errorf("read/write/body inventory %d/%d/%d", reads, writes, bodies)
	}
	return p15CacheNativeWireError(actions)
}

func TestP15CacheNestedListGraphs(t *testing.T) {
	for _, tc := range p15CacheNestedCases(t) {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.Name+"/"+string(profile), func(t *testing.T) {
				var actions, err = p15CacheCompileRecord(t, tc.Source, false, profile)
				if err != nil {
					t.Fatalf("present nested-list cache missing: %v", err)
				}
				if err := p15CacheNestedGraphContract(actions, tc.Kind, false); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15CacheNestedListZeroTTL(t *testing.T) {
	for _, tc := range p15CacheNestedCases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			var source = strings.Replace(tc.Source, "ttl:300", "ttl:0", 1)
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if err != nil {
				t.Fatal(err)
			}
			for _, action := range actions {
				switch strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") {
				case "getstoredcontent", "setstoredcontent", "gettimebetweendates", "detect.dictionary", "base64encode":
					t.Fatal("zero TTL emitted persistence helper", action.WFWorkflowActionIdentifier)
				}
			}
		})
	}
}

func TestP15CacheNestedListGlobalNamespace(t *testing.T) {
	var tc = p15CacheNestedCases(t)[6]
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			var source = strings.Replace(tc.Source, "global:false", "global:true", 1)
			var actions, err = p15CacheCompileRecord(t, source, false, profile)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15CacheNestedGraphContract(actions, tc.Kind, true); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15CacheNestedListConsumers(t *testing.T) {
	var tc = p15CacheNestedCases(t)[3]
	for _, test := range []struct{ name, tail string }{
		{"index", "let inner=cached[0]\nvar total=-1\nif inner!=none {total=count(inner)}\nreturn total\n"},
		{"iteration", "var total=0\nfor inner in cached {total+=count(inner)}\nreturn total\n"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(test.name+"/"+string(profile), func(t *testing.T) {
				var source = strings.Replace(tc.Source, "return count(cached)\n", test.tail, 1)
				if _, err := p15CacheCompileRecord(t, source, false, profile); err != nil {
					t.Fatal("typed cell consumer lost its layout", err)
				}
			})
		}
	}
}

func TestP15CacheNestedListImplicitNativeBoundary(t *testing.T) {
	var tc = p15CacheNestedCases(t)[3]
	for _, ttl := range []int{0, 300} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			for _, safe := range []bool{false, true} {
				t.Run(fmt.Sprintf("ttl=%d/%s/explicit_new_input=%t", ttl, profile, safe), func(t *testing.T) {
					var source = strings.Replace(tc.Source, "let cached=cache(", "cache(", 1)
					source = strings.Replace(source, "ttl:300", fmt.Sprintf("ttl:%d", ttl), 1)
					var tail = "native.action(\"is.workflow.actions.detect.text\",{})\nreturn 1\n"
					if safe {
						tail = "text(\"fresh public input\")\n" + tail
					}
					source = strings.Replace(source, "return count(cached)\n", tail, 1)
					var _, err = p15CacheCompileRecord(t, source, false, profile)
					if safe {
						if err != nil {
							t.Fatal("fresh explicit input retained stale private provenance", err)
						}
					} else if err == nil || !strings.Contains(err.Error(), "E_TARGET_VALUE_SHAPE") || !strings.Contains(err.Error(), "omitted native input") {
						t.Fatalf("unbound cache output lost private enrollment: %v", err)
					}
				})
			}
		}
	}
}

func TestP15CacheNestedListCapturedWrites(t *testing.T) {
	for _, ttl := range []int{0, 300} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("ttl=%d/%s", ttl, profile), func(t *testing.T) {
				var source = fmt.Sprintf("shortcut \"nested captures\" {version:\"27\"}\nvar counter=0\nlet first=cache(key:\"P15_COMPLEX_KEY\",ttl:%d){counter=1\nlet counter:List<List<Bool>>=[[],[false,true],[]]\ntext(\"P15_CACHE_BODY_ONCE\")\nyield counter}\ncounter=2\nlet second=cache(key:\"P15_COMPLEX_KEY\",ttl:%d){counter=3\ntext(\"P15_CACHE_BODY_ONCE\")\nlet value:List<List<Bool>>=[[],[false,true],[]]\nyield value}\nreturn counter\n", ttl, ttl)
				if _, err := p15CacheCompileRecord(t, source, false, profile); err != nil {
					t.Fatal("nested captured-write lifecycle", err)
				}
			})
		}
	}
}

func TestP15CacheNestedListMutableSnapshot(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			var source = "shortcut \"nested mutable snapshot\" {version:\"27\"}\nvar inner:List<Number>=[0,2]\nlet cached=cache(key:\"P15_COMPLEX_KEY\",ttl:300){text(\"P15_CACHE_BODY_ONCE\")\nlet old=inner\ninner=[9]\nlet value:List<List<Number>>=[old,[],old]\nyield value}\nreturn count(cached)\n"
			if _, err := p15CacheCompileRecord(t, source, false, profile); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15CacheNestedListDynamicPayloads(t *testing.T) {
	var raw, err = os.ReadFile("testdata/p15-cache-nested-lists/dynamic-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []p15CacheNestedCase
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 4 {
		t.Fatal("authored dynamic nested-list cases", err, len(cases))
	}
	for _, tc := range cases {
		for _, ttl := range []int{0, 300} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/ttl=%d/%s", tc.Name, ttl, profile), func(t *testing.T) {
					var source = strings.Replace(tc.Source, "ttl:300", fmt.Sprintf("ttl:%d", ttl), 1)
					var actions, err = p15CacheCompileRecord(t, source, false, profile)
					if err != nil {
						t.Fatal("dynamic nested-list payload", err)
					}
					if ttl > 0 {
						if err := p15CacheNestedGraphContract(actions, tc.Kind, false); err != nil {
							t.Fatal(err)
						}
					} else {
						for _, action := range actions {
							switch strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") {
							case "getstoredcontent", "setstoredcontent", "gettimebetweendates", "detect.dictionary", "base64encode":
								t.Fatal("zero TTL emitted persistence helper", action.WFWorkflowActionIdentifier)
							}
						}
						if err := p15CacheNativeWireError(actions); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func TestP15CacheNestedListRejectedShapes(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"map_of_nested", "let value:Map<Text,List<List<Number>>>={\"x\":[[0]]}"},
		{"list_map_nested", "let value:List<Map<Text,List<List<Number>>>>=[{\"x\":[[0]]}]"},
		{"nested_map", "let value:List<List<Map<Text,Number>>>=[[{\"x\":0}]]"},
		{"nested_optional", "let value:List<List<Optional<Bool>>>=[[false]]"},
		{"nested_null", "let value:List<List<JsonNull>>=[[null]]"},
		{"nested_date", "let value:List<List<Date>>=[[currentDate()]]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source = "shortcut \"nested boundary\" {version:\"27\"}\nlet cached=cache(key:\"k\",ttl:300){" + tc.value + "\nyield value}\nreturn 1\n"
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if tc.name != "nested_date" {
				if err != nil {
					t.Fatal("source-proven recursive/presence shape rejected", err)
				}
				if err := p15CacheNativeWireError(actions); err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "E_CACHE_VALUE_TYPE") {
				t.Fatalf("unqualified nested layout acquired persistence: %v", err)
			}
		})
	}
}

func TestP15CacheNestedListSourceFixture(t *testing.T) {
	var source, err = os.ReadFile("tests/language-v2/cache-nested-lists-v2.cherri")
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			if _, err := p15CacheCompileRecord(t, string(source), false, profile); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Original public-CLI graphs are retained separately. The independent model
// compares these complete emitted graphs after identity-only normalization.
func TestP15CacheNestedListPreservedControls(t *testing.T) {
	var raw, err = os.ReadFile("testdata/p15-cache-nested-lists/controls.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []p15CacheNestedCase
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 3 {
		t.Fatal(err, len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if _, err := p15CacheCompileRecord(t, tc.Source, false, BuildProfileRelease); err != nil {
				t.Fatal(err)
			}
		})
	}
}
