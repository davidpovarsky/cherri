package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// This consumes only the already validated same-compile witness. It does not
// parse the authored Legacy program as V2, recompile it to invent origins, or
// decompile any native payload. The caller must rebuild its full original
// mobile request successfully before publishing the source/preview transaction.
func applyLegacyPreviewSourceArgument(content string, start, end int, expression string) (string, error) {
	if start < 0 || start >= end || end > len(content) || !utf8.ValidString(content) ||
		(start != len(content) && !utf8.RuneStart(content[start])) ||
		(end != len(content) && !utf8.RuneStart(content[end])) {
		return content, fmt.Errorf("native Legacy preview source range is invalid; source preserved")
	}
	replacement, err := legacyPreviewLiteral(expression)
	if err != nil {
		return content, err
	}
	return content[:start] + replacement + content[end:], nil
}

// Native visual fields supply scalar values. Validate just that new value using
// the existing lexer/parser, with exact token boundaries; it supplies no source
// origin. Nonliteral expressions remain read-only. Render the decoded value in
// Legacy's own literal vocabulary, without changing unrelated source bytes.
func legacyPreviewLiteral(expression string) (string, error) {
	invalid := fmt.Errorf("invalid replacement expression for a Legacy scalar preview field; source preserved")
	text := strings.TrimSpace(expression)
	if text == "" || !utf8.ValidString(text) {
		return "", invalid
	}
	parser := syntax.NewParser(source.NewFile("preview-value", "preview-value", 1, text))
	program := parser.ParseProgram()
	if len(parser.Errors()) != 0 || len(program.Statements) != 1 {
		return "", invalid
	}
	statement, okay := program.Statements[0].(*syntax.ExprStmt)
	if !okay || statement.Expr.NodeSpan().Start.ByteOffset != 0 || statement.Expr.NodeSpan().End.ByteOffset != len(text) {
		return "", invalid
	}
	expr := statement.Expr
	sign := ""
	if unary, okay := expr.(*syntax.UnaryExpr); okay {
		if unary.Op != syntax.TokenMinus {
			return "", invalid
		}
		expr, sign = unary.Operand, "-"
	}
	literal, okay := expr.(*syntax.LiteralExpr)
	if !okay || (sign != "" && literal.Type != syntax.TokenNumber) {
		return "", invalid
	}
	switch literal.Type {
	case syntax.TokenTrue:
		return "true", nil
	case syntax.TokenFalse:
		return "false", nil
	case syntax.TokenNumber:
		number := sign + literal.Value
		value, err := strconv.ParseFloat(number, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return "", invalid
		}
		if !strings.ContainsAny(number, "eE_") {
			return number, nil
		}
		// Legacy's real number parser accepts decimal notation, not exponents.
		return strconv.FormatFloat(value, 'f', -1, 64), nil
	case syntax.TokenString, syntax.TokenRawString:
		value := literal.Value
		if strings.ContainsAny(value, "{}") {
			// Double-quoted Legacy strings interpolate braces. A raw literal
			// preserves them, except for values its existing codec cannot encode.
			if strings.HasSuffix(value, "\\") || strings.Contains(value, "\r") {
				return "", invalid
			}
			return "'" + strings.ReplaceAll(value, "'", "\\'") + "'", nil
		}
		var out strings.Builder
		out.WriteByte('"')
		for _, char := range value {
			switch char {
			case '\\':
				out.WriteString(`\\`)
			case '"':
				out.WriteString(`\"`)
			case '\n':
				out.WriteString(`\n`)
			case '\r':
				out.WriteString(`\r`)
			case '\t':
				out.WriteString(`\t`)
			default:
				out.WriteRune(char)
			}
		}
		out.WriteByte('"')
		return out.String(), nil
	}
	return "", invalid
}
