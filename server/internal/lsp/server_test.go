package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/publi0/zed-cnab/server/internal/cnab"
)

type testClient struct {
	t      *testing.T
	pw     *io.PipeWriter
	msgs   chan *RPCMessage
	nextID int
	done   chan error
}

func startTestServer(t *testing.T) *testClient {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()

	srv := NewServer(inR, outW)
	done := make(chan error, 1)
	go func() {
		err := srv.Run()
		_ = outW.Close()
		done <- err
	}()

	msgs := make(chan *RPCMessage, 128)
	tr := NewTransport(outR, inW)
	go func() {
		defer close(msgs)
		for {
			msg, err := tr.Read()
			if err != nil {
				return
			}
			msgs <- msg
		}
	}()

	return &testClient{
		t:    t,
		pw:   inW,
		msgs: msgs,
		done: done,
	}
}

func (c *testClient) send(msg any) {
	c.t.Helper()
	data, err := json.Marshal(msg)
	if err != nil {
		c.t.Fatalf("marshal: %v", err)
	}
	frame := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(data), data)
	if _, err := io.WriteString(c.pw, frame); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

func (c *testClient) call(method string, params any) *RPCMessage {
	c.t.Helper()
	c.nextID++
	id := c.nextID
	rawParams, _ := json.Marshal(params)
	c.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  json.RawMessage(rawParams),
	})
	for msg := range c.msgs {
		// Skip async notifications like publishDiagnostics while awaiting reply
		if len(msg.ID) == 0 {
			continue
		}
		return msg
	}
	c.t.Fatalf("channel closed waiting for %s", method)
	return nil
}

func (c *testClient) notify(method string, params any) {
	c.t.Helper()
	rawParams, _ := json.Marshal(params)
	c.send(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  json.RawMessage(rawParams),
	})
}

func (c *testClient) close() {
	c.t.Helper()
	_ = c.call("shutdown", nil)
	c.notify("exit", nil)
	_ = c.pw.Close()
	if err := <-c.done; err != nil {
		c.t.Fatalf("server exited with error: %v", err)
	}
}

func sampleCNAB240(withErrors bool) string {
	pad := func(s string, n int) string {
		if len(s) >= n {
			return s[:n]
		}
		return s + strings.Repeat(" ", n-len(s))
	}
	// Header de Arquivo (240)
	h0 := pad("34100000         211222333000181"+strings.Repeat(" ", 20)+"01234 0000001234561 "+pad("ACME TECNOLOGIA LTDA", 30)+pad("ITAU UNIBANCO SA", 30)+strings.Repeat(" ", 10)+"11112202614300000000110300000", 240)
	// Header de Lote Cobrança (240)
	h1 := pad("34100011R01  060 2011222333000181"+strings.Repeat(" ", 20)+"01234 0000001234561 "+pad("ACME TECNOLOGIA LTDA", 30)+strings.Repeat(" ", 80)+"000000011112202600000000", 240)
	// Segmento P (240)
	venc := "25122026"
	seqP := "00001"
	if withErrors {
		venc = "31022026" // Invalid date (Feb 31)
		seqP = "00009"    // Wrong sequence
	}
	segP := "34100013" + seqP + "P 01" + "01234 0000001234561 " + pad("109000001234", 20) + "11122" + pad("NF-2026-001", 15) + venc + "000000000125050" + "00000 02N111220263" + strings.Repeat("0", 77) + pad("USO-EMP-001", 25) + "3002000090000000000 "
	// Segmento Q (240)
	cpf := "000052998224725"
	if withErrors {
		cpf = "000052998224726" // Invalid CPF check digit
	}
	segQ := "3410001300002Q 011" + cpf + pad("MARIA SILVA SANTOS", 40) + pad("AV PAULISTA 1000", 40) + pad("BELA VISTA", 15) + "01310100" + pad("SAO PAULO", 15) + "SP0" + strings.Repeat("0", 15) + strings.Repeat(" ", 40) + "000" + strings.Repeat(" ", 28)
	// Trailer de Lote (240)
	qtdLote := "000004"
	if withErrors {
		qtdLote = "000099" // Wrong count
	}
	t5 := pad("34100015         "+qtdLote+"000001"+"00000000000125050"+"000000000000000000000000000000000000000000000000000000000000000000000        ", 240)
	// Trailer de Arquivo (240)
	t9 := pad("34199999         000001000006000000", 240)

	return strings.Join([]string{h0, h1, segP, segQ, t5, t9}, "\r\n") + "\r\n"
}

