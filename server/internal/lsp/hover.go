package lsp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

func (s *Server) handleHover(msg *RPCMessage) {
	var params TextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, nil)
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil {
		_ = s.transport.Reply(msg.ID, nil)
		return
	}
	pf := doc.Parsed
	if params.Position.Line < 0 || params.Position.Line >= len(pf.Lines) {
		_ = s.transport.Reply(msg.ID, nil)
		return
	}
	pl := &pf.Lines[params.Position.Line]
	if pl.Raw == "" || pl.Spec == nil {
		_ = s.transport.Reply(msg.ID, nil)
		return
	}

	runeCol := utf16ToRuneCol(pl.Raw, params.Position.Character)

	// Cursor on UTF-8 BOM at line 0 col 0
	if pl.HasBOM && runeCol == 0 {
		md := "### ❌ UTF-8 BOM (`U+FEFF`) `pos. 0`\n\n" +
			"Este arquivo começa com um **Byte Order Mark (BOM)** invisível de 3 bytes.\n\n" +
			"- Bancos brasileiros rejeitam arquivos CNAB com BOM (ele desloca todas as posições da Linha 1).\n" +
			"- Use **Code Action** (`Cmd+.` / `Ctrl+.`) para remover o BOM automaticamente."
		rng := makeLineRange(pl.Raw, pl.LineNumber, 0, 1)
		_ = s.transport.Reply(msg.ID, &Hover{
			Contents: MarkupContent{Kind: "markdown", Value: md},
			Range:    &rng,
		})
		return
	}

	field, fieldIdx := pl.FieldAtCol(runeCol)
	if field == nil {
		expected := pf.Layout.ExpectedWidth()
		bomOff := 0
		if pl.HasBOM {
			bomOff = 1
		}
		logicalLen := pl.RuneLen - bomOff
		if expected > 0 && logicalLen > expected && runeCol >= expected+bomOff {
			md := fmt.Sprintf(
				"### ⚠️ Excesso de caracteres na linha `pos. %03d–%03d`\n\n"+
					"- **Posição do cursor:** `%d` (linha `%d`)\n"+
					"- **Tamanho da linha:** `%d` chars (esperado exatamente **`%d`** para `%s`)\n"+
					"- **Dica:** Use **Code Action** (`Ctrl+.` / `Cmd+.`) para aparar automaticamente para %d posições.",
				expected+1, logicalLen, runeCol-bomOff+1, pl.LineNumber+1, logicalLen, expected, pf.Layout.Label(), expected,
			)
			rng := makeLineRange(pl.Raw, pl.LineNumber, expected+bomOff, pl.RuneLen)
			_ = s.transport.Reply(msg.ID, &Hover{
				Contents: MarkupContent{Kind: "markdown", Value: md},
				Range:    &rng,
			})
			return
		}
		// Cursor is right after the last character of the line (e.g. col 240 -> pos 241)
		if last, lastIdx := pl.LastNonEmptyField(); last != nil && runeCol == last.EndCol {
			md := buildFieldHoverMarkdown(pf, pl, last, lastIdx, runeCol, true)
			rng := makeLineRange(pl.Raw, pl.LineNumber, last.StartCol, last.EndCol)
			_ = s.transport.Reply(msg.ID, &Hover{
				Contents: MarkupContent{Kind: "markdown", Value: md},
				Range:    &rng,
			})
			return
		}
		_ = s.transport.Reply(msg.ID, nil)
		return
	}

	md := buildFieldHoverMarkdown(pf, pl, field, fieldIdx, runeCol, false)
	rng := makeLineRange(pl.Raw, pl.LineNumber, field.StartCol, field.EndCol)
	_ = s.transport.Reply(msg.ID, &Hover{
		Contents: MarkupContent{Kind: "markdown", Value: md},
		Range:    &rng,
	})
}

