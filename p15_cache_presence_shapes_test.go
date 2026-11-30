package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func p15CachePresenceShapes() []p15CacheComplexCase {
	return []p15CacheComplexCase{
		{"optional_zero", "Optional<Number>", "0", "optional<number>"},
		{"optional_false", "Optional<Bool>", "false", "optional<bool>"},
		{"optional_empty_text", "Optional<Text>", `""`, "optional<text>"},
		{"optional_none", "Optional<Number>", "none", "optional<number>"},
		{"optional_empty_list", "Optional<List<Number>>", "[]", "optional<list<number>>"},
		{"optional_one_list", "Optional<List<Bool>>", "[false]", "optional<list<bool>>"},
		{"optional_empty_map", "Optional<Map<Text,Number>>", "{}", "optional<map<number>>"},
		{"optional_null", "Optional<JsonNull>", "null", "optional<null>"},
		{"optional_null_absent", "Optional<JsonNull>", "none", "optional<null>"},
		{"list_optional", "List<Optional<Bool>>", "[none,false,true,none]", "list<optional<bool>>"},
		{"map_optional", "Map<Text,Optional<Bool>>", `{"missing":none,"false":false}`, "map<optional<bool>>"},
		{"list_null", "List<JsonNull>", "[null,null]", "list<null>"},
		{"map_null", "Map<Text,JsonNull>", `{"present":null}`, "map<null>"},
		{"nested_optional", "List<List<Optional<Bool>>>", "[[],[none,false,true],[]]", "list<cell<list<optional<bool>>>>"},
		{"nested_map", "List<List<Map<Text,Number>>>", `[[{"zero":0}],[],[{}]]`, "list<cell<list<map<number>>>>"},
		{"map_nested", "Map<Text,List<List<Number>>>", `{"values":[[],[0,2],[]]}`, "map<list<list<number>>>"},
		{"map_optional_list", "Map<Text,Optional<List<Number>>>", `{"missing":none,"empty":[],"one":[0]}`, "map<optional<list<number>>>"},
		{"cell_lookalike", "Map<Text,Text>", `{"_cherri_value_cell_v1":"1","kind":"none","has_value":"0"}`, "map<text>"},
	}
}

func TestP15CachePresenceShapeGraphs(t *testing.T) {
	for _, tc := range p15CachePresenceShapes() {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				var source = p15CacheComplexSource(tc, 300, false)
				// Private values are consumed through language presence/count, not
				// leaked to an unqualified native Return input by the test itself.
				var tail = "return 1\n"
				if strings.HasPrefix(tc.kind, "optional<") {
					tail = "var present=0\nif cached!=none {present=1}\nreturn present\n"
				}
				source = strings.Replace(source, "return cached\n", tail, 1)
				var actions, err = p15CacheCompileRecord(t, source, false, profile)
				if err != nil {
					t.Fatal("source-proven presence/recursive layout rejected", err)
				}
				if err := p15CacheNestedGraphContract(actions, tc.kind, false); err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(tc.kind, "optional<") {
					if err := p15CachePresenceConsumerError(actions); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

// The source's final None predicate must consume the independently decoded
// has_value producer, never the cached payload or a native content-count test.
func p15CachePresenceConsumerError(actions []ShortcutAction) error {
	var presence string
	var at int
	for index, action := range actions {
		var p = action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" && p["WFDictionaryKey"] == "has_value" {
			presence, _ = p["UUID"].(string)
			at = index
		}
	}
	if presence == "" {
		return errors.New("no independent cache result-presence producer")
	}
	for _, action := range actions[at+1:] {
		var p = action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" || p["WFConditionalActionString"] != "0" {
			continue
		}
		var refs = p15CacheCarrierRefs(p)
		if len(refs) != 1 || refs[0]["OutputUUID"] != presence {
			return errors.New("None predicate does not consume the independent presence producer")
		}
		return nil
	}
	return errors.New("missing source None predicate after the cache result")
}

func TestP15CachePresenceConsumerOracle(t *testing.T) {
	var tc = p15CachePresenceShapes()[1]
	var source = strings.Replace(p15CacheComplexSource(tc, 300, false), "return cached\n", "var present=0\nif cached!=none {present=1}\nreturn present\n", 1)
	var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
	if err != nil {
		t.Fatal(err)
	}
	if err := p15CachePresenceConsumerError(actions); err != nil {
		t.Fatal(err)
	}
	var corrupt = append([]ShortcutAction(nil), actions...)
	var payload string
	for index := range corrupt {
		var p = deepClonePlistMap(corrupt[index].WFWorkflowActionParameters)
		corrupt[index].WFWorkflowActionParameters = p
		if corrupt[index].WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" && p["WFDictionaryKey"] == "value" {
			payload, _ = p["UUID"].(string)
		}
		if payload != "" && corrupt[index].WFWorkflowActionIdentifier == "is.workflow.actions.conditional" && p["WFConditionalActionString"] == "0" {
			for _, ref := range p15CacheCarrierRefs(p) {
				ref["OutputUUID"] = payload
			}
		}
	}
	if payload == "" || p15CachePresenceConsumerError(corrupt) == nil {
		t.Fatal("oracle accepted payload-as-presence corruption")
	}
}