func TestLSPEndToEndAllFeatures(t *testing.T) {
	client := startTestServer(t)
	defer client.close()

	// 0. Pre-initialize request MUST return -32002 ServerNotInitialized per LSP 3.17
	preInit := client.call("textDocument/hover", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: "file:///tmp/pre.rem"},
		Position:     Position{Line: 0, Character: 0},
	})
	if preInit.Error == nil || preInit.Error.Code != -32002 {
		t.Fatalf("expected -32002 ServerNotInitialized before initialize, got %+v", preInit)
	}

	// 1. Initialize + verify serverInfo.version matches ServerVersion!
	initResp := client.call("initialize", map[string]any{
		"processId":    nil,
		"rootUri":      "file:///tmp",
		"capabilities": map[string]any{},
		"initializationOptions": map[string]any{
			"inlayHintsMode": "key_fields",
			"showEndSummary": true,
			"showLineBadge":  true,
			"strictAscii":    true,
		},
	})
	if initResp.Error != nil {
		t.Fatalf("initialize error: %+v", initResp.Error)
	}
	var initResult struct {
		ServerInfo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	_ = json.Unmarshal(initResp.Result, &initResult)
	if initResult.ServerInfo.Version != ServerVersion {
		t.Fatalf("serverInfo.version %q != ServerVersion %q", initResult.ServerInfo.Version, ServerVersion)
	}
	client.notify("initialized", map[string]any{})

	// 2. Open valid CNAB 240 file
	uri := "file:///tmp/remessa.rem"
	text := sampleCNAB240(false)
	client.notify("textDocument/didOpen", map[string]any{
		"textDocument": TextDocumentItem{
			URI:        uri,
			LanguageID: "cnab",
			Version:    1,
			Text:       text,
		},
	})

	// 3. Pull diagnostics -> must be 0 errors!
	diagResp := client.call("textDocument/diagnostic", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ := json.Marshal(diagResp.Result)
	var diagReport struct {
		Kind  string          `json:"kind"`
		Items []LSPDiagnostic `json:"items"`
	}
	_ = json.Unmarshal(rawBytes, &diagReport)
	if len(diagReport.Items) != 0 {
		t.Fatalf("expected 0 diagnostics on valid CNAB240, got %+v", diagReport.Items)
	}

	// 4. Hover on Valor Nominal do Título (line 2, col 90 -> 1-based pos 91 inside 086-100)
	hoverResp := client.call("textDocument/hover", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 2, Character: 90},
	})
	rawBytes, _ = json.Marshal(hoverResp.Result)
	var hover Hover
	_ = json.Unmarshal(rawBytes, &hover)
	if !strings.Contains(hover.Contents.Value, "Valor Nominal do Título") ||
		!strings.Contains(hover.Contents.Value, "086–100") ||
		!strings.Contains(hover.Contents.Value, "R$ 1.250,50") {
		t.Fatalf("unexpected hover content:\n%s", hover.Contents.Value)
	}
	if hover.Range == nil || hover.Range.Start.Character != 85 || hover.Range.End.Character != 100 {
		t.Fatalf("unexpected hover range: %+v", hover.Range)
	}

	// 5. Inlay Hints
	inlayResp := client.call("textDocument/inlayHint", InlayHintParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Range:        Range{Start: Position{Line: 0, Character: 0}, End: Position{Line: 5, Character: 240}},
	})
	rawBytes, _ = json.Marshal(inlayResp.Result)
	var hints []InlayHint
	_ = json.Unmarshal(rawBytes, &hints)
	if len(hints) < 10 {
		t.Fatalf("expected rich inlay hints, got only %d", len(hints))
	}
	foundValorHint := false
	for _, h := range hints {
		if h.Position.Line == 2 && strings.Contains(h.Label, "Valor[086–100]:") {
			foundValorHint = true
		}
	}
	if !foundValorHint {
		t.Fatalf("expected Valor[086–100]: inlay hint on line 2, got %+v", hints)
	}

	// 6. Document Symbols + verify strict LSP range containment invariant!
	symResp := client.call("textDocument/documentSymbol", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ = json.Marshal(symResp.Result)
	var syms []DocumentSymbol
	_ = json.Unmarshal(rawBytes, &syms)
	if len(syms) != 3 { // Header 0, Lote 0001, Trailer 9
		t.Fatalf("expected 3 top-level symbols (Header, Lote, Trailer), got %d", len(syms))
	}
	var checkSym func(parent *Range, s DocumentSymbol)
	checkSym = func(parent *Range, s DocumentSymbol) {
		if !rangeContains(s.Range, s.SelectionRange) {
			t.Errorf("symbol %q selectionRange %+v not inside range %+v", s.Name, s.SelectionRange, s.Range)
		}
		if parent != nil && !rangeContains(*parent, s.Range) {
			t.Errorf("child symbol %q range %+v not inside parent %+v", s.Name, s.Range, *parent)
		}
		for _, ch := range s.Children {
			r := s.Range
			checkSym(&r, ch)
		}
	}
	for _, s := range syms {
		checkSym(nil, s)
	}

	// 7. Semantic Tokens + verify monotonic non-negative deltas!
	tokResp := client.call("textDocument/semanticTokens/full", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ = json.Marshal(tokResp.Result)
	var toks SemanticTokens
	_ = json.Unmarshal(rawBytes, &toks)
	if len(toks.Data) == 0 || len(toks.Data)%5 != 0 {
		t.Fatalf("invalid semantic tokens length: %d", len(toks.Data))
	}
	for i := 0; i < len(toks.Data); i += 5 {
		if toks.Data[i] < 0 || toks.Data[i+1] < 0 || toks.Data[i+2] <= 0 {
			t.Fatalf("invalid semantic token tuple at %d: %v", i, toks.Data[i:i+5])
		}
	}

	// 8. Document Highlight
	hlResp := client.call("textDocument/documentHighlight", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 2, Character: 88},
	})
	rawBytes, _ = json.Marshal(hlResp.Result)
	var hls []DocumentHighlight
	_ = json.Unmarshal(rawBytes, &hls)
	if len(hls) != 1 || hls[0].Range.Start.Character != 85 || hls[0].Range.End.Character != 100 {
		t.Fatalf("unexpected document highlight: %+v", hls)
	}

	// 9. Selection Range (field -> line -> lot -> file)
	selResp := client.call("textDocument/selectionRange", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"positions":    []Position{{Line: 2, Character: 88}},
	})
	rawBytes, _ = json.Marshal(selResp.Result)
	var sels []SelectionRange
	_ = json.Unmarshal(rawBytes, &sels)
	if len(sels) != 1 || sels[0].Parent == nil || sels[0].Parent.Parent == nil || sels[0].Parent.Parent.Parent == nil {
		t.Fatalf("expected 4-level selection range (field->line->lot->file), got %+v", sels)
	}

	// 10. Folding Range (Lote 0001 + P/Q group)
	foldResp := client.call("textDocument/foldingRange", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ = json.Marshal(foldResp.Result)
	var folds []FoldingRange
	_ = json.Unmarshal(rawBytes, &folds)
	if len(folds) < 2 {
		t.Fatalf("expected at least 2 folding ranges (lot + P/Q group), got %+v", folds)
	}

	// 11. Completion on Banco (pos 1-3 -> 0-based col 1) with exact fixed-width replacement
	compResp := client.call("textDocument/completion", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 0, Character: 1},
	})
	rawBytes, _ = json.Marshal(compResp.Result)
	var comp CompletionList
	_ = json.Unmarshal(rawBytes, &comp)
	if len(comp.Items) < 50 {
		t.Fatalf("expected bank completions, got %d", len(comp.Items))
	}
	for _, item := range comp.Items {
		if item.TextEdit == nil || len(item.TextEdit.NewText) != 3 {
			t.Fatalf("expected exact 3-char fixed-width TextEdit, got %+v", item.TextEdit)
		}
	}

	// 12. CodeLens
	lensResp := client.call("textDocument/codeLens", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ = json.Marshal(lensResp.Result)
	var lenses []CodeLens
	_ = json.Unmarshal(rawBytes, &lenses)
	if len(lenses) != 2 || !strings.Contains(lenses[0].Command.Title, "CNAB 240") {
		t.Fatalf("unexpected code lenses: %+v", lenses)
	}

	// 13. Update document with errors -> verify diagnostics & Code Actions!
	client.notify("textDocument/didChange", map[string]any{
		"textDocument": VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		"contentChanges": []map[string]string{
			{"text": sampleCNAB240(true)},
		},
	})
	diagResp2 := client.call("textDocument/diagnostic", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	rawBytes, _ = json.Marshal(diagResp2.Result)
	_ = json.Unmarshal(rawBytes, &diagReport)
	if len(diagReport.Items) < 4 {
		t.Fatalf("expected at least 4 errors (seq, date, cpf, trailer count), got %+v", diagReport.Items)
	}

	// Request code actions on Trailer de Lote (line 4) -> should suggest fixing qtd_registros_lote to 000004!
	caResp := client.call("textDocument/codeAction", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"range":        Range{Start: Position{Line: 4, Character: 17}, End: Position{Line: 4, Character: 23}},
	})
	rawBytes, _ = json.Marshal(caResp.Result)
	var actions []CodeAction
	_ = json.Unmarshal(rawBytes, &actions)
	foundFix := false
	for _, a := range actions {
		if a.Kind == "quickfix" && strings.Contains(a.Title, "000004") {
			foundFix = true
		}
	}
	if !foundFix {
		t.Fatalf("expected quickfix to update lot record count to 000004, got %+v", actions)
	}
}

