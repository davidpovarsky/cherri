package lsp

import "github.com/electrikmilk/cherri/internal/language/source"

type fixPosition struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

func (p fixPosition) before(q source.Position) bool {
	return p.Line < q.LSPLine() || p.Line == q.LSPLine() && p.Character < q.LSPCharacterColumn()
}

func (s *Server) handleCodeActions(msg *rpcMessage) {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Range   struct{ Start, End fixPosition } `json:"range"`
		Context struct {
			Only []string `json:"only"`
		} `json:"context"`
	}
	if !s.decodeParams(msg, &p) {
		return
	}
	uri := p.TextDocument.URI
	actions := []map[string]any{}
	allow := len(p.Context.Only) == 0
	for _, kind := range p.Context.Only {
		if kind == "quickfix" {
			allow = true
		}
	}
	if allow {
		for _, fix := range s.svc.QuickFixes(uri) {
			a, b := fix.Span.Start, fix.Span.End
			if p.Range.End.before(a) || !p.Range.Start.before(b) && (p.Range.Start.Line != b.LSPLine() || p.Range.Start.Character != b.LSPCharacterColumn()) {
				continue
			}
			edits := []map[string]any{{"range": wireRange(fix.Edit.Span), "newText": fix.Edit.NewText}}
			actions = append(actions, map[string]any{"title": fix.Title, "kind": "quickfix", "edit": map[string]any{"changes": map[string]any{uri: edits}}})
		}
	}
	s.sendResponse(msg.ID, actions)
}