func buildFieldHoverMarkdown(pf *cnab.ParsedFile, pl *cnab.ParsedLine, f *cnab.ParsedField, idx int, cursorRune int, pastEnd bool) string {
	var b strings.Builder
	spec := f.Spec
	bomOff := 0
	if pl.HasBOM {
		bomOff = 1
	}

	// Title: Column name + exact 1-based FEBRABAN position range
	fmt.Fprintf(&b, "### %s  `pos. %s`\n\n", spec.Name, spec.PosRange())

	// Exact file coordinates + relative offset inside the column
	logicalCursor1 := cursorRune - bomOff + 1
	relOffset := cursorRune - f.StartCol + 1
	if pastEnd {
		fmt.Fprintf(&b, "**Posição no arquivo:** Linha `%d` • Colunas **`%s`** (`%d` %s) • Cursor na pos. **`%03d`** *(após o último campo)*\n\n",
			pl.LineNumber+1, spec.PosRange(), spec.Length(), plural(spec.Length(), "posição", "posições"), logicalCursor1)
	} else {
		fmt.Fprintf(&b, "**Posição no arquivo:** Linha `%d` • Colunas **`%s`** (`%d` %s) • Cursor na pos. **`%03d`** *(char `%d/%d` da coluna)*\n\n",
			pl.LineNumber+1, spec.PosRange(), spec.Length(), plural(spec.Length(), "posição", "posições"), logicalCursor1, relOffset, spec.Length())
	}

	if f.Truncated {
		fmt.Fprintf(&b, "> ⚠️ **Campo truncado:** linha termina antes da posição `%03d` (presentes `%d/%d` caracteres).\n\n",
			spec.End, len([]rune(f.Raw)), spec.Length())
	}

	// Formatted & Raw values (with explicit space visualization!)
	if f.Formatted != "" {
		fmt.Fprintf(&b, "**Valor interpretado:** **%s**\n\n", markdownInlineCode(f.Formatted))
	}
	fmt.Fprintf(&b, "**Valor bruto:** %s\n\n", formatRawVisible(f.Raw))

	// Extra decoded details (e.g. Barcode 47-digit Linha Digitável / Fator de Vencimento, or MultiCode C047/G059 list)
	if f.ExtraHover != "" {
		b.WriteString(f.ExtraHover)
	}

	// Metadata
	reqLabel := "Opcional"
	if spec.Required {
		reqLabel = "Obrigatório"
	}
	meta := []string{
		fmt.Sprintf("Picture `%s`", spec.Picture),
		fmt.Sprintf("Tipo `%s`", fieldTypeLabel(spec.Type)),
		reqLabel,
	}
	if spec.FebrabanCode != "" {
		meta = append(meta, fmt.Sprintf("Nota FEBRABAN `%s`", spec.FebrabanCode))
	}
	fmt.Fprintf(&b, "**Especificação:** %s\n\n", strings.Join(meta, " • "))

	// Context (Layout, Bank, Lot, Record)
	ctxParts := []string{pf.Layout.Label()}
	if pf.Direction != cnab.DirectionUnknown {
		ctxParts = append(ctxParts, string(pf.Direction))
	}
	if pf.BankCode != "" {
		if pf.BankName != "" {
			ctxParts = append(ctxParts, fmt.Sprintf("%s (%s)", pf.BankCode, pf.BankName))
		} else {
			ctxParts = append(ctxParts, "Banco "+pf.BankCode)
		}
	} else if pf.ISPB != "" {
		if pf.BankName != "" {
			ctxParts = append(ctxParts, fmt.Sprintf("ISPB %s (%s)", pf.ISPB, pf.BankName))
		} else {
			ctxParts = append(ctxParts, "ISPB "+pf.ISPB)
		}
	}
	if pl.LotNumber != "" && pl.LotNumber != "0000" && pl.LotNumber != "9999" {
		ctxParts = append(ctxParts, "Lote "+pl.LotNumber)
	}
	ctxParts = append(ctxParts, pl.Spec.Name)
	fmt.Fprintf(&b, "**Registro:** %s\n\n", strings.Join(ctxParts, " • "))

	// Validation status for this field (intersection includes multi-column structural errors!)
	diags := collectFieldDiagnostics(pf, pl, f)
	if len(diags) == 0 && !f.Truncated {
		b.WriteString("**Validação:** ✅ Válido\n\n")
	} else if len(diags) > 0 {
		b.WriteString("**Validação:**\n")
		for _, d := range diags {
			icon := "ℹ️"
			switch d.Severity {
			case cnab.SeverityError:
				icon = "❌"
			case cnab.SeverityWarning:
				icon = "⚠️"
			}
			fmt.Fprintf(&b, "- %s `%s`: %s\n", icon, d.Code, d.Message)
		}
		b.WriteString("\n")
	}

	// File/Lot Reconciliation Table on Headers & Trailers (always visible in Zed Hover!)
	if recon := buildReconciliationSection(pf, pl); recon != "" {
		b.WriteString(recon)
	}

	if spec.Description != "" {
		fmt.Fprintf(&b, "---\n*%s*\n\n", spec.Description)
	}

	// Neighbor columns navigator
	var nav []string
	if idx > 0 {
		prev := pl.Fields[idx-1].Spec
		nav = append(nav, fmt.Sprintf("◀ `%s [%s]`", prev.Name, prev.PosRange()))
	}
	nav = append(nav, fmt.Sprintf("**`%s [%s]`**", spec.Name, spec.PosRange()))
	if idx < len(pl.Fields)-1 {
		next := pl.Fields[idx+1].Spec
		nav = append(nav, fmt.Sprintf("`%s [%s]` ▶", next.Name, next.PosRange()))
	}
	b.WriteString(strings.Join(nav, " · "))

	return b.String()
}