func rangeContains(outer, inner Range) bool {
	if inner.Start.Line < outer.Start.Line || inner.End.Line > outer.End.Line {
		return false
	}
	if inner.Start.Line == outer.Start.Line && inner.Start.Character < outer.Start.Character {
		return false
	}
	if inner.End.Line == outer.End.Line && inner.End.Character > outer.End.Character {
		return false
	}
	return true
}

func BenchmarkParse10000LinesCNAB240(b *testing.B) {
	sample := sampleCNAB240(false)
	parts := strings.Split(strings.TrimSpace(sample), "\r\n")
	var buf bytes.Buffer
	buf.WriteString(parts[0] + "\r\n")
	buf.WriteString(parts[1] + "\r\n")
	for i := 0; i < 4998; i++ {
		buf.WriteString(parts[2] + "\r\n")
		buf.WriteString(parts[3] + "\r\n")
	}
	buf.WriteString(parts[4] + "\r\n")
	buf.WriteString(parts[5] + "\r\n")
	big := buf.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf := cnab.Parse(big, cnab.ParseOptions{StrictASCII: true})
		if pf.NonEmptyLines != 10000 {
			b.Fatalf("expected 10000 lines, got %d", pf.NonEmptyLines)
		}
	}
}

// applyTextEdits applies LSP TextEdits (sorted bottom-to-top) to a document string for E2E verification.
func applyTextEdits(text string, edits []TextEdit) string {
	sorted := append([]TextEdit(nil), edits...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Range.Start.Line != sorted[j].Range.Start.Line {
			return sorted[i].Range.Start.Line > sorted[j].Range.Start.Line
		}
		return sorted[i].Range.Start.Character > sorted[j].Range.Start.Character
	})
	lines := strings.Split(text, "\n")
	for _, ed := range sorted {
		l := ed.Range.Start.Line
		if l < 0 || l >= len(lines) || ed.Range.End.Line != l {
			continue
		}
		hasCR := strings.HasSuffix(lines[l], "\r")
		clean := strings.TrimRight(lines[l], "\r")
		startRune := utf16ToRuneCol(clean, ed.Range.Start.Character)
		endRune := utf16ToRuneCol(clean, ed.Range.End.Character)
		r := []rune(clean)
		if startRune > len(r) {
			startRune = len(r)
		}
		if endRune > len(r) {
			endRune = len(r)
		}
		updated := string(r[:startRune]) + ed.NewText + string(r[endRune:])
		if hasCR {
			updated += "\r"
		}
		lines[l] = updated
	}
	return strings.Join(lines, "\n")
}

