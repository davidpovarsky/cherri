package main

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// Emit the callback only in the already validated page region. Entry is the
// actual native Dictionary, even on an empty-items page; no helper follows the
// entry before authored body effects. Nothing is the explicit Void boundary.
func (b *paginateExpansion) emitPageCallback(page WFTextTokenAttachment) {
	if b.callback == nil || b.callback.Select != nil || b.err != nil {
		return
	}
	if b.callback.InputName == "" || b.callback.EmitAction == nil || b.callback.Body == nil {
		b.err = fmt.Errorf("E_PAGINATE_CALLBACK: incomplete page callback contract")
		return
	}
	id := strings.ToUpper(nextGeneratedUUID("paginate"))
	b.add("getvariable", map[string]any{
		"WFVariable": page, "UUID": id, "CustomOutputName": b.callback.InputName,
	})
	if b.err != nil {
		return
	}
	b.err = b.callback.Body(backend.Reference{
		Kind: backend.RefActionResult, ProducerID: id, ProducerName: b.callback.InputName,
	})
	if b.err != nil {
		return
	}
	b.add("nothing", map[string]any{})
}

// Selection is emitted inside the original bounded item region, after the
// existing itemKey/type guard. Capture the selected input before body helpers;
// a later captured-variable write cannot retarget the input or result cell.
func (b *paginateExpansion) emitItemSelector(item WFTextTokenAttachment) {
	if b.err != nil {
		return
	}
	callback := b.callback
	if callback == nil || callback.Select == nil || callback.Body != nil ||
		callback.EmitAction == nil || callback.InputName == "" {
		b.err = fmt.Errorf("E_PAGINATE_SELECTOR: incomplete or ambiguous selector contract")
		return
	}
	id := strings.ToUpper(nextGeneratedUUID("paginate"))
	b.add("getvariable", map[string]any{
		"WFVariable": item, "UUID": id, "CustomOutputName": callback.InputName,
	})
	if b.err != nil {
		return
	}
	cell, err := callback.Select(backend.Reference{
		Kind: backend.RefActionResult, ProducerID: id, ProducerName: callback.InputName,
	})
	if err != nil {
		b.err = err
		return
	}
	if cell.Kind != backend.RefActionResult || cell.ProducerID == "" {
		b.err = fmt.Errorf("E_PAGINATE_SELECTOR_CELL: selector did not produce its source-owned result cell")
		return
	}
	b.append("results", debugOutputRefNamed(cell.ProducerID, cell.ProducerName))
}
