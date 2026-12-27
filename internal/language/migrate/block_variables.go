package migrate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// adaptToV2Rules writes out what Shortcuts does by itself and V2 asks for:
//   - A variable belongs to the whole shortcut, also when a block assigns it.
//     V2 forgets it after the block, so it is declared before that block.
//   - Math reads a dictionary value or a text as a number. V2 wants .number.
//   - Legacy binary + always uses Math, even for two text references.
func adaptToV2Rules(text string, registry *schema.Registry, legacy bool) (string, *syntax.Program) {
	program := parseMigrated(text)
	// Declaring a variable gives it a type, which can show an operand to convert.
	for range 4 {
		// Analyze changes the tree it reads.
		evidence := parseMigrated(text)
		if program == nil || evidence == nil {
			return text, program
		}
		analyzer := analysis.NewAnalyzer(registry)
		analyzer.Analyze(evidence)

		var unknown []source.Span
		operands := make(map[source.Span]bool)
		for _, diagnostic := range analyzer.Diagnostics() {
			switch {
			case diagnostic.Code == analysis.CodeUnknownName:
				unknown = append(unknown, diagnostic.Span)
			case diagnostic.Code == analysis.CodeArgumentType && strings.HasPrefix(diagnostic.Message, analysis.NumericOperandMessage):
				operands[diagnostic.Span] = true
			}
		}

		edits := declareBlockVariables(program, text, unknown)
		edits = append(edits, convertOperands(text, analyzer.ExprTypes(), operands, legacy)...)
		changed := applyMigrationEdits(text, edits)
		next := parseMigrated(changed)
		if len(edits) == 0 || next == nil {
			return text, program
		}
		text, program = changed, next
	}
	return text, program
}

func parseMigrated(text string) *syntax.Program {
	parser := syntax.NewParser(source.NewFile("migration-rules", "migration.cherri", 1, text))
	program := parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		return nil
	}
	return program
}

type migrationEdit struct {
	start, end int
	text       string
}

func applyMigrationEdits(text string, edits []migrationEdit) string {
	// From the end, so that the offsets before an edit stay right.
	slices.SortStableFunc(edits, func(a, b migrationEdit) int { return b.start - a.start })
	for _, edit := range edits {
		text = text[:edit.start] + edit.text + text[edit.end:]
	}
	return text
}

func declareBlockVariables(program *syntax.Program, text string, unknown []source.Span) (edits []migrationEdit) {
	if len(unknown) == 0 {
		return nil
	}
	// The top level and each function have their own variables.
	bodies := [][]syntax.Statement{program.Statements}
	for _, declaration := range program.Declarations {
		if function, ok := declaration.(*syntax.FunctionDecl); ok && function.Body != nil {
			bodies = append(bodies, function.Body.Statements)
		}
	}
	var bindings []*syntax.BindingStmt
	walkMigrationBindings(program, func(binding *syntax.BindingStmt) { bindings = append(bindings, binding) }, nil)

	for bodyIndex, body := range bodies {
		// The statement of this body that an offset is in.
		statementAt := func(offset int) int {
			return slices.IndexFunc(body, func(statement syntax.Statement) bool {
				span := statement.NodeSpan()
				return span.Start.ByteOffset <= offset && offset < span.End.ByteOffset
			})
		}
		first := make(map[string]int)
		var names []string
		for _, span := range unknown {
			name := identifierAt(text, span.Start.ByteOffset)
			index := statementAt(span.Start.ByteOffset)
			if name == "" || index == -1 {
				continue
			}
			if known, seen := first[name]; !seen {
				names = append(names, name)
				first[name] = index
			} else {
				first[name] = min(known, index)
			}
		}
		for _, name := range names {
			var assignments []migrationEdit
			for _, binding := range bindings {
				start := binding.Span.Start.ByteOffset
				index := statementAt(start)
				if binding.Name != name || index == -1 {
					continue
				}
				if binding.Value == nil {
					assignments = nil // It is declared without a value to assign.
					break
				}
				first[name] = min(first[name], index)
				assignments = append(assignments, migrationEdit{start, binding.Value.NodeSpan().Start.ByteOffset, name + " = "})
			}
			if len(assignments) == 0 {
				continue
			}
			// Until a block assigns it, Shortcuts reads nothing from it. "none" does
			// not fit the top level: V2 only assigns an Optional from a value it can
			// check, and the result of an action is not one. "" would be an item
			// when something is added to the variable.
			before := body[first[name]].NodeSpan().Start.ByteOffset
			declaration := fmt.Sprintf("rawAction(\"is.workflow.actions.setvariable\", {\"WFVariableName\": %q})\n", name)
			if !strings.HasSuffix(strings.TrimSpace(text[:before]), "nothing()") {
				// Set Variable without a value takes the result of the action above it.
				declaration = "nothing()\n" + declaration
			}
			if strings.Contains(text, fmt.Sprintf("{\"WFVariableName\": %q})", name)) {
				declaration = "" // An import of a shortcut that has this already.
			}
			if bodyIndex != 0 {
				// A function does not see the variables of raw actions.
				declaration = fmt.Sprintf("var %s: %s? = none\n", name, types.AnyContent.Name())
			}
			// Last, so that it ends up before an assignment at the same place.
			edits = append(append(edits, assignments...), migrationEdit{before, before, declaration})
		}
	}
	return edits
}

func identifierAt(text string, offset int) string {
	end := offset
	for end < len(text) && migrationIdentifierByte(text[end]) {
		end++
	}
	return text[offset:end]
}

func convertOperands(text string, expressions map[syntax.Expression]types.Type, operands map[source.Span]bool, legacy bool) (edits []migrationEdit) {
	if !legacy && len(operands) == 0 {
		return nil
	}
	for expression, result := range expressions {
		binary, ok := expression.(*syntax.BinaryExpr)
		if !ok {
			continue
		}
		// V2 accepts Text + Text as concatenation, so there is no numeric
		// diagnostic. Preserve Math's implicit conversions and original links.
		if legacy && binary.Op == syntax.TokenPlus && result != nil && result.Equals(types.Text) &&
			mathReference(binary.Left) && mathReference(binary.Right) {
			left, right := binary.Left.NodeSpan(), binary.Right.NodeSpan()
			call := fmt.Sprintf(`native.action("is.workflow.actions.math", parameters: {"WFMathOperation": "+", "WFInput": %s, "WFMathOperand": %s})`,
				text[left.Start.ByteOffset:left.End.ByteOffset], text[right.Start.ByteOffset:right.End.ByteOffset])
			edits = append(edits, migrationEdit{binary.Span.Start.ByteOffset, binary.Span.End.ByteOffset, call})
			continue
		}
		for _, operand := range []syntax.Expression{binary.Left, binary.Right} {
			if mathReference(operand) {
				if span := operand.NodeSpan(); operands[span] {
					edits = append(edits, migrationEdit{span.End.ByteOffset, span.End.ByteOffset, ".number"})
				}
			}
		}
	}
	return edits
}

func mathReference(operand syntax.Expression) bool {
	switch operand.(type) {
	case *syntax.IdentExpr, *syntax.IndexExpr, *syntax.MemberExpr:
		return true
	}
	return false
}
