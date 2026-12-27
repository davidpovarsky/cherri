package schema

import (
	"slices"
	"sort"
	"strings"
	"unicode"
)

// These are query terms only. They never register source names.
var searchTerms = map[string]string{
	"adjust": "change", "total": "sum", "details": "detail", "remind": "reminder", "alarmclock": "alarm", "power": "battery", "copying": "copy",
	"make": "create", "new": "create", "add": "create", "fetch": "get", "read": "get",
	"web": "url", "website": "url", "link": "url", "speech": "speak", "say": "speak",
	"sms": "message", "email": "mail", "pictures": "photo", "picture": "photo", "photos": "photo",
	"files": "file", "notes": "note", "reminders": "reminder", "numbers": "number", "items": "item",
	"words": "word", "contacts": "contact", "events": "event", "images": "image", "regex": "match",
	"סוללה": "battery", "תזכורת": "reminder", "תזכורות": "reminder", "פתק": "note", "פתקים": "note",
	"תמונה": "photo", "תמונות": "photo", "טקסט": "text", "תאריך": "date", "קובץ": "file", "קבצים": "file",
	"הודעה": "message", "שלח": "send", "העתק": "copy", "ללוח": "clipboard", "לוח": "clipboard", "טיימר": "timer", "שמור": "save",
	"תרגום": "translate", "מיקום": "location", "בחר": "select", "דואר": "mail", "מוזיקה": "music",
}

func searchWords(s string) []string {
	rs := []rune(stripApostrophes.Replace(s))
	var b strings.Builder
	for i, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			b.WriteByte(' ')
			continue
		}
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(rs[i-1]) || unicode.IsUpper(rs[i-1]) && i+1 < len(rs) && unicode.IsLower(rs[i+1])) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	var words []string
	for _, w := range strings.Fields(b.String()) {
		switch w {
		case "a", "an", "me", "the", "of", "to", "my", "in", "from", "on", "with", "and", "for", "is", "please":
			continue
		}
		if t := searchTerms[w]; t != "" {
			w = t
		}
		words = append(words, w)
	}
	return words
}

type searchEntry struct {
	view  *OneAction
	terms map[string]int
	names []string
}

func (c *OneCatalog) buildSearch() {
	for _, v := range c.Actions {
		if v.Structured || v.Action.CallableName == "rawAction" {
			continue
		}
		e := searchEntry{view: v, terms: map[string]int{}}
		index := func(text string, weight int) {
			for _, word := range searchWords(text) {
				e.terms[word] = max(e.terms[word], weight)
			}
		}
		for _, name := range append([]string{v.Name, v.Action.CallableName, v.Action.Docs.Title}, v.Aliases...) {
			if name == "" {
				continue
			}
			// Prefer a focused title over longer, app-specific matches.
			words := searchWords(name)
			for _, word := range words {
				e.terms[word] = max(e.terms[word], 35+20/len(words))
			}
			spelling := strings.ToLower(OneTitleName(name))
			if !slices.Contains(e.names, spelling) {
				e.names = append(e.names, spelling)
			}
		}
		for label := range v.LabelAliases {
			index(label, 12)
		}
		for _, label := range v.Labels {
			index(label, 12)
		}
		for _, p := range v.Action.Parameters {
			if p.Label == "operation" {
				for _, value := range p.EnumValues {
					index(value, 24)
				}
			}
		}
		for _, op := range v.Operations {
			index(op, 12)
		}
		index(v.Action.Docs.Description, 6)
		index(v.Action.Docs.Category, 3)
		c.search = append(c.search, e)
	}
}

