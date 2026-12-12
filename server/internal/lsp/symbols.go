package lsp

import (
	"encoding/json"
	"fmt"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// LSP SymbolKind constants.
const (
	SymbolNamespace = 3
	SymbolClass     = 5
	SymbolProperty  = 7
	SymbolField     = 8
	SymbolEnum      = 10
	SymbolConstant  = 14
	SymbolString    = 15
	SymbolNumber    = 16
	SymbolStruct    = 23
)

const (
	maxFieldChildLines   = 2500
	maxTotalLinesOutline = 10000
)

// handleDocumentSymbol produces a rich hierarchical DocumentSymbol tree:
// - CNAB 240: File Headers/Trailers + Lotes -> Records -> Non-empty Columns [start–end]
// - CNAB 400/150/750: Records -> Non-empty Columns [start–end]
// Powers BOTH Zed's Outline panel (Cmd-Shift-O) AND live Breadcrumbs at the top of the editor!
func (s *Server) handleDocumentSymbol(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []DocumentSymbol{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown {
		_ = s.transport.Reply(msg.ID, []DocumentSymbol{})
		return
	}

	pf := doc.Parsed
	includeFieldChildren := pf.NonEmptyLines <= maxFieldChildLines

	if pf.Layout == cnab.LayoutCNAB240 && len(pf.Lots) > 0 {
		_ = s.transport.Reply(msg.ID, buildCNAB240Symbols(pf, includeFieldChildren))
		return
	}

	limit := len(pf.Lines)
	if limit > maxTotalLinesOutline {
		limit = maxTotalLinesOutline
	}
	symbols := make([]DocumentSymbol, 0, min(pf.NonEmptyLines, limit))
	for i := 0; i < limit; i++ {
		pl := &pf.Lines[i]
		if pl.Raw == "" || pl.Spec == nil {
			continue
		}
		symbols = append(symbols, buildLineSymbol(pl, includeFieldChildren))
	}
	_ = s.transport.Reply(msg.ID, symbols)
}

func buildCNAB240Symbols(pf *cnab.ParsedFile, includeFields bool) []DocumentSymbol {
	lotByStart := make(map[int]cnab.LotSummary, len(pf.Lots))
	for _, lot := range pf.Lots {
		lotByStart[lot.StartLine] = lot
	}

	out := make([]DocumentSymbol, 0, len(pf.Lots)+2)
	for i := 0; i < len(pf.Lines); i++ {
		pl := &pf.Lines[i]
		if pl.Raw == "" || pl.Spec == nil {
			continue
		}
		if lot, ok := lotByStart[i]; ok {
			endLine := lot.EndLine
			if endLine < i {
				endLine = i
			}
			if endLine >= len(pf.Lines) {
				endLine = len(pf.Lines) - 1
			}
			lotEndChar := runeToUTF16Col(pf.Lines[endLine].Raw, pf.Lines[endLine].RuneLen)
			lotRange := Range{
				Start: Position{Line: i, Character: 0},
				End:   Position{Line: endLine, Character: lotEndChar},
			}
			selEnd := runeToUTF16Col(pl.Raw, min(pl.RuneLen, 14))
			lotSel := Range{
				Start: Position{Line: i, Character: 0},
				End:   Position{Line: i, Character: selEnd},
			}
			detail := fmt.Sprintf("%d reg(s)", lot.RecordCount)
			if lot.TotalCents > 0 {
				detail += " • " + cnab.FormatCentsBRL(lot.TotalCents)
			}
			lotSym := DocumentSymbol{
				Name:           fmt.Sprintf("Lote %s — %s", lot.LotNumber, lot.ServiceName),
				Detail:         detail,
				Kind:           SymbolNamespace,
				Range:          lotRange,
				SelectionRange: lotSel,
				Children:       make([]DocumentSymbol, 0, min(endLine-i+1, maxTotalLinesOutline)),
			}
			// On massive lots (> maxTotalLinesOutline), still emit Header + Trailer of lot cleanly
			if endLine-i+1 <= maxTotalLinesOutline {
				for j := i; j <= endLine; j++ {
					child := &pf.Lines[j]
					if child.Raw == "" || child.Spec == nil {
						continue
					}
					lotSym.Children = append(lotSym.Children, buildLineSymbol(child, includeFields))
				}
			} else {
				lotSym.Children = append(lotSym.Children, buildLineSymbol(pl, false))
				if endLine != i && pf.Lines[endLine].Spec != nil {
					lotSym.Children = append(lotSym.Children, buildLineSymbol(&pf.Lines[endLine], false))
				}
			}
			out = append(out, lotSym)
			i = endLine
			continue
		}
		out = append(out, buildLineSymbol(pl, includeFields))
	}
	return out
}

func buildLineSymbol(pl *cnab.ParsedLine, includeFields bool) DocumentSymbol {
	lineEndU16 := runeToUTF16Col(pl.Raw, pl.RuneLen)
	lineRange := Range{
		Start: Position{Line: pl.LineNumber, Character: 0},
		End:   Position{Line: pl.LineNumber, Character: lineEndU16},
	}
	selEnd := runeToUTF16Col(pl.Raw, min(pl.RuneLen, 14))
	selRange := Range{
		Start: Position{Line: pl.LineNumber, Character: 0},
		End:   Position{Line: pl.LineNumber, Character: selEnd},
	}

	kind := SymbolStruct
	if pl.RecordType == "0" || pl.RecordType == "A" || pl.RecordType == "9" || pl.RecordType == "Z" {
		kind = SymbolClass
	}

	sym := DocumentSymbol{
		Name:           fmt.Sprintf("L%d [%s] %s", pl.LineNumber+1, pl.Spec.Badge, pl.Spec.Name),
		Detail:         pl.Summary,
		Kind:           kind,
		Range:          lineRange,
		SelectionRange: selRange,
	}

	if includeFields {
		sym.Children = make([]DocumentSymbol, 0, len(pl.Fields))
		isASCII := pl.ByteLen == pl.RuneLen
		for idx := range pl.Fields {
			f := &pl.Fields[idx]
			if f.EndCol <= f.StartCol {
				continue
			}
			// Omit empty filler fields from Outline to reduce noise and JSON payload by ~30%
			if f.Spec.Type == cnab.FieldFiller && cnab.IsAllSpaces(f.Raw) {
				continue
			}
			var fRange Range
			if isASCII {
				fRange = Range{
					Start: Position{Line: pl.LineNumber, Character: f.StartCol},
					End:   Position{Line: pl.LineNumber, Character: f.EndCol},
				}
			} else {
				fRange = makeLineRange(pl.Raw, pl.LineNumber, f.StartCol, f.EndCol)
			}
			sym.Children = append(sym.Children, DocumentSymbol{
				Name:           fmt.Sprintf("%s [%s]", f.Spec.Name, f.Spec.PosRange()),
				Detail:         f.Formatted,
				Kind:           fieldSymbolKind(f.Spec.Type),
				Range:          fRange,
				SelectionRange: fRange,
			})
		}
	}
	return sym
}

func fieldSymbolKind(ft cnab.FieldType) int {
	switch ft {
	case cnab.FieldNumeric, cnab.FieldIDNumeric, cnab.FieldDecimal, cnab.FieldPercent:
		return SymbolNumber
	case cnab.FieldEnum, cnab.FieldBankCode, cnab.FieldISPB, cnab.FieldMultiCode:
		return SymbolEnum
	case cnab.FieldFiller:
		return SymbolConstant
	case cnab.FieldAlpha:
		return SymbolString
	default:
		return SymbolField
	}
}
