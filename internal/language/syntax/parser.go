package syntax

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/electrikmilk/cherri/internal/language/source"
)

// ParseError records a syntax error with source span.
type ParseError struct {
	Span    source.Span
	Message string
	code    string
}

func (e ParseError) String() string {
	return fmt.Sprintf("%s: %s", e.Span, e.Message)
}

// Precedence levels for Pratt expression parsing
const (
	precNone = iota
	precTernary
	precCoalesce
	precOr
	precAnd
	precEquality
	precRelational
	precAdditive
	precMultiplicative
	precUnary
	precPostfix
)

// Parser parses Cherri v2 source tokens into an AST.
type Parser struct {
	file                  *source.File
	lexer                 *Lexer
	curr                  Token
	peek                  Token
	errors                []ParseError
	comments              []source.Trivia
	suppressTrailingBlock bool
	parenthesized         map[Expression]bool
}

func (p *Parser) collectComments(tok Token) {
	for _, tr := range tok.Leading {
		if tr.Kind == source.TriviaLineComment || tr.Kind == source.TriviaBlockComment {
			p.comments = append(p.comments, tr)
		}
	}
}

// NewParser creates a new Parser for a source file.
func NewParser(file *source.File) *Parser {
	l := NewLexer(file)
	p := &Parser{
		file:          file,
		lexer:         l,
		parenthesized: make(map[Expression]bool),
	}
	p.curr = p.lexer.NextToken()
	p.collectComments(p.curr)
	p.peek = p.lexer.NextToken()
	p.collectComments(p.peek)
	return p
}

// Errors returns all accumulated syntax errors.
func (p *Parser) Errors() []ParseError {
	return p.errors
}

func (p *Parser) errorAt(span source.Span, msg string) {
	p.errorCodeAt(span, CodeSyntax, msg)
}

func (p *Parser) errorCodeAt(span source.Span, code, msg string) {
	p.errors = append(p.errors, ParseError{Span: span, Message: msg, code: code})
}

func (p *Parser) advance() Token {
	prev := p.curr
	p.curr = p.peek
	p.peek = p.lexer.NextToken()
	p.collectComments(p.peek)
	return prev
}

func (p *Parser) expect(tt TokenType) (Token, bool) {
	if p.curr.Type == tt {
		return p.advance(), true
	}
	p.errorAt(p.curr.Span, fmt.Sprintf("expected %v, got %v (%q)", tt, p.curr.Type, p.curr.Text))
	return p.curr, false
}

// expectTypeClose consumes a generic type's closing angle bracket. The lexer
// correctly keeps >= together in expressions, but List<T>=value closes a type
// and then assigns. Split only here so whitespace does not change typed bindings
// or parameter defaults, while expression comparisons retain their operator.
func (p *Parser) expectTypeClose() (Token, bool) {
	if p.curr.Type != TokenGreaterEqual {
		return p.expect(TokenGreater)
	}
	closing := p.curr
	closing.Type = TokenGreater
	closing.Text = ">"
	closing.Span.End = p.file.PositionFromByteOffset(closing.Span.Start.ByteOffset + 1)
	p.curr.Type = TokenAssign
	p.curr.Text = "="
	p.curr.Span.Start = closing.Span.End
	p.curr.Leading = nil
	return closing, true
}

func (p *Parser) match(tt TokenType) bool {
	if p.curr.Type == tt {
		p.advance()
		return true
	}
	return false
}

// ParseProgram parses an entire Cherri v2 file.
func (p *Parser) ParseProgram() *Program {
	prog := &Program{
		Span: source.Span{Document: p.file.ID},
	}

	for p.curr.Type != TokenEOF {
		// Skip semicolons
		if p.curr.Type == TokenSemicolon {
			p.advance()
			continue
		}

		prevTok := p.curr
		if p.isDeclarationStart() {
			decl := p.parseDeclaration()
			if decl != nil {
				prog.Declarations = append(prog.Declarations, decl)
			}
		} else {
			stmt := p.parseStatement()
			if stmt != nil {
				prog.Statements = append(prog.Statements, stmt)
			}
		}
		if p.curr.Type == prevTok.Type && p.curr.Text == prevTok.Text && p.curr.Span == prevTok.Span && p.curr.Type != TokenEOF {
			p.errors = append(p.errors, ParseError{
				Span:    p.curr.Span,
				Message: fmt.Sprintf("unexpected token %q", p.curr.Text),
			})
			p.advance()
		}
	}

	prog.Comments = p.comments
	if len(prog.Statements) > 0 {
		prog.Span = prog.Statements[0].NodeSpan().Merge(prog.Statements[len(prog.Statements)-1].NodeSpan())
	}
	return prog
}

func (p *Parser) isDeclarationStart() bool {
	switch p.curr.Type {
	case TokenImport, TokenShortcut, TokenSetup, TokenTypeKW, TokenEnum, TokenAction, TokenFunction, TokenCopy, TokenTrigger:
		return true
	default:
		return false
	}
}

func (p *Parser) parseDeclaration() Declaration {
	switch p.curr.Type {
	case TokenImport:
		d := p.parseImportDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenShortcut:
		d := p.parseShortcutDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenSetup:
		d := p.parseSetupDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenTypeKW:
		d := p.parseTypeDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenEnum:
		d := p.parseEnumDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenAction:
		d := p.parseActionDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenFunction:
		d := p.parseFunctionDecl()
		if d == nil {
			return nil
		}
		return d
	case TokenCopy:
		d := p.parseCopyBlockStmt()
		if d == nil {
			return nil
		}
		return d
	case TokenTrigger:
		d := p.parseTriggerDecl()
		if d == nil {
			return nil
		}
		return d
	default:
		p.errorAt(p.curr.Span, fmt.Sprintf("unexpected declaration keyword: %s", p.curr.Text))
		p.advance()
		return nil
	}
}

func (p *Parser) parseImportDecl() *ImportDecl {
	startTok := p.advance() // import
	var pathTok Token
	if p.curr.Type == TokenString || p.curr.Type == TokenIdent {
		pathTok = p.advance()
	} else {
		p.errorAt(p.curr.Span, "expected string or identifier for import path")
		return nil
	}

	alias := ""
	endSpan := pathTok.Span
	if p.curr.Type == TokenAs {
		p.advance()
		aliasTok, ok := p.expect(TokenIdent)
		if !ok {
			return nil
		}
		alias = aliasTok.Text
		endSpan = aliasTok.Span
	} else {
		base := filepath.Base(pathTok.Text)
		base = strings.TrimSuffix(base, ".cherri")
		alias = base
	}
	p.match(TokenSemicolon)

	return &ImportDecl{
		Span:  startTok.Span.Merge(endSpan),
		Path:  pathTok.Text,
		Alias: alias,
	}
}

