// Package one links and checks immutable One syntax snapshots.
package one

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

type Module struct {
	Tree    *s.Program
	imports map[string]*Module
	defs    map[string]*s.Definition
}
type Call struct {
	View       *schema.OneAction
	DateOp     string
	Magnitude  int
	Unit       string
	FilterText bool

	Cache  schema.CacheOptions
	Name   string
	Action *schema.ActionSchema
	Decl   *s.Definition
	Slots  []int // source order -> parameter index
}
type Program struct {
	Dispatch  *backend.OneDispatch
	Recursive []*s.Call
	Imported  bool
	Warnings  []s.Diagnostic
	// Repair is populated only for a checked, meaning-preserving source edit.
	Repair struct {
		Span source.Span
		Text string
	}
	explained        bool
	validating       bool
	DeclarationTypes map[s.Token]Type

	Catalog     *schema.OneCatalog
	Terminates  bool
	Descriptors map[*s.Definition]Descriptor
	Archive     []byte
	Types       map[s.Node]Type
	Setups      map[s.Token]*s.Setup
	Triggers    map[*s.Trigger]map[string]any
	Metadata    map[string]any
	Root        *Module
	Modules     []*Module
	Registry    *schema.Registry
	Calls       map[*s.Call]*Call
	Owner       map[*s.Definition]*Module
	Symbols     map[s.Node]s.Token
	Literals    map[s.Node]any
	Diagnostics []s.Diagnostic
}
type checker struct {
	*Program
	mod      *Module
	root     *workspace.Root
	dir      string
	loaded   map[string]*Module
	visiting map[string]bool
	edges    map[*s.Definition][]*s.Call
	fn       *s.Definition
}

func fail(n s.Node, code, format string, args ...any) {
	panic(s.Diagnostic{Stage: "analysis", Code: "E_ONE_" + code, Span: n.NodeSpan(), Message: fmt.Sprintf(format, args...)})
}

func (p *Program) catch() {
	if e := recover(); e != nil {
		if d, ok := e.(s.Diagnostic); ok {
			p.Diagnostics = append(p.Diagnostics, d)
		} else {
			panic(e)
		}
	}
}

func Text(n s.Node) (string, bool) {
	x, ok := n.(*s.String)
	if !ok {
		return "", false
	}
	var b strings.Builder
	for _, part := range x.Parts {
		t, ok := part.(s.Token)
		if !ok {
			return "", false
		}
		b.WriteString(t.Value)
	}
	return b.String(), true
}

func Literal(n s.Node) string {
	v, ok := Text(n)
	if !ok {
		fail(n, "CONSTANT", "Use constant text without holes here.")
	}
	return v
}

func Name(path *s.Path) string {
	var parts []string
	for _, t := range path.Parts {
		parts = append(parts, t.Text)
	}
	return strings.Join(parts, ".")
}

var reserved = regexp.MustCompile(`^(native|Repeat(Index|Item)[0-9]*|ShortcutInput|_)$`)

func valid(t s.Token) {
	if reserved.MatchString(t.Text) {
		fail(t, "RESERVED", "Choose a different name. %q is reserved.", t.Text)
	}
}

func Bind(tree *s.Program) (p *Program) {
	return bindTree(tree, false)
}
func bindTree(tree *s.Program, validating bool) (p *Program) {
	p = &Program{Imported: strings.HasPrefix(tree.File.Content, "// cherri-import-v1 "), validating: validating, Registry: schema.DefaultRegistry(), Calls: map[*s.Call]*Call{}, Owner: map[*s.Definition]*Module{}, Symbols: map[s.Node]s.Token{}, Literals: map[s.Node]any{}}
	defer p.catch()
	p.Catalog = schema.DefaultOneCatalog()
	if len(tree.Diagnostics) > 0 {
		p.Diagnostics = tree.Diagnostics
		return
	}
	path := tree.File.URI
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	c := &checker{Program: p, dir: filepath.Dir(path), loaded: map[string]*Module{}, visiting: map[string]bool{}, edges: map[*s.Definition][]*s.Call{}}
	defer func() {
		if c.root != nil {
			c.root.Close()
		}
	}()
	p.Root = c.load(tree, filepath.Base(path), true)
	for _, m := range p.Modules {
		c.mod = m
		c.bindModule()
	}
	state := map[*s.Definition]int{}
	var visit func(*s.Definition)
	visit = func(d *s.Definition) {
		if state[d] != 0 {
			return
		}
		state[d] = 1
		for _, call := range c.edges[d] {
			dest := p.Calls[call].Decl
			if state[dest] == 1 {
				if p.Imported && p.Owner[dest] == p.Root {
					p.Recursive = append(p.Recursive, call)
					continue
				}
				fail(call.Path, "RECURSION", "Replace recursive call to %s with a loop.", Name(call.Path))
			}
			visit(dest)
		}
		state[d] = 2
	}
	for _, m := range p.Modules {
		for _, n := range m.Tree.Body {
			if d, ok := n.(*s.Definition); ok {
				visit(d)
			}
		}
	}
	return
}

