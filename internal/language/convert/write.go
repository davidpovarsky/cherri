// Package convert projects checked compatibility programs onto One syntax.
// The caller must compile both editions. A successful projection is not proof.
package convert

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

type Problem struct {
	Line   int
	Reason string
}

func (p Problem) Error() string { return fmt.Sprintf("line %d: %s", p.Line, p.Reason) }

type Draft struct {
	Text              string
	Lines             []int
	GeneratedTriggers map[int]bool
}

func (d Draft) Original(line int) int {
	if line > 0 && line <= len(d.Lines) {
		return d.Lines[line-1]
	}
	return 1
}

type writer struct {
	Draft
	input              string
	original3          bool
	fields             map[string]string
	setterModes        map[string]string
	copies             map[string]*s.CopyBlockStmt
	outer              *s.CallExpr
	serial             int
	legacy, local      bool
	resultType         string
	shapes, namedFiles map[string]bool
	positions          map[string]bool
	catalog            *schema.OneCatalog
	reg                *schema.Registry
	facts              map[source.Span]types.Type
	functions          map[string]*s.FunctionDecl
	names              map[string]string
	zero               map[string]bool
	loops              s.LoopScope
	frames             []frame
	comments           []source.Trivia
	last               int
	origins            []int
	out                strings.Builder
}

func Write(path, text string, id edition.ID, doc map[string]any) (d Draft, err error) {
	defer func() {
		if r := recover(); r != nil {
			if p, ok := r.(Problem); ok {
				err = p
				return
			}
			panic(r)
		}
	}()
	w := writer{input: text, legacy: id != edition.V2, reg: schema.DefaultRegistry(), facts: map[source.Span]types.Type{}, functions: map[string]*s.FunctionDecl{}, names: map[string]string{}, zero: map[string]bool{}}
	w.original3 = id == edition.Original
	if w.legacy {
		w.fields = classicFields(doc)
		w.setterModes = classicModes(doc)
		adapted, diags, e := migrate.ForOne(text, &w.origins)
		if e != nil {
			return d, Problem{diags[0].Line, diags[0].Message}
		}
		w.input = adapted

	}
	f := source.NewFile(source.DocumentID(path), path, 1, w.input)
	if w.legacy {
		lexer := s.NewLexer(f)
		for tok := lexer.NextToken(); tok.Type != s.TokenEOF; tok = lexer.NextToken() {
			if tok.Type == s.TokenAction && strings.TrimSpace(w.input[strings.LastIndexByte(w.input[:tok.Span.Start.ByteOffset], '\n')+1:tok.Span.Start.ByteOffset]) == "" {
				return d, Problem{w.original(tok.Span.Start.Line), "classic action declaration requires a verified One descriptor"}
			}
		}
	}
	parser := s.NewParser(f)
	program := parser.ParseProgram()
	if issues := parser.Errors(); len(issues) > 0 {
		return d, Problem{w.original(issues[0].Span.Start.Line), issues[0].Message}
	}
	// Analysis can rewrite its input. Keep the syntax tree with the authored
	// order and the original labels separate from the type evidence.
	w.catalog = schema.DefaultOneCatalog()
	checker := analysis.NewAnalyzer(w.reg)
	checker.Analyze(s.NewParser(f).ParseProgram())
	for expr, t := range checker.ExprTypes() {
		w.facts[expr.NodeSpan()] = t
	}
	w.comments = program.Comments
	w.copies = map[string]*s.CopyBlockStmt{}
	w.shapes = map[string]bool{}
	w.namedFiles = map[string]bool{}
	w.positions = map[string]bool{}
	var header *s.ShortcutDecl
	for _, decl := range program.Declarations {
		switch x := decl.(type) {
		case *s.FunctionDecl:
			w.functions[x.Name] = x
		case *s.ShortcutDecl:
			header = x
		case *s.ImportDecl:
			w.fail(x, "import needs a converted module and edition manifest")
		}
	}
	w.header(strings.TrimSuffix(filepath.Base(path), ".cherri"), header, doc)
	for _, decl := range program.Declarations {
		switch x := decl.(type) {
		case *s.CopyBlockStmt:
			w.copies[x.Name] = x
		case *s.ShortcutDecl:
			continue
		case *s.FunctionDecl:
			var args []string
			for _, p := range x.Parameters {
				field := p.Name + ": " + w.typ(p.TypeExpr)
				if p.DefaultExpr != nil {
					field += " = " + w.expr(p.DefaultExpr)
				}
				args = append(args, field)
			}
			line := "function " + x.Name + "(" + strings.Join(args, ", ") + ")"
			if x.ReturnType != nil && w.typ(x.ReturnType) != "Void" {
				line += " -> " + w.typ(x.ReturnType)
			}
			w.line(x, line+" {")
			w.local = true
			w.resultType = w.typ(x.ReturnType)
			w.block(x.Body, false)
			w.local = false
			w.resultType = ""
		case *s.SetupDecl:
			w.line(x, "setup "+x.Name+": "+w.typ(x.TypeExpr)+" {")
			w.put(x.Span.Start.Line, "prompt: "+quote(x.Prompt))
			if x.DefaultValue != "" || strings.Contains(w.raw(x), "default:") {
				w.put(x.Span.Start.Line, "default: "+quote(x.DefaultValue))
			}
			w.close(x)
		case *s.TypeDecl, *s.EnumDecl:
			w.line(decl, w.raw(decl))
		default:
			w.fail(decl, "definition requires a verified One descriptor")
		}
	}
	mode, _ := s.ResolveMainOutputMode(program)
	for i, stmt := range program.Statements {
		// A final Nothing suppresses implicit output. One emits its own
		// barrier on fallthrough. Keep the preceding statement non-implicit.
		if i > 0 && i == len(program.Statements)-1 {
			if st, ok := stmt.(*s.ExprStmt); ok {
				if call, ok := st.Expr.(*s.CallExpr); ok && w.raw(call.Callee) == "nothing" && call.PrimaryArg == nil && len(call.NamedArgs) == 0 && call.Block == nil && w.functions["nothing"] == nil {
					continue
				}
			}
		}
		w.statement(stmt, false, i == len(program.Statements)-1 && (w.legacy || mode == s.MainOutputLegacy))
	}
	w.trivia(len(w.input) + 1)
	w.Text = w.out.String()
	return w.Draft, nil
}