func (p *Parser) parseShortcutDecl() *ShortcutDecl {
	startTok := p.advance() // shortcut
	nameTok, ok := p.expect(TokenString)
	if !ok {
		return nil
	}
	if _, ok := p.expect(TokenLBrace); !ok {
		return nil
	}

	decl := &ShortcutDecl{
		Name: nameTok.Text,
	}

	for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
		if p.curr.Type == TokenTrigger {
			trig := p.parseTriggerDecl()
			if trig != nil {
				decl.Triggers = append(decl.Triggers, *trig)
			}
			continue
		}

		// Field in header metadata
		if p.curr.Type == TokenIdent {
			fieldTok := p.advance()
			if _, ok := p.expect(TokenColon); !ok {
				break
			}
			val := p.parseExpression(precNone)
			for p.curr.Type == TokenComma && p.peek.Type != TokenColon {
				p.advance()
				nextElem := p.parseExpression(precNone)
				if nextElem != nil {
					if listExpr, isList := val.(*ListExpr); isList {
						listExpr.Elements = append(listExpr.Elements, nextElem)
					} else {
						val = &ListExpr{
							Span:     val.NodeSpan().Merge(nextElem.NodeSpan()),
							Elements: []Expression{val, nextElem},
						}
					}
				}
			}
			if decl.Metadata == nil {
				decl.Metadata = &RecordExpr{
					Span: fieldTok.Span,
				}
			}
			decl.Metadata.Fields = append(decl.Metadata.Fields, RecordFieldExpr{
				Name:  fieldTok.Text,
				Value: val,
			})
			p.match(TokenComma)
			continue
		}

		p.advance()
	}

	endTok, _ := p.expect(TokenRBrace)
	decl.Span = startTok.Span.Merge(endTok.Span)
	return decl
}

func (p *Parser) parseTriggerDecl() *TriggerDecl {
	startTok := p.advance() // trigger
	familyTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	trig := &TriggerDecl{
		Span:       startTok.Span.Merge(familyTok.Span),
		Family:     familyTok.Text,
		Parameters: make(map[string]any),
	}
	if p.match(TokenLParen) {
		for p.curr.Type != TokenRParen && p.curr.Type != TokenEOF {
			// contains is a contextual trigger argument label, not a comparison here.
			if (p.curr.Type == TokenIdent || p.curr.Type == TokenContains) && p.peek.Type == TokenColon {
				paramNameTok := p.advance()
				p.advance() // colon
				paramName := paramNameTok.Text
				if _, exists := trig.Parameters[paramName]; exists {
					p.errorAt(paramNameTok.Span, "duplicate trigger parameter "+paramName)
				}
				switch paramName {
				case "event":
					if p.match(TokenDot) {
						evTok, _ := p.expect(TokenIdent)
						trig.Event = evTok.Text
						trig.Parameters["event"] = evTok.Text
					} else if p.curr.Type == TokenIdent || p.curr.Type == TokenString {
						evTok := p.advance()
						trig.Event = evTok.Text
						trig.Parameters["event"] = evTok.Text
					} else {
						p.errorAt(p.curr.Span, "expected trigger parameter value for event")
					}
				case "level":
					if p.curr.Type == TokenNumber {
						numTok := p.advance()
						var lvl float64
						fmt.Sscanf(numTok.Text, "%f", &lvl)
						trig.Level = lvl
						trig.HasLevel = true
						trig.Parameters["level"] = lvl
					} else {
						p.errorAt(p.curr.Span, "expected trigger parameter value for level")
					}
				case "locations":
					if p.match(TokenLBracket) {
						for p.curr.Type != TokenRBracket && p.curr.Type != TokenEOF {
							if p.curr.Type == TokenString || p.curr.Type == TokenIdent {
								locTok := p.advance()
								trig.Locations = append(trig.Locations, locTok.Text)
							} else {
								p.errorAt(p.curr.Span, "expected trigger location value")
							}
							if !p.match(TokenComma) {
								break
							}
						}
						p.expect(TokenRBracket)
						trig.Parameters["locations"] = trig.Locations
					} else {
						p.errorAt(p.curr.Span, "expected trigger parameter value for locations")
					}
				default:
					val := p.parseExpression(precNone)
					trig.Parameters[paramName] = val
				}
			} else if p.match(TokenDot) {
				evTok, _ := p.expect(TokenIdent)
				if _, exists := trig.Parameters["event"]; exists {
					p.errorAt(evTok.Span, "duplicate trigger parameter event")
				}
				trig.Event = evTok.Text
				trig.Parameters["event"] = evTok.Text
			} else if p.curr.Type == TokenNumber {
				numTok := p.advance()
				if _, exists := trig.Parameters["level"]; exists {
					p.errorAt(numTok.Span, "duplicate trigger parameter level")
				}
				var lvl float64
				fmt.Sscanf(numTok.Text, "%f", &lvl)
				trig.Level = lvl
				trig.HasLevel = true
				trig.Parameters["level"] = lvl
			} else if p.curr.Type == TokenLBracket {
				p.advance()
				for p.curr.Type != TokenRBracket && p.curr.Type != TokenEOF {
					if p.curr.Type == TokenString || p.curr.Type == TokenIdent {
						locTok := p.advance()
						trig.Locations = append(trig.Locations, locTok.Text)
					} else {
						p.errorAt(p.curr.Span, "expected trigger location value")
					}
					if !p.match(TokenComma) {
						break
					}
				}
				p.expect(TokenRBracket)
				trig.Parameters["locations"] = trig.Locations
			} else if p.curr.Type == TokenIdent || p.curr.Type == TokenString {
				tok := p.advance()
				if trig.Family == "screenshot" {
					trig.Locations = append(trig.Locations, tok.Text)
					trig.Parameters["locations"] = trig.Locations
				} else {
					if _, exists := trig.Parameters["event"]; exists {
						p.errorAt(tok.Span, "duplicate trigger parameter event")
					}
					trig.Event = tok.Text
					trig.Parameters["event"] = tok.Text
				}
			} else {
				p.errorAt(p.curr.Span, "unexpected trigger argument")
				p.advance()
			}

			if !p.match(TokenComma) {
				break
			}
		}
		endTok, _ := p.expect(TokenRParen)
		trig.Span = startTok.Span.Merge(endTok.Span)
	}
	return trig
}

func (p *Parser) parseSetupDecl() *SetupDecl {
	startTok := p.advance() // setup
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	var typeAnno TypeAnnotation
	if p.match(TokenColon) {
		typeAnno = p.parseTypeAnnotation()
	}
	if _, ok := p.expect(TokenLBrace); !ok {
		return nil
	}

	prompt := ""
	defVal := ""
	for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
		if p.curr.Type == TokenIdent {
			field := p.advance().Text
			p.expect(TokenColon)
			valTok, _ := p.expect(TokenString)
			if field == "prompt" {
				prompt = valTok.Text
			} else if field == "default" {
				defVal = valTok.Text
			}
		} else {
			p.advance()
		}
	}
	endTok, _ := p.expect(TokenRBrace)

	return &SetupDecl{
		Span:         startTok.Span.Merge(endTok.Span),
		Name:         nameTok.Text,
		TypeExpr:     typeAnno,
		Prompt:       prompt,
		DefaultValue: defVal,
	}
}