func (c *checker) load(tree *s.Program, file string, main bool) *Module {
	if len(c.loaded) >= 256 {
		fail(tree, "LIMIT", "Reduce the number of imported modules.")
	}
	m := &Module{tree, map[string]*Module{}, map[string]*s.Definition{}}
	c.loaded[file] = m
	c.visiting[file] = true
	var phase int
	var exported, header bool
	for _, n := range tree.Body {
		switch x := n.(type) {
		case *s.Import:
			if phase != 0 {
				fail(n, "IMPORT", "Move imports before declarations.")
			}
			valid(x.Alias)
			if m.imports[x.Alias.Text] != nil {
				fail(x.Alias, "DUPLICATE", "Choose a unique module alias.")
			}
			path := Literal(x.Path)
			if !strings.HasSuffix(path, ".cherri") {
				fail(x.Path, "IMPORT", "Use a relative .cherri file.")
			}
			if c.root == nil {
				var err error
				c.root, err = workspace.Open(filepath.Join(c.dir, file))
				if err != nil {
					fail(x.Path, "IMPORT", "Cannot open the entry workspace.")
				}
			}
			m.imports[x.Alias.Text] = c.read(file, path, x)
		case *s.Header:
			if !main || header || phase > 1 {
				fail(n, "HEADER", "Put one header before definitions and statements.")
			}
			phase = 1
			header = true
		case *s.Setup:
			if !main || phase > 2 {
				fail(n, "SETUP", "Declare setup questions before definitions in the root file.")
			}
			phase = 2
		case *s.Definition:
			if phase > 3 || main && x.Exported {
				fail(x.Name, "DEFINITION", "Define before use in the declarations section. Only libraries export names.")
			}
			phase = 3
			exported = exported || x.Exported
			valid(x.Name)
			name := x.Name.Text
			_, builtin := c.Catalog.Lookup(name)
			if m.defs[name] != nil || m.imports[name] != nil || builtin || intrinsic(name) != nil {
				fail(x.Name, "DUPLICATE", "Choose a unique name. %s is already declared.", name)
			}
			m.defs[name] = x
			c.Owner[x] = m
		default:
			if !main {
				fail(n, "LIBRARY", "Move executable statements to the root file.")
			}
			phase = 4
		}
	}
	if !main && !exported {
		fail(tree, "EXPORT", "Export at least one definition.")
	}
	delete(c.visiting, file)
	c.Modules = append(c.Modules, m)
	return m
}

func (c *checker) read(file, path string, x *s.Import) *Module {
	r, err := c.root.Open(file, path)
	if err != nil {
		fail(x.Path, "IMPORT", "Cannot read %q within workspace. %v", path, err)
	}
	defer r.Close()
	real, err := filepath.EvalSymlinks(filepath.Join(c.dir, r.RelativePath))
	rel, e := filepath.Rel(c.dir, real)
	info, stat := os.Stat(real)
	if err != nil || e != nil || stat != nil || !filepath.IsLocal(rel) || !os.SameFile(info, r.Info) {
		fail(x.Path, "IMPORT", "Use a stable local module path.")
	}
	for _, f := range []string{rel, r.RelativePath} {
		if err := edition.CheckModule(c.root, f, edition.One); err != nil {
			fail(x.Path, "EDITION", "Import a One module. %v", err)
		}
	}
	if c.visiting[rel] {
		fail(x.Path, "CYCLE", "Remove import cycle through %s.", rel)
	}
	if m := c.loaded[rel]; m != nil {
		return m
	}
	b, err := io.ReadAll(io.LimitReader(r.File, 4<<20+1))
	if err != nil || len(b) > 4<<20 {
		fail(x.Path, "IMPORT", "Cannot read module within size limit.")
	}
	tree := Parse(source.NewFile(source.DocumentID(real), real, 1, string(b)))
	if len(tree.Diagnostics) > 0 {
		panic(tree.Diagnostics[0])
	}
	return c.load(tree, rel, false)
}

func (m *Module) lookup(name string) *s.Definition {
	a, b, ok := strings.Cut(name, ".")
	if !ok {
		return m.defs[a]
	}
	if sub := m.imports[a]; sub != nil {
		if d := sub.defs[b]; d != nil && d.Exported {
			return d
		}
	}
	return nil
}

func intrinsic(name string) []string {
	switch name {
	case "qty":
		return []string{"value", "unit"}
	case "color":
		return []string{"red", "green", "blue", "alpha"}
	case "native.action":
		return []string{"identifier", "parameters"}
	case "native.ref", "native.plist", "native.workflow", "Ask", "empty", "present", "require", "number", "isToday":
		return []string{"value"}
	case "contains", "beginsWith", "endsWith":
		return []string{"value", "text"}
	case "between":
		return []string{"value", "low", "high"}
	}
	return nil
}

