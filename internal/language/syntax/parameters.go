package syntax

// parseParameterDecl shares the existing function grammar with inline headers.
// Bare block inputs retain their supplied type; annotations and defaults keep
// the same original source nodes used by named function parameters.
func (p *Parser) parseParameterDecl(allowInferred bool) *ParameterDecl {
	var name Token
	if p.curr.Type == TokenIdent || p.curr.Type == TokenTypeKW || p.curr.Type == TokenVar {
		name = p.advance()
	} else {
		var okay bool
		name, okay = p.expect(TokenIdent)
		if !okay {
			return nil
		}
	}
	var parameter = &ParameterDecl{Span: name.Span, Name: name.Text}
	parameter.Optional = p.match(TokenQuestion)
	if !allowInferred || p.curr.Type == TokenColon {
		p.expect(TokenColon)
		parameter.TypeExpr = p.parseTypeAnnotation()
	}
	if p.match(TokenAssign) {
		parameter.DefaultExpr = p.parseExpression(precNone)
	}
	return parameter
}

// A body assignment or call must not be reinterpreted as a parameter default.
func (p *Parser) scopedBlockHeaderAhead() bool {
	if p.curr.Type != TokenIdent && p.curr.Type != TokenTypeKW && p.curr.Type != TokenVar {
		return false
	}
	switch p.peek.Type {
	case TokenIn, TokenColon, TokenQuestion, TokenComma:
		return true
	default:
		return false
	}
}
