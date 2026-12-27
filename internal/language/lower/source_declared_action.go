package lower

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
)

// A source declaration is distinct from native.action/native.workflow and
// exact imported parameters. Keep that distinction at the authored call site,
// before the shared backend receives an otherwise indistinguishable raw node.
func (l *Lowerer) emitSourceDeclaredAction(node *ir.NativeActionNode) {
	if node.ExactRawParameters || node.ExactRawEnvelope != nil {
		l.emitAction(node)
		return
	}
	session, supported := l.session.(backend.SourceDeclaredActionSession)
	if !supported {
		// The IR-only and analysis/mock backends retain their existing route.
		// The canonical production backend implements the explicit capability.
		l.emitAction(node)
		return
	}
	l.prepareLiteralContainerParameters(node)
	l.lastEmittedIdentifier, l.lastEmittedOutputUUID = node.AppleIdentifier, node.OutputUUID
	if l.emitErr == nil {
		l.emitErr = session.EmitSourceDeclaredAction(
			node.AppleIdentifier, node.Parameters, node.NodeID,
			node.OutputUUID, node.OutputName, node.GroupingIdentifier,
		)
	}
	l.workflow.AddAction(node)
}