func TestFixAllCompositionalAndAdjacentFields(t *testing.T) {
	client := startTestServer(t)
	defer client.close()

	client.call("initialize", map[string]any{"processId": nil, "capabilities": map[string]any{}})
	client.notify("initialized", map[string]any{})

	// Build a CNAB 240 with multiple simultaneous auto-fixable errors:
	// 1. UTF-8 BOM on line 0 + short line (trimmed trailing whitespace!)
	// 2. Accented pagador name on line 3
	// 3. Adjacent errors on Trailer de Lote (line 4): pos 18..23 (qtd_registros_lote) AND pos 24..29 (qtd_titulos_simples)!
	base := sampleCNAB240(false)
	parts := strings.Split(base, "\r\n")
	parts[0] = "\uFEFF" + strings.TrimRight(parts[0], " ") // BOM + trimmed trailing spaces
	parts[3] = strings.Replace(parts[3], "MARIA SILVA SANTOS", "MARÍA SÍLVA SANTOS", 1)
	// Adjacent errors on line 4: pos 18..23 (idx 17..23) = "    04" (CNAB020) AND pos 24..29 (idx 23..29) = "     1" (CNAB020)
	// AND adjacent pos 30..46 (idx 29..46) = wrong total "00000000000999999" (CNAB114)!
	parts[4] = parts[4][:17] + "    04" + "     1" + "00000000000999999" + parts[4][46:]
	broken := strings.Join(parts, "\r\n")

	uri := "file:///tmp/broken_fixall.rem"
	client.notify("textDocument/didOpen", map[string]any{
		"textDocument": TextDocumentItem{URI: uri, LanguageID: "cnab", Version: 1, Text: broken},
	})

	caResp := client.call("textDocument/codeAction", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"range":        Range{Start: Position{Line: 0, Character: 0}, End: Position{Line: 5, Character: 240}},
		"context":      map[string]any{"only": []string{"source.fixAll"}},
	})
	var actions []CodeAction
	_ = json.Unmarshal(caResp.Result, &actions)
	if len(actions) != 1 || actions[0].Kind != "source.fixAll" || actions[0].Edit == nil {
		t.Fatalf("expected 1 source.fixAll action, got %+v", actions)
	}
	edits := actions[0].Edit.Changes[uri]
	if len(edits) < 3 {
		t.Fatalf("expected edits across BOM/short line 0, accents line 3, and adjacent fields line 4; got %d edits: %+v", len(edits), edits)
	}

	// Actually apply edits and re-parse!
	fixed := applyTextEdits(broken, edits)
	pf := cnab.Parse(fixed, cnab.ParseOptions{StrictASCII: true})
	if pf.HasBOM {
		t.Fatal("BOM was not removed by Fix All")
	}
	errs, warns := pf.CountDiagnostics()
	if errs != 0 || warns != 0 {
		t.Fatalf("expected 0 errors & 0 warnings after applying Fix All, got errs=%d warns=%d: %+v", errs, warns, pf.Diagnostics)
	}
}

