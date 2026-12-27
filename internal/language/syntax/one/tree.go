// Package one implements the One edition of Cherri's syntax layer.
package one

import "github.com/electrikmilk/cherri/internal/language/source"

type Node interface{ NodeSpan() source.Span }
type Range struct{ Span source.Span }

func (r Range) NodeSpan() source.Span { return r.Span }

// Kind is an EBNF terminal, a keyword, punctuation, or EOF.
// Text is the exact spelling. Value holds decoded RAW and CHUNK data.
type Token struct {
	Range
	Kind, Text, Value string
	style             string
}

type Diagnostic struct {
	Stage   string      `json:"stage"`
	Code    string      `json:"code"`
	Span    source.Span `json:"span"`
	Message string      `json:"message"`
}
type Program struct {
	Range
	File        *source.File
	Tokens      []Token
	Comments    []source.Trivia
	Diagnostics []Diagnostic
	Body        []Node
}
type Import struct {
	Range
	Path  *String
	Alias Token
}
type Header struct {
	Range
	Name   *String
	Fields []Node
}
type Field struct {
	Range
	Name  Token
	Value Node
}
type Trigger struct {
	Range
	Name Token
	Args []Argument
}
type Setup struct {
	Range
	Name   Token
	Type   *Type
	Fields []Node
}

// Definition.Kind is type, enum, action or function. Only a function has a Body.
type Definition struct {
	Range
	Exported   bool
	Kind, Name Token
	Members    []Field
	Params     []Parameter
	Type       *Type // alias target or declared result
	Body       *Block
	Descriptor *Map
}
type Parameter struct {
	Range
	Name    Token
	Type    *Type
	Default Node
}
type Type struct {
	Range
	Units []Unit
}
type Unit struct {
	Range
	Name       *Path
	Args       []*Type
	Properties []Property
	Optional   bool
}
type Property struct {
	Range
	Name     Token
	Optional bool
	Type     *Type
}

type Block struct {
	Range
	Body []Node
}
type Binding struct {
	Range
	Kind, Name Token
	Type       *Type
	Value      Node
}
type Assignment struct {
	Range
	Name, Op Token
	Value    Node
}
type Exit struct {
	Range
	Kind  Token
	Value Node
}
type If struct {
	Range
	Condition Node
	Then      *Block
	Else      Node
}
type Loop struct {
	Range
	Kind  Token
	Names []Token
	Input Node
	Body  *Block
}
type Menu struct {
	Range
	Prompt Node
	Arms   []Arm
}
type Arm struct {
	Range
	Label *String
	Body  []Node
}

type Path struct {
	Range
	Parts []Token
}
type Call struct {
	Range
	Path     *Path
	Args     []Argument
	Callback *Callback
}
type Argument struct {
	Range
	Label Token
	Value Node
}
type Callback struct {
	Range
	Names []Token
	Body  *Block
}
type Group struct {
	Range
	Value Node
}
type Unary struct {
	Range
	Op    Token
	Value Node
}
type Binary struct {
	Range
	Left  Node
	Op    Token
	Right Node
}
type Conditional struct {
	Range
	Condition, Then, Else Node
}
type Index struct {
	Range
	Base, Key Node
}
type EnumValue struct {
	Range
	Name Token
}
type List struct {
	Range
	Elements []Node
}
type Map struct {
	Range
	Pairs []Pair
}
type Pair struct {
	Range
	Key   *String
	Value Node
}
type String struct {
	Range
	Parts []Node
} // RAW or CHUNK tokens and *Hole
type Hole struct {
	Range
	Value Node
}
