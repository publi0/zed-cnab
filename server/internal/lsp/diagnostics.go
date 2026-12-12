package lsp

import (
	"encoding/json"
	"fmt"
)

func (s *Server) buildLSPDiagnostics(doc *Document) []LSPDiagnostic {
	if doc == nil || doc.Parsed == nil {
		return []LSPDiagnostic{}
	}
	s.mu.RLock()
	maxDiags := s.settings.MaxDiagnostics
	s.mu.RUnlock()

	pf := doc.Parsed
	total := len(pf.Diagnostics)
	limit := total
	if maxDiags > 0 && total > maxDiags {
		limit = maxDiags
	}

	out := make([]LSPDiagnostic, 0, limit+1)
	for i := 0; i < limit; i++ {
		d := pf.Diagnostics[i]
		lineText := ""
		if d.Line >= 0 && d.Line < len(pf.Lines) {
			lineText = pf.Lines[d.Line].Raw
		}
		startU16 := runeToUTF16Col(lineText, d.StartCol)
		endU16 := runeToUTF16Col(lineText, d.EndCol)
		if endU16 < startU16 {
			endU16 = startU16
		}
		out = append(out, LSPDiagnostic{
			Range: Range{
				Start: Position{Line: d.Line, Character: startU16},
				End:   Position{Line: d.Line, Character: endU16},
			},
			Severity: int(d.Severity),
			Code:     d.Code,
			Source:   "cnab",
			Message:  d.Message,
		})
	}

	if total > limit {
		out = append(out, LSPDiagnostic{
			Range: Range{
				Start: Position{Line: 0, Character: 0},
				End:   Position{Line: 0, Character: 1},
			},
			Severity: 3, // Information
			Code:     "CNAB999",
			Source:   "cnab",
			Message:  fmt.Sprintf("Exibindo os primeiros %d de %d diagnósticos (ajuste `maxDiagnostics` ou execute `cnab-lsp check` para listar todos).", limit, total),
		})
	}
	return out
}

func (s *Server) publishDiagnosticsIfNeeded(doc *Document) {
	if doc == nil {
		return
	}
	s.mu.RLock()
	pullOnly := s.caps.pullDiagnostics
	s.mu.RUnlock()
	if pullOnly {
		return
	}
	ver := doc.Version
	_ = s.transport.Notify("textDocument/publishDiagnostics", PublishDiagnosticsParams{
		URI:         doc.URI,
		Version:     &ver,
		Diagnostics: s.buildLSPDiagnostics(doc),
	})
}

func (s *Server) handlePullDiagnostic(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, map[string]any{"kind": "full", "items": []LSPDiagnostic{}})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	_ = s.transport.Reply(msg.ID, map[string]any{
		"kind":  "full",
		"items": s.buildLSPDiagnostics(doc),
	})
}