func TestNFDFixAllAndQuickFixPreserveExactWidth(t *testing.T) {
	client := startTestServer(t)
	defer client.close()

	client.call("initialize", map[string]any{"processId": nil, "capabilities": map[string]any{}})
	client.notify("initialized", map[string]any{})

	// Construct a 240-rune Segmento Q line where nome_pagador (pos 34..73 = 40 runes) contains NFD "JOSE\u0301"
	// Note: "JOSE\u0301" has 5 runes ('J','O','S','E','\u0301'), so pad with 35 spaces = exact 40 runes!
	base := sampleCNAB240(false)
	parts := strings.Split(base, "\r\n")
	segQ := parts[3]
	nfdName := "JOSE\u0301" + strings.Repeat(" ", 35)
	if len([]rune(nfdName)) != 40 {
		t.Fatalf("setup error: nfdName runes=%d", len([]rune(nfdName)))
	}
	parts[3] = segQ[:33] + nfdName + segQ[73:]
	if len([]rune(parts[3])) != 240 {
		t.Fatalf("setup error: segQ runes=%d", len([]rune(parts[3])))
	}
	docText := strings.Join(parts, "\r\n")
	uri := "file:///tmp/nfd_width.rem"
	client.notify("textDocument/didOpen", map[string]any{
		"textDocument": TextDocumentItem{URI: uri, LanguageID: "cnab", Version: 1, Text: docText},
	})

	// 1. Test ALL individual Quick Fixes on line 3 (both CNAB011 field fix and CNAB004 line fix)
	caResp := client.call("textDocument/codeAction", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"range":        Range{Start: Position{Line: 3, Character: 33}, End: Position{Line: 3, Character: 73}},
	})
	var actions []CodeAction
	_ = json.Unmarshal(caResp.Result, &actions)
	checkedQuickFix := 0
	for _, a := range actions {
		if a.Edit == nil {
			continue
		}
		edits := a.Edit.Changes[uri]
		applied := applyTextEdits(docText, edits)
		pf := cnab.Parse(applied, cnab.ParseOptions{StrictASCII: true})
		if pf.Lines[3].RuneLen != 240 {
			t.Fatalf("action %q (%s) corrupted NFD line width: got %d runes (expected 240)!", a.Title, a.Kind, pf.Lines[3].RuneLen)
		}
		if uf := pf.Lines[3].Field("uf_pagador"); uf == nil || uf.Raw != "SP" {
			t.Fatalf("action %q shifted downstream uf_pagador column: got %+v", a.Title, uf)
		}
		if errs, warns := pf.CountDiagnostics(); errs != 0 || warns != 0 {
			t.Fatalf("action %q left diagnostics: %+v", a.Title, pf.Diagnostics)
		}
		checkedQuickFix++
	}
	if checkedQuickFix < 3 {
		t.Fatalf("expected at least 3 actions (CNAB011, CNAB004, Fix All), checked %d", checkedQuickFix)
	}

	// 2. Also verify malformed forceBank ("34") in didChangeConfiguration is safely ignored!
	client.notify("workspace/didChangeConfiguration", map[string]any{
		"settings": map[string]any{"forceBank": "34"},
	})
	diagResp := client.call("textDocument/diagnostic", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	var report struct {
		Items []LSPDiagnostic `json:"items"`
	}
	_ = json.Unmarshal(diagResp.Result, &report)
	for _, d := range report.Items {
		if d.Code == "CNAB102" {
			t.Fatalf("malformed forceBank '34' should be ignored, but triggered CNAB102: %+v", d)
		}
	}

	// 3. Verify strictAscii=false suppresses BOTH CNAB004 and CNAB011 and offers NO Fix All for accents!
	client.notify("workspace/didChangeConfiguration", map[string]any{
		"settings": map[string]any{"strictAscii": false},
	})
	diagNoStrict := client.call("textDocument/diagnostic", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
	})
	report.Items = nil
	_ = json.Unmarshal(diagNoStrict.Result, &report)
	if len(report.Items) != 0 {
		t.Fatalf("strictAscii=false expected 0 diagnostics on accented file, got %+v", report.Items)
	}
	caNoStrict := client.call("textDocument/codeAction", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"range":        Range{Start: Position{Line: 0, Character: 0}, End: Position{Line: 5, Character: 240}},
		"context":      map[string]any{"only": []string{"source.fixAll"}},
	})
	var noStrictActions []CodeAction
	_ = json.Unmarshal(caNoStrict.Result, &noStrictActions)
	if len(noStrictActions) != 0 {
		t.Fatalf("strictAscii=false should offer 0 Fix All actions on accented file, got %+v", noStrictActions)
	}
}

