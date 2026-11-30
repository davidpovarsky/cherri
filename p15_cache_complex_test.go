package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

type p15CacheComplexCase struct {
	name, sourceType, value, kind string
}

// These authored source types and values are independent of cache admission and
// encoding helpers. The retained graphs are executed by the separate oracle.
func p15CacheComplexCases() []p15CacheComplexCase {
	return []p15CacheComplexCase{
		{"list_text", "List<Text>", "[\"\",\"שלום 🍒\",\"quote \\\" braces {} \\\\ ￼\"]", "list<text>"},
		{"list_number", "List<Number>", "[0,-2.5,7]", "list<number>"},
		{"list_bool", "List<Bool>", "[false,true,false]", "list<bool>"},
		{"empty_list", "List<Number>", "[]", "list<number>"},
		{"map_text", "Map<Text,Text>", "{\"שלום\":\"\",\"brace{}\":\"quote \\\" \\\\ ￼\",\"space key\":\"two\\nlines\"}", "map<text>"},
		{"map_number", "Map<Text,Number>", "{\"zero\":0,\"fraction\":-2.5}", "map<number>"},
		{"map_bool", "Map<Text,Bool>", "{\"false\":false,\"true\":true}", "map<bool>"},
		{"empty_map", "Map<Text,Number>", "{}", "map<number>"},
		{"map_map", "Map<Text,Map<Text,Number>>", "{\"empty\":{},\"values\":{\"zero\":0,\"fraction\":-2.5}}", "map<map<number>>"},
		{"map_list", "Map<Text,List<Bool>>", "{\"empty\":[],\"values\":[false,true,false]}", "map<list<bool>>"},
		{"list_map_list", "List<Map<Text,List<Number>>>", "[{\"empty\":[]},{\"values\":[0,-2.5,7]}]", "list<map<list<number>>>"},
		{"list_one_number", "List<Number>", "[0]", "list<number>"},
		{"list_one_text", "List<Text>", "[\"\"]", "list<text>"},
		{"list_one_bool", "List<Bool>", "[false]", "list<bool>"},
		{"list_one_map", "List<Map<Text,Number>>", "[{}]", "list<map<number>>"},
		{"map_path_key", "Map<Text,Number>", "{\"a.b\":7}", "map<number>"},
		{"map_empty_key", "Map<Text,Number>", "{text(\"\"):7}", "map<number>"},
		{"map_cell_keys", "Map<Text,Text>", "{\"_cherri_value_cell_v1\":\"1\",\"kind\":\"null\",\"has_value\":\"1\"}", "map<text>"},
		{"null", "JsonNull", "null", "null"},
	}
}
func p15CacheComplexSource(tc p15CacheComplexCase, ttl int, global bool) string {
	var tail = "return cached\n"
	if tc.kind == "null" {
		tail = "let values:List<JsonNull>=[cached]\nreturn count(values)\n"
	}
	return fmt.Sprintf("shortcut \"cache complex\" { version:\"27\" }\nlet cached=cache(key:\"P15_COMPLEX_KEY\",ttl:%d,global:%t){\ntext(\"P15_CACHE_BODY_ONCE\")\nlet value:%s=%s\nyield value\n}\n%s", ttl, global, tc.sourceType, tc.value, tail)
}
func p15CacheComplexNamespace(kind string, global bool) string {
	var key = sha256.Sum256([]byte("P15_COMPLEX_KEY"))
	var shape = sha256.Sum256([]byte(kind))
	var scope = "local"
	if global {
		scope = "global"
	}
	return "cherri.cache.v2." + scope + "." + hex.EncodeToString(shape[:]) + "." + hex.EncodeToString(key[:])
}
func TestP15CacheComplexPersistentGraphs(t *testing.T) {
	for _, tc := range p15CacheComplexCases() {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				var actions, err = p15CacheCompileRecord(t, p15CacheComplexSource(tc, 300, false), false, profile)
				if err != nil {
					t.Fatalf("present source-proven structural persistence missing: %v", err)
				}
				var reads, writes, bodies = 0, 0, 0
				for _, action := range actions {
					var params = action.WFWorkflowActionParameters
					switch strings.TrimPrefix(action.WFWorkflowActionIdentifier, "is.workflow.actions.") {
					case "getstoredcontent", "setstoredcontent":
						if params["WFStoredContentKey"] != p15CacheComplexNamespace(tc.kind, false) || params["WFStoredContentGlobalValue"] != false {
							t.Fatal("structural namespace/scope mismatch", params)
						}
						if strings.HasSuffix(action.WFWorkflowActionIdentifier, "getstoredcontent") {
							reads++
						} else {
							writes++
						}
					case "gettext":
						if params["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
							bodies++
						}
					case "runworkflow":
						t.Fatal("cache body became a separate workflow")
					}
				}
				if reads != 1 || writes != 1 || bodies != 1 {
					t.Fatalf("read/write/body inventory %d/%d/%d", reads, writes, bodies)
				}
			})
		}
	}
}
func TestP15CacheComplexZeroTTLGraphs(t *testing.T) {
	for _, tc := range p15CacheComplexCases() {
		t.Run(tc.name, func(t *testing.T) {
			var actions, err = p15CacheCompileRecord(t, p15CacheComplexSource(tc, 0, false), false, BuildProfileDebug)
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
func TestP15CacheComplexUnqualifiedShapes(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"optional", "let value:Optional<Number>=none"},
		{"nested_list", "let value:List<List<Number>>=[[0]]"},
		{"nested_null", "let value:List<JsonNull>=[null]"},
		{"map_optional", "let value:Map<Text,Optional<Bool>>={\"x\":false}"},
		{"nested_date", "let value:List<Date>=[currentDate()]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source = "shortcut \"cache rejected\" {version:\"27\"}\nlet cached=cache(key:\"k\",ttl:1){" + tc.source + "\nyield value}\nreturn 1"
			var actions, err = p15CacheCompileRecord(t, source, false, BuildProfileDebug)
			// Preserve this original case identity as the newly admitted capability.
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
				t.Fatalf("unqualified shape lacks cache rejection: %v", err)
			}
		})
	}
}

