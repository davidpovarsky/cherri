package analysis

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// The Home Screen intent explicitly excludes these targets in Apple's original
// availability annotations. macOS is also rejected by the canonical NonMacOnly
// gate; keep these narrower exclusions local to this exact new intent.
func (a *Analyzer) checkAppleShortcutsWorkflowTarget(identifier string, expr syntax.Expression) {
	if identifier != "com.apple.shortcuts.AddShortcutToHomeScreenAction" || !a.hasExplicitTarget {
		return
	}
	for _, target := range a.targets {
		switch strings.ToLower(target) {
		case "watchos", "tvos", "visionos":
			a.error(CodeUnsupportedTarget, expr.NodeSpan(), "Add Shortcut to Home Screen is not available on "+target)
		}
	}
}

func (a *Analyzer) checkAppleShortcutsWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.shortcuts.AddShortcutToHomeScreenAction":
		referenceRequired = key == "shortcut" || key == "image"
	case "com.apple.shortcuts.ChangeShortcutIconAction",
		"com.apple.shortcuts.GetShortcutAttributesAction",
		"com.apple.shortcuts.RenameShortcutAction",
		"com.apple.shortcuts.SetShortcutAttributesAction":
		referenceRequired = key == "shortcut"
	case "com.apple.shortcuts.MoveShortcutToFolderAction":
		referenceRequired = key == "shortcuts" || key == "folder"
		allowsEmptyArray = key == "shortcuts"
	case "com.apple.shortcuts.OpenNavigationDestinationAction":
		referenceRequired = key == "target"
	}
	if !referenceRequired || isReferenceLikeExpr(expr) {
		return
	}
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	if list, ok := expr.(*syntax.ListExpr); ok && allowsEmptyArray && len(list.Elements) == 0 {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Shortcuts shortcut, folder and file fields require a native reference; only the shortcuts array also accepts an empty array")
}