func buildReconciliationSection(pf *cnab.ParsedFile, pl *cnab.ParsedLine) string {
	switch pl.RecordType {
	case "0", "A", "9", "Z":
		errs, warns := pf.CountDiagnostics()
		var b strings.Builder
		b.WriteString("**Resumo & Reconciliação do Arquivo:**\n\n")
		b.WriteString("| Indicador | Valor |\n|---|---|\n")
		fmt.Fprintf(&b, "| Registros não-vazios | `%d` |\n", pf.NonEmptyLines)
		if len(pf.Lots) > 0 {
			fmt.Fprintf(&b, "| Lotes | `%d` |\n", len(pf.Lots))
		}
		if pf.CobranCents > 0 && pf.PagamCents > 0 {
			fmt.Fprintf(&b, "| Total Cobrança | `%s` |\n", cnab.FormatCentsBRL(pf.CobranCents))
			fmt.Fprintf(&b, "| Total Pagamentos | `%s` |\n", cnab.FormatCentsBRL(pf.PagamCents))
		} else if pf.TotalCents > 0 {
			fmt.Fprintf(&b, "| Total Financeiro Calculado | `%s` |\n", cnab.FormatCentsBRL(pf.TotalCents))
		}
		fmt.Fprintf(&b, "| Diagnósticos | `%d erro(s), %d aviso(s)` |\n\n", errs, warns)
		return b.String()
	case "1", "5":
		if pf.Layout != cnab.LayoutCNAB240 {
			return ""
		}
		for _, lot := range pf.Lots {
			if lot.StartLine == pl.LineNumber || lot.TrailerLine == pl.LineNumber {
				var b strings.Builder
				fmt.Fprintf(&b, "**Reconciliação do Lote `%s` (%s):**\n\n", lot.LotNumber, lot.ServiceName)
				b.WriteString("| Métrica | Calculado | Declarado |\n|---|---|---|\n")
				declCnt := "—"
				if lot.HasTrailer {
					declCnt = fmt.Sprintf("%d", lot.DeclaredCount)
				}
				fmt.Fprintf(&b, "| Registros no Lote | `%d` | `%s` |\n", lot.RecordCount, declCnt)
				if lot.TotalCents > 0 || lot.DeclaredCents > 0 {
					declVal := "—"
					if lot.DeclaredCents > 0 {
						declVal = cnab.FormatCentsBRL(lot.DeclaredCents)
					}
					fmt.Fprintf(&b, "| Valor Total | `%s` | `%s` |\n", cnab.FormatCentsBRL(lot.TotalCents), declVal)
				}
				b.WriteString("\n")
				return b.String()
			}
		}
	}
	return ""
}

