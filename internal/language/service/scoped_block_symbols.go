package service

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// The shared parser retains each authored parameter and annotation. Its body
// span includes the header, so visibility begins after the actual header "in",
// never at the opening brace or inside an annotation. A later loop "in" cannot
// complete a malformed header in an editor's partial source.
func scopedBlockSymbols(file *source.File, block *syntax.ScopedBlock, inTokens []syntax.Token) ([]scopedDeclaration, []identRef) {
	if file == nil || block == nil || block.Body == nil || len(block.Parameters) == 0 {
		return nil, nil
	}
	headerEnd := block.Body.Span.Start.ByteOffset
	for _, parameter := range block.Parameters {
		if parameter == nil || parameter.Name == "" {
			return nil, nil
		}
		if parameter.Span.End.ByteOffset > headerEnd {
			headerEnd = parameter.Span.End.ByteOffset
		}
		if parameter.TypeExpr != nil && parameter.TypeExpr.NodeSpan().End.ByteOffset > headerEnd {
			headerEnd = parameter.TypeExpr.NodeSpan().End.ByteOffset
		}
		if parameter.DefaultExpr != nil && parameter.DefaultExpr.NodeSpan().End.ByteOffset > headerEnd {
			headerEnd = parameter.DefaultExpr.NodeSpan().End.ByteOffset
		}
	}
	bodyStart := block.Body.Span.End.ByteOffset
	if len(block.Body.Statements) > 0 {
		bodyStart = block.Body.Statements[0].NodeSpan().Start.ByteOffset
	}
	visibleAfter := -1
	for _, token := range inTokens {
		if token.Span.Start.ByteOffset < headerEnd {
			continue
		}
		if token.Span.End.ByteOffset <= bodyStart {
			visibleAfter = token.Span.End.ByteOffset
		}
		break
	}
	if visibleAfter < 0 {
		return nil, nil
	}
	scope := file.SpanForOffsets(visibleAfter, block.Body.Span.End.ByteOffset)
	declarations := make([]scopedDeclaration, 0, len(block.Parameters))
	references := make([]identRef, 0, len(block.Parameters))
	for _, parameter := range block.Parameters {
		declarations = append(declarations, scopedDeclaration{
			name: parameter.Name, declSpan: parameter.Span,
			ownerSpan: block.Body.Span, parameter: true,
			scopeSpan: scope, scopeEndExclusive: true,
		})
		references = append(references, identRef{name: parameter.Name, span: parameter.Span})
	}
	return declarations, references
}

// Display uses the same block signature carried by compiler capabilities.
// Illustrative names do not prescribe authored names or create another catalog.
// Brackets mark an optional body; they are not inserted into authored source.
func scopedBlockDisplaySuffix(action *schema.ActionSchema) string {
	if action == nil || !action.ScopedBlock {
		return ""
	}
	body := "{ <#body#> }"
	if action.BlockSignature != nil && len(action.BlockSignature.Inputs) > 0 {
		parameters := make([]string, len(action.BlockSignature.Inputs))
		for index, input := range action.BlockSignature.Inputs {
			parameters[index] = fmt.Sprintf("input%d: %s", index+1, input.TypeName)
		}
		body = "{ " + strings.Join(parameters, ", ") + " in <#body#> }"
	}
	if action.ScopedBlockOptional {
		return " [" + body + "]"
	}
	return " " + body
}