func TestP15CacheComplexGlobalNamespace(t *testing.T) {
	var tc = p15CacheComplexCases()[5]
	var actions, err = p15CacheCompileRecord(t, p15CacheComplexSource(tc, 300, true), false, BuildProfileDebug)
	if err != nil {
		t.Fatal(err)
	}
	var count int
	for _, action := range actions {
		if strings.HasSuffix(action.WFWorkflowActionIdentifier, "storedcontent") {
			var p = action.WFWorkflowActionParameters
			if p["WFStoredContentKey"] != p15CacheComplexNamespace(tc.kind, true) || p["WFStoredContentGlobalValue"] != true {
				t.Fatal("global structural namespace lost", p)
			}
			count++
		}
	}
	if count != 2 {
		t.Fatalf("read/write scope count %d", count)
	}
}

func TestP15CacheComplexCapturedWrites(t *testing.T) {
	for _, ttl := range []int{0, 300} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("ttl=%d/%s", ttl, profile), func(t *testing.T) {
				var source = fmt.Sprintf("shortcut \"complex captures\" {version:\"27\"}\nvar counter=0\nlet first=cache(key:\"P15_COMPLEX_KEY\",ttl:%d){counter=1\nlet counter:Map<Text,List<Bool>>={\"empty\":[],\"values\":[false,true]}\ntext(\"P15_CACHE_BODY_ONCE\")\nyield counter}\ncounter=2\nlet second=cache(key:\"P15_COMPLEX_KEY\",ttl:%d){counter=3\ntext(\"P15_CACHE_BODY_ONCE\")\nlet value:Map<Text,List<Bool>>={\"empty\":[],\"values\":[false,true]}\nyield value}\nreturn counter", ttl, ttl)
				var actions, err = p15CacheCompileRecord(t, source, false, profile)
				if err != nil {
					t.Fatal(err)
				}
				var effects, reads, writes int
				for _, action := range actions {
					var p = action.WFWorkflowActionParameters
					switch action.WFWorkflowActionIdentifier {
					case "is.workflow.actions.gettext":
						if p["WFTextActionText"] == "P15_CACHE_BODY_ONCE" {
							effects++
						}
					case "is.workflow.actions.getstoredcontent":
						reads++
					case "is.workflow.actions.setstoredcontent":
						writes++
					}
				}
				if effects != 2 {
					t.Fatal("captured body lost", effects)
				}
				if ttl == 0 && (reads != 0 || writes != 0) || ttl > 0 && (reads != 2 || writes != 2) {
					t.Fatal("two source calls lost lifecycle", reads, writes)
				}
				if ttl > 0 {
					if err := p15CacheNativeWireError(actions); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestP15CacheComplexSourceFixture(t *testing.T) {
	var source, err = os.ReadFile("tests/language-v2/cache-structural-v2.cherri")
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