func (p *Parser) parseTypeDecl() *TypeDecl {
	startTok := p.advance() // type
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	p.expect(TokenAssign)
	typeAnno := p.parseTypeAnnotation()
	p.match(TokenSemicolon)

	return &TypeDecl{
		Span:     startTok.Span.Merge(nameTok.Span),
		Name:     nameTok.Text,
		TypeExpr: typeAnno,
	}
}

func (p *Parser) parseEnumDecl() *EnumDecl {
	startTok := p.advance() // enum
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	p.expect(TokenLBrace)

	var members []EnumMember
	for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
		var name string
		var span source.Span
		if p.curr.Type == TokenString {
			sTok := p.advance()
			name = sTok.Text
			span = sTok.Span
		} else {
			mTok, ok := p.expect(TokenIdent)
			if !ok {
				break
			}
			name = mTok.Text
			span = mTok.Span
		}
		wire := name
		if p.match(TokenAssign) {
			wireTok, _ := p.expect(TokenString)
			wire = wireTok.Text
		}
		members = append(members, EnumMember{
			Span:      span,
			Name:      name,
			WireValue: wire,
		})
		if !p.match(TokenComma) {
			break
		}
	}
	endTok, _ := p.expect(TokenRBrace)

	return &EnumDecl{
		Span:    startTok.Span.Merge(endTok.Span),
		Name:    nameTok.Text,
		Members: members,
	}
}

func (p *Parser) parseFunctionDecl() *FunctionDecl {
	startTok := p.advance() // function
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	p.expect(TokenLParen)

	var params []ParameterDecl
	for p.curr.Type != TokenRParen && p.curr.Type != TokenEOF {
		var parameter = p.parseParameterDecl(false)
		if parameter == nil {
			break
		}
		params = append(params, *parameter)
		if !p.match(TokenComma) {
			break
		}
	}
	p.expect(TokenRParen)

	var retType TypeAnnotation
	if p.match(TokenArrow) || p.match(TokenColon) {
		retType = p.parseTypeAnnotation()
	}

	body := p.parseBlockStmt()
	return &FunctionDecl{
		Span:       startTok.Span.Merge(body.Span),
		Name:       nameTok.Text,
		Parameters: params,
		ReturnType: retType,
		Body:       body,
	}
}

func (p *Parser) parseActionDecl() *ActionDecl {
	startTok := p.advance() // action
	if p.curr.Type == TokenIdent && p.curr.Text == "mac" {
		p.advance()
	}
	var appleIdent string
	if p.curr.Type == TokenString {
		idTok := p.advance()
		appleIdent = strings.Trim(idTok.Text, `"'`)
		parts := strings.Split(appleIdent, ".")
		if len(parts) < 3 || (len(parts) == 3 && appleIdent == strings.ToLower(appleIdent)) {
			if !strings.HasPrefix(appleIdent, "is.workflow.actions.") {
				appleIdent = "is.workflow.actions." + appleIdent
			}
		}
	}
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	if appleIdent == "" {
		appleIdent = "is.workflow.actions." + strings.ToLower(nameTok.Text)
	}
	p.expect(TokenLParen)

	var params []ParameterDecl
	bindings := make(map[string]ActionBinding)
	explicitBindings := make(map[string]bool)

	for p.curr.Type != TokenRParen && p.curr.Type != TokenEOF {
		var firstTok Token
		if p.curr.Type == TokenIdent || p.curr.Type == TokenTypeKW || p.curr.Type == TokenVar {
			firstTok = p.advance()
		} else {
			tok, ok := p.expect(TokenIdent)
			if !ok {
				break
			}
			firstTok = tok
		}
		var paramName string
		var paramType TypeAnnotation
		var wireKey string
		var opt bool
		var defExpr Expression

		if p.curr.Type == TokenIdent || p.curr.Type == TokenTypeKW || (p.curr.Type == TokenQuestion && (p.peek.Type == TokenIdent || p.peek.Type == TokenTypeKW)) {
			// Legacy syntax: typeName [?]paramName: 'WireKey'
			typeName := firstTok.Text
			opt = p.match(TokenQuestion)
			var pTok Token
			if p.curr.Type == TokenTypeKW || p.curr.Type == TokenIdent || p.curr.Type == TokenVar {
				pTok = p.advance()
			} else {
				pTok, _ = p.expect(TokenIdent)
			}
			paramName = pTok.Text
			r := []rune(typeName)
			r[0] = unicode.ToUpper(r[0])
			paramType = &NamedTypeAnnotation{
				Span: firstTok.Span,
				Name: string(r),
			}
			if p.match(TokenColon) {
				if p.curr.Type == TokenString {
					wTok := p.advance()
					wireKey = strings.Trim(wTok.Text, `"'`)
				} else {
					paramType = p.parseTypeAnnotation()
				}
			}
		} else {
			// Standard v2: paramName: Type
			paramName = firstTok.Text
			opt = p.match(TokenQuestion)
			p.expect(TokenColon)
			paramType = p.parseTypeAnnotation()
			if p.curr.Type == TokenColon {
				p.advance()
				if p.curr.Type == TokenString {
					wTok := p.advance()
					wireKey = strings.Trim(wTok.Text, `"'`)
				}
			}
		}

		if p.match(TokenAssign) {
			defExpr = p.parseExpression(precNone)
		}

		params = append(params, ParameterDecl{
			Span:        firstTok.Span,
			Name:        paramName,
			Optional:    opt,
			TypeExpr:    paramType,
			DefaultExpr: defExpr,
		})
		if wireKey != "" {
			bindings[paramName] = ActionBinding{WireKey: wireKey}
		}
		if !p.match(TokenComma) {
			break
		}
	}
	endSpan := p.curr.Span
	p.expect(TokenRParen)

	var retType TypeAnnotation
	if p.match(TokenArrow) || p.match(TokenColon) {
		retType = p.parseTypeAnnotation()
	}

	var fixed map[string]string
	var fixedSpans map[string]source.Span
	primary := ""
	if p.curr.Type == TokenLBrace {
		p.advance()
		for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
			if p.curr.Type == TokenString {
				key := p.advance()
				p.expect(TokenColon)
				if p.curr.Type != TokenString {
					p.errorAt(p.curr.Span, "use a text literal for a fixed field or use native.action for typed parameters")
					if p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
						p.advance()
					}
					p.match(TokenComma)
					continue
				}
				value := p.advance()
				if fixed == nil {
					fixed = make(map[string]string)
					fixedSpans = make(map[string]source.Span)
				}
				if _, exists := fixed[key.Text]; exists {
					p.errorAt(key.Span, fmt.Sprintf("duplicate fixed field %q; keep one value", key.Text))
				}
				fixed[key.Text] = value.Text
				fixedSpans[key.Text] = key.Span
			} else if p.curr.Type == TokenIdent {
				fieldToken := p.advance()
				field := fieldToken.Text
				p.expect(TokenColon)
				if field == "identifier" {
					idTok, _ := p.expect(TokenString)
					appleIdent = idTok.Text
				} else if field == "primary" {
					primTok, _ := p.expect(TokenString)
					primary = primTok.Text
				} else if field == "bindings" {
					p.expect(TokenLBrace)
					for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
						var paramNameTok Token
						if p.curr.Type == TokenIdent || p.curr.Type == TokenTypeKW || p.curr.Type == TokenVar {
							paramNameTok = p.advance()
						} else {
							tok, ok := p.expect(TokenIdent)
							if !ok {
								break
							}
							paramNameTok = tok
						}
						p.expect(TokenColon)
						p.expect(TokenLBrace)
						var b ActionBinding
						seenFields := make(map[string]bool)
						for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
							fieldToken := p.advance()
							bField := fieldToken.Text
							if seenFields[bField] {
								p.errorAt(fieldToken.Span, fmt.Sprintf("duplicate action binding field %q", bField))
							}
							seenFields[bField] = true
							p.expect(TokenColon)
							bVal, _ := p.expect(TokenString)
							if bField == "key" {
								b.WireKey = bVal.Text
							} else if bField == "codec" {
								b.Codec = bVal.Text
							} else {
								p.errorAt(fieldToken.Span, "unknown action binding field; use key or codec")
							}
							p.match(TokenComma)
						}
						p.expect(TokenRBrace)
						if explicitBindings[paramNameTok.Text] {
							p.errorAt(paramNameTok.Span, fmt.Sprintf("duplicate action binding %q", paramNameTok.Text))
						}
						explicitBindings[paramNameTok.Text] = true
						bindings[paramNameTok.Text] = b
						p.match(TokenComma)
					}
					p.expect(TokenRBrace)
				} else {
					p.errorAt(fieldToken.Span, "unknown action field; use identifier, primary, bindings or a quoted fixed key")
					p.advance()
				}
			} else {
				p.errorAt(p.curr.Span, "expected an action field or a quoted fixed key")
				p.advance()
			}
			p.match(TokenComma)
		}
		endTok, _ := p.expect(TokenRBrace)
		endSpan = endTok.Span
	}

	return &ActionDecl{
		Span:            startTok.Span.Merge(endSpan),
		Name:            nameTok.Text,
		Parameters:      params,
		ReturnType:      retType,
		AppleIdentifier: appleIdent,
		PrimaryParam:    primary,
		FixedText:       fixed,
		FixedKeySpans:   fixedSpans,
		Bindings:        bindings,
	}
}