func (w *writer) original(line int) int {
	if line > 0 && line <= len(w.origins) {
		return w.origins[line-1]
	}
	return max(1, line)
}

func (w *writer) fail(n s.Node, reason string) {
	panic(Problem{w.original(n.NodeSpan().Start.Line), reason})
}

func (w *writer) raw(n s.Node) string {
	span := n.NodeSpan()
	return w.input[span.Start.ByteOffset:span.End.ByteOffset]
}

func (w *writer) typ(t s.TypeAnnotation) string {
	if t == nil {
		return "Text"
	}
	name := w.raw(t)
	if w.legacy {
		switch name {
		case "number", "int", "float":
			return "Number"
		case "text", "string":
			return "Text"
		case "bool", "boolean":
			return "Bool"
		case "List":
			return "List<AnyContent>"
		case "Dictionary":
			return "Map<Text, AnyContent>"
		case "void":
			return "Void"
		}
	}
	return name
}

func (w *writer) put(line int, text string) {
	if w.last != 0 && line > w.last+1 {
		w.out.WriteByte('\n')
		w.Lines = append(w.Lines, w.original(line-1))
	}
	w.out.WriteString(text + "\n")
	for range 1 + strings.Count(text, "\n") {
		w.Lines = append(w.Lines, w.original(line))
	}
	w.last = line
}

func (w *writer) trivia(before int) {
	for len(w.comments) > 0 && w.comments[0].Span.Start.ByteOffset < before {
		c := w.comments[0]
		w.comments = w.comments[1:]
		w.put(c.Span.Start.Line, c.Text)
		w.last = c.Span.End.Line
	}
}