func collectFieldDiagnostics(pf *cnab.ParsedFile, pl *cnab.ParsedLine, f *cnab.ParsedField) []cnab.Diagnostic {
	var out []cnab.Diagnostic
	for _, d := range pf.Diagnostics {
		if d.Line != pl.LineNumber {
			continue
		}
		if d.FieldKey != "" {
			if d.FieldKey == f.Spec.Key {
				out = append(out, d)
			}
			continue
		}
		// Exclude whole-line encoding warnings so they don't clutter every single column hover.
		if d.Code == "CNAB004" || d.Code == "CNAB006" || d.Code == "CNAB008" {
			continue
		}
		// Half-open intersection: includes multi-column structural errors (CNAB100/101/104/106/111)!
		if d.StartCol < f.EndCol && d.EndCol > f.StartCol {
			out = append(out, d)
		}
	}
	return out
}

func fieldTypeLabel(ft cnab.FieldType) string {
	switch ft {
	case cnab.FieldNumeric:
		return "Numérico (Quantidade)"
	case cnab.FieldIDNumeric:
		return "Identificador Numérico"
	case cnab.FieldCEP:
		return "CEP (8 dígitos)"
	case cnab.FieldAlpha:
		return "Alfanumérico"
	case cnab.FieldDecimal:
		return "Monetário / Decimal"
	case cnab.FieldPercent:
		return "Percentual (%)"
	case cnab.FieldDateDDMMYYYY:
		return "Data (DDMMAAAA)"
	case cnab.FieldDateYYYYMMDD:
		return "Data (AAAAMMDD)"
	case cnab.FieldDateDDMMYY:
		return "Data (DDMMAA)"
	case cnab.FieldTimeHHMMSS:
		return "Hora (HHMMSS)"
	case cnab.FieldCPFCNPJ:
		return "CPF / CNPJ"
	case cnab.FieldBankCode:
		return "Código Banco COMPE"
	case cnab.FieldISPB:
		return "Código ISPB (8 dígitos)"
	case cnab.FieldBarcode:
		return "Código de Barras (44 dígitos)"
	case cnab.FieldPixKey:
		return "Chave Pix"
	case cnab.FieldTxID:
		return "Pix TxId"
	case cnab.FieldE2EID:
		return "Pix EndToEndId"
	case cnab.FieldMultiCode:
		return "Múltiplos Códigos (2 chars)"
	case cnab.FieldFiller:
		return "Reservado / Brancos"
	case cnab.FieldEnum:
		return "Código de Domínio"
	default:
		return string(ft)
	}
}

// formatRawVisible visualizes spaces explicitly with middle dots '·' so padding is unmistakable.
func formatRawVisible(raw string) string {
	if raw == "" {
		return "`(vazio)`"
	}
	if cnab.IsAllSpaces(raw) {
		return fmt.Sprintf("`(%d espaços em branco)`", len(raw))
	}
	if !strings.ContainsRune(raw, ' ') {
		return markdownInlineCode(raw)
	}
	vis := strings.ReplaceAll(raw, " ", "·")
	leadSpaces := len(raw) - len(strings.TrimLeft(raw, " "))
	trailSpaces := len(raw) - len(strings.TrimRight(raw, " "))
	var meta []string
	if leadSpaces > 0 {
		meta = append(meta, fmt.Sprintf("%d espaço(s) à esq.", leadSpaces))
	}
	if trailSpaces > 0 {
		meta = append(meta, fmt.Sprintf("%d espaço(s) à dir.", trailSpaces))
	}
	if len(meta) > 0 {
		return fmt.Sprintf("%s *(`·` = espaço; %s)*", markdownInlineCode(vis), strings.Join(meta, ", "))
	}
	return fmt.Sprintf("%s *(`·` = espaço)*", markdownInlineCode(vis))
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}
