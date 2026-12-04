import Foundation
final class Target: NSObject {}
func report(_ s: String) { FileHandle.standardOutput.write((s + "\n").data(using: .utf8)!) }
let manager = UndoManager(); manager.groupsByEvent = false
let target = Target(); let unrelated = Target()
manager.beginUndoGrouping(); manager.registerUndo(withTarget: unrelated) { _ in report("UNRELATED") }; manager.endUndoGrouping()
manager.beginUndoGrouping()
manager.registerUndo(withTarget: target) { object in
 manager.disableUndoRegistration(); manager.removeAllActions(withTarget: object)
 report("inside undo")
}
manager.endUndoGrouping(); manager.undo(); manager.enableUndoRegistration(); manager.removeAllActions(withTarget: target)
report("pre redo undoing=\(manager.isUndoing) redoing=\(manager.isRedoing) undo=\(manager.canUndo) redo=\(manager.canRedo) level=\(manager.groupingLevel)")
if manager.canRedo { manager.redo() }
report("post redo undoing=\(manager.isUndoing) redoing=\(manager.isRedoing) undo=\(manager.canUndo) redo=\(manager.canRedo) level=\(manager.groupingLevel)")
if !manager.isUndoing && !manager.isRedoing { manager.undo(); report("unrelated done") }