func TestFormattingDefinitionReferencesRangeTokensAndWireNull(t *testing.T) {
	client := startTestServer(t)

	// Advertise Pull Diagnostics + workspace refresh capabilities
	initResp := client.call("initialize", map[string]any{
		"processId": nil,
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"diagnostic": map[string]any{"dynamicRegistration": false},
			},
			"workspace": map[string]any{
				"inlayHint":      map[string]any{"refreshSupport": true},
				"semanticTokens": map[string]any{"refreshSupport": true},
				"codeLens":       map[string]any{"refreshSupport": true},
			},
		},
	})
	if initResp.Error != nil {
		t.Fatalf("initialize error: %+v", initResp.Error)
	}
	client.notify("initialized", map[string]any{})

	// Open a file whose lines were right-trimmed by Zed save + BOM
	trimmed := "\uFEFF" + strings.TrimRight(sampleCNAB240(false), " ")
	lines := strings.Split(trimmed, "\r\n")
	for i := range lines {
		if lines[i] != "" {
			lines[i] = strings.TrimRight(lines[i], " ")
		}
	}
	trimmedDoc := strings.Join(lines, "\r\n")
	uri := "file:///tmp/format_nav.rem"
	client.notify("textDocument/didOpen", map[string]any{
		"textDocument": TextDocumentItem{URI: uri, LanguageID: "cnab", Version: 1, Text: trimmedDoc},
	})

	// 1. textDocument/formatting should restore exact 240-char width & remove BOM
	fmtResp := client.call("textDocument/formatting", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"options":      map[string]any{"tabSize": 2, "insertSpaces": true},
	})
	var fmtEdits []TextEdit
	_ = json.Unmarshal(fmtResp.Result, &fmtEdits)
	if len(fmtEdits) == 0 {
		t.Fatal("expected formatting edits for BOM + trimmed lines")
	}
	restored := applyTextEdits(trimmedDoc, fmtEdits)
	pf := cnab.Parse(restored, cnab.ParseOptions{StrictASCII: true})
	if errs, warns := pf.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("formatting did not restore clean CNAB 240: %+v", pf.Diagnostics)
	}

	// Reload clean file into server for navigation tests
	client.notify("textDocument/didChange", map[string]any{
		"textDocument":   VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		"contentChanges": []map[string]string{{"text": restored}},
	})

	// 2. Go to Definition from Segmento Q (line 3) -> should jump to Segmento P (line 2)
	defResp := client.call("textDocument/definition", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 3, Character: 20},
	})
	var locs []Location
	_ = json.Unmarshal(defResp.Result, &locs)
	if len(locs) != 1 || locs[0].Range.Start.Line != 2 {
		t.Fatalf("expected definition from Seg Q -> Seg P (line 2), got %+v", locs)
	}

	// 3. Find References on Lote 0001 (line 2, col 5) -> should find all 4 lot lines (1, 2, 3, 4)
	refResp := client.call("textDocument/references", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"position":     Position{Line: 2, Character: 5},
		"context":      map[string]any{"includeDeclaration": true},
	})
	var refs []Location
	_ = json.Unmarshal(refResp.Result, &refs)
	if len(refs) != 4 {
		t.Fatalf("expected 4 references for Lote 0001, got %d (%+v)", len(refs), refs)
	}

	// 4. semanticTokens/range (only line 2)
	rangeTokResp := client.call("textDocument/semanticTokens/range", map[string]any{
		"textDocument": TextDocumentIdentifier{URI: uri},
		"range":        Range{Start: Position{Line: 2, Character: 0}, End: Position{Line: 2, Character: 240}},
	})
	var rangeToks SemanticTokens
	_ = json.Unmarshal(rangeTokResp.Result, &rangeToks)
	if len(rangeToks.Data) == 0 || len(rangeToks.Data)%5 != 0 {
		t.Fatalf("unexpected range semantic tokens: %d", len(rangeToks.Data))
	}

	// 5. Hover past end of line (col 240) -> honest "após o último campo" message
	pastHoverResp := client.call("textDocument/hover", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 2, Character: 240},
	})
	var pastHover Hover
	_ = json.Unmarshal(pastHoverResp.Result, &pastHover)
	if !strings.Contains(pastHover.Contents.Value, "após o último campo") {
		t.Fatalf("expected honest past-end hover, got:\n%s", pastHover.Contents.Value)
	}

	// 6. Wire check: hover on out-of-range line MUST return JSON `"result": null` (NOT omitted!)
	emptyHoverResp := client.call("textDocument/hover", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 99, Character: 0},
	})
	if string(emptyHoverResp.Result) != "null" {
		t.Fatalf("expected exact wire JSON null for empty hover, got %q", string(emptyHoverResp.Result))
	}

	// 7. Wire check: shutdown MUST return JSON `"result": null` and reject subsequent requests with -32600
	shutResp := client.call("shutdown", nil)
	if string(shutResp.Result) != "null" {
		t.Fatalf("expected exact wire JSON null for shutdown, got %q", string(shutResp.Result))
	}
	afterShut := client.call("textDocument/hover", TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: 0, Character: 0},
	})
	if afterShut.Error == nil || afterShut.Error.Code != -32600 {
		t.Fatalf("expected -32600 InvalidRequest after shutdown, got %+v", afterShut)
	}
	client.notify("exit", nil)
	_ = client.pw.Close()
	if err := <-client.done; err != nil {
		t.Fatalf("server exited with error: %v", err)
	}
}