func (w *writer) line(n s.Node, text string) {
	span := n.NodeSpan()
	w.trivia(span.Start.ByteOffset)
	if len(w.comments) > 0 {
		c := w.comments[0]
		if c.Span.Start.Line == span.End.Line && c.Span.Start.ByteOffset >= span.End.ByteOffset && c.Kind == source.TriviaLineComment && !strings.HasSuffix(text, "{") {
			text += " " + c.Text
			w.comments = w.comments[1:]
		}
	}
	w.put(span.Start.Line, text)
}

func (w *writer) close(n s.Node) {
	span := n.NodeSpan()
	w.trivia(span.End.ByteOffset)
	w.put(span.End.Line, "}")
}

func (w *writer) header(name string, h *s.ShortcutDecl, doc map[string]any) {
	line := 1
	if h != nil {
		line = h.Span.Start.Line
		w.trivia(h.Span.Start.ByteOffset)
		if h.Name != "" {
			name = h.Name
		}
	}
	var fields []string
	for _, key := range []string{"WFWorkflowTypes", "WFQuickActionSurfaces"} {
		var items []string
		values, _ := doc[key].([]any)
		label := "from"
		for _, value := range values {
			if key == "WFQuickActionSurfaces" {
				label = "quickActions"
				items = append(items, quote(strings.ToLower(fmt.Sprint(value))))
				continue
			}
			for k, v := range schema.WorkflowTypes {
				if v == value && k != "quickactions" {
					items = append(items, quote(k))
				}
			}
		}
		if len(items) > 0 {
			fields = append(fields, label+": ["+strings.Join(items, ", ")+"]")
		}
	}
	inputs, _ := doc["WFWorkflowInputContentItemClasses"].([]any)
	defaults := schema.DefaultInputContentItemClasses()
	if inputs != nil && fmt.Sprint(inputs) != fmt.Sprint(defaults) {
		var names []string
		for _, v := range inputs {
			name := fmt.Sprint(v)
			for key, cls := range schema.ContentItemClasses {
				if cls == v {
					name = key
					break
				}
			}
			names = append(names, quote(name))
		}
		if len(names) > 6 {
			var rows []string
			for len(names) > 0 {
				n := min(5, len(names))
				rows = append(rows, strings.Join(names[:n], ", "))
				names = names[n:]
			}
			fields = append(fields, "inputs: [\n"+strings.Join(rows, ",\n")+"\n]")
		} else {
			fields = append(fields, "inputs: ["+strings.Join(names, ", ")+"]")
		}
	}
	if h != nil && h.Metadata != nil {
		for _, f := range h.Metadata.Fields {
			switch f.Name {
			case "from", "quickActions", "quickactions", "outputMode":
				continue
			case "version":
				if v, ok := f.Value.(*s.LiteralExpr); !ok || (v.Value != "27" && v.Value != "27.0") {
					w.fail(f.Value, "target version requires a separate profile")
				}
				continue
			case "noinput":
				if w.raw(f.Value) != "getclipboard" {
					w.fail(f.Value, "no-input behavior needs a verified header constructor")
				}
				fields = append(fields, "noInput: clipboard()")
				continue
			case "inputs":
				continue
			case "outputs":
				var names []string
				values, _ := doc["WFWorkflowOutputContentItemClasses"].([]any)
				for _, v := range values {
					names = append(names, quote(fmt.Sprint(v)))
				}
				fields = append(fields, f.Name+": ["+strings.Join(names, ", ")+"]")
			case "icon", "color":
				icon, _ := doc["WFWorkflowIcon"].(map[string]any)
				fields = append(fields, fmt.Sprintf(`icon: {"glyph": %v, "color": %v}`, icon["WFWorkflowIconGlyphNumber"], icon["WFWorkflowIconStartColor"]))
			case "nativeClientVersion", "noInput":
				fields = append(fields, f.Name+": "+w.raw(f.Value))
			default:
				w.fail(f.Value, "unsupported shortcut field "+f.Name)
			}
		}
	}
	if len(fields) == 0 && h == nil {
		return
	}
	w.put(line, "shortcut "+quote(name)+" {")
	for _, field := range fields {
		w.put(line, field)
	}
	if h != nil {
		w.GeneratedTriggers = map[int]bool{}
		for i := range h.Triggers {
			t := &h.Triggers[i]
			_, explicit := t.Parameters["uuid"]
			w.GeneratedTriggers[i] = !explicit
			trigger := w.raw(t)
			if !strings.Contains(trigger, "(") {
				trigger += "()"
			}
			w.line(t, trigger)
		}
		w.close(h)
	} else {
		w.put(line, "}")
	}
	w.put(0, "")
}

