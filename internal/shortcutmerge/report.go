package shortcutmerge

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

type Report struct {
	Completeness string    `json:"completeness,omitempty"`
	Mode         string    `json:"mode"`
	Name         string    `json:"name"`
	Actions      int       `json:"actions"`
	Bytes        int       `json:"bytes"`
	Inputs       []*Detail `json:"inputs"`
	Warnings     []string  `json:"warnings,omitempty"`
	Error        string    `json:"error,omitempty"`
}
type Detail struct {
	Origins     []Origin `json:"origins,omitempty"`
	Name        string   `json:"name"`
	Title       string   `json:"title,omitempty"`
	Actions     int      `json:"actions"`
	Bytes       int      `json:"bytes"`
	Method      string   `json:"method,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	Calls       int      `json:"calls"`
	External    []string `json:"external,omitempty"`
	Hosts       []string `json:"hosts,omitempty"`
	Apps        []string `json:"apps,omitempty"`
	Sensitive   []string `json:"sensitive,omitempty"`
	PossibleKey bool     `json:"possibleKey,omitempty"`
	EarlyRead   bool     `json:"possibleReadBeforeSet,omitempty"`
}

var secret = regexp.MustCompile(`(?i)(bearer\s+\S+|(?:api[_-]?key|access[_-]?token|secret|password|authorization|token)["' ]*[:=]|(?:sk-|gh[pousr]_|AKIA|AIza|xox[baprs]-|eyJ)[a-z0-9_.-]{6,}|[a-z0-9_+/=-]{32,})`)
var keyLabel = regexp.MustCompile(`(?i)^(?:api[_-]?key|access[_-]?token|secret|password|authorization|token)$`)
var host = regexp.MustCompile(`(?i)https?://[^\s/"'?#<>]+`)
var sensitive = regexp.MustCompile(`(?i)clipboard|contact|location|photo|health|message|send|mail|delete|remove|url|download|upload|http|record|camera|calendar|file|ssh|script|password|payment|runworkflow|openapp|note|reminder|network|device|speak|share|call|post`)

func redact(s string) string {
	if secret.MatchString(s) || host.MatchString(s) {
		return "[redacted]"
	}
	return s
}
func inspect(in Input) *Detail {
	var d = &Detail{Name: redact(in.Name), Title: redact(in.Title), Bytes: in.Bytes, Actions: len(list(in.Root[actions]))}
	var hosts, apps, risks = map[string]bool{}, map[string]bool{}, map[string]bool{}
	var scan func(any)
	scan = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				scan(item)
			}
		case dict:
			for k, item := range x {
				if strings.Contains(strings.ToLower(k), "bundleidentifier") || k == "WFAppIdentifier" {
					if s := str(item); s != "" {
						apps[redact(s)] = true
					}
				}
				if keyLabel.MatchString(k) && str(item) != "" {
					d.PossibleKey = true
				}
				scan(item)
			}
		case string:
			for _, s := range host.FindAllString(x, -1) {
				if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
					hosts[redact(strings.ToLower(u.Hostname()))] = true
				}
			}
			if secret.MatchString(x) && !uuidPattern.MatchString(x) && !strings.HasPrefix(x, prefix) && !(strings.HasPrefix(x, "WF") && strings.HasSuffix(x, "ContentItem")) {
				d.PossibleKey = true
			}
		}
	}
	scan(in.Root)
	for _, raw := range list(in.Root[actions]) {
		var id = str(obj(raw)[identifier])
		if !strings.HasPrefix(id, prefix) {
			apps[redact(id)] = true
			risks[redact(id)] = true
		} else if sensitive.MatchString(id) {
			risks[redact(id)] = true
		}
	}
	d.Hosts = slices.Sorted(maps.Keys(hosts))
	d.Apps = slices.Sorted(maps.Keys(apps))
	d.Sensitive = slices.Sorted(maps.Keys(risks))
	return d
}

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$`)

func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %q, %d actions, %d bytes unsigned\n", r.Mode, r.Name, r.Actions, r.Bytes)
	if r.Completeness != "" {
		fmt.Fprintln(&b, r.Completeness)
	}
	for i, d := range r.Inputs {
		fmt.Fprintf(&b, "%d. %q (%d actions, %d bytes, %d calls) %s %s\n", i+1, d.Name, d.Actions, d.Bytes, d.Calls, d.Method, d.Reason)
		if r.Mode == "menu" {
			fmt.Fprintf(&b, "   title %q\n", d.Title)
		}
		fmt.Fprintf(&b, "   external %q  hosts %q  apps %q  sensitive %q\n", d.External, d.Hosts, d.Apps, d.Sensitive)
		if d.PossibleKey {
			b.WriteString("   Warning: possible key or token in text, value withheld.\n")
		}
		if d.EarlyRead {
			b.WriteString("   Possible read before assignment. Caller variables must remain isolated.\n")
		}
	}
	for _, w := range r.Warnings {
		fmt.Fprintln(&b, w)
	}
	if r.Error != "" {
		fmt.Fprintln(&b, "REFUSED", r.Error)
	}
	return b.String()
}