func (c *checker) resolve(x *s.Call) *Call {
	name := Name(x.Path)
	r := &Call{Name: name, Magnitude: -1}
	defer c.explain(x, r)
	labels := intrinsic(name)
	if c.mod.lookup(name) == nil {
		switch name {
		case "append":
			labels = []string{"value", "to"}
		case "calculateExpression":
			if c.Imported {
				labels = []string{"formula"}
			}
		case "getVariable":
			labels = []string{"value"}
		case "output":
			if c.Imported && len(x.Args) == 0 {
				labels = []string{}
			}
		}
	}
	primary := 0
	optional := map[int]bool{}
	if name == "print" {
		fail(x.Path, "PRINT", "Use show for display or an explicit physical printing action.")
	}
	if labels == nil {
		if d := c.mod.lookup(name); d != nil && (d.Body != nil || d.Descriptor != nil) {
			r.Decl = d
			c.edges[c.fn] = append(c.edges[c.fn], x)
			if d.Descriptor != nil {
				primary = -1
			}
			for i, p := range d.Params {
				labels = append(labels, p.Name.Text)
				optional[i] = p.Default != nil
				if d.Descriptor != nil {
					for _, entry := range d.Descriptor.Pairs {
						if Literal(entry.Key) == "primary" && Literal(entry.Value) == p.Name.Text {
							primary = i
						}
					}
				}
			}
		} else if view, ok := c.Catalog.Lookup(name); ok {
			if view.Structured {
				fail(x.Path, "CONTROL", "Use a structured if, menu, repeat or for block instead of calling %s.", view.Name)
			}
			if alt := view.OmitDestination; alt != "" && len(x.Args) > 0 {
				prompt := true
				for _, arg := range x.Args {
					if arg.Label.Text != "" && arg.Label.Text != "overwrite" && arg.Label.Text != view.Labels[view.Primary] {
						prompt = false
					}
				}
				if prompt {
					view, _ = c.Catalog.Lookup(alt)
				}
			}
			r.View = view
			r.Action = view.Action
			r.Name = r.Action.CallableName
			labels = view.Labels
			if signature := intrinsic(r.Name); signature != nil {
				// A title synonym must not expose extra legacy slots.
				labels = labels[:len(signature)]
			}
			primary = view.Primary
			for i := range labels {
				optional[i] = !view.Required[i]
			}
			// An explicit label for the new primary disambiguates a legacy
			// positional call. Never swap the evaluation order of its expressions.
			if len(x.Args) > 1 && x.Args[0].Label.Text == "" {
				old, _ := r.Action.PrimaryParameter()
				for _, arg := range x.Args[1:] {
					if k, ok := view.LabelAliases[arg.Label.Text]; ok && k == view.Primary {
						for i := range labels {
							if old == &r.Action.Parameters[i] {
								primary = i
							}
						}
					}
				}
			}
		} else {
			fail(x.Path, "CALL", "Unknown call %q.", name)
		}
	}
	used := map[int]bool{}
	for i, arg := range x.Args {
		slot := -1
		if arg.Label.Text != "" {
			if r.View != nil {
				if k, ok := r.View.LabelAliases[arg.Label.Text]; ok && k < len(labels) {
					slot = k
				}
				for _, op := range r.View.Operations {
					if arg.Label.Text == op {
						if r.DateOp != "" {
							fail(arg, "DUPLICATE", "Use one operation.")
						}
						r.DateOp = op
						slot = r.View.LabelAliases["operation"]
						if call, ok := arg.Value.(*s.Call); ok && Name(call.Path) == "qty" {
							slot = r.View.LabelAliases["unit"]
							used[r.View.LabelAliases["operation"]] = true
						} else {
							r.Magnitude = i
							optional[r.View.LabelAliases["unit"]] = false
						}
					}
				}
			} else {
				for j, label := range labels {
					if label == arg.Label.Text {
						slot = j
						break
					}
				}
			}
			namedPrimary := r.View != nil && r.View.Primary >= 0 && (i == 0 || primary != r.View.Primary || x.Args[0].Label.Text != "" && r.Action.PrimaryParameterID != r.Action.Parameters[r.View.Primary].ID)
			if slot < 0 || slot == primary && !namedPrimary || name == "qty" || name == "color" {
				fail(arg.Label, "LABEL", "Use a positional primary and exact labels for %s %v.", name, labels)
			}
		} else if name == "color" || name == "qty" {
			slot = i
		} else if i == 0 {
			slot = primary
		}
		if slot < 0 || slot >= len(labels) {
			fail(arg.Value, "POSITION", "Label arguments after the primary of %s %v.", name, labels)
		}
		if used[slot] {
			fail(arg, "DUPLICATE", "Supply %s once.", labels[slot])
		}
		used[slot] = true
		r.Slots = append(r.Slots, slot)
	}
	for i, label := range labels {
		if !used[i] && !optional[i] {
			if r.Name == "output" {
				fail(x.Path, "MISSING", "output needs a value. Use stop() to finish without a result.")
			}
			fail(x.Path, "MISSING", "Supply %s to %s.", label, name)
		}
	}
	if x.Callback != nil && (r.Action == nil || !schema.CanonicalScopedBlockSignature(r.Action)) {
		fail(x.Callback, "CALLBACK", "Use do only with a registered block action.")
	}
	if r.Action != nil && r.Action.ScopedBlock && !r.Action.ScopedBlockOptional && x.Callback == nil {
		fail(x, "CALLBACK", "Add a do block.")
	}
	c.Calls[x] = r
	return r
}