func (w *writer) block(b *s.BlockStmt, value bool) {
	w.body(b, value)
	w.close(b)
}

func (w *writer) body(b *s.BlockStmt, value bool) {
	files := w.namedFiles
	w.namedFiles = maps.Clone(files)
	oldPositions, oldShapes := w.positions, w.shapes
	w.positions, w.shapes = maps.Clone(oldPositions), maps.Clone(oldShapes)
	defer func() { w.namedFiles = files; w.positions, w.shapes = oldPositions, oldShapes }()
	for i, n := range b.Statements {
		w.statement(n, value && i == len(b.Statements)-1, false)
	}
}

func (w *writer) statement(n s.Statement, yield, implicit bool) {
	old := w.outer
	w.outer = nil
	defer func() { w.outer = old }()
	switch x := n.(type) {
	case *s.PasteStmt:
		block := w.copies[x.Name]
		if block == nil {
			w.fail(x, "unresolved or recursive paste "+x.Name)
		}
		delete(w.copies, x.Name)
		for i, stmt := range block.Body.Statements {
			last := i == len(block.Body.Statements)-1
			w.statement(stmt, last && yield, last && implicit)
		}
		w.copies[x.Name] = block
	case *s.BindingStmt:
		prefix := "const "
		if x.Mutable {
			prefix = "var "
		}
		prefix += x.Name
		if call, ok := x.Value.(*s.CallExpr); ok && w.legacy && w.raw(call.Callee) == "number" && strings.Contains(w.raw(call), "Ask") && x.TypeExpr == nil {
			prefix += ": Number"
		}
		if x.TypeExpr != nil {
			prefix += ": " + w.typ(x.TypeExpr)
		}
		if x.Value == nil {
			w.fail(n, "uninitialized binding requires an explicit One value")
		}
		w.rhs(n, prefix+" = ", x.Value)
		call, isCall := x.Value.(*s.CallExpr)
		w.namedFiles[x.Name] = !x.Mutable && isCall && w.raw(call.Callee) == "setName"
		if v, ok := x.Value.(*s.LiteralExpr); ok && v.Type == s.TokenNumber && !strings.Contains(v.Value, ".") && !x.Mutable {
			w.positions[x.Name] = true
		}
		if _, ok := x.Value.(*s.MapExpr); ok && !x.Mutable {
			w.shapes[x.Name] = true
		}
		if implicit {
			w.put(x.Span.End.Line, "output("+x.Name+")")
		}
	case *s.AssignStmt:
		w.rhs(n, x.Name+" "+operators[x.Op]+" ", x.Value)
		if implicit {
			w.put(x.Span.End.Line, "output("+x.Name+")")
		}
	case *s.ExprStmt:
		if c, ok := x.Expr.(*s.CallExpr); ok && c.Block != nil {
			w.callback(x, "", c)
			return
		}
		w.outer, _ = x.Expr.(*s.CallExpr)
		val := w.expr(x.Expr)
		if yield {
			val = "yield " + val
		} else if implicit {
			if call, ok := x.Expr.(*s.CallExpr); ok {
				a, found := w.reg.LookupAction(w.raw(call.Callee))
				if found && a.OutputType != nil && a.OutputType.Kind() != types.KindVoid && a.OutputType.Kind() != types.KindUnknown && a.CallableName != "rawAction" && a.CallableName != "output" && a.CallableName != "stop" {
					val = "output(" + val + ")"
				}
			}
		}
		w.line(n, val)
	case *s.ReturnStmt:
		val := ""
		if x.Value != nil {
			val = w.expr(x.Value)
		}
		if w.local {
			if w.legacy && w.resultType == "Number" {
				if f, ok := x.Value.(*s.FStringExpr); ok && len(f.Parts) == 1 && f.Parts[0].IsExpr {
					if t := w.facts[f.Parts[0].Expr.NodeSpan()]; t == types.Number {
						val = w.expr(f.Parts[0].Expr)
					}
				}
			}
			w.line(n, "return "+val)
		} else if val == "" || val == "none" {
			w.line(n, "stop()")
		} else {
			w.line(n, "output("+val+")")
		}
	case *s.YieldStmt:
		w.line(n, "yield "+w.expr(x.Value))
	case *s.IfStmt, *s.RepeatStmt, *s.ForStmt, *s.MenuStmt:
		w.control(n, "", n, yield)
	default:
		w.fail(n, "unsupported statement in One")
	}
}

