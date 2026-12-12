package lsp

import (
	"encoding/json"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

// SemanticTokenTypes maps CNAB column categories to distinct, universally themed LSP token types.
var SemanticTokenTypes = []string{
	"keyword",    // 0: SemKeyword (record type, segment)
	"namespace",  // 1: SemNamespace (bank, agency, account, lot)
	"number",     // 2: SemNumber (values, quantities, sequences)
	"string",     // 3: SemString (names, addresses, messages)
	"type",       // 4: SemType (dates, times)
	"variable",   // 5: SemVariable (CPF/CNPJ, Nosso Número, Barcode, Pix key, TxId)
	"enumMember", // 6: SemEnum (domain codes: movimento, espécie, carteira)
	"comment",    // 7: SemComment (filler / brancos / uso FEBRABAN — dimmed cleanly without strikethrough!)
	"operator",   // 8: SemOperator (check digits DV/DAC)
	"property",   // 9: SemProperty (alternate high-contrast color for adjacent same-category columns!)
}

var SemanticTokenModifiers = []string{
	"readonly",     // bit 0: subtle alternate flag
	"modification", // bit 1: field with validation error
}

// Cap full-file semantic tokens above this line count (Zed uses semanticTokens/range for visible viewport!).
const maxFullSemanticTokenLines = 5000

func (s *Server) handleSemanticTokensFull(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, SemanticTokens{Data: []int{}})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown {
		_ = s.transport.Reply(msg.ID, SemanticTokens{Data: []int{}})
		return
	}
	endLine := len(doc.Parsed.Lines) - 1
	if endLine >= maxFullSemanticTokenLines {
		endLine = maxFullSemanticTokenLines - 1
	}
	_ = s.transport.Reply(msg.ID, encodeSemanticTokens(doc.Parsed, 0, endLine))
}

func (s *Server) handleSemanticTokensRange(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
		Range        Range                  `json:"range"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, SemanticTokens{Data: []int{}})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown {
		_ = s.transport.Reply(msg.ID, SemanticTokens{Data: []int{}})
		return
	}
	startLine := max(0, params.Range.Start.Line)
	endLine := min(len(doc.Parsed.Lines)-1, params.Range.End.Line)
	_ = s.transport.Reply(msg.ID, encodeSemanticTokens(doc.Parsed, startLine, endLine))
}

func encodeSemanticTokens(pf *cnab.ParsedFile, startLine, endLine int) SemanticTokens {
	if startLine > endLine || len(pf.Lines) == 0 {
		return SemanticTokens{Data: []int{}}
	}
	estLines := endLine - startLine + 1
	data := make([]int, 0, estLines*32*5)
	prevLine := 0
	prevStart := 0

	for i := startLine; i <= endLine; i++ {
		pl := &pf.Lines[i]
		if pl.Raw == "" || pl.Spec == nil {
			continue
		}
		isASCII := pl.ByteLen == pl.RuneLen
		prevTokenType := -1

		for fIdx := range pl.Fields {
			f := &pl.Fields[fIdx]
			if f.EndCol <= f.StartCol {
				continue
			}
			var u16Start, u16End int
			if isASCII {
				u16Start = f.StartCol
				u16End = f.EndCol
			} else {
				u16Start = runeToUTF16Col(pl.Raw, f.StartCol)
				u16End = runeToUTF16Col(pl.Raw, f.EndCol)
			}
			length := u16End - u16Start
			if length <= 0 {
				continue
			}

			tokenType := int(f.Spec.Semantic)
			if tokenType < 0 || tokenType >= len(SemanticTokenTypes) {
				tokenType = int(cnab.SemString)
			}

			// Alternate visually distinct token types whenever two adjacent non-filler columns share the same color
			// (e.g., 8 consecutive monetary columns in Segmento U or 9 in CNAB 400 Retorno!).
			if tokenType != int(cnab.SemComment) && tokenType == prevTokenType {
				tokenType = alternateContrastToken(tokenType)
			}
			prevTokenType = tokenType

			deltaLine := i - prevLine
			deltaStart := u16Start
			if deltaLine == 0 {
				deltaStart = u16Start - prevStart
			}

			modifiers := 0
			if fIdx%2 == 1 {
				modifiers |= 1 << 0 // readonly
			}
			if f.HasErrors() {
				modifiers |= 1 << 1 // modification
			}

			data = append(data, deltaLine, deltaStart, length, tokenType, modifiers)
			prevLine = i
			prevStart = u16Start
		}
	}

	return SemanticTokens{Data: data}
}

func alternateContrastToken(tok int) int {
	switch cnab.SemanticCategory(tok) {
	case cnab.SemNumber:
		return int(cnab.SemProperty) // number <-> property (contrasts clearly across all Zed themes!)
	case cnab.SemString:
		return int(cnab.SemVariable) // string <-> variable
	case cnab.SemNamespace:
		return int(cnab.SemType) // namespace <-> type
	case cnab.SemVariable:
		return int(cnab.SemProperty)
	case cnab.SemEnum:
		return int(cnab.SemKeyword)
	case cnab.SemType:
		return int(cnab.SemProperty)
	default:
		return int(cnab.SemProperty)
	}
}
