package lsp

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

func (s *Server) handleCodeAction(msg *RPCMessage) {
	var params struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
		Range        Range                  `json:"range"`
		Context      struct {
			Only []string `json:"only"`
		} `json:"context"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = s.transport.Reply(msg.ID, []CodeAction{})
		return
	}
	doc := s.getDoc(params.TextDocument.URI)
	if doc == nil || doc.Parsed == nil {
		_ = s.transport.Reply(msg.ID, []CodeAction{})
		return
	}

	wantQuickFix := allowsActionKind(params.Context.Only, "quickfix")
	wantFixAll := allowsActionKind(params.Context.Only, "source.fixAll")

	pf := doc.Parsed
	actions := make([]CodeAction, 0)

	// Determine whether a specific field-level quickfix overlaps the cursor (so line-wide CNAB004 isn't also IsPreferred).
	hasSpecificFieldFix := false
	for _, d := range pf.Diagnostics {
		if d.FixKind == cnab.FixNone || d.Code == "CNAB004" {
			continue
		}
		if cursorIntersectsRange(params.Range, diagRange(pf, d)) {
			hasSpecificFieldFix = true
			break
		}
	}

	if wantQuickFix {
		for _, d := range pf.Diagnostics {
			if d.FixKind == cnab.FixNone {
				continue
			}
			dRng := diagRange(pf, d)
			if !cursorIntersectsRange(params.Range, dRng) {
				continue
			}
			edit, ok := buildFixEdit(pf, d)
			if !ok {
				continue
			}
			title := d.FixTitle
			if title == "" {
				title = fmt.Sprintf("Corrigir %s", d.Code)
			}
			lspDiag := LSPDiagnostic{
				Range:    dRng,
				Severity: int(d.Severity),
				Code:     d.Code,
				Source:   "cnab",
				Message:  d.Message,
			}
			preferred := true
			if d.Code == "CNAB004" && hasSpecificFieldFix {
				preferred = false
			}
			actions = append(actions, CodeAction{
				Title:       title,
				Kind:        "quickfix",
				Diagnostics: []LSPDiagnostic{lspDiag},
				IsPreferred: preferred,
				Edit: &WorkspaceEdit{
					Changes: map[string][]TextEdit{
						doc.URI: {edit},
					},
				},
			})
		}
	}

	// Build a single clean, composed per-line "Fix All" edit set (handles adjacent fields + CNAB004 + BOM + pad/trim in ONE pass!).
	if wantFixAll {
		fixAllEdits, fixedCount := buildComposedFixAllEdits(pf)
		if fixedCount >= 1 && len(fixAllEdits) > 0 {
			actions = append(actions, CodeAction{
				Title: fmt.Sprintf("CNAB: Corrigir automaticamente %d problema(s) no arquivo", fixedCount),
				Kind:  "source.fixAll",
				Edit: &WorkspaceEdit{
					Changes: map[string][]TextEdit{
						doc.URI: fixAllEdits,
					},
				},
			})
		}
	}

	_ = s.transport.Reply(msg.ID, actions)
}

func allowsActionKind(only []string, kind string) bool {
	if len(only) == 0 {
		return true
	}
	for _, k := range only {
		if k == kind || strings.HasPrefix(kind, k+".") || k == "source" && strings.HasPrefix(kind, "source.") {
			return true
		}
	}
	return false
}

// buildComposedFixAllEdits composes all auto-fixable diagnostics per line in memory,
// emitting at most 1 clean non-overlapping TextEdit per affected line.
func buildComposedFixAllEdits(pf *cnab.ParsedFile) ([]TextEdit, int) {
	byLine := make(map[int][]cnab.Diagnostic)
	for _, d := range pf.Diagnostics {
		if d.FixKind == cnab.FixNone {
			continue
		}
		if d.Line < 0 || d.Line >= len(pf.Lines) {
			continue
		}
		byLine[d.Line] = append(byLine[d.Line], d)
	}
	if len(byLine) == 0 {
		return nil, 0
	}

	lineNums := make([]int, 0, len(byLine))
	for ln := range byLine {
		lineNums = append(lineNums, ln)
	}
	sort.Ints(lineNums)

	edits := make([]TextEdit, 0, len(lineNums))
	fixedCount := 0

	for _, ln := range lineNums {
		pl := &pf.Lines[ln]
		diags := byLine[ln]
		buf := []rune(pl.Raw)
		lineFixes := 0

		// Step 1: Apply non-overlapping same-length field replacements (adjacent [17,23) and [23,29) do NOT overlap!).
		type span struct{ s, e int }
		var applied []span
		for _, d := range diags {
			if d.FixKind != cnab.FixZeroPadNumeric && d.FixKind != cnab.FixReplaceFieldValue &&
				!(d.FixKind == cnab.FixNormalizeASCII && d.FieldKey != "") {
				continue
			}
			if d.StartCol < 0 || d.EndCol > len(buf) || d.EndCol <= d.StartCol {
				continue
			}
			repl := []rune(d.FixValue)
			if len(repl) != d.EndCol-d.StartCol {
				continue
			}
			conflict := false
			for _, sp := range applied {
				// Strict half-open overlap check: [a,b) overlaps [c,d) iff a < d && c < b
				if d.StartCol < sp.e && sp.s < d.EndCol {
					conflict = true
					break
				}
			}
			if conflict {
				continue
			}
			copy(buf[d.StartCol:d.EndCol], repl)
			applied = append(applied, span{d.StartCol, d.EndCol})
			lineFixes++
		}

		// Step 2: Apply line-wide ASCII normalization (CNAB004) column-by-column preserving exact fixed widths.
		hasLineASCII := false
		for _, d := range diags {
			if d.FixKind == cnab.FixNormalizeASCII && d.FieldKey == "" {
				hasLineASCII = true
				break
			}
		}
		if hasLineASCII {
			// Preserve leading BOM for Step 3 so BOM removal accounts for it cleanly
			if len(buf) > 0 && buf[0] == '\uFEFF' {
				norm := []rune(cnab.NormalizeLineASCIIBySpec(pl.Spec, string(buf[1:]), len(buf)-1))
				buf = append([]rune{'\uFEFF'}, norm...)
			} else {
				buf = []rune(cnab.NormalizeLineASCIIBySpec(pl.Spec, string(buf), len(buf)))
			}
			lineFixes++
		}

		// Step 3: Apply BOM removal (CNAB007) if present.
		for _, d := range diags {
			if d.FixKind == cnab.FixRemoveBOM && len(buf) > 0 && buf[0] == '\uFEFF' {
				buf = buf[1:]
				lineFixes++
				break
			}
		}

		// Step 4: Apply line length pad or trim (CNAB002 / CNAB003).
		for _, d := range diags {
			if d.FixKind == cnab.FixPadLine && d.ExpectedLen > len(buf) {
				pad := make([]rune, d.ExpectedLen-len(buf))
				for idx := range pad {
					pad[idx] = ' '
				}
				buf = append(buf, pad...)
				lineFixes++
				break
			}
			if d.FixKind == cnab.FixTrimLine && d.ExpectedLen > 0 && len(buf) > d.ExpectedLen {
				buf = buf[:d.ExpectedLen]
				lineFixes++
				break
			}
		}

		newLine := string(buf)
		if newLine != pl.Raw && lineFixes > 0 {
			edits = append(edits, TextEdit{
				Range:   makeLineRange(pl.Raw, ln, 0, pl.RuneLen),
				NewText: newLine,
			})
			fixedCount += lineFixes
		}
	}

	return edits, fixedCount
}

func buildFixEdit(pf *cnab.ParsedFile, d cnab.Diagnostic) (TextEdit, bool) {
	if d.Line < 0 || d.Line >= len(pf.Lines) {
		return TextEdit{}, false
	}
	pl := &pf.Lines[d.Line]
	switch d.FixKind {
	case cnab.FixRemoveBOM:
		if !pl.HasBOM || pl.RuneLen < 1 {
			return TextEdit{}, false
		}
		return TextEdit{
			Range:   makeLineRange(pl.Raw, d.Line, 0, 1),
			NewText: "",
		}, true

	case cnab.FixPadLine:
		bomOff := 0
		if pl.HasBOM {
			bomOff = 1
		}
		missing := d.ExpectedLen - (pl.RuneLen - bomOff)
		if missing <= 0 {
			return TextEdit{}, false
		}
		endU16 := runeToUTF16Col(pl.Raw, pl.RuneLen)
		return TextEdit{
			Range: Range{
				Start: Position{Line: d.Line, Character: endU16},
				End:   Position{Line: d.Line, Character: endU16},
			},
			NewText: strings.Repeat(" ", missing),
		}, true

	case cnab.FixTrimLine:
		bomOff := 0
		if pl.HasBOM {
			bomOff = 1
		}
		target := d.ExpectedLen + bomOff
		if d.ExpectedLen <= 0 || pl.RuneLen <= target {
			return TextEdit{}, false
		}
		return TextEdit{
			Range:   makeLineRange(pl.Raw, d.Line, target, pl.RuneLen),
			NewText: "",
		}, true

	case cnab.FixZeroPadNumeric, cnab.FixReplaceFieldValue, cnab.FixNormalizeASCII:
		if d.EndCol < d.StartCol {
			return TextEdit{}, false
		}
		// Universal fixed-width safety invariant: a replacement fix MUST preserve exact rune width
		// so it can never shrink/expand a fixed-width CNAB column or shift downstream positions!
		if len([]rune(d.FixValue)) != d.EndCol-d.StartCol {
			return TextEdit{}, false
		}
		return TextEdit{
			Range:   makeLineRange(pl.Raw, d.Line, d.StartCol, d.EndCol),
			NewText: d.FixValue,
		}, true
	default:
		return TextEdit{}, false
	}
}

func diagRange(pf *cnab.ParsedFile, d cnab.Diagnostic) Range {
	lineText := ""
	if d.Line >= 0 && d.Line < len(pf.Lines) {
		lineText = pf.Lines[d.Line].Raw
	}
	return makeLineRange(lineText, d.Line, d.StartCol, d.EndCol)
}

// cursorIntersectsRange is inclusive at boundaries so a zero-width cursor standing at the start/end of a diagnostic triggers its quickfix.
func cursorIntersectsRange(cursor, diag Range) bool {
	if cursor.End.Line < diag.Start.Line || diag.End.Line < cursor.Start.Line {
		return false
	}
	if cursor.End.Line == diag.Start.Line && cursor.End.Character < diag.Start.Character {
		return false
	}
	if diag.End.Line == cursor.Start.Line && diag.End.Character < cursor.Start.Character {
		return false
	}
	return true
}
