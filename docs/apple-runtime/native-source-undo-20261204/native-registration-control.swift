import Foundation
final class Target: NSObject {}
for remove in [false, true] {
 let manager = UndoManager(); manager.groupsByEvent = false
 let target = Target()
 manager.beginUndoGrouping()
 manager.registerUndo(withTarget: target) { object in
  manager.disableUndoRegistration()
  if remove { manager.removeAllActions(withTarget: object) }
  print("inside remove=\(remove) enabled=\(manager.isUndoRegistrationEnabled) undoing=\(manager.isUndoing) level=\(manager.groupingLevel)")
 }
 manager.endUndoGrouping(); manager.undo()
 print("after undo remove=\(remove) enabled=\(manager.isUndoRegistrationEnabled) undoing=\(manager.isUndoing) redo=\(manager.canRedo) level=\(manager.groupingLevel)")
 manager.enableUndoRegistration()
 print("after enable remove=\(remove) undoing=\(manager.isUndoing) redo=\(manager.canRedo) level=\(manager.groupingLevel)")
}
