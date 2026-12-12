package lsp

import (
	"encoding/json"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// handleFormatting provides a safe CNAB document formatter (`Format Document`):
// it ONLY removes a leading UTF-8 BOM (if present) and right-pads short CNAB lines with spaces
// to the exact canonical FEBRABAN width (150 / 240 / 400 / 750), never altering financial data or trimming valid lines.
// This acts as a safe recovery tool if another editor trimmed trailing whitespace!
func (s *Server) handleFormatting(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []TextEdit{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown {
		_ = s.transport.Reply(msg.ID, []TextEdit{})
		return
	}

	pf := doc.Parsed
	expected := pf.Layout.ExpectedWidth()
	if expected <= 0 {
		_ = s.transport.Reply(msg.ID, []TextEdit{})
		return
	}

	edits := make([]TextEdit, 0)
	for i := range pf.Lines {
		pl := &pf.Lines[i]
		if pl.Raw == "" {
			continue
		}
		bomOff := 0
		if pl.HasBOM {
			bomOff = 1
		}
		logicalLen := pl.RuneLen - bomOff

		if pl.HasBOM && logicalLen < expected {
			// Consolidate BOM removal + right-padding in one edit on line 0
			missing := expected - logicalLen
			newLine := strings.TrimPrefix(pl.Raw, "\uFEFF") + strings.Repeat(" ", missing)
			edits = append(edits, TextEdit{
				Range:   makeLineRange(pl.Raw, i, 0, pl.RuneLen),
				NewText: newLine,
			})
			continue
		}
		if pl.HasBOM {
			edits = append(edits, TextEdit{
				Range:   makeLineRange(pl.Raw, i, 0, 1),
				NewText: "",
			})
			continue
		}
		if logicalLen > 0 && logicalLen < expected {
			missing := expected - logicalLen
			endU16 := runeToUTF16Col(pl.Raw, pl.RuneLen)
			edits = append(edits, TextEdit{
				Range: Range{
					Start: Position{Line: i, Character: endU16},
					End:   Position{Line: i, Character: endU16},
				},
				NewText: strings.Repeat(" ", missing),
			})
		}
	}

	_ = s.transport.Reply(msg.ID, edits)
}
