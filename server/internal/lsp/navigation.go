package lsp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// handleDocumentHighlight highlights the exact column [StartCol..EndCol] under the cursor.
func (s *Server) handleDocumentHighlight(msg *RPCMessage) {
	var params TextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []DocumentHighlight{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil {
		_ = s.transport.Reply(msg.ID, []DocumentHighlight{})
		return
	}
	pf := doc.Parsed
	if params.Position.Line < 0 || params.Position.Line >= len(pf.Lines) {
		_ = s.transport.Reply(msg.ID, []DocumentHighlight{})
		return
	}
	pl := &pf.Lines[params.Position.Line]
	if pl.Raw == "" || pl.Spec == nil {
		_ = s.transport.Reply(msg.ID, []DocumentHighlight{})
		return
	}
	runeCol := utf16ToRuneCol(pl.Raw, params.Position.Character)
	f, _ := pl.FieldAtCol(runeCol)
	if f == nil || f.EndCol <= f.StartCol {
		_ = s.transport.Reply(msg.ID, []DocumentHighlight{})
		return
	}

	_ = s.transport.Reply(msg.ID, []DocumentHighlight{
		{
			Range: makeLineRange(pl.Raw, pl.LineNumber, f.StartCol, f.EndCol),
			Kind:  2, // Read highlight
		},
	})
}

// handleSelectionRange builds smart selection expansion:
// exact CNAB column -> entire line -> enclosing CNAB 240 lot -> entire file (deduplicating identical ranges).
func (s *Server) handleSelectionRange(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
		Positions    []Position             `json:"positions"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []SelectionRange{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || len(doc.Parsed.Lines) == 0 {
		_ = s.transport.Reply(msg.ID, []SelectionRange{})
		return
	}
	pf := doc.Parsed
	lastLine := len(pf.Lines) - 1
	fileRange := Range{
		Start: Position{Line: 0, Character: 0},
		End:   Position{Line: lastLine, Character: runeToUTF16Col(pf.Lines[lastLine].Raw, pf.Lines[lastLine].RuneLen)},
	}

	pushRange := func(parent *SelectionRange, rng Range) *SelectionRange {
		if parent != nil && parent.Range == rng {
			return parent
		}
		return &SelectionRange{Range: rng, Parent: parent}
	}

	results := make([]SelectionRange, 0, len(params.Positions))
	for _, pos := range params.Positions {
		if pos.Line < 0 || pos.Line >= len(pf.Lines) {
			results = append(results, SelectionRange{Range: Range{Start: pos, End: pos}})
			continue
		}
		parent := pushRange(nil, fileRange)

		// Enclosing CNAB 240 lot (with bounds check)
		for _, lot := range pf.Lots {
			endLIdx := lot.EndLine
			if endLIdx >= len(pf.Lines) {
				endLIdx = len(pf.Lines) - 1
			}
			if pos.Line >= lot.StartLine && pos.Line <= endLIdx && endLIdx > lot.StartLine {
				endL := pf.Lines[endLIdx]
				lotRng := Range{
					Start: Position{Line: lot.StartLine, Character: 0},
					End:   Position{Line: endLIdx, Character: runeToUTF16Col(endL.Raw, endL.RuneLen)},
				}
				parent = pushRange(parent, lotRng)
				break
			}
		}

		pl := &pf.Lines[pos.Line]
		parent = pushRange(parent, makeLineRange(pl.Raw, pl.LineNumber, 0, pl.RuneLen))

		runeCol := utf16ToRuneCol(pl.Raw, pos.Character)
		if f, _ := pl.FieldAtCol(runeCol); f != nil && f.EndCol > f.StartCol {
			parent = pushRange(parent, makeLineRange(pl.Raw, pl.LineNumber, f.StartCol, f.EndCol))
		}
		results = append(results, *parent)
	}
	_ = s.transport.Reply(msg.ID, results)
}

// handleFoldingRange allows folding CNAB 240 lots (Header 1 -> Trailer 5) and multi-segment detail groups (P+Q+R+S, T+U, A+B, J+J52).
func (s *Server) handleFoldingRange(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []FoldingRange{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil {
		_ = s.transport.Reply(msg.ID, []FoldingRange{})
		return
	}
	pf := doc.Parsed
	ranges := make([]FoldingRange, 0)

	if pf.Layout == cnab.LayoutCNAB240 {
		for _, lot := range pf.Lots {
			if lot.EndLine > lot.StartLine {
				ranges = append(ranges, FoldingRange{
					StartLine: lot.StartLine,
					EndLine:   lot.EndLine,
					Kind:      "region",
				})
			}
		}
		groupStart := -1
		lastDetailLine := -1
		for i := range pf.Lines {
			pl := &pf.Lines[i]
			if pl.RecordType == "3" {
				if isPrimarySegment(pl.Segment) {
					if groupStart != -1 && lastDetailLine > groupStart {
						ranges = append(ranges, FoldingRange{StartLine: groupStart, EndLine: lastDetailLine, Kind: "region"})
					}
					groupStart = i
				}
				lastDetailLine = i
			} else if pl.Raw != "" {
				if groupStart != -1 && lastDetailLine > groupStart {
					ranges = append(ranges, FoldingRange{StartLine: groupStart, EndLine: lastDetailLine, Kind: "region"})
				}
				groupStart = -1
			}
		}
		// Flush trailing open segment group at EOF (e.g. while editing before Trailer 5 is added)
		if groupStart != -1 && lastDetailLine > groupStart {
			ranges = append(ranges, FoldingRange{StartLine: groupStart, EndLine: lastDetailLine, Kind: "region"})
		}
	}

	_ = s.transport.Reply(msg.ID, ranges)
}

func isPrimarySegment(seg string) bool {
	switch seg {
	case "P", "T", "A", "J", "N", "O", "G":
		return true
	default:
		return false
	}
}

// handleCodeLens provides an executive summary banner at line 1 and per-lot summaries in CNAB 240.
func (s *Server) handleCodeLens(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []CodeLens{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown || doc.Parsed.NonEmptyLines == 0 {
		_ = s.transport.Reply(msg.ID, []CodeLens{})
		return
	}
	pf := doc.Parsed
	errs, warns := pf.CountDiagnostics()

	parts := []string{pf.Layout.Label()}
	if pf.Direction != cnab.DirectionUnknown {
		parts = append(parts, string(pf.Direction))
	}
	if pf.BankCode != "" {
		if pf.BankName != "" {
			parts = append(parts, fmt.Sprintf("%s %s", pf.BankCode, pf.BankName))
		} else {
			parts = append(parts, "Banco "+pf.BankCode)
		}
	} else if pf.ISPB != "" {
		if pf.BankName != "" {
			parts = append(parts, fmt.Sprintf("ISPB %s (%s)", pf.ISPB, pf.BankName))
		} else {
			parts = append(parts, "ISPB "+pf.ISPB)
		}
	}
	if len(pf.Lots) > 0 {
		parts = append(parts, fmt.Sprintf("%d lote(s)", len(pf.Lots)))
	}
	parts = append(parts, fmt.Sprintf("%d registro(s)", pf.NonEmptyLines))
	if pf.CobranCents > 0 && pf.PagamCents > 0 {
		parts = append(parts, fmt.Sprintf("Cob %s / Pag %s", cnab.FormatCentsBRL(pf.CobranCents), cnab.FormatCentsBRL(pf.PagamCents)))
	} else if pf.TotalCents > 0 {
		parts = append(parts, "Total "+cnab.FormatCentsBRL(pf.TotalCents))
	}
	switch {
	case errs == 0 && warns == 0:
		parts = append(parts, "✅ Válido")
	case errs == 0:
		parts = append(parts, fmt.Sprintf("⚠️ %d aviso(s)", warns))
	default:
		parts = append(parts, fmt.Sprintf("❌ %d erro(s), %d aviso(s)", errs, warns))
	}

	lenses := []CodeLens{
		{
			Range: Range{
				Start: Position{Line: 0, Character: 0},
				End:   Position{Line: 0, Character: 0},
			},
			Command: &Command{
				Title:   strings.Join(parts, " • "),
				Command: "cnab.noop",
			},
		},
	}

	for _, lot := range pf.Lots {
		lotParts := []string{
			fmt.Sprintf("Lote %s — %s", lot.LotNumber, lot.ServiceName),
			fmt.Sprintf("%d reg(s)", lot.RecordCount),
		}
		if lot.TitleCount > 0 {
			lotParts = append(lotParts, fmt.Sprintf("%d título(s)/pag.", lot.TitleCount))
		}
		if lot.TotalCents > 0 {
			lotParts = append(lotParts, cnab.FormatCentsBRL(lot.TotalCents))
		}
		lenses = append(lenses, CodeLens{
			Range: Range{
				Start: Position{Line: lot.StartLine, Character: 0},
				End:   Position{Line: lot.StartLine, Character: 0},
			},
			Command: &Command{
				Title:   strings.Join(lotParts, " • "),
				Command: "cnab.noop",
			},
		})
	}

	_ = s.transport.Reply(msg.ID, lenses)
}