func TestExitWithoutShutdownReturnsExitCode1(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	srv := NewServer(inR, outW)
	done := make(chan error, 1)
	go func() {
		err := srv.Run()
		_ = outW.Close()
		done <- err
	}()
	go func() { _, _ = io.Copy(io.Discard, outR) }()

	payload := `{"jsonrpc":"2.0","method":"exit","params":null}`
	_, _ = io.WriteString(inW, fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload))
	_ = inW.Close()
	<-done
	if srv.ExitCode() != 1 {
		t.Fatalf("expected ExitCode() == 1 on exit without shutdown, got %d", srv.ExitCode())
	}
}

func TestUTF16SurrogatePairs(t *testing.T) {
	line := "A😀B"
	if got := runeToUTF16Col(line, 2); got != 3 { // 'A'(1) + '😀'(2 UTF-16 code units) = 3
		t.Fatalf("runeToUTF16Col('A😀B', 2) expected 3, got %d", got)
	}
	if got := utf16ToRuneCol(line, 3); got != 2 {
		t.Fatalf("utf16ToRuneCol('A😀B', 3) expected 2, got %d", got)
	}
}

func TestFirstLinePatternFromConfigToml(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "..", "languages", "cnab", "config.toml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config.toml: %v", err)
	}
	reExtract := regexp.MustCompile(`first_line_pattern\s*=\s*'([^']+)'`)
	m := reExtract.FindStringSubmatch(string(data))
	if len(m) != 2 {
		t.Fatalf("could not extract first_line_pattern from %s", cfgPath)
	}
	pattern := m[1]
	if len(pattern) > 256 {
		t.Fatalf("first_line_pattern length %d exceeds Zed's 256-char limit", len(pattern))
	}
	// Convert Rust regex \x{feff} to Go RE2 \x{feff} (Go RE2 supports \x{feff} natively!)
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("invalid first_line_pattern regex %q: %v", pattern, err)
	}

	// Must match EVERY example file's first line (with and without BOM)
	exDir := filepath.Join("..", "..", "..", "examples")
	entries, err := os.ReadDir(exDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".rem") && !strings.HasSuffix(e.Name(), ".ret") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(exDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		firstLine := strings.SplitN(strings.TrimRight(string(b), "\r\n"), "\n", 2)[0]
		firstLine = strings.TrimRight(firstLine, "\r")
		if !re.MatchString(firstLine) {
			t.Errorf("first_line_pattern did NOT match %s: %q", e.Name(), firstLine[:min(40, len(firstLine))])
		}
		if !re.MatchString("\uFEFF" + firstLine) {
			t.Errorf("first_line_pattern did NOT match BOM-prefixed %s", e.Name())
		}
	}

	// Must match BB TESTE header and trimmed header
	if !re.MatchString("01TESTE  01COBRANCA       ") {
		t.Error("first_line_pattern should match BB 01TESTE header")
	}
	// Must NOT match ordinary prose, code, or logs
	for _, nonCNAB := range []string{
		"package main",
		"2026-12-11 INFO server started",
		"Hello world",
		"0123456789abcdef",
	} {
		if re.MatchString(nonCNAB) {
			t.Errorf("first_line_pattern falsely matched %q", nonCNAB)
		}
	}
}