// --- Type Annotation Parsing ---

func (p *Parser) parseTypeAnnotation() TypeAnnotation {
	primary := p.parsePrimaryTypeAnnotation()
	if p.match(TokenPipe) {
		members := []TypeAnnotation{primary}
		for {
			members = append(members, p.parsePrimaryTypeAnnotation())
			if !p.match(TokenPipe) {
				break
			}
		}
		return &UnionTypeAnnotation{
			Span:    members[0].NodeSpan().Merge(members[len(members)-1].NodeSpan()),
			Members: members,
		}
	}
	return primary
}

func (p *Parser) parsePrimaryTypeAnnotation() TypeAnnotation {
	if p.curr.Type == TokenLBrace {
		// Record type: { a: Text, b?: Number }
		startTok := p.advance()
		var fields []RecordTypeField
		for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
			fTok, _ := p.expect(TokenIdent)
			opt := p.match(TokenQuestion)
			p.expect(TokenColon)
			tAnno := p.parseTypeAnnotation()
			fields = append(fields, RecordTypeField{
				Name:     fTok.Text,
				Optional: opt,
				TypeExpr: tAnno,
			})
			if !p.match(TokenComma) {
				break
			}
		}
		endTok, _ := p.expect(TokenRBrace)
		var record TypeAnnotation = &RecordTypeAnnotation{
			Span:   startTok.Span.Merge(endTok.Span),
			Fields: fields,
		}
		if p.curr.Type == TokenQuestion {
			question := p.advance()
			record = &OptionalTypeAnnotation{Span: record.NodeSpan().Merge(question.Span), Inner: record}
		}
		return record
	}

	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return &NamedTypeAnnotation{Span: p.curr.Span, Name: "Unknown"}
	}

	var base TypeAnnotation
	if p.match(TokenLess) {
		// Generic type: List<T> or Map<K, V>
		var typeArgs []TypeAnnotation
		for p.curr.Type != TokenGreater && p.curr.Type != TokenGreaterEqual && p.curr.Type != TokenEOF {
			typeArgs = append(typeArgs, p.parseTypeAnnotation())
			if !p.match(TokenComma) {
				break
			}
		}
		endTok, _ := p.expectTypeClose()
		base = &GenericTypeAnnotation{
			Span:     nameTok.Span.Merge(endTok.Span),
			Name:     nameTok.Text,
			TypeArgs: typeArgs,
		}
	} else if p.match(TokenDot) {
		memberTok, _ := p.expect(TokenIdent)
		base = &NamedTypeAnnotation{
			Span:      nameTok.Span.Merge(memberTok.Span),
			Namespace: nameTok.Text,
			Name:      memberTok.Text,
		}
	} else {
		base = &NamedTypeAnnotation{
			Span: nameTok.Span,
			Name: nameTok.Text,
		}
	}

	if p.match(TokenQuestion) {
		base = &OptionalTypeAnnotation{
			Span:  base.NodeSpan(),
			Inner: base,
		}
	}
	return base
}

