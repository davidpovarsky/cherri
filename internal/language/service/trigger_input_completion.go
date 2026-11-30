package service

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Trigger globals remain legal for externally attached automations. Suggestions
// need an authored family, a real unshadowed reference, or an explicit prefix;
// offering every event input otherwise contaminates ordinary typed completion.
func nativeTriggerCompletionContext(program *syntax.Program, declarations []scopedDeclaration, references []identRef, tokens []syntax.Token, offset int) map[string]bool {
	var names = make(map[string]bool)
	var addFamily = func(family string) {
		if identifier, found := schema.LookupTriggerFamily(family); found {
			if name, hasInput := schema.NativeTriggerInputName(identifier); hasInput {
				names[name] = true
			}
		}
	}
	if program != nil {
		for _, declaration := range program.Declarations {
			switch declaration := declaration.(type) {
			case *syntax.TriggerDecl:
				addFamily(declaration.Family)
			case *syntax.ShortcutDecl:
				for _, trigger := range declaration.Triggers {
					addFamily(trigger.Family)
				}
			}
		}
	}
	for _, reference := range references {
		if _, native := schema.LookupNativeTriggerInput(reference.name); native && resolveIdentifierReference(declarations, reference) == nil {
			names[reference.name] = true
		}
	}
	if len(tokens) > 0 {
		var last = tokens[len(tokens)-1]
		var member = len(tokens) > 1 && tokens[len(tokens)-2].Type == syntax.TokenDot
		if last.Type == syntax.TokenIdent && last.Span.End.ByteOffset == offset && !member {
			for _, input := range schema.NativeTriggerInputs() {
				if strings.HasPrefix(input.Name, last.Text) {
					names[input.Name] = true
				}
			}
		}
	}
	return names
}
