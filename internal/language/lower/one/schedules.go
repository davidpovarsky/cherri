package one

import (
	"fmt"
	"strings"

	b "github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func (l *lowerer) cache(x *s.Call) val {
	options := l.Calls[x].Cache
	kind := strings.ToLower(l.Types[x].Name)
	config := b.ScopedCacheConfig{Kind: kind, Namespace: options.Namespace(kind), TTL: options.TTL, Global: options.Global, RepeatDepth: len(l.loops)}
	prefix := "__cherri_cache_" + strings.ReplaceAll(l.uuid(), "-", "")
	result, err := b.EmitScopedCache(config, prefix, l.uuid,
		func(id string, p params, uuid, name string) error {
			l.at(x)
			return l.session.EmitRawAction(id, p, uuid, name, "")
		},
		func() (*b.Reference, error) {
			return l.material(l.seq(x.Callback.Body.Body, true)).Ref, nil
		})
	l.must(err)
	l.lastID, l.lastAction = result.ProducerID, "getvariable"
	return val{Kind: b.ValReference, Ref: result}
}

func (l *lowerer) paginate(x *s.Call, call b.ResolvedCall) (string, error) {
	session, ok := l.session.(interface {
		b.ScopedPaginationSession
		EmitExactRawAction(string, map[string]any, bool) error
	})
	if !ok {
		l.fail(x, "Page callbacks require the canonical backend.")
	}
	return session.EmitScopedPaginateCall(call, b.ScopedPageCallback{
		InputName:   "__cherri_page_" + strings.ReplaceAll(l.uuid(), "-", "") + "_callback_input",
		RepeatDepth: len(l.loops),
		EmitAction: func(id string, p params) error {
			l.at(x)
			return session.EmitExactRawAction(id, p, true)
		},
		Body: func(page b.Reference) error {
			if page.Kind != b.RefActionResult || page.ProducerID == "" {
				return fmt.Errorf("missing validated page producer")
			}
			outer := l.loops
			l.loops = outer.Enter(syntax.PageLoop)
			defer func() { l.loops = outer }()
			l.values[x.Callback.Names[0]] = val{Kind: b.ValReference, Ref: &page}
			l.seq(x.Callback.Body.Body, false)
			return nil
		},
	})
}