func (p *Parser) parseStatement() Statement {
	switch p.curr.Type {
	case TokenLet, TokenVar:
		if p.curr.Type == TokenVar && (p.peek.Type == TokenAssign || p.peek.Type == TokenPlusAssign || p.peek.Type == TokenMinusAssign || p.peek.Type == TokenStarAssign || p.peek.Type == TokenSlashAssign) {
			return p.parseAssignStmt()
		}
		b := p.parseBindingStmt()
		if b == nil {
			return nil
		}
		return b
	case TokenReturn:
		r := p.parseReturnStmt()
		if r == nil {
			return nil
		}
		return r
	case TokenYield:
		y := p.parseYieldStmt()
		if y == nil {
			return nil
		}
		return y
	case TokenIf:
		i := p.parseIfStmt()
		if i == nil {
			return nil
		}
		return i
	case TokenFor:
		f := p.parseForStmt()
		if f == nil {
			return nil
		}
		return f
	case TokenRepeat:
		rep := p.parseRepeatStmt()
		if rep == nil {
			return nil
		}
		return rep
	case TokenMenu:
		m := p.parseMenuStmt()
		if m == nil {
			return nil
		}
		return m
	case TokenCopy:
		c := p.parseCopyBlockStmt()
		if c == nil {
			return nil
		}
		return c
	case TokenPaste:
		pst := p.parsePasteStmt()
		if pst == nil {
			return nil
		}
		return pst
	case TokenWhile, TokenBreak, TokenContinue:
		kwTok := p.advance()
		p.errorAt(kwTok.Span, fmt.Sprintf("unsupported keyword '%s': while, break, and continue are reserved unsupported future keywords in Cherri v2.0", kwTok.Text))
		for p.curr.Type != TokenSemicolon && p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && !p.currHasLeadingNewline() {
			p.advance()
		}
		p.match(TokenSemicolon)
		return nil
	case TokenConst:
		kwTok := p.advance()
		p.errorCodeAt(kwTok.Span, CodeLegacySyntax, "Error [E_LEGACY_SYNTAX]: 'const' declaration is legacy Cherri syntax. Please migrate to Cherri v2.0 using 'cherri-migrate' or update to 'let'.")
		for p.curr.Type != TokenSemicolon && p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && !p.currHasLeadingNewline() {
			p.advance()
		}
		p.match(TokenSemicolon)
		return nil
	case TokenAtIdent:
		nameTok := p.advance()
		p.errorCodeAt(nameTok.Span, CodeLegacySyntax, fmt.Sprintf("Error [E_LEGACY_SYNTAX]: '%s' variable syntax is legacy Cherri syntax. Please migrate to Cherri v2.0 using 'cherri-migrate' or update to 'var' / 'let'.", nameTok.Text))
		for p.curr.Type != TokenSemicolon && p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && !p.currHasLeadingNewline() {
			p.advance()
		}
		p.match(TokenSemicolon)
		return nil
	case TokenDirective:
		dirTok := p.advance()
		p.errorCodeAt(dirTok.Span, CodeLegacySyntax, fmt.Sprintf("Error [E_LEGACY_SYNTAX]: '%s' preprocessor directive is legacy Cherri syntax. Please migrate to Cherri v2.0 using 'cherri-migrate'.", dirTok.Text))
		for p.curr.Type != TokenSemicolon && p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && !p.currHasLeadingNewline() {
			p.advance()
		}
		p.match(TokenSemicolon)
		return nil
	case TokenLBrace:
		blk := p.parseBlockStmt()
		if blk == nil {
			return nil
		}
		return blk
	case TokenIdent:
		if p.peek.Type == TokenAssign || p.peek.Type == TokenPlusAssign ||
			p.peek.Type == TokenMinusAssign || p.peek.Type == TokenStarAssign || p.peek.Type == TokenSlashAssign {
			a := p.parseAssignStmt()
			if a == nil {
				return nil
			}
			return a
		}
		e := p.parseExprStmt()
		if e == nil {
			return nil
		}
		return e
	default:
		e := p.parseExprStmt()
		if e == nil {
			return nil
		}
		return e
	}
}

func (p *Parser) parseCopyBlockStmt() *CopyBlockStmt {
	startTok := p.advance() // copy
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	body := p.parseBlockStmt()
	return &CopyBlockStmt{
		Span: startTok.Span.Merge(body.Span),
		Name: nameTok.Text,
		Body: body,
	}
}

func (p *Parser) parsePasteStmt() *PasteStmt {
	startTok := p.advance() // paste
	nameTok, ok := p.expect(TokenIdent)
	if !ok {
		return nil
	}
	p.match(TokenSemicolon)
	return &PasteStmt{
		Span: startTok.Span.Merge(nameTok.Span),
		Name: nameTok.Text,
	}
}

func (p *Parser) parseBindingStmt() *BindingStmt {
	startTok := p.advance() // let or var
	isVar := startTok.Type == TokenVar
	var nameTok Token
	if p.curr.Type == TokenIdent || (p.curr.Type >= TokenLet && p.curr.Type <= TokenContinue) {
		nameTok = p.advance()
	} else {
		var ok bool
		nameTok, ok = p.expect(TokenIdent)
		if !ok {
			return nil
		}
	}

	var typeAnno TypeAnnotation
	if p.match(TokenColon) {
		typeAnno = p.parseTypeAnnotation()
	}

	var val Expression
	if p.match(TokenAssign) {
		val = p.parseExpression(precNone)
	}

	p.match(TokenSemicolon)
	span := startTok.Span.Merge(nameTok.Span)
	if val != nil {
		span = startTok.Span.Merge(val.NodeSpan())
	}

	return &BindingStmt{
		Span:     span,
		Mutable:  isVar,
		Name:     nameTok.Text,
		TypeExpr: typeAnno,
		Value:    val,
	}
}

func (p *Parser) parseAssignStmt() *AssignStmt {
	nameTok := p.advance()
	opTok := p.advance() // =, +=, -=, *=, /=
	val := p.parseExpression(precNone)
	p.match(TokenSemicolon)

	span := nameTok.Span
	if val != nil {
		span = span.Merge(val.NodeSpan())
	}

	return &AssignStmt{
		Span:  span,
		Name:  nameTok.Text,
		Op:    opTok.Type,
		Value: val,
	}
}

func (p *Parser) parseReturnStmt() *ReturnStmt {
	startTok := p.advance() // return
	var val Expression
	if p.curr.Type != TokenSemicolon && p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && !p.currHasLeadingNewline() {
		val = p.parseExpression(precNone)
	}
	p.match(TokenSemicolon)
	span := startTok.Span
	if val != nil {
		span = startTok.Span.Merge(val.NodeSpan())
	}
	return &ReturnStmt{
		Span:  span,
		Value: val,
	}
}

func (p *Parser) parseYieldStmt() *YieldStmt {
	startTok := p.advance() // yield
	val := p.parseExpression(precNone)
	p.match(TokenSemicolon)
	return &YieldStmt{
		Span:  startTok.Span.Merge(val.NodeSpan()),
		Value: val,
	}
}

func (p *Parser) parseBlockStmt() *BlockStmt {
	startTok, _ := p.expect(TokenLBrace)
	return p.parseBlockContents(startTok)
}

func (p *Parser) parseBlockContents(startTok Token) *BlockStmt {
	var stmts []Statement
	for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
		if p.curr.Type == TokenSemicolon {
			p.advance()
			continue
		}
		prevTok := p.curr
		stmt := p.parseStatement()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
		if p.curr.Type == prevTok.Type && p.curr.Text == prevTok.Text && p.curr.Span == prevTok.Span && p.curr.Type != TokenEOF {
			p.errors = append(p.errors, ParseError{
				Span:    p.curr.Span,
				Message: fmt.Sprintf("unexpected token %q", p.curr.Text),
			})
			p.advance()
		}
	}
	endTok, _ := p.expect(TokenRBrace)
	return &BlockStmt{
		Span:       startTok.Span.Merge(endTok.Span),
		Statements: stmts,
	}
}