// Search ranks exact spellings above word coverage, then spelling proximity.
// Catalog order is independent of map iteration. Exact lookups skip this index.
func (c *OneCatalog) Search(query string, limit int) []*OneAction {
	if limit <= 0 || len(query) > 512 || strings.TrimSpace(query) == "" {
		return nil
	}
	c.searchOnce.Do(c.buildSearch)
	terms := searchWords(query)
	// Measure spelling on translated terms too. The UTF-8 byte length
	// of an unrelated Hebrew word should never improve an English match.
	if len(terms) > 0 && strings.IndexFunc(query, func(r rune) bool { return r > unicode.MaxASCII && unicode.IsLetter(r) }) >= 0 {
		query = strings.Join(terms, " ")
	}
	query = strings.ToLower(OneTitleName(query))
	if query == "" {
		return nil
	}
	type hit struct {
		view  *OneAction
		score int
	}
	var hits []hit
	for _, e := range c.search {
		score := 0
		for _, w := range terms {
			weight := e.terms[w]
			switch w {
			case "create", "get", "text":
				weight = weight / 2
			}
			score += weight
		}
		closest := 0
		for _, n := range e.names {
			if query == n {
				closest = 10000
				break
			}
			if len(query) <= 100 && len(n) <= 100 {
				if len(query) > len(n)*2+2 || len(n) > len(query)*2+2 {
					continue
				}
				d := distance(query, n)
				similarity := max(0, 30-30*d/max(len(query), len(n)))
				if d <= 2 && len(query) > 3 {
					similarity += 60
				}
				closest = max(closest, similarity)
			}
		}
		hits = append(hits, hit{e.view, score + closest})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score == hits[j].score {
			return hits[i].view.Name < hits[j].view.Name
		}
		return hits[i].score > hits[j].score
	})
	var out []*OneAction
	for _, h := range hits[:min(limit, len(hits))] {
		out = append(out, h.view)
	}
	return out
}
func distance(x, y string) int {
	a, b := []rune(strings.ToLower(x)), []rune(strings.ToLower(y))
	row := make([]int, len(b)+1)
	for i := range row {
		row[i] = i
	}
	for i, r := range a {
		prev := row[0]
		row[0] = i + 1
		for j, t := range b {
			cost := 0
			if r != t {
				cost = 1
			}
			prev, row[j+1] = row[j+1], min(row[j]+1, row[j+1]+1, prev+cost)
		}
	}
	return row[len(b)]
}

// ResultLabel and ParameterLabel describe the source signature, including
// distinctions that cannot be read directly from the native slots.
func (v *OneAction) ResultLabel() string {
	result := v.Action.OutputTypeName
	if item, _ := v.PickerItem(); item != "" {
		return item + " | List<" + item + "> with selectMultiple: true"
	}
	switch v.Action.AppleIdentifier {
	case "is.workflow.actions.text.split", "is.workflow.actions.text.match":
		return "List<Text>"
	case "is.workflow.actions.getitemfromlist":
		switch v.Name {
		case "getFirstItem", "getLastItem", "getListItem", "getRandomItem":
			return "T? (T if in bounds)"
		}
	}
	if v.Name == "output" || v.Name == "stop" {
		return "Void"
	}
	return result
}

func (v *OneAction) ParameterLabel(i int) (typ string, optional bool) {
	p := v.Action.Parameters[i]
	typ, optional = p.TypeName, !v.Required[i] || v.OmitDestination != "" && v.Labels[i] == "to"
	if p.RawType == "color" {
		typ = "Color"
	}
	if v.Name == "number" && i == v.Primary {
		return "Text", false
	}
	if v.Name == "output" && i == v.Primary {
		return "AnyContent", false
	}
	if v.TextFilterKey != "" && i == v.Primary {
		typ = "Text | " + p.TypeName
	}
	if p.Variadic {
		typ = "List<" + p.TypeName + ">"
	}
	return
}

func (v *OneAction) Signature() string {
	// The One intrinsic shadows the legacy action with extra slots.
	if v.Name == "require" {
		return "require(T?) -> T"
	}
	var args []string
	for j := -1; j < len(v.Labels); j++ {
		i := j
		if j < 0 {
			i = v.Primary
		} else if j == v.Primary {
			continue
		}
		if i < 0 {
			continue
		}
		typ, optional := v.ParameterLabel(i)
		if i != v.Primary {
			typ = v.Labels[i] + ": " + typ
		}
		if optional {
			typ = "[" + typ + "]"
		}
		args = append(args, typ)
	}
	return v.Name + "(" + strings.Join(args, ", ") + ") -> " + v.ResultLabel()
}
