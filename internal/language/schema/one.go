package schema

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// OneAction is a source view. Indices always refer to the original Parameters.
// Neither wire order nor the registry shared with other editions is mutated.
type OneAction struct {
	Structured                     bool
	Materialize                    []string
	UnitAliases, Examples          map[string]string
	Action                         *ActionSchema
	Name                           string
	Aliases                        []string
	Primary                        int
	Labels                         []string
	LabelAliases                   map[string]int
	Required                       []bool
	Defaults                       map[string]bool
	OmitDestination, TextFilterKey string
	Operations                     []string
}
type OneCatalog struct {
	searchOnce sync.Once
	search     []searchEntry
	Actions    []*OneAction
	index      map[string]*OneAction
}

func (c *OneCatalog) Lookup(name string) (*OneAction, bool) {
	v := c.index[name]
	return v, v != nil
}

//go:embed one.json
var oneData []byte

type oneOverride struct {
	Structured                                    bool
	Materialize                                   []string
	UnitAliases, Examples                         map[string]string
	Name, Primary, OmitDestination, TextFilterKey string
	Labels, LabelAliases                          map[string]string
	Aliases, Required, Operations                 []string
	Defaults                                      map[string]bool
}

var oneOverrides = func() map[string]oneOverride {
	var d map[string]oneOverride
	if err := json.Unmarshal(oneData, &d); err != nil {
		panic(err)
	}
	return d
}()

// Title forms use catalog text only. An ambiguous title never shadows an
// explicit source name or another action's registered spelling.
func titleName(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(words) == 0 {
		return ""
	}
	for i, w := range words {
		r := []rune(w)
		if i == 0 {
			if strings.ToUpper(w) == w {
				words[i] = strings.ToLower(w)
				continue
			}
			r[0] = unicode.ToLower(r[0])
		} else {
			r[0] = unicode.ToUpper(r[0])
		}
		words[i] = string(r)
	}
	return strings.Join(words, "")
}

// DefaultOneCatalog shares a read-only projection of the immutable registry.
// Rebuilding the projection for every editor change dominates small analyses.
func DefaultOneCatalog() *OneCatalog { return defaultOneCatalog() }

var defaultOneCatalog = sync.OnceValue(func() *OneCatalog { return NewOneCatalog(DefaultRegistry()) })

var stripApostrophes = strings.NewReplacer("'", "", "’", "")

// OneTitleName is the identifier spelling of a display title. An
// apostrophe inside a word does not start another word.
func OneTitleName(title string) string {
	return titleName(stripApostrophes.Replace(title))
}
func NewOneCatalog(r *Registry) *OneCatalog {
	c := &OneCatalog{index: map[string]*OneAction{}}
	titles := map[string]*OneAction{}
	for _, a := range append(r.AllActions(), r.CompilerMacros()...) {
		d := oneOverrides[a.CallableName]
		v := &OneAction{Structured: d.Structured, Action: a, Materialize: d.Materialize, UnitAliases: d.UnitAliases, Examples: d.Examples, Name: d.Name, Primary: -1, LabelAliases: map[string]int{}, Defaults: d.Defaults, Operations: d.Operations, OmitDestination: d.OmitDestination, TextFilterKey: d.TextFilterKey}
		if v.Name == "" {
			v.Name = a.CallableName
		}
		primary, _ := a.PrimaryParameter()
		for i, p := range a.Parameters {
			label := d.Labels[p.Label]
			if label == "" {
				label = p.Label
			}
			v.Labels = append(v.Labels, label)
			v.LabelAliases[label] = i
			v.LabelAliases[p.Label] = i
			if d.Primary == p.Label || d.Primary == "" && primary == &a.Parameters[i] {
				v.Primary = i
			}
			_, hasDefault := d.Defaults[p.Label]
			v.Required = append(v.Required, slices.Contains(d.Required, p.Label) || !hasDefault && !p.Optional && p.DefaultValue == nil)
		}
		if _, slot := v.PickerItem(); slot >= 0 {
			v.LabelAliases["selectMultiple"] = slot
			v.LabelAliases["multiple"] = slot
			v.Labels[slot] = "selectMultiple"
		}
		for alias, label := range d.LabelAliases {
			if i, ok := v.LabelAliases[label]; ok {
				v.LabelAliases[alias] = i
			}
		}
		for _, name := range append([]string{v.Name, a.CallableName}, d.Aliases...) {
			if name == "print" || name == "rawAction" {
				continue
			}
			if name != v.Name {
				v.Aliases = append(v.Aliases, name)
			}
			c.index[name] = v
		}
		for _, name := range []string{a.Docs.Title, titleName(a.Docs.Title), OneTitleName(a.Docs.Title)} {
			if strings.IndexFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' }) >= 0 {
				continue
			}
			if name == "" || name == "print" || name == "rawAction" || a.CallableName == "rawAction" {
				continue
			}
			if old, ok := titles[name]; ok && old != v {
				titles[name] = nil
			} else {
				titles[name] = v
			}
		}
		c.Actions = append(c.Actions, v)
	}
	for name, v := range titles {
		if v != nil && c.index[name] == nil {
			v.Aliases = append(v.Aliases, name)
			c.index[name] = v
		}
	}
	for _, v := range c.Actions {
		slices.Sort(v.Aliases)
	}
	return c
}

// PickerItem returns the item type and the switch controlling multiplicity.
// These are One result refinements. Storage and shared signatures stay unchanged.
func (v *OneAction) PickerItem() (string, int) {
	item := ""
	switch v.Action.CallableName {
	case "selectFile":
		item = "File"
	case "selectFolder":
		item = "Folder"
	case "selectPhotos":
		item = "Image"
	case "selectContact":
		item = "Contact"
	default:
		return "", -1
	}
	for i, p := range v.Action.Parameters {
		if p.Label == "selectMultiple" || p.Label == "multiple" {
			return item, i
		}
	}
	return "", -1
}
