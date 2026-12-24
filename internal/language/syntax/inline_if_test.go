package syntax

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
)

func TestInlineIfFormatIsStable(t *testing.T) {
	for _, code := range []string{
		`let r = n > 5 ? "big" : "small"`,
		`let r = a ? b ? 1 : 2 : c ? 3 : 4`,
		`let r = (a ? b : c) ? 1 : 2`,
		`let r = a ?? b ?? "last"`,
		`let r = (a ?? b) ?? "last"`,
		`let r = (a ? b : c) ?? "last"`,
		`let r = a ?? b ? 1 : 2`,
		`let r = a ?? (b ? 1 : 2)`,
		`let r = a && b ?? c`,
		`let r = (a ?? 2) + 5`,
		`let r = !(a ? b : c)`,
		`let r = (a ?? b).name`,
		`let r = [a ? 1 : 2, 3]`,
		`let r = {"k": a ? 1 : 2, "z": b ?? 3}`,
		`show(a ? b : c, title: b ?? "x")`,
	} {
		var parser = NewParser(source.NewFile("test.cherri", "test.cherri", 1, code))
		var program = parser.ParseProgram()
		if len(parser.Errors()) != 0 {
			t.Errorf("%s: %v", code, parser.Errors())
			continue
		}
		if formatted := strings.TrimSpace(Format(program)); formatted != code {
			t.Errorf("%s is formatted as %s", code, formatted)
		}
	}
}

func TestInlineIfNeedsBothValues(t *testing.T) {
	for _, code := range []string{`let r = a ? 1`, `let r = a ? 1 :`, `let r = a ??`, `let r = ? 1 : 2`} {
		var parser = NewParser(source.NewFile("test.cherri", "test.cherri", 1, code))
		parser.ParseProgram()
		if len(parser.Errors()) == 0 {
			t.Errorf("%s is accepted", code)
		}
	}
}
