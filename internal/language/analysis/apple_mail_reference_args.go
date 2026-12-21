package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Match only the qualified Mail intent fields before ordinary content literals
// can be promoted into producer actions. Recipient fields are not ordinary
// arrays: their native whole-field state rejects even a raw empty array.
// Requiredness and the precise native reference kinds remain in the original
// action checks; this guard does not create entity or account selections.
func (a *Analyzer) checkAppleMailWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	referenceRequired, allowsEmptyArray := false, false
	switch identifier {
	case "com.apple.mail.ArchiveMessageIntent", "com.apple.mail.DeleteDraftIntent", "com.apple.mail.DeleteMessageIntent":
		referenceRequired = key == "entities"
		allowsEmptyArray = referenceRequired
	case "com.apple.mail.ComposeMessageIntent":
		referenceRequired = key == "to" || key == "cc" || key == "bcc" || key == "account" || key == "attachments"
		allowsEmptyArray = key == "attachments"
	case "com.apple.mail.ForwardMessageIntent", "com.apple.mail.ReplyMessageIntent":
		referenceRequired = key == "target" || key == "to" || key == "cc" || key == "bcc" || key == "account" || key == "attachments"
		allowsEmptyArray = key == "attachments"
	case "com.apple.mail.SaveDraftIntent":
		referenceRequired = key == "target"
	case "com.apple.mail.SendDraftIntent":
		referenceRequired = key == "target" || key == "sendLaterDate"
	case "com.apple.mail.SendMail":
		allowsEmptyArray = key == "to" || key == "cc" || key == "bcc" || key == "attachments"
		referenceRequired = allowsEmptyArray || key == "account" || key == "inReplyTo"
	case "com.apple.mail.SetMailMessageIsRead":
		referenceRequired = key == "message"
	case "com.apple.mail.UnsubscribeMessageIntent":
		referenceRequired = key == "messages"
		allowsEmptyArray = referenceRequired
	case "com.apple.mail.UpdateMessageIntent":
		referenceRequired = key == "target" || key == "mailbox"
		allowsEmptyArray = key == "target"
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
	a.error(CodeArgumentType, expr.NodeSpan(), "Mail parameters require a native reference; only ordinary array fields also accept an empty array")
}
