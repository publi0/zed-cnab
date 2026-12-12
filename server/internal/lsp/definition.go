package lsp

import (
	"encoding/json"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// handleDefinition enables `gd` (Go to Definition) between related CNAB records:
//   - CNAB 240: Seg Q/R/S/Y -> parent Seg P; Seg U -> Seg T; Seg B/C -> Seg A; Seg J-52 -> Seg J;
//     Seg W/Z -> parent N/O/A/J; Trailer de Lote (5) -> Header de Lote (1); Trailer Arquivo (9) -> Header Arquivo (0).
//   - CNAB 750: Reg 2/3/4/5 -> Reg 1 with matching TxId; Trailer (9) -> Header (0).
//   - CNAB 400: Reg 2/3/4/5 -> preceding Reg 1/7 (or matching Nosso Número); Trailer (9) -> Header (0).
//   - CNAB 150: Trailer (Z) -> Header (A).
func (s *Server) handleDefinition(msg *RPCMessage) {
	var params TextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || params.Position.Line < 0 || params.Position.Line >= len(doc.Parsed.Lines) {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}

	pf := doc.Parsed
	lineIdx := params.Position.Line
	pl := &pf.Lines[lineIdx]
	if pl.Raw == "" || pl.Spec == nil {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}

	targetLine := findDefinitionLine(pf, lineIdx)
	if targetLine < 0 || targetLine == lineIdx || targetLine >= len(pf.Lines) {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	tpl := &pf.Lines[targetLine]
	_ = s.transport.Reply(msg.ID, []Location{
		{
			URI:   doc.URI,
			Range: makeLineRange(tpl.Raw, targetLine, 0, min(tpl.RuneLen, 14)),
		},
	})
}

func findDefinitionLine(pf *cnab.ParsedFile, lineIdx int) int {
	pl := &pf.Lines[lineIdx]
	switch pf.Layout {
	case cnab.LayoutCNAB240:
		switch pl.RecordType {
		case "9":
			for i := 0; i < lineIdx; i++ {
				if pf.Lines[i].RecordType == "0" {
					return i
				}
			}
		case "5":
			for i := lineIdx - 1; i >= 0; i-- {
				if pf.Lines[i].RecordType == "1" && pf.Lines[i].LotNumber == pl.LotNumber {
					return i
				}
			}
		case "3":
			switch pl.Segment {
			case "Q", "R", "S", "Y", "Y03":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "P", "T")
			case "U":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "T")
			case "B", "C":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "A")
			case "J52":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "J")
			case "W":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "N", "O")
			case "Z":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "A", "J", "N", "O")
			case "H":
				return findPrevSegmentInLot(pf, lineIdx, pl.LotNumber, "G")
			default:
				// From primary segment, jump to Header de Lote
				for i := lineIdx - 1; i >= 0; i-- {
					if pf.Lines[i].RecordType == "1" && pf.Lines[i].LotNumber == pl.LotNumber {
						return i
					}
				}
			}
		}

	case cnab.LayoutCNAB750:
		switch pl.RecordType {
		case "9":
			for i := 0; i < lineIdx; i++ {
				if pf.Lines[i].RecordType == "0" {
					return i
				}
			}
		case "2", "3", "4", "5":
			if tx := pl.Field("txid"); tx != nil {
				want := strings.TrimSpace(tx.Raw)
				if want != "" {
					for i := 0; i < len(pf.Lines); i++ {
						if pf.Lines[i].RecordType == "1" {
							if tx1 := pf.Lines[i].Field("txid"); tx1 != nil && strings.TrimSpace(tx1.Raw) == want {
								return i
							}
						}
					}
				}
			}
		}

	case cnab.LayoutCNAB400:
		switch pl.RecordType {
		case "9":
			for i := 0; i < lineIdx; i++ {
				if pf.Lines[i].RecordType == "0" {
					return i
				}
			}
		case "2", "3", "4", "5":
			for i := lineIdx - 1; i >= 0; i-- {
				if pf.Lines[i].RecordType == "1" || pf.Lines[i].RecordType == "7" {
					return i
				}
			}
		}

	case cnab.LayoutCNAB150:
		if pl.RecordType == "Z" {
			for i := 0; i < lineIdx; i++ {
				if pf.Lines[i].RecordType == "A" {
					return i
				}
			}
		}
	}
	return -1
}

func findPrevSegmentInLot(pf *cnab.ParsedFile, fromLine int, lot string, targets ...string) int {
	for i := fromLine - 1; i >= 0; i-- {
		cand := &pf.Lines[i]
		if cand.RecordType == "1" || cand.RecordType == "0" {
			break
		}
		if cand.RecordType == "3" && cand.LotNumber == lot {
			for _, t := range targets {
				if cand.Segment == t {
					return i
				}
			}
		}
	}
	return -1
}

// handleReferences enables `gr` (Find All References) on Nosso Número, TxId, or Lote de Serviço across the file!
func (s *Server) handleReferences(msg *RPCMessage) {
	var params TextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || params.Position.Line < 0 || params.Position.Line >= len(doc.Parsed.Lines) {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	pf := doc.Parsed
	pl := &pf.Lines[params.Position.Line]
	if pl.Raw == "" || pl.Spec == nil {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	runeCol := utf16ToRuneCol(pl.Raw, params.Position.Character)
	f, _ := pl.FieldAtCol(runeCol)
	if f == nil {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}

	key := f.Spec.Key
	if key != "nosso_numero" && key != "txid" && key != "lote_servico" && key != "numero_documento" {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}
	want := strings.TrimSpace(f.Raw)
	if want == "" || cnab.IsAllZeros(want) {
		_ = s.transport.Reply(msg.ID, []Location{})
		return
	}

	locs := make([]Location, 0)
	for i := range pf.Lines {
		cand := &pf.Lines[i]
		if cand.Spec == nil {
			continue
		}
		if cf := cand.Field(key); cf != nil && strings.TrimSpace(cf.Raw) == want {
			locs = append(locs, Location{
				URI:   doc.URI,
				Range: makeLineRange(cand.Raw, i, cf.StartCol, cf.EndCol),
			})
		}
	}
	_ = s.transport.Reply(msg.ID, locs)
}