func TestP15CachePresenceZeroTTL(t *testing.T) {
	for _, tc := range p15CachePresenceShapes() {
		t.Run(tc.name, func(t *testing.T) {
			var source = strings.Replace(p15CacheComplexSource(tc, 0, false), "return cached\n", "return 1\n", 1)
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if err != nil {
				t.Fatal(err)
			}
			var bodies int
			for _, action := range actions {
				if action.WFWorkflowActionParameters["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
					bodies++
				}
				switch strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") {
				case "getstoredcontent", "setstoredcontent", "gettimebetweendates", "detect.dictionary", "base64encode":
					t.Fatal("zero TTL emitted persistence work", action)
				}
			}
			if bodies != 1 {
				t.Fatalf("body compiled %d times", bodies)
			}
		})
	}
}

func TestP15CachePresenceCapturedSnapshot(t *testing.T) {
	for _, ttl := range []int{0, 300} {
		t.Run(fmt.Sprintf("ttl=%d", ttl), func(t *testing.T) {
			var source = fmt.Sprintf("shortcut \"cache independent presence\" {version:\"27\"}\nvar value:Optional<Bool>=false\nlet cached=cache(key:\"P15_COMPLEX_KEY\",ttl:%d){text(\"P15_CACHE_BODY_ONCE\")\nlet old=value\nvalue=none\nyield old}\nvalue=true\nvar observed=0\nif cached!=none {if cached==false {observed=1}}\nreturn observed\n", ttl)
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if err != nil {
				t.Fatal(err)
			}
			if ttl > 0 {
				if err := p15CacheNestedGraphContract(actions, "optional<bool>", false); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestP15CachePresenceUnusedResult(t *testing.T) {
	for _, value := range []string{"false", "none"} {
		t.Run(value, func(t *testing.T) {
			var source = "shortcut \"cache presence demand\" {version:\"27\"}\nvar value:Optional<Bool>=" + value + "\nlet ignored=cache(key:\"P15_COMPLEX_KEY\",ttl:300){text(\"P15_CACHE_BODY_ONCE\")\nyield value}\nreturn 1\n"
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if err != nil {
				t.Fatal("persistent presence was discarded with the unused result", err)
			}
			if err := p15CacheNestedGraphContract(actions, "optional<bool>", false); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15CachePresenceModuleScope(t *testing.T) {
	for _, scenario := range []string{"unrelated_imported_cache", "root_shadow_imported_body"} {
		for _, value := range []string{"false", "none"} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(scenario+"/"+value+"/"+string(profile), func(t *testing.T) {
					var body = "var value:Optional<Bool>=" + value + "\nlet ignored=cache(key:\"P15_COMPLEX_KEY\",ttl:300){text(\"P15_CACHE_BODY_ONCE\")\nyield value}\nreturn 1\n"
					var main = "shortcut \"cache module presence\" {version:\"27\"}\nimport \"./dep.cherri\" as dep\n" + body
					var dependency = "function cache()->Number{return 99}\n"
					if scenario == "root_shadow_imported_body" {
						main = "shortcut \"cache module presence\" {version:\"27\"}\nimport \"./dep.cherri\" as dep\nfunction cache()->Number{return 99}\nreturn dep.compute()\n"
						dependency = "function compute()->Number{\n" + body + "}\n"
					}
					var path, source = p15ModuleProject(t, map[string]string{"main.cherri": main, "dep.cherri": dependency})
					var data, err = CompileSourceToPlistWithOptions(path, source, CompileOptions{BuildProfile: profile})
					if err != nil {
						t.Fatal("an unrelated module scope removed required cache-body presence", err)
					}
					var root, decodeErr = decodeShortcutRawMap(data)
					if decodeErr != nil {
						t.Fatal(decodeErr)
					}
					var actions, okay = root["WFWorkflowActions"].([]any)
					if !okay {
						t.Fatal("actual compiled action array missing")
					}
					var reads, writes, bodies = 0, 0, 0
					for _, raw := range actions {
						var action = raw.(map[string]any)
						var params, _ = action["WFWorkflowActionParameters"].(map[string]any)
						switch action["WFWorkflowActionIdentifier"] {
						case "is.workflow.actions.getstoredcontent":
							reads++
						case "is.workflow.actions.setstoredcontent":
							writes++
						case "is.workflow.actions.gettext":
							if params["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
								bodies++
							}
						}
					}
					if reads != 1 || writes != 1 || bodies != 1 {
						t.Fatalf("the unused cache was omitted or duplicated: read/write/body %d/%d/%d", reads, writes, bodies)
					}
				})
			}
		}
	}
}

func TestP15CachePresenceGlobalNamespace(t *testing.T) {
	var tc = p15CachePresenceShapes()[1]
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			var source = strings.Replace(p15CacheComplexSource(tc, 300, true), "return cached\n", "var present=0\nif cached!=none {present=1}\nreturn present\n", 1)
			var actions, err = p15CacheCompileRecord(t, source, false, profile)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15CacheNestedGraphContract(actions, tc.kind, true); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15CachePresenceUnsupportedLeaves(t *testing.T) {
	for _, tc := range []struct{ name, declaration string }{
		{"date_list", "let value:List<Date>=[currentDate()]"},
		{"optional_file", "let value:Optional<File>=none"},
		{"list_optional_file", "let value:List<Optional<File>>=[none]"},
		{"optional_date", "let value:Optional<Date>=none"},
		{"untyped_none", "let value=none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source = "shortcut \"cache denied\" {version:\"27\"}\nlet c=cache(key:\"k\",ttl:300){" + tc.declaration + "\nyield value}\nreturn 1"
			var _, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			if err == nil || !strings.Contains(err.Error(), "E_CACHE_VALUE_TYPE") {
				t.Fatalf("unsupported source/native provenance acquired persistence: %v", err)
			}
		})
	}
}

func TestP15CacheLegacyLiteralShapes(t *testing.T) {
	for _, tc := range []struct{ name, literal, kind string }{
		{"list", "[0,-2.5,7]", "list<number>"},
		{"map", `{"false":false,"true":true}`, "map<bool>"},
		{"map_lists", `{"empty":[],"one":[0]}`, "map<list<number>>"},
		{"map_nested", `{"empty":[],"lists":[[],[0],[]]}`, "map<list<list<number>>>"},
		{"list_maps", `[{"x":0},{}]`, "list<map<number>>"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				var source = "#define name Cache Legacy literal\n#define version 27\nconst cached=cache(\"P15_COMPLEX_KEY\",300,false){\ntext(\"P15_CACHE_BODY_ONCE\")\nyield " + tc.literal + "\n}\n"
				var actions, err = p15CacheCompileRecord(t, source, true, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15CacheNestedGraphContract(actions, tc.kind, false); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15CachePresenceSourceFixtures(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		legacy     bool
	}{
		{"v2", "tests/language-v2/cache-presence-shapes-v2.cherri", false},
		{"legacy", "tests/cache-presence-shapes.cherri", true},
	} {
		var source, err = os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				if _, err := p15CacheCompileRecord(t, string(source), tc.legacy, profile); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