// TestVersionSyncedAcrossRepo guarantees extension.toml, Cargo.toml, and lsp.ServerVersion never drift.
func TestVersionSyncedAcrossRepo(t *testing.T) {
	reVer := regexp.MustCompile(`(?m)^version\s*=\s*"([^"]+)"`)
	for _, rel := range []string{"extension.toml", "Cargo.toml"} {
		p := filepath.Join("..", "..", "..", rel)
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		m := reVer.FindStringSubmatch(string(data))
		if len(m) != 2 {
			t.Fatalf("version not found in %s", rel)
		}
		if m[1] != ServerVersion {
			t.Fatalf("%s version = %q, expected lsp.ServerVersion = %q", rel, m[1], ServerVersion)
		}
	}
}

func BenchmarkParse10000ValidLinesCNAB240(b *testing.B) {
	sample := sampleCNAB240(false)
	parts := strings.Split(strings.TrimSpace(sample), "\r\n")
	var buf bytes.Buffer
	buf.WriteString(parts[0] + "\r\n")
	buf.WriteString(parts[1] + "\r\n")
	seq := 1
	for i := 0; i < 4998; i++ {
		p := parts[2]
		p = p[:8] + fmt.Sprintf("%05d", seq) + p[13:37] + fmt.Sprintf("%-20s", fmt.Sprintf("109%09d", i+1)) + p[57:]
		seq++
		q := parts[3]
		q = q[:8] + fmt.Sprintf("%05d", seq) + q[13:]
		seq++
		buf.WriteString(p + "\r\n")
		buf.WriteString(q + "\r\n")
	}
	t5 := parts[4]
	t5 = t5[:17] + fmt.Sprintf("%06d%06d%017d", 4998*2+2, 4998, int64(4998)*125050) + t5[46:]
	t9 := parts[5]
	t9 = t9[:23] + fmt.Sprintf("%06d", 10000) + t9[29:]
	buf.WriteString(t5 + "\r\n")
	buf.WriteString(t9 + "\r\n")
	big := buf.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf := cnab.Parse(big, cnab.ParseOptions{StrictASCII: true})
		if pf.NonEmptyLines != 10000 {
			b.Fatalf("expected 10000 lines, got %d", pf.NonEmptyLines)
		}
	}
}

func BenchmarkIncrementalEdit100000LinesCNAB240(b *testing.B) {
	sample := sampleCNAB240(false)
	parts := strings.Split(strings.TrimSpace(sample), "\r\n")
	lines := make([]string, 0, 100000)
	lines = append(lines, parts[0], parts[1])
	for i := 0; i < 49998; i++ {
		p := parts[2]
		p = p[:8] + fmt.Sprintf("%05d", (2*i+1)%99999+1) + p[13:37] + fmt.Sprintf("%-20s", fmt.Sprintf("109%09d", i+1)) + p[57:]
		q := parts[3]
		q = q[:8] + fmt.Sprintf("%05d", (2*i+2)%99999+1) + q[13:]
		lines = append(lines, p, q)
	}
	lines = append(lines, parts[4], parts[5])
	orig := strings.Join(lines, "\r\n") + "\r\n"
	prev := cnab.Parse(orig, cnab.ParseOptions{StrictASCII: true})

	// Simulate editing 1 character in the middle of a 100,000-line file!
	mid := lines[50000]
	lines[50000] = mid[:85] + "000000000999900" + mid[100:]
	edited := strings.Join(lines, "\r\n") + "\r\n"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf := cnab.ParseWithPrev(edited, cnab.ParseOptions{StrictASCII: true}, prev)
		if pf.NonEmptyLines != 100000 {
			b.Fatalf("expected 100000 lines, got %d", pf.NonEmptyLines)
		}
	}
}