func (p *Parser) parseIfStmt() *IfStmt {
	startTok := p.advance() // if
	modern, legacy := false, false
	if p.curr.Type == TokenIdent && p.peek.Type == TokenColon &&
		(p.curr.Text == "modern" || p.curr.Text == "legacy") {
		modern, legacy = p.curr.Text == "modern", p.curr.Text == "legacy"
		p.advance() // explicit native comparison mode
		p.advance() // :
	}
	cond := p.parseControlExpression()
	thenBlock := p.parseBlockStmt()

	var elseBlock Statement
	if p.match(TokenElse) {
		if p.curr.Type == TokenIf {
			elseBlock = p.parseIfStmt()
		} else {
			elseBlock = p.parseBlockStmt()
		}
	}

	span := startTok.Span.Merge(thenBlock.Span)
	if elseBlock != nil {
		span = startTok.Span.Merge(elseBlock.NodeSpan())
	}

	return &IfStmt{
		Span:      span,
		Modern:    modern,
		Legacy:    legacy,
		Condition: cond,
		ThenBlock: thenBlock,
		ElseBlock: elseBlock,
	}
}

func (p *Parser) parseForStmt() *ForStmt {
	startTok := p.advance() // for
	indexVar := ""
	itemVar := ""

	expectVar := func() string {
		if p.curr.Type == TokenIdent || p.curr.Type == TokenNull {
			return p.advance().Text
		}
		tok, _ := p.expect(TokenIdent)
		return tok.Text
	}

	if p.match(TokenLParen) {
		// (index, item)
		indexVar = expectVar()
		p.expect(TokenComma)
		itemVar = expectVar()
		p.expect(TokenRParen)
	} else {
		itemVar = expectVar()
	}

	p.expect(TokenIn)
	iter := p.parseControlExpression()
	body := p.parseBlockStmt()

	return &ForStmt{
		Span:      startTok.Span.Merge(body.Span),
		IndexVar:  indexVar,
		ItemVar:   itemVar,
		Iterable:  iter,
		BodyBlock: body,
	}
}

func (p *Parser) parseRepeatStmt() *RepeatStmt {
	startTok := p.advance() // repeat
	var count Expression
	idxVar := ""
	var legacyIndex bool
	if p.curr.Type == TokenIdent && p.peek.Type == TokenFor {
		legacyIndex = true
		idxTok := p.advance()
		idxVar = idxTok.Text
		p.advance() // consume "for"
		if p.match(TokenNone) {
			count = nil
		} else {
			count = p.parseControlExpression()
		}
	} else {
		if p.match(TokenNone) {
			count = nil
		} else {
			count = p.parseControlExpression()
		}
		if p.match(TokenAs) {
			idxTok, _ := p.expect(TokenIdent)
			idxVar = idxTok.Text
		}
	}
	body := p.parseBlockStmt()

	return &RepeatStmt{
		Span:        startTok.Span.Merge(body.Span),
		Count:       count,
		IndexVar:    idxVar,
		LegacyIndex: legacyIndex,
		BodyBlock:   body,
	}
}

func (p *Parser) parseMenuStmt() *MenuStmt {
	startTok := p.advance() // menu
	var prompt Expression
	hasEmptyPrompt := false
	legacyCancel := false

	assignPrompt := func(val Expression) {
		if val == nil {
			prompt = nil
			return
		}
		if lit, ok := val.(*LiteralExpr); ok && lit.Type == TokenNone {
			prompt = val
			return
		}
		prompt = val
		if lit, ok := val.(*LiteralExpr); ok && lit.Type == TokenString && lit.Value == "" {
			hasEmptyPrompt = true
		}
	}

	if p.match(TokenLParen) {
		for p.curr.Type != TokenRParen && p.curr.Type != TokenEOF {
			if p.curr.Type == TokenIdent && p.peek.Type == TokenColon {
				lbl := p.advance().Text
				p.advance() // :
				val := p.parseExpression(precNone)
				switch lbl {
				case "prompt":
					assignPrompt(val)
				case "legacyCancel":
					if lit, ok := val.(*LiteralExpr); ok && lit.Type == TokenTrue {
						legacyCancel = true
					}
				}
			} else {
				assignPrompt(p.parseExpression(precNone))
			}
			if !p.match(TokenComma) {
				break
			}
		}
		p.expect(TokenRParen)
	} else if p.curr.Type == TokenString {
		promptTok := p.advance()
		assignPrompt(&LiteralExpr{
			Span:  promptTok.Span,
			Type:  promptTok.Type,
			Value: promptTok.Text,
		})
	} else if p.curr.Type == TokenFStringStart {
		assignPrompt(p.parseFString())
	} else if p.curr.Type == TokenNone {
		promptTok := p.advance()
		assignPrompt(&LiteralExpr{
			Span:  promptTok.Span,
			Type:  promptTok.Type,
			Value: "",
		})
	}
	p.expect(TokenLBrace)

	var cases []MenuCase
	parseCaseBody := func() *BlockStmt {
		if p.curr.Type == TokenLBrace {
			return p.parseBlockStmt()
		}
		startSpan := p.curr.Span
		var stmts []Statement
		for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF && p.curr.Type != TokenCase && !(p.curr.Type == TokenIdent && p.curr.Text == "item") {
			if p.curr.Type == TokenSemicolon {
				p.advance()
				continue
			}
			s := p.parseStatement()
			if s != nil {
				stmts = append(stmts, s)
			}
		}
		endSpan := startSpan
		if len(stmts) > 0 {
			endSpan = stmts[len(stmts)-1].NodeSpan()
		}
		return &BlockStmt{
			Span:       startSpan.Merge(endSpan),
			Statements: stmts,
		}
	}

	parseCaseEntry := func() MenuCase {
		label := ""
		var valExpr Expression
		var customTitle string
		hasTitle := false
		plain := false
		labelSpan := p.curr.Span
		switch p.curr.Type {
		case TokenString:
			tok, _ := p.expect(TokenString)
			label = tok.Text
			labelSpan = tok.Span
		case TokenNone:
			tok := p.advance()
			label = ""
			labelSpan = tok.Span
		case TokenNull:
			// Preserve JSON null for semantic validation instead of turning it
			// into the empty-label spelling reserved for none.
			tok := p.advance()
			valExpr = &LiteralExpr{Span: tok.Span, Type: tok.Type, Value: tok.Text}
			labelSpan = tok.Span
		case TokenFStringStart:
			valExpr = p.parseFString()
			if valExpr != nil {
				labelSpan = valExpr.NodeSpan()
			}
		case TokenIdent, TokenNumber:
			if p.curr.Type == TokenIdent && (p.peek.Type == TokenDot || p.peek.Type == TokenLBracket || p.peek.Type == TokenLParen) {
				valExpr = p.parseControlExpression()
				if valExpr != nil {
					labelSpan = valExpr.NodeSpan()
				}
			} else {
				tok := p.advance()
				label = tok.Text
				labelSpan = tok.Span
			}
		default:
			valExpr = p.parseControlExpression()
			if valExpr != nil {
				labelSpan = valExpr.NodeSpan()
			}
		}
		for p.curr.Type == TokenIdent {
			if p.curr.Text == "plain" && (p.peek.Type == TokenColon || p.peek.Type == TokenLBrace || (p.peek.Type == TokenIdent && p.peek.Text == "title")) {
				p.advance()
				plain = true
			} else if p.curr.Text == "title" && p.peek.Type == TokenString {
				p.advance()
				tTok, _ := p.expect(TokenString)
				customTitle = tTok.Text
				hasTitle = true
				if label == "" {
					label = customTitle
				}
			} else {
				break
			}
		}
		p.match(TokenColon)
		body := parseCaseBody()
		return MenuCase{
			Span:      labelSpan.Merge(body.Span),
			Label:     label,
			Value:     valExpr,
			Title:     customTitle,
			HasTitle:  hasTitle,
			Plain:     plain,
			BodyBlock: body,
		}
	}

	for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
		if p.match(TokenCase) {
			cases = append(cases, parseCaseEntry())
		} else if p.curr.Type == TokenIdent && p.curr.Text == "item" {
			p.advance() // item
			cases = append(cases, parseCaseEntry())
		} else {
			p.advance()
		}
	}
	endTok, _ := p.expect(TokenRBrace)

	return &MenuStmt{
		Span:           startTok.Span.Merge(endTok.Span),
		Prompt:         prompt,
		HasEmptyPrompt: hasEmptyPrompt,
		LegacyCancel:   legacyCancel,
		Cases:          cases,
	}
}