func (w *writer) rhs(n s.Node, prefix string, e s.Expression) {
	switch x := e.(type) {
	case *s.CallExpr:
		if x.Block != nil {
			w.callback(n, prefix, x)
			return
		}
	case *s.IfStmt:
		if x.Inline == s.NotInlineIf {
			w.control(n, prefix, x, true)
			return
		}
	case *s.RepeatStmt, *s.ForStmt, *s.MenuStmt:
		w.control(n, prefix, e, true)
		return
	}
	w.outer, _ = e.(*s.CallExpr)
	w.line(n, prefix+w.expr(e))
}

func (w *writer) control(at s.Node, prefix string, n s.Node, value bool) {
	switch x := n.(type) {
	case *s.IfStmt:
		w.line(at, prefix+"if "+w.condition(x.Condition)+" {")
		if x.ElseBlock == nil {
			w.block(x.ThenBlock, value)
			return
		}
		w.body(x.ThenBlock, value)
		w.trivia(x.ThenBlock.Span.End.ByteOffset)
		w.last = x.ThenBlock.Span.End.Line
		switch other := x.ElseBlock.(type) {
		case *s.BlockStmt:
			w.line(other, "} else {")
			w.block(other, value)
		case *s.IfStmt:
			w.control(other, "} else ", other, value)
		}
	case *s.RepeatStmt:
		if x.Count == nil {
			w.fail(x, "repeat has no count")
		}
		count := w.expr(x.Count)
		idx, _ := w.loop(x.IndexVar, "", !x.LegacyIndex, x.BodyBlock)
		w.line(at, prefix+"repeat "+idx+" for "+count+" {")
		w.block(x.BodyBlock, value)
		w.leave()
	case *s.ForStmt:
		list := w.expr(x.Iterable)
		idx, item := w.loop(x.IndexVar, x.ItemVar, !w.legacy, x.BodyBlock)
		if idx != "_" {
			item += ", " + idx
		}
		w.line(at, prefix+"for "+item+" in "+list+" {")
		w.block(x.BodyBlock, value)
		w.leave()
	case *s.MenuStmt:
		if x.Prompt == nil || x.LegacyCancel {
			w.fail(x, "menu needs a prompt and One cancellation semantics")
		}
		w.line(at, prefix+"menu "+w.expr(x.Prompt)+" {")
		for _, c := range x.Cases {
			if c.Value != nil || c.HasTitle {
				w.fail(c.BodyBlock, "menu needs a static label without a title override")
			}
			w.trivia(c.Span.Start.ByteOffset)
			w.put(c.Span.Start.Line, "item "+quote(c.Label)+":")
			w.body(c.BodyBlock, value)
			w.last = c.BodyBlock.Span.End.Line
		}
		w.close(x)
	}
}

func (w *writer) callback(n s.Node, prefix string, x *s.CallExpr) {
	call := *x
	call.Block = nil
	var names []string
	for _, p := range x.Block.Parameters {
		names = append(names, p.Name)
	}
	header := prefix + w.call(&call) + " do "
	if len(names) > 0 {
		header += strings.Join(names, ", ") + " in "
	}
	w.line(n, header+"{")
	w.block(x.Block.Body, prefix != "")
}
