package lsp

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// handleCompletion suggests valid domain codes for the CNAB column under the cursor,
// using exact fixed-width TextEdits so column alignment is NEVER broken.
func (s *Server) handleCompletion(msg *RPCMessage) {
	var params TextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}
	pf := doc.Parsed
	if params.Position.Line < 0 || params.Position.Line >= len(pf.Lines) {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}
	pl := &pf.Lines[params.Position.Line]
	if pl.Raw == "" || pl.Spec == nil {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}
	runeCol := utf16ToRuneCol(pl.Raw, params.Position.Character)
	f, _ := pl.FieldAtCol(runeCol)
	if f == nil || f.Truncated {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}

	entries := f.Spec.AllDomainEntries()
	if len(entries) == 0 && f.Spec.ExpectedValue != "" {
		entries = map[string]string{f.Spec.ExpectedValue: f.Spec.Description}
	}
	if len(entries) == 0 {
		_ = s.transport.Reply(msg.ID, CompletionList{Items: []CompletionItem{}})
		return
	}

	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// In fixed-width CNAB files, the column already contains characters before the cursor (e.g. "341").
	// Including the existing prefix before the cursor in FilterText prevents Zed's client-side filter
	// from hiding all other valid codes when opening completion inside an already-filled column!
	prefixInField := ""
	if rel := runeCol - f.StartCol; rel > 0 && rel <= len([]rune(f.Raw)) {
		prefixInField = string([]rune(f.Raw)[:rel])
	}

	fieldRange := makeLineRange(pl.Raw, pl.LineNumber, f.StartCol, f.EndCol)
	items := make([]CompletionItem, 0, len(keys))
	for _, code := range keys {
		desc := entries[code]
		newText := padToFieldWidth(code, f.Spec)
		filterText := code + " " + desc
		if prefixInField != "" && !strings.HasPrefix(strings.ToLower(filterText), strings.ToLower(prefixInField)) {
			filterText = prefixInField + " " + filterText
		}
		items = append(items, CompletionItem{
			Label:      fmt.Sprintf("%s — %s", strings.TrimSpace(code), desc),
			Kind:       20, // EnumMember
			Detail:     fmt.Sprintf("%s [pos. %s]", f.Spec.Name, f.Spec.PosRange()),
			SortText:   code,
			FilterText: filterText,
			Documentation: &MarkupContent{
				Kind:  "markdown",
				Value: fmt.Sprintf("**%s** (`pos. %s`)\n\nInsere %s (%s).", f.Spec.Name, f.Spec.PosRange(), markdownInlineCode(newText), desc),
			},
			TextEdit: &TextEdit{
				Range:   fieldRange,
				NewText: newText,
			},
		})
	}

	_ = s.transport.Reply(msg.ID, CompletionList{
		IsIncomplete: true,
		Items:        items,
	})
}

func padToFieldWidth(code string, spec *cnab.FieldSpec) string {
	w := spec.Length()
	r := []rune(code)
	if len(r) == w {
		return code
	}
	if len(r) > w {
		return string(r[:w])
	}
	isNumericPic := spec.Type == cnab.FieldNumeric ||
		spec.Type == cnab.FieldIDNumeric ||
		spec.Type == cnab.FieldBankCode ||
		spec.Type == cnab.FieldISPB ||
		strings.HasPrefix(spec.Picture, "9(")
	if isNumericPic {
		return strings.Repeat("0", w-len(r)) + code
	}
	return code + strings.Repeat(" ", w-len(r))
}