func (p *Parser) parseExprStmt() *ExprStmt {
	expr := p.parseExpression(precNone)
	p.match(TokenSemicolon)
	if expr == nil {
		return nil
	}
	return &ExprStmt{
		Span: expr.NodeSpan(),
		Expr: expr,
	}
}

// --- Pratt Expression Parsing ---

// A brace following an unparenthesized control operand belongs to that control
// statement. Parenthesize a block call used as the operand to disambiguate it.
func (p *Parser) parseControlExpression() Expression {
	previous := p.suppressTrailingBlock
	p.suppressTrailingBlock = true
	expr := p.parseExpression(precNone)
	p.suppressTrailingBlock = previous
	return expr
}

func (p *Parser) parseExpression(minPrec int) Expression {
	left := p.parsePrefix()
	if left == nil {
		return nil
	}

	for minPrec < infixPrecedence(p.curr.Type) {
		left = p.parseInfix(left)
	}

	return left
}

func (p *Parser) parsePrefix() Expression {
	tok := p.curr

	switch tok.Type {
	case TokenString, TokenRawString, TokenNumber, TokenTrue, TokenFalse, TokenNone, TokenNull:
		p.advance()
		return &LiteralExpr{
			Span:  tok.Span,
			Type:  tok.Type,
			Value: tok.Text,
		}

	case TokenIdent, TokenVar, TokenTypeKW:
		p.advance()
		return &IdentExpr{
			Span: tok.Span,
			Name: tok.Text,
		}

	case TokenAtIdent:
		p.advance()
		p.errorCodeAt(tok.Span, CodeLegacySyntax, fmt.Sprintf("Error [E_LEGACY_SYNTAX]: '%s' variable syntax is legacy Cherri syntax. Please migrate to Cherri v2.0 using 'cherri-migrate' or update to variable reference.", tok.Text))
		return &IdentExpr{
			Span: tok.Span,
			Name: tok.Text,
		}

	case TokenDot:
		// Leading dot: .member (enum shorthand)
		p.advance()
		memTok, _ := p.expect(TokenIdent)
		return &EnumMemberExpr{
			Span:   tok.Span.Merge(memTok.Span),
			Member: memTok.Text,
		}

	case TokenFStringStart:
		return p.parseFString()

	case TokenBang, TokenMinus, TokenPlus:
		p.advance()
		operand := p.parseExpression(precUnary)
		if operand == nil {
			return nil
		}
		return &UnaryExpr{
			Span:    tok.Span.Merge(operand.NodeSpan()),
			Op:      tok.Type,
			Operand: operand,
		}

	case TokenLParen:
		p.advance()
		previous := p.suppressTrailingBlock
		p.suppressTrailingBlock = false
		expr := p.parseExpression(precNone)
		p.suppressTrailingBlock = previous
		p.expect(TokenRParen)
		if expr != nil {
			p.parenthesized[expr] = true
		}
		return expr

	case TokenLBracket:
		// List literal [a, b, c]
		startTok := p.advance()
		var elements []Expression
		for p.curr.Type != TokenRBracket && p.curr.Type != TokenEOF {
			elem := p.parseExpression(precNone)
			if elem != nil {
				elements = append(elements, elem)
			}
			if !p.match(TokenComma) {
				break
			}
		}
		endTok, _ := p.expect(TokenRBracket)
		return &ListExpr{
			Span:     startTok.Span.Merge(endTok.Span),
			Elements: elements,
		}

	case TokenLBrace:
		// Map literal {"k": v}
		startTok := p.advance()
		var entries []MapEntry
		for p.curr.Type != TokenRBrace && p.curr.Type != TokenEOF {
			key := p.parseExpression(precNone)
			p.expect(TokenColon)
			val := p.parseExpression(precNone)
			entries = append(entries, MapEntry{Key: key, Value: val})
			if !p.match(TokenComma) {
				break
			}
		}
		endTok, _ := p.expect(TokenRBrace)
		return &MapExpr{
			Span:    startTok.Span.Merge(endTok.Span),
			Entries: entries,
		}

	case TokenIf:
		return p.parseIfStmt()

	case TokenRepeat:
		return p.parseRepeatStmt()

	case TokenFor:
		return p.parseForStmt()

	case TokenMenu:
		return p.parseMenuStmt()

	default:
		p.errorAt(tok.Span, fmt.Sprintf("unexpected token in expression: %s", tok.Text))
		p.advance()
		return nil
	}
}

func (p *Parser) parseFString() *FStringExpr {
	startTok := p.advance() // consume f"
	var parts []FStringPart

	for p.curr.Type != TokenEOF {
		if p.curr.Type == TokenFStringEnd {
			endTok := p.advance()
			return &FStringExpr{
				Span:  startTok.Span.Merge(endTok.Span),
				Parts: parts,
			}
		}

		if p.curr.Type == TokenFStringPart {
			tok := p.advance()
			parts = append(parts, FStringPart{
				IsExpr: false,
				Text:   tok.Text,
			})
			continue
		}

		if p.curr.Type == TokenLBrace {
			p.advance() // consume '{'
			expr := p.parseExpression(precNone)
			p.expect(TokenRBrace)
			parts = append(parts, FStringPart{
				IsExpr: true,
				Expr:   expr,
			})
			continue
		}

		if p.curr.Type == TokenError {
			errTok := p.advance()
			p.errorAt(errTok.Span, errTok.Text)
			if p.curr.Type == TokenFStringEnd {
				p.advance()
			}
			return &FStringExpr{
				Span:  startTok.Span.Merge(errTok.Span),
				Parts: parts,
			}
		}

		// Fallback for unexpected token
		p.errorAt(p.curr.Span, fmt.Sprintf("unexpected token in f-string: %s", p.curr.Text))
		p.advance()
	}

	p.errorAt(startTok.Span, "unterminated f-string")
	return &FStringExpr{
		Span:  startTok.Span,
		Parts: parts,
	}
}

