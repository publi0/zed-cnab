package lsp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

func (s *Server) handleInlayHint(msg *RPCMessage) {
	var params InlayHintParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []InlayHint{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil || doc.Parsed.Layout == cnab.LayoutUnknown {
		_ = s.transport.Reply(msg.ID, []InlayHint{})
		return
	}

	s.mu.RLock()
	st := s.settings
	s.mu.RUnlock()

	if st.InlayHintsMode == "off" {
		_ = s.transport.Reply(msg.ID, []InlayHint{})
		return
	}

	pf := doc.Parsed
	startLine := max(0, params.Range.Start.Line)
	endLine := min(len(pf.Lines)-1, params.Range.End.Line)
	// Per LSP 3.17: if End.Character == 0 and End.Line > Start.Line, End.Line is exclusive.
	if params.Range.End.Line > params.Range.Start.Line && params.Range.End.Character == 0 && endLine == params.Range.End.Line {
		endLine--
	}
	if startLine > endLine {
		_ = s.transport.Reply(msg.ID, []InlayHint{})
		return
	}

	inRange := func(pos Position) bool {
		if pos.Line < params.Range.Start.Line || pos.Line > params.Range.End.Line {
			return false
		}
		if pos.Line == params.Range.Start.Line && pos.Character < params.Range.Start.Character {
			return false
		}
		if pos.Line == params.Range.End.Line && pos.Character > params.Range.End.Character {
			return false
		}
		return true
	}

	hints := make([]InlayHint, 0, (endLine-startLine+1)*4)
	for i := startLine; i <= endLine; i++ {
		pl := &pf.Lines[i]
		if pl.Raw == "" || pl.Spec == nil {
			continue
		}

		// 1. Fixed-width start-of-line record badge: e.g. "[3 SEG-P   ]"
		// Keeps column 1 vertically aligned across every line in the file!
		badgeEmittedAtZero := false
		if st.ShowLineBadge {
			pos := Position{Line: i, Character: 0}
			if inRange(pos) {
				badge := fmt.Sprintf("[%s]", pl.Spec.Badge)
				if pl.ErrorCount > 0 {
					badge = fmt.Sprintf("❌[%s]", pl.Spec.Badge)
				} else if pl.WarnCount > 0 {
					badge = fmt.Sprintf("⚠ [%s]", pl.Spec.Badge)
				}
				tip := fmt.Sprintf("**%s** (Linha %d • %d/%d chars)\n\n%s",
					pl.Spec.Name, i+1, pl.RuneLen, pl.Spec.Width, pl.Spec.Description)
				if pl.Summary != "" {
					tip += "\n\n**Resumo:** " + pl.Summary
				}
				hints = append(hints, InlayHint{
					Position:     pos,
					Label:        badge,
					Kind:         1, // Type
					PaddingRight: true,
					Tooltip:      &MarkupContent{Kind: "markdown", Value: tip},
				})
				badgeEmittedAtZero = true
			}
		}

		// 2. Column name + 1-based position hints inside the line (modes: key_fields / all_fields)
		if st.InlayHintsMode == "key_fields" || st.InlayHintsMode == "all_fields" {
			for idx := range pl.Fields {
				f := &pl.Fields[idx]
				if f.Truncated && f.Raw == "" {
					continue
				}
				if f.Spec.Type == cnab.FieldFiller {
					continue
				}
				if st.InlayHintsMode == "key_fields" && !f.Spec.Important {
					continue
				}
				// Avoid colliding two hints at exact {Line: i, Character: 0}
				u16Col := runeToUTF16Col(pl.Raw, f.StartCol)
				if u16Col == 0 && badgeEmittedAtZero {
					continue
				}
				pos := Position{Line: i, Character: u16Col}
				if !inRange(pos) {
					continue
				}
				lbl := f.Spec.ShortLabel
				if lbl == "" {
					lbl = f.Spec.Name
				}
				labelText := fmt.Sprintf("%s[%s]:", lbl, f.Spec.PosRange())
				tip := fmt.Sprintf("**%s** (`pos. %s`, %d chars)\n\n- Valor: %s\n- Bruto: %s\n- Picture: `%s`",
					f.Spec.Name, f.Spec.PosRange(), f.Spec.Length(),
					markdownInlineCode(f.Formatted), formatRawVisible(f.Raw), f.Spec.Picture)
				hints = append(hints, InlayHint{
					Position:     pos,
					Label:        labelText,
					Kind:         2, // Parameter
					PaddingLeft:  f.StartCol > 0,
					PaddingRight: false,
					Tooltip:      &MarkupContent{Kind: "markdown", Value: tip},
				})
			}
		}

		// 3. End-of-line decoded summary (O(1) using precomputed pl.ErrorCount / pl.WarnCount!)
		if st.ShowEndSummary && pl.Summary != "" {
			endU16 := runeToUTF16Col(pl.Raw, pl.RuneLen)
			pos := Position{Line: i, Character: endU16}
			if inRange(pos) {
				prefix := "│ "
				if pl.ErrorCount > 0 {
					prefix = fmt.Sprintf("│ ❌ %d erro(s) • ", pl.ErrorCount)
				} else if pl.WarnCount > 0 {
					prefix = fmt.Sprintf("│ ⚠️ %d aviso(s) • ", pl.WarnCount)
				}
				hints = append(hints, InlayHint{
					Position:    pos,
					Label:       prefix + pl.Summary,
					Kind:        1,
					PaddingLeft: true,
					Tooltip:     &MarkupContent{Kind: "markdown", Value: buildLineTooltip(pl)},
				})
			}
		}
	}

	_ = s.transport.Reply(msg.ID, hints)
}

func buildLineTooltip(pl *cnab.ParsedLine) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### %s (Linha %d)\n\n", pl.Spec.Name, pl.LineNumber+1)
	b.WriteString("| Posição | Coluna | Valor |\n|---|---|---|\n")
	shown := 0
	for _, f := range pl.Fields {
		if f.Spec.Type == cnab.FieldFiller {
			continue
		}
		if cnab.IsAllSpaces(f.Raw) && !f.Spec.Required {
			continue
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n",
			f.Spec.PosRange(),
			escapeMarkdownTableCell(f.Spec.Name),
			markdownInlineCode(escapeMarkdownTableCell(f.Formatted)))
		shown++
		if shown >= 18 {
			b.WriteString("| … | *Passe o cursor sobre qualquer coluna para detalhes completos* | |\n")
			break
		}
	}
	return b.String()
}