func infixPrecedence(tt TokenType) int {
	switch tt {
	case TokenQuestion:
		return precTernary
	case TokenCoalesce:
		return precCoalesce
	case TokenOr:
		return precOr
	case TokenAnd:
		return precAnd
	case TokenEqual, TokenNotEqual:
		return precEquality
	case TokenLess, TokenLessEqual, TokenGreater, TokenGreaterEqual, TokenContains, TokenBeginsWith, TokenEndsWith:
		return precRelational
	case TokenPlus, TokenMinus:
		return precAdditive
	case TokenStar, TokenSlash, TokenPercent:
		return precMultiplicative
	case TokenDot, TokenLBracket, TokenLParen:
		return precPostfix
	default:
		return precNone
	}
}

func (p *Parser) parseInfix(left Expression) Expression {
	opTok := p.curr

	switch opTok.Type {
	case TokenDot:
		p.advance()
		var propName string
		var propSpan source.Span
		if p.curr.Type == TokenIdent || p.curr.Type == TokenAction {
			propName = p.curr.Text
			propSpan = p.curr.Span
			p.advance()
		} else {
			p.errorAt(p.curr.Span, "expected identifier after '.'")
			return left
		}
		// If left is an identifier that looks like a type, could be EnumType.member
		if id, ok := left.(*IdentExpr); ok && isUpper(id.Name) {
			return &EnumMemberExpr{
				Span:     id.Span.Merge(propSpan),
				TypeName: id.Name,
				Member:   propName,
			}
		}
		return &MemberExpr{
			Span:     left.NodeSpan().Merge(propSpan),
			Target:   left,
			Property: propName,
		}

	case TokenLBracket:
		p.advance()
		indexExpr := p.parseExpression(precNone)
		endTok, _ := p.expect(TokenRBracket)
		return &IndexExpr{
			Span:   left.NodeSpan().Merge(endTok.Span),
			Target: left,
			Index:  indexExpr,
		}

	case TokenLParen:
		return p.parseCallExpr(left)

	case TokenQuestion:
		p.advance()
		whenTrue := p.parseExpression(precNone)
		if !p.match(TokenColon) {
			p.errorAt(p.curr.Span, "expected ':' and a value for when the condition is false")
			return left
		}
		// One below the operator, so that another ternary can follow the colon.
		whenFalse := p.parseExpression(precTernary - 1)
		return inlineIf(TernaryIf, left, whenTrue, whenFalse)

	case TokenCoalesce:
		p.advance()
		return inlineIf(CoalesceIf, left, left, p.parseExpression(precCoalesce-1))

	default:
		prec := infixPrecedence(opTok.Type)
		p.advance()
		right := p.parseExpression(prec)
		if right == nil {
			return left
		}
		if isComparisonOperator(opTok.Type) && (p.unparenthesizedComparison(left) || p.unparenthesizedComparison(right)) {
			p.errorAt(opTok.Span, "chained comparisons require explicit parentheses or a logical operator")
		}
		return &BinaryExpr{
			Span:  left.NodeSpan().Merge(right.NodeSpan()),
			Left:  left,
			Op:    opTok.Type,
			Right: right,
		}
	}
}

func inlineIf(operator InlineIf, condition, whenTrue, whenFalse Expression) Expression {
	if whenTrue == nil || whenFalse == nil {
		return condition // The missing value is already an error.
	}
	var yield = func(value Expression) *BlockStmt {
		return &BlockStmt{Span: value.NodeSpan(), Statements: []Statement{&YieldStmt{Span: value.NodeSpan(), Value: value}}}
	}
	return &IfStmt{
		Span:      condition.NodeSpan().Merge(whenFalse.NodeSpan()),
		Condition: condition,
		ThenBlock: yield(whenTrue),
		ElseBlock: yield(whenFalse),
		Inline:    operator,
	}
}

func (p *Parser) parseCallExpr(callee Expression) *CallExpr {
	p.advance() // (
	previous := p.suppressTrailingBlock
	p.suppressTrailingBlock = false // Nested arguments have their own parentheses.
	call := &CallExpr{
		Callee: callee,
	}

	// Arguments: can start with unlabeled primary argument, followed by named or positional arguments
	first := true
	for p.curr.Type != TokenRParen && p.curr.Type != TokenEOF {
		if first && p.peek.Type != TokenColon {
			// First argument without colon is primary argument
			primary := p.parseExpression(precNone)
			call.PrimaryArg = primary
			first = false
			if !p.match(TokenComma) {
				break
			}
			continue
		}

		// Named argument: label: val
		if (p.curr.Type == TokenIdent || (p.curr.Type >= TokenLet && p.curr.Type <= TokenDirective)) && p.peek.Type == TokenColon {
			labelTok := p.advance()
			p.expect(TokenColon)
			val := p.parseExpression(precNone)
			if val == nil {
				break
			}
			call.NamedArgs = append(call.NamedArgs, NamedArg{
				Span:  labelTok.Span.Merge(val.NodeSpan()),
				Label: labelTok.Text,
				Value: val,
			})
		} else {
			// Positional argument
			val := p.parseExpression(precNone)
			if val == nil {
				break
			}
			call.NamedArgs = append(call.NamedArgs, NamedArg{
				Span:  val.NodeSpan(),
				Label: "",
				Value: val,
			})
		}
		first = false
		if !p.match(TokenComma) {
			break
		}
	}

	endTok, _ := p.expect(TokenRParen)
	p.suppressTrailingBlock = previous
	call.Span = callee.NodeSpan().Merge(endTok.Span)
	if !previous && p.curr.Type == TokenLBrace && !p.currHasLeadingNewline() {
		startTok := p.advance()
		var parameters []*ParameterDecl
		if p.scopedBlockHeaderAhead() {
			for {
				var parameter = p.parseParameterDecl(true)
				if parameter == nil {
					break
				}
				parameters = append(parameters, parameter)
				if !p.match(TokenComma) {
					break
				}
			}
			p.expect(TokenIn)
		}
		body := p.parseBlockContents(startTok)
		call.Block = &ScopedBlock{Span: body.Span, Body: body, Parameters: parameters}
		call.Span = call.Span.Merge(body.Span)
	}
	return call
}

func isUpper(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

func (p *Parser) currHasLeadingNewline() bool {
	for _, tr := range p.curr.Leading {
		if strings.Contains(tr.Text, "\n") {
			return true
		}
	}
	return false
}
