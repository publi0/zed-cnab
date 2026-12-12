package cnab

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	fillerSpaceLabels [256]string
	fillerZeroLabels  [256]string
)

func init() {
	for i := 0; i < len(fillerSpaceLabels); i++ {
		fillerSpaceLabels[i] = fmt.Sprintf("(%d espaços)", i)
		fillerZeroLabels[i] = fmt.Sprintf("(%d zeros)", i)
	}
}

// Parse parses and validates an entire CNAB document, returning structured lines, columns, lots, and diagnostics.
func Parse(content string, opts ParseOptions) *ParsedFile {
	return ParseWithPrev(content, opts, nil)
}

// ParseWithPrev parses and validates a CNAB document, reusing unchanged parsed lines from prev
// (common prefix + common suffix) so typing in large files (10k–100k+ lines) stays interactive.
func ParseWithPrev(content string, opts ParseOptions, prev *ParsedFile) *ParsedFile {
	// Sanitize ForceBank: only accept valid 3-digit COMPE codes to prevent malformed quickfixes.
	fb := strings.TrimSpace(opts.ForceBank)
	if len(fb) != 3 || !IsAllDigits(fb) {
		opts.ForceBank = ""
	} else {
		opts.ForceBank = fb
	}

	rawLines := splitLines(content)
	pf := &ParsedFile{
		TotalLines: len(rawLines),
		Lines:      make([]ParsedLine, len(rawLines)),
		Opts:       opts,
	}

	if len(rawLines) == 0 {
		return pf
	}

	// Track line endings (CRLF vs LF) ONLY on lines that actually ended with '\n' (i < len(rawLines)-1).
	crlfCount, lfCount := 0, 0
	for i := 0; i < len(rawLines)-1; i++ {
		if strings.HasSuffix(rawLines[i], "\r") {
			crlfCount++
		} else {
			lfCount++
		}
	}
	switch {
	case crlfCount > 0 && lfCount == 0:
		pf.LineEnding = "CRLF"
	case lfCount > 0 && crlfCount == 0:
		pf.LineEnding = "LF"
	case crlfCount > 0 && lfCount > 0:
		pf.LineEnding = "MIXED"
	}

	det := Detect(rawLines, opts)
	pf.Layout = det.Layout
	pf.Direction = det.Direction
	pf.BankCode = det.BankCode
	pf.BankName = det.BankName
	pf.ISPB = det.ISPB
	pf.CompanyName = det.CompanyName

	expectedWidth := pf.Layout.ExpectedWidth()

	if pf.Layout == LayoutUnknown {
		if strings.HasPrefix(content, "\uFEFF") {
			pf.HasBOM = true
			pf.Lines[0] = ParsedLine{
				LineNumber: 0,
				Raw:        strings.TrimRight(rawLines[0], "\r"),
				RuneLen:    utf8.RuneCountInString(strings.TrimRight(rawLines[0], "\r")),
				ByteLen:    len(strings.TrimRight(rawLines[0], "\r")),
				HasCR:      strings.HasSuffix(rawLines[0], "\r"),
				HasBOM:     true,
				BOMOffset:  1,
			}
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line:     0,
				StartCol: 0,
				EndCol:   1,
				Severity: SeverityError,
				Code:     "CNAB007",
				Message:  "Arquivo inicia com UTF-8 BOM (U+FEFF). Bancos brasileiros rejeitam arquivos CNAB com BOM (desloca todas as colunas da linha 1).",
				FixKind:  FixRemoveBOM,
				FixTitle: "Remover UTF-8 BOM (U+FEFF) do início do arquivo",
				FixValue: "",
			})
		}
		if strings.TrimSpace(strings.TrimPrefix(content, "\uFEFF")) != "" {
			firstClean := strings.TrimRight(rawLines[0], "\r")
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line:     0,
				StartCol: 0,
				EndCol:   min(utf8.RuneCountInString(firstClean), 20),
				Severity: SeverityWarning,
				Code:     "CNAB000",
				Message:  "Não foi possível detectar automaticamente o layout CNAB (esperado 150, 240, 400 ou 750 caracteres por linha com assinatura de cabeçalho válida).",
			})
		}
		finalizeDiagnostics(pf)
		return pf
	}

	// Determine reusable common prefix & suffix from prev when file-level context matches.
	canReusePrev := prev != nil &&
		prev.Layout == pf.Layout &&
		prev.Direction == pf.Direction &&
		prev.BankCode == pf.BankCode &&
		prev.Opts == opts &&
		len(prev.Lines) > 0
	prefixReuse, suffixReuse := 0, 0
	if canReusePrev {
		minLen := min(len(rawLines), len(prev.Lines))
		for prefixReuse < minLen && strings.TrimRight(rawLines[prefixReuse], "\r") == prev.Lines[prefixReuse].Raw {
			prefixReuse++
		}
		for suffixReuse < minLen-prefixReuse {
			newIdx := len(rawLines) - 1 - suffixReuse
			oldIdx := len(prev.Lines) - 1 - suffixReuse
			if strings.TrimRight(rawLines[newIdx], "\r") != prev.Lines[oldIdx].Raw {
				break
			}
			suffixReuse++
		}
	}

	// Estimate newly-parsed lines to allocate ParsedField objects in a compact contiguous slab.
	estNewLines := len(rawLines) - prefixReuse - suffixReuse
	if estNewLines < 0 {
		estNewLines = 0
	}
	avgFields := 28
	if pf.Layout == LayoutCNAB150 || pf.Layout == LayoutCNAB750 {
		avgFields = 18
	}
	fieldSlab := make([]ParsedField, 0, estNewLines*avgFields)

	// State for CNAB 240 lot context while parsing sequentially.
	activeLotService := ""
	activeLotForma := ""

	for i, rl := range rawLines {
		hasCR := strings.HasSuffix(rl, "\r")
		clean := strings.TrimRight(rl, "\r")

		hasBOM := false
		logical := clean
		bomOffset := 0
		if i == 0 && strings.HasPrefix(clean, "\uFEFF") {
			hasBOM = true
			pf.HasBOM = true
			logical = strings.TrimPrefix(clean, "\uFEFF")
			bomOffset = 1
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line:     0,
				StartCol: 0,
				EndCol:   1,
				Severity: SeverityError,
				Code:     "CNAB007",
				Message:  "Arquivo inicia com UTF-8 BOM (U+FEFF). Bancos brasileiros rejeitam arquivos CNAB com BOM (desloca todas as colunas da linha 1).",
				FixKind:  FixRemoveBOM,
				FixTitle: "Remover UTF-8 BOM (U+FEFF) do início do arquivo",
				FixValue: "",
			})
		}

		// Detect invalid UTF-8 bytes or U+FFFD replacement characters (e.g. Latin-1 / Windows-1252 opened as UTF-8).
		isASCII := isPureASCII(logical)
		if !isASCII && (!utf8.ValidString(logical) || strings.ContainsRune(logical, '\uFFFD')) {
			if !pf.HasInvalidUTF8 {
				pf.HasInvalidUTF8 = true
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line:     i,
					StartCol: 0,
					EndCol:   min(utf8.RuneCountInString(clean), 20),
					Severity: SeverityWarning,
					Code:     "CNAB008",
					Message:  "Arquivo contém bytes não-UTF-8 ou caractere de substituição U+FFFD (provavelmente ISO-8859-1 / Windows-1252). Evite salvar diretamente no Zed sem converter o encoding, pois pode corromper posições fixas.",
				})
			}
		}

		logicalRuneLen := len(logical)
		if !isASCII {
			logicalRuneLen = utf8.RuneCountInString(logical)
		}
		actualRuneLen := logicalRuneLen + bomOffset

		pl := ParsedLine{
			LineNumber: i,
			Raw:        clean,
			RuneLen:    actualRuneLen,
			ByteLen:    len(clean),
			HasCR:      hasCR,
			HasBOM:     hasBOM,
			BOMOffset:  bomOffset,
		}

		// Trailing empty line at EOF is normal (standard newline termination).
		if logical == "" {
			if i < len(rawLines)-1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line:     i,
					StartCol: 0,
					EndCol:   0,
					Severity: SeverityError,
					Code:     "CNAB001",
					Message:  "Linha em branco no meio do arquivo CNAB não é permitida pela FEBRABAN.",
				})
			}
			pf.Lines[i] = pl
			continue
		}

		pf.NonEmptyLines++

		// Line length validation (logical rune count vs expected width, excluding BOM which has its own CNAB007 error).
		if expectedWidth > 0 && logicalRuneLen != expectedWidth {
			if logicalRuneLen < expectedWidth {
				missing := expectedWidth - logicalRuneLen
				startCol := max(0, actualRuneLen-1)
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line:        i,
					StartCol:    startCol,
					EndCol:      actualRuneLen,
					Severity:    SeverityError,
					Code:        "CNAB002",
					Message:     fmt.Sprintf("Comprimento da linha inválido: %d caracteres (esperado exatamente %d para %s; faltam %d).", logicalRuneLen, expectedWidth, pf.Layout.Label(), missing),
					FixKind:     FixPadLine,
					FixTitle:    fmt.Sprintf("Completar linha com %d espaços até %d posições", missing, expectedWidth),
					ExpectedLen: expectedWidth,
				})
			} else {
				extra := logicalRuneLen - expectedWidth
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line:        i,
					StartCol:    expectedWidth + bomOffset,
					EndCol:      actualRuneLen,
					Severity:    SeverityError,
					Code:        "CNAB003",
					Message:     fmt.Sprintf("Comprimento da linha excedido: %d caracteres (esperado exatamente %d para %s; sobram %d).", logicalRuneLen, expectedWidth, pf.Layout.Label(), extra),
					FixKind:     FixTrimLine,
					FixTitle:    fmt.Sprintf("Cortar %d caractere(s) excedente(s) para %d posições", extra, expectedWidth),
					ExpectedLen: expectedWidth,
				})
			}
		}

		// Match record spec based on layout (using logical line without BOM).
		var spec *RecordSpec
		switch pf.Layout {
		case LayoutCNAB240:
			if logicalRuneLen >= 8 {
				pl.RecordType = sliceRunes(logical, isASCII, 7, 8)
				pl.LotNumber = sliceRunes(logical, isASCII, 3, 7)
			}
			if pl.RecordType == "1" {
				if logicalRuneLen >= 11 {
					activeLotService = sliceRunes(logical, isASCII, 9, 11)
				} else {
					activeLotService = ""
				}
				if logicalRuneLen >= 13 {
					activeLotForma = sliceRunes(logical, isASCII, 11, 13)
				} else {
					activeLotForma = ""
				}
				pl.Service = activeLotService
				pl.Forma = activeLotForma
			} else if pl.RecordType == "3" || pl.RecordType == "5" || pl.RecordType == "2" || pl.RecordType == "4" {
				pl.Service = activeLotService
				pl.Forma = activeLotForma
			}
			spec = MatchCNAB240Record(logical, pf.Direction, pf.BankCode, activeLotService, activeLotForma)
			if pl.RecordType == "5" {
				activeLotService = ""
				activeLotForma = ""
			}
		case LayoutCNAB400:
			if logicalRuneLen >= 1 {
				pl.RecordType = sliceRunes(logical, isASCII, 0, 1)
			}
			spec = MatchCNAB400Record(logical, pf.Direction, pf.BankCode)
		case LayoutCNAB150:
			if logicalRuneLen >= 1 {
				pl.RecordType = strings.ToUpper(sliceRunes(logical, isASCII, 0, 1))
			}
			spec = MatchCNAB150Record(logical)
		case LayoutCNAB750:
			if logicalRuneLen >= 1 {
				pl.RecordType = sliceRunes(logical, isASCII, 0, 1)
			}
			spec = MatchCNAB750Record(logical)
		}

		// Multi-byte UTF-8 check (excluding BOM on line 0), honored only when StrictASCII is enabled.
		if opts.StrictASCII && !isASCII && len(logical) != logicalRuneLen {
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line:     i,
				StartCol: bomOffset,
				EndCol:   actualRuneLen,
				Severity: SeverityWarning,
				Code:     "CNAB004",
				Message:  fmt.Sprintf("Linha contém caracteres multibyte UTF-8 (%d bytes para %d caracteres). Arquivos CNAB devem usar caracteres ASCII single-byte sem acentos.", len(logical), logicalRuneLen),
				FixKind:  FixNormalizeASCII,
				FixTitle: "Converter linha para ASCII padrão FEBRABAN (remover acentos preservando caixa e posições)",
				FixValue: NormalizeLineASCIIBySpec(spec, logical, logicalRuneLen),
			})
		}

		if spec == nil {
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line:     i,
				StartCol: bomOffset,
				EndCol:   min(actualRuneLen, 14+bomOffset),
				Severity: SeverityError,
				Code:     "CNAB005",
				Message:  fmt.Sprintf("Tipo de registro %q não reconhecido para %s.", pl.RecordType, pf.Layout.Label()),
			})
			pf.Lines[i] = pl
			continue
		}

		pl.Spec = spec
		pl.Segment = spec.Segment

		// Fast incremental reuse when line content and surrounding context are unchanged.
		prevIdx := -1
		if canReusePrev {
			if i < prefixReuse {
				prevIdx = i
			} else if suffixReuse > 0 && i >= len(rawLines)-suffixReuse {
				prevIdx = len(prev.Lines) - (len(rawLines) - i)
			}
		}
		if prevIdx >= 0 {
			prevL := &prev.Lines[prevIdx]
			if prevL.Spec == spec &&
				prevL.BOMOffset == bomOffset &&
				prevL.Service == pl.Service &&
				prevL.Forma == pl.Forma &&
				(prevIdx == i || !prevL.HasFieldDiags) {
				pl.Fields = prevL.Fields
				pl.Summary = prevL.Summary
				pl.HasFieldDiags = prevL.HasFieldDiags
				if prevL.HasFieldDiags {
					for idx := range pl.Fields {
						if len(pl.Fields[idx].Diagnostics) > 0 {
							pf.Diagnostics = append(pf.Diagnostics, pl.Fields[idx].Diagnostics...)
						}
					}
				}
				pf.Lines[i] = pl
				continue
			}
		}

		parseLineFields(&pl, logical, isASCII, logicalRuneLen, bomOffset, opts, &pf.Diagnostics, &fieldSlab)
		pl.Summary = buildLineSummary(&pl, pf.Layout)
		pf.Lines[i] = pl
	}

	// Cross-line structural, sequence, duplication, and financial reconciliation validations.
	switch pf.Layout {
	case LayoutCNAB240:
		validateCNAB240Structure(pf)
	case LayoutCNAB400:
		validateCNAB400Structure(pf)
	case LayoutCNAB150:
		validateCNAB150Structure(pf)
	case LayoutCNAB750:
		validateCNAB750Structure(pf)
	}

	if pf.LineEnding == "MIXED" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line:     0,
			StartCol: 0,
			EndCol:   1,
			Severity: SeverityWarning,
			Code:     "CNAB006",
			Message:  "O arquivo mistura quebras de linha CRLF e LF. Recomenda-se padronizar (FEBRABAN recomenda CRLF).",
		})
	}

	finalizeDiagnostics(pf)
	return pf
}

func isPureASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// NormalizeLineASCIIBySpec normalizes a CNAB line to pure ASCII field-by-field when spec is known,
// guaranteeing that stripping NFD combining marks NEVER shrinks a column or shifts subsequent positions.
func NormalizeLineASCIIBySpec(spec *RecordSpec, logical string, logicalRuneLen int) string {
	if spec == nil {
		return NormalizeFEBRABANASCIIFixedWidth(logical, logicalRuneLen, false)
	}
	runes := []rune(logical)
	n := len(runes)
	var b strings.Builder
	b.Grow(n)
	for i := range spec.Fields {
		fs := &spec.Fields[i]
		start0 := fs.Start - 1
		if start0 >= n {
			break
		}
		end0 := fs.End
		if end0 > n {
			end0 = n
		}
		seg := string(runes[start0:end0])
		leftZero := fs.Type == FieldNumeric || fs.Type == FieldIDNumeric || fs.Type == FieldDecimal
		b.WriteString(NormalizeFEBRABANASCIIFixedWidth(seg, end0-start0, leftZero))
	}
	if n > spec.Width {
		tail := string(runes[spec.Width:])
		b.WriteString(NormalizeFEBRABANASCIIFixedWidth(tail, n-spec.Width, false))
	}
	return b.String()
}

func sliceRunes(s string, isASCII bool, start, end int) string {
	if isASCII {
		if start < 0 {
			start = 0
		}
		if start >= len(s) {
			return ""
		}
		if end > len(s) {
			end = len(s)
		}
		return s[start:end]
	}
	r := []rune(s)
	if start < 0 {
		start = 0
	}
	if start >= len(r) {
		return ""
	}
	if end > len(r) {
		end = len(r)
	}
	return string(r[start:end])
}

func parseLineFields(pl *ParsedLine, logical string, isASCII bool, logicalRuneLen int, bomOffset int, opts ParseOptions, fileDiags *[]Diagnostic, slab *[]ParsedField) {
	var runes []rune
	if !isASCII {
		runes = []rune(logical)
	}

	nFields := len(pl.Spec.Fields)
	startIdx := len(*slab)
	if cap(*slab)-startIdx < nFields {
		// Allocate a fresh chunk to keep amortization O(1) without copying older lines' backing arrays.
		chunk := max(nFields*256, 4096)
		*slab = make([]ParsedField, nFields, chunk)
		startIdx = 0
	} else {
		*slab = (*slab)[:startIdx+nFields]
	}
	pl.Fields = (*slab)[startIdx : startIdx+nFields : startIdx+nFields]

	// First pass: extract raw values (O(1) zero-copy slicing on ASCII fast-path!).
	for idx := range pl.Spec.Fields {
		spec := &pl.Spec.Fields[idx]
		start0 := spec.Start - 1
		end0 := spec.End
		if start0 >= logicalRuneLen {
			pl.Fields[idx] = ParsedField{
				Spec:      spec,
				Raw:       "",
				StartCol:  logicalRuneLen + bomOffset,
				EndCol:    logicalRuneLen + bomOffset,
				Truncated: true,
			}
			continue
		}
		truncated := false
		if end0 > logicalRuneLen {
			end0 = logicalRuneLen
			truncated = true
		}
		var raw string
		if isASCII {
			raw = logical[start0:end0]
		} else {
			raw = string(runes[start0:end0])
		}
		pl.Fields[idx] = ParsedField{
			Spec:      spec,
			Raw:       raw,
			StartCol:  start0 + bomOffset,
			EndCol:    end0 + bomOffset,
			Truncated: truncated,
		}
	}

	// Second pass: format and validate each field.
	for idx := range pl.Fields {
		f := &pl.Fields[idx]
		if f.Truncated && f.Raw == "" {
			continue
		}
		validateAndFormatField(pl, f, opts)
		if len(f.Diagnostics) > 0 {
			pl.HasFieldDiags = true
			*fileDiags = append(*fileDiags, f.Diagnostics...)
		}
	}
}

func validateAndFormatField(pl *ParsedLine, f *ParsedField, opts ParseOptions) {
	spec := f.Spec
	raw := f.Raw
	addDiag := func(sev Severity, code, msg string, fk FixKind, fTitle, fVal string) {
		// Never emit destructive field-width replacement Quick Fixes on truncated fields!
		if f.Truncated && (fk == FixZeroPadNumeric || fk == FixReplaceFieldValue) {
			fk = FixNone
			fTitle = ""
			fVal = ""
		}
		f.Diagnostics = append(f.Diagnostics, Diagnostic{
			Line:      pl.LineNumber,
			StartCol:  f.StartCol,
			EndCol:    f.EndCol,
			Severity:  sev,
			Code:      code,
			Message:   fmt.Sprintf("[%s pos. %s] %s", spec.Name, spec.PosRange(), msg),
			FieldKey:  spec.Key,
			FieldName: spec.Name,
			FixKind:   fk,
			FixTitle:  fTitle,
			FixValue:  fVal,
		})
	}

	// Check control characters on all fields; check non-ASCII when StrictASCII is enabled.
	hasNonASCII, hasCtrl := HasNonASCIIOrControl(raw)
	if hasCtrl {
		fieldW := utf8.RuneCountInString(raw)
		if !f.Truncated {
			fieldW = spec.Length()
		}
		leftZero := spec.Type == FieldNumeric || spec.Type == FieldIDNumeric || spec.Type == FieldDecimal
		addDiag(SeverityError, "CNAB010", "Contém caractere de controle inválido.", FixNormalizeASCII,
			fmt.Sprintf("Limpar caracteres de controle em %s", spec.Name), NormalizeFEBRABANASCIIFixedWidth(raw, fieldW, leftZero))
	} else if hasNonASCII && opts.StrictASCII && spec.Type != FieldFiller {
		fieldW := utf8.RuneCountInString(raw)
		if !f.Truncated {
			fieldW = spec.Length()
		}
		leftZero := spec.Type == FieldNumeric || spec.Type == FieldIDNumeric || spec.Type == FieldDecimal
		addDiag(SeverityWarning, "CNAB011", "Contém acentuação ou caractere não-ASCII (FEBRABAN exige ASCII sem acentos).", FixNormalizeASCII,
			fmt.Sprintf("Remover acentos de %s", spec.Name), NormalizeFEBRABANASCIIFixedWidth(raw, fieldW, leftZero))
	}

	// If field is partially truncated, report clear formatted notice and skip misleading fixed-length checks.
	if f.Truncated {
		f.Formatted = fmt.Sprintf("%s (truncado: %d/%d chars)", strings.TrimSpace(raw), utf8.RuneCountInString(raw), spec.Length())
		return
	}

	// Fixed expected value check.
	if spec.ExpectedValue != "" && raw != spec.ExpectedValue {
		addDiag(SeverityError, "CNAB012",
			fmt.Sprintf("Valor esperado %q, encontrado %q.", spec.ExpectedValue, raw),
			FixReplaceFieldValue,
			fmt.Sprintf("Corrigir %s para %q", spec.Name, spec.ExpectedValue),
			spec.ExpectedValue)
	}

	switch spec.Type {
	case FieldFiller:
		if IsAllSpaces(raw) {
			if len(raw) < len(fillerSpaceLabels) {
				f.Formatted = fillerSpaceLabels[len(raw)]
			} else {
				f.Formatted = fmt.Sprintf("(%d espaços)", len(raw))
			}
		} else if IsAllZeros(raw) {
			if len(raw) < len(fillerZeroLabels) {
				f.Formatted = fillerZeroLabels[len(raw)]
			} else {
				f.Formatted = fmt.Sprintf("(%d zeros)", len(raw))
			}
		} else {
			f.Formatted = strings.TrimSpace(raw)
		}

	case FieldIDNumeric:
		if !IsAllDigits(raw) {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" && !spec.Required {
				f.Formatted = "(vazio)"
			} else if IsAllDigits(trimmed) {
				padded := fmt.Sprintf("%0*s", spec.Length(), trimmed)
				addDiag(SeverityError, "CNAB020",
					fmt.Sprintf("Campo numérico contém espaços (%q); deve ser preenchido com zeros à esquerda.", raw),
					FixZeroPadNumeric,
					fmt.Sprintf("Preencher %s com zeros à esquerda (%s)", spec.Name, padded),
					padded)
				f.Formatted = trimmed
			} else {
				addDiag(SeverityError, "CNAB021",
					fmt.Sprintf("Campo numérico deve conter apenas dígitos 0–9 (encontrado %q).", raw),
					FixNone, "", "")
				f.Formatted = raw
			}
		} else {
			// Preserve exact identifier digits without thousands separators!
			f.Formatted = raw
		}

	case FieldCEP:
		if !IsAllDigits(raw) {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" && !spec.Required {
				f.Formatted = "(não informado)"
			} else if IsAllDigits(trimmed) {
				padded := fmt.Sprintf("%0*s", spec.Length(), trimmed)
				addDiag(SeverityError, "CNAB020",
					fmt.Sprintf("CEP contém espaços (%q); deve ter 8 dígitos numéricos.", raw),
					FixZeroPadNumeric,
					fmt.Sprintf("Preencher CEP com zeros à esquerda (%s)", padded),
					padded)
				f.Formatted = trimmed
			} else {
				addDiag(SeverityError, "CNAB021",
					fmt.Sprintf("CEP deve conter apenas dígitos 0–9 (encontrado %q).", raw),
					FixNone, "", "")
				f.Formatted = raw
			}
		} else {
			f.Formatted = FormatCEP(raw)
		}

	case FieldNumeric:
		if !IsAllDigits(raw) {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" && !spec.Required {
				f.Formatted = "(vazio)"
			} else if IsAllDigits(trimmed) {
				padded := fmt.Sprintf("%0*s", spec.Length(), trimmed)
				addDiag(SeverityError, "CNAB020",
					fmt.Sprintf("Campo numérico contém espaços (%q); deve ser preenchido com zeros à esquerda.", raw),
					FixZeroPadNumeric,
					fmt.Sprintf("Preencher %s com zeros à esquerda (%s)", spec.Name, padded),
					padded)
				f.Formatted = trimmed
			} else {
				addDiag(SeverityError, "CNAB021",
					fmt.Sprintf("Campo numérico deve conter apenas dígitos 0–9 (encontrado %q).", raw),
					FixNone, "", "")
				f.Formatted = raw
			}
		} else {
			if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
				f.Formatted = formatIntThousands(n)
			} else {
				f.Formatted = strings.TrimLeft(raw, "0")
				if f.Formatted == "" {
					f.Formatted = "0"
				}
			}
		}

	case FieldPercent:
		if !IsAllDigits(raw) {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" && !spec.Required {
				f.Formatted = "(vazio)"
			} else if IsAllDigits(trimmed) {
				padded := fmt.Sprintf("%0*s", spec.Length(), trimmed)
				addDiag(SeverityError, "CNAB020",
					fmt.Sprintf("Campo percentual contém espaços (%q); deve usar zeros à esquerda.", raw),
					FixZeroPadNumeric,
					fmt.Sprintf("Preencher %s com zeros à esquerda", spec.Name),
					padded)
				f.Formatted = raw
			} else {
				addDiag(SeverityError, "CNAB022",
					fmt.Sprintf("Campo percentual inválido (%q); esperado apenas dígitos.", raw),
					FixNone, "", "")
				f.Formatted = raw
			}
		} else if pct, ok := FormatPercent(raw, spec.Decimals); ok {
			f.Formatted = pct
		} else {
			f.Formatted = raw
		}

	case FieldDecimal:
		if !IsAllDigits(raw) {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" && !spec.Required {
				f.Formatted = "(vazio)"
			} else if IsAllDigits(trimmed) {
				padded := fmt.Sprintf("%0*s", spec.Length(), trimmed)
				addDiag(SeverityError, "CNAB020",
					fmt.Sprintf("Campo monetário/decimal contém espaços (%q); deve usar zeros à esquerda.", raw),
					FixZeroPadNumeric,
					fmt.Sprintf("Preencher %s com zeros à esquerda", spec.Name),
					padded)
				f.Formatted = raw
			} else {
				addDiag(SeverityError, "CNAB022",
					fmt.Sprintf("Campo monetário/decimal inválido (%q); esperado apenas dígitos.", raw),
					FixNone, "", "")
				f.Formatted = raw
			}
		} else if isPercentMode(pl, spec.ModeField) {
			if pct, ok := FormatPercent(raw, spec.Decimals); ok {
				f.Formatted = pct
			} else {
				f.Formatted = raw
			}
		} else {
			formatted, _, ok := FormatBRL(raw, spec.Decimals)
			if ok {
				f.Formatted = formatted
			} else {
				f.Formatted = raw
			}
		}

	case FieldDateDDMMYYYY, FieldDateYYYYMMDD, FieldDateDDMMYY:
		formatted, valid, empty := ParseDate(raw, spec.Type, spec.AllowSentinels)
		f.Formatted = formatted
		if !valid {
			addDiag(SeverityError, "CNAB030",
				fmt.Sprintf("Data inválida: %q (%s).", raw, formatted),
				FixNone, "", "")
		} else if empty && spec.Required {
			addDiag(SeverityWarning, "CNAB031",
				"Data obrigatória está zerada ou em branco.",
				FixNone, "", "")
		}

	case FieldTimeHHMMSS:
		formatted, valid, empty := ParseTimeHHMMSS(raw)
		f.Formatted = formatted
		if !valid {
			addDiag(SeverityError, "CNAB032",
				fmt.Sprintf("Hora inválida: %q (esperado HHMMSS).", raw),
				FixNone, "", "")
		} else if empty && spec.Required {
			addDiag(SeverityWarning, "CNAB033", "Hora obrigatória não informada.", FixNone, "", "")
		}

	case FieldBankCode:
		if !IsAllDigits(raw) {
			if !IsAllSpaces(raw) || spec.Required {
				addDiag(SeverityError, "CNAB040",
					fmt.Sprintf("Código de banco inválido (%q); esperado 3 dígitos COMPE.", raw),
					FixNone, "", "")
			}
			f.Formatted = strings.TrimSpace(raw)
		} else if IsAllZeros(raw) {
			f.Formatted = "000 (Não informado / Pix por Chave)"
			// In CNAB 240 Seg A Pix Transferência (camara 009 or forma 45), bank 000 is mandatory!
			isPixSegA := pl.Segment == "A" && (pl.Forma == "45" || (pl.Field("camara_centralizadora") != nil && pl.Field("camara_centralizadora").Raw == "009"))
			if spec.Required && !isPixSegA {
				addDiag(SeverityWarning, "CNAB041", "Código do banco obrigatório está zerado (000).", FixNone, "", "")
			}
		} else {
			if bn := BankName(raw); bn != "" {
				f.DomainDesc = bn
				f.Formatted = fmt.Sprintf("%s — %s", raw, bn)
			} else {
				f.Formatted = raw
				addDiag(SeverityWarning, "CNAB042",
					fmt.Sprintf("Código de banco COMPE %q não catalogado nesta extensão.", raw),
					FixNone, "", "")
			}
		}

	case FieldISPB:
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			f.Formatted = "(não informado)"
			if spec.Required {
				addDiag(SeverityError, "CNAB043", "Código ISPB obrigatório não informado.", FixNone, "", "")
			}
		} else if !IsAllDigits(trimmed) || len(trimmed) != 8 {
			addDiag(SeverityError, "CNAB044", fmt.Sprintf("ISPB inválido (%q); esperado 8 dígitos.", trimmed), FixNone, "", "")
			f.Formatted = trimmed
		} else {
			// NOTE: "00000000" IS the official BACEN ISPB of Banco do Brasil S.A.!
			// Check ISPBName BEFORE treating zeros as empty; only treat 00000000 as empty in non-Pix Seg B when unused.
			if name := ISPBName(trimmed); name != "" {
				if trimmed == "00000000" && !spec.Required && pl.Spec != nil && pl.Spec.ID == "cnab240_seg_b" {
					f.Formatted = "00000000 (Não informado ou Banco do Brasil)"
				} else {
					f.DomainDesc = name
					f.Formatted = fmt.Sprintf("%s — %s", trimmed, name)
				}
			} else {
				f.Formatted = trimmed
			}
		}

	case FieldCPFCNPJ:
		validateCPFCNPJField(pl, f, addDiag)

	case FieldBarcode:
		info := InspectBarcode44(raw)
		if info.Empty {
			f.Formatted = "(vazio)"
			// Segmento J with forma_lancamento == "47" (Pix QR Code) intentionally zeroes the barcode!
			isPixQRSegJ := pl.Segment == "J" && pl.Forma == "47"
			if spec.Required && !isPixQRSegJ {
				addDiag(SeverityError, "CNAB055", "Código de barras obrigatório está zerado ou em branco.", FixNone, "", "")
			}
		} else if !info.Valid {
			f.Formatted = info.ErrorMsg
			addDiag(SeverityError, "CNAB050", info.ErrorMsg, FixNone, "", "")
		} else {
			// Disambiguate pre- vs post-22/02/2025 Fator de Vencimento using Segmento J date context when available.
			resolvedDue := info.DueDate
			cycleLabel := "ciclo FEBRABAN pós-22/02/2025"
			if info.DueFactor > 0 && !info.IsConcessionaria {
				var refDate time.Time
				if pfDate := pl.Field("data_pagamento"); pfDate != nil && len(pfDate.Raw) == 8 && IsAllDigits(pfDate.Raw) && !IsAllZeros(pfDate.Raw) {
					if dt, err := time.Parse("02012006", pfDate.Raw); err == nil {
						refDate = dt
					}
				}
				d, isPre := DecodeFatorVencimentoCycle(info.DueFactor, refDate)
				resolvedDue = d
				if isPre {
					cycleLabel = "ciclo FEBRABAN pré-22/02/2025"
				}
				// If Segmento J explicitly matches either cycle, honor that exact cycle!
				if pl.Segment == "J" {
					if df := pl.Field("data_vencimento"); df != nil {
						if segDate, ok, empty := ParseDate(df.Raw, FieldDateDDMMYYYY, true); ok && !empty {
							if segDate == info.DueDatePreReset {
								resolvedDue = info.DueDatePreReset
								cycleLabel = "ciclo FEBRABAN pré-22/02/2025"
							} else if segDate == info.DueDatePostReset {
								resolvedDue = info.DueDatePostReset
								cycleLabel = "ciclo FEBRABAN pós-22/02/2025"
							}
						}
					}
				}
			}

			// Rebuild summary with the resolved due date when disambiguated
			if !info.IsConcessionaria && resolvedDue != "" && resolvedDue != info.DueDate {
				f.Formatted = strings.Replace(info.Summary, "Venc "+info.DueDate, "Venc "+resolvedDue, 1)
			} else {
				f.Formatted = info.Summary
			}

			// Build rich extra hover details (Linha Digitável + Fator de Vencimento)
			var extra strings.Builder
			if info.LinhaDigitavel != "" {
				fmt.Fprintf(&extra, "**Linha Digitável (47 dígitos):** `%s`\n\n", info.LinhaDigitavel)
			}
			if info.DueFactor > 0 && resolvedDue != "" {
				fmt.Fprintf(&extra, "**Fator de Vencimento:** `%04d` → **`%s`** (%s)\n\n", info.DueFactor, resolvedDue, cycleLabel)
			}
			f.ExtraHover = extra.String()

			// Segment vs Barcode type check
			if (pl.Segment == "O" || (pl.Spec != nil && pl.Spec.ID == "cnab150_reg_g")) && !info.IsConcessionaria {
				addDiag(SeverityWarning, "CNAB056", "Registro de concessionária/arrecadação contém código de barras de boleto bancário (esperado início '8').", FixNone, "", "")
			}
			if pl.Segment == "J" && info.IsConcessionaria {
				addDiag(SeverityWarning, "CNAB057", "Segmento J (boletos bancários) contém código de barras de concessionária/tributo (início '8' pertence ao Segmento O).", FixNone, "", "")
			}

			// Cross-check Barcode Value and DueDate against Segmento J fields!
			if pl.Segment == "J" && !info.IsConcessionaria {
				if vf := pl.Field("valor_titulo"); vf != nil && IsAllDigits(vf.Raw) && info.ValueCents > 0 {
					if segVal, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil && segVal != info.ValueCents {
						addDiag(SeverityWarning, "CNAB058",
							fmt.Sprintf("Valor embutido no código de barras (%s) diverge do Valor do Título no Segmento J (%s).", FormatCentsBRL(info.ValueCents), FormatCentsBRL(segVal)),
							FixNone, "", "")
					}
				}
				if df := pl.Field("data_vencimento"); df != nil && resolvedDue != "" {
					if segDate, ok, empty := ParseDate(df.Raw, FieldDateDDMMYYYY, true); ok && !empty &&
						segDate != info.DueDatePostReset && segDate != info.DueDatePreReset {
						addDiag(SeverityWarning, "CNAB059",
							fmt.Sprintf("Vencimento embutido no código de barras (%s) diverge da Data de Vencimento no Segmento J (%s).", resolvedDue, segDate),
							FixNone, "", "")
					}
				}
			}
		}

	case FieldPixKey:
		// In CNAB 240 Seg B Pix with forma_iniciacao == "05" (Dados Bancários), pos 128-226 holds Account Type, not Pix key!
		if pl.Spec != nil && pl.Spec.ID == "cnab240_seg_b_pix" {
			if inic := pl.Field("forma_iniciacao"); inic != nil && strings.TrimSpace(inic.Raw) == "05" {
				t := strings.TrimSpace(raw)
				if t == "" {
					f.Formatted = "(dados bancários — sem chave)"
				} else {
					f.Formatted = fmt.Sprintf("%s (Tipo de Conta / Dados Bancários)", t)
				}
				return
			}
		}
		kind, valid := ValidatePixKey(raw)
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			f.Formatted = "(não informada)"
			if spec.Required {
				addDiag(SeverityError, "CNAB051", "Chave Pix obrigatória está em branco.", FixNone, "", "")
			}
		} else if !valid {
			f.Formatted = fmt.Sprintf("%s (%s)", trimmed, kind)
			addDiag(SeverityWarning, "CNAB052", fmt.Sprintf("Chave Pix %q: %s.", trimmed, kind), FixNone, "", "")
		} else {
			f.DomainDesc = kind
			f.Formatted = fmt.Sprintf("%s (%s)", trimmed, kind)
		}

	case FieldTxID:
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			f.Formatted = "(não informado)"
			if spec.Required {
				addDiag(SeverityError, "CNAB053", "TxId obrigatório está em branco.", FixNone, "", "")
			}
		} else {
			f.Formatted = trimmed
			isStatic := false
			if tc := pl.Field("tipo_cobranca"); tc != nil && strings.TrimSpace(tc.Raw) == "1" {
				isStatic = true
			}
			// J-52 Pix pos 211-240 is 30 chars and may carry short/static TxId
			if pl.Spec != nil && pl.Spec.ID == "cnab240_seg_j52_pix" {
				isStatic = true
			}
			if !ValidateTxID(trimmed, isStatic) {
				addDiag(SeverityWarning, "CNAB054",
					fmt.Sprintf("TxId %q fora do padrão BACEN (26–35 chars alfanuméricos para Dinâmico/CobV ou 1–25/'***' para Estático).", trimmed),
					FixNone, "", "")
			}
		}

	case FieldE2EID:
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			f.Formatted = "(não informado)"
			if spec.Required {
				addDiag(SeverityError, "CNAB053", "EndToEndId obrigatório está em branco.", FixNone, "", "")
			}
		} else {
			f.Formatted = trimmed
			if !ValidateE2EID(trimmed) {
				addDiag(SeverityWarning, "CNAB054",
					fmt.Sprintf("EndToEndId %q fora do padrão SPI/BACEN (32 chars: E/D + ISPB(8) + AAAAMMDDHHMM + seq(11)).", trimmed),
					FixNone, "", "")
			} else if len(trimmed) >= 9 {
				ispb := trimmed[1:9]
				if psp := ISPBName(ispb); psp != "" {
					f.Formatted = fmt.Sprintf("%s (PSP %s — %s)", trimmed, ispb, psp)
				}
			}
		}

	case FieldMultiCode:
		decodeMultiCodeField(pl, f)

	case FieldEnum:
		trimmed := strings.TrimSpace(raw)
		if desc, ok := spec.LookupDomain(raw); ok {
			f.DomainDesc = desc
			f.Formatted = fmt.Sprintf("%s — %s", trimmed, desc)
		} else if desc, ok := spec.LookupDomain(trimmed); ok {
			f.DomainDesc = desc
			f.Formatted = fmt.Sprintf("%s — %s", trimmed, desc)
		} else {
			f.Formatted = trimmed
			if f.Formatted == "" {
				f.Formatted = "(vazio)"
			}
			if trimmed == "" && spec.Required {
				addDiag(SeverityError, "CNAB060", "Campo codificado obrigatório está em branco.", FixNone, "", "")
			} else if trimmed != "" && (spec.Domain != nil || spec.DomainName != "") {
				// Only suppress all-zeros when NOT required!
				if !IsAllZeros(trimmed) || spec.Required {
					addDiag(SeverityWarning, "CNAB061",
						fmt.Sprintf("Código %q não catalogado na tabela FEBRABAN para %s.", trimmed, spec.Name),
						FixNone, "", "")
				}
			}
		}

	case FieldAlpha:
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			f.Formatted = "(vazio)"
			if spec.Required {
				addDiag(SeverityWarning, "CNAB070", "Campo obrigatório está em branco.", FixNone, "", "")
			}
		} else {
			f.Formatted = trimmed
			// Validate EMV Pix Copia e Cola CRC-16 CCITT if present in Pix payload fields!
			if spec.Key == "dados_qrcode_pix" || spec.Key == "email_ou_emv" {
				if isEMV, valid, exp := ValidateEMVCRC16(trimmed); isEMV {
					if valid {
						f.Formatted = "Payload EMV Pix Copia e Cola (CRC-16 válido)"
					} else {
						f.Formatted = "Payload EMV Pix Copia e Cola (CRC-16 INVÁLIDO)"
						msg := "Payload EMV Pix com CRC-16 CCITT inválido"
						if exp != "" {
							msg += fmt.Sprintf(" (esperado %s)", exp)
						}
						addDiag(SeverityError, "CNAB052", msg+".", FixNone, "", "")
					}
				}
			}
		}
	}
}

func isPercentMode(pl *ParsedLine, modeKey string) bool {
	if modeKey == "" || pl == nil {
		return false
	}
	mf := pl.Field(modeKey)
	if mf == nil {
		return false
	}
	code := strings.TrimSpace(mf.Raw)
	switch modeKey {
	case "codigo_multa", "modalidade_multa", "modalidade_abatimento":
		return code == "2"
	case "codigo_juros":
		return code == "2" || code == "4"
	case "codigo_desconto_1", "codigo_desconto_2", "codigo_desconto_3", "modalidade_desconto":
		return code == "2" || code == "5" || code == "6"
	case "modalidade_juros":
		return code == "2" || code == "3" || code == "4" || code == "6" || code == "7" || code == "8"
	default:
		return false
	}
}

func decodeMultiCodeField(pl *ParsedLine, f *ParsedField) {
	raw := f.Raw
	if IsAllSpaces(raw) {
		f.Formatted = "(nenhuma ocorrência)"
		return
	}
	domainName := f.Spec.DomainName
	// For G059 (Pagamentos), "00        " means "00 — Crédito ou Débito Efetivado" (the most common return success!).
	// Only skip all-zeros when the entire multi-slot field is zero-filled (e.g. "0000000000" filler on remessa)
	// or for Cobrança tables where "00" is an empty slot.
	if domainName == "g059_ocorrencias" {
		if len(raw) > 2 && IsAllZeros(raw) {
			f.Formatted = "(nenhuma ocorrência)"
			return
		}
	} else if IsAllZeros(strings.TrimSpace(raw)) {
		f.Formatted = "(nenhuma ocorrência)"
		return
	}

	// Context-sensitive FEBRABAN C047 table selection on CNAB 240 Segmento T:
	// mov 06/09/17 -> C047-C (Liquidação/Baixa), mov 28 -> C047-B (Tarifas), else C047-A (Rejeições).
	lookupTbl := SharedDomains[domainName]
	tableTitle := "Códigos decodificados"
	if domainName == "c047_rejeicoes" {
		if mf := pl.Field("codigo_movimento"); mf != nil {
			switch mf.Raw {
			case "06", "09", "17":
				lookupTbl = SharedDomains["c047_liquidacao"]
				tableTitle = "Motivos de Liquidação / Baixa (FEBRABAN C047-C)"
			case "28":
				lookupTbl = SharedDomains["c047_tarifas"]
				tableTitle = "Tarifas / Custas (FEBRABAN C047-B)"
			default:
				tableTitle = "Motivos de Rejeição (FEBRABAN C047-A)"
			}
		}
	}

	var decoded []string
	var hoverRows strings.Builder
	seen := make(map[string]bool, 5)
	fmt.Fprintf(&hoverRows, "**%s:**\n\n", tableTitle)
	for i := 0; i+1 < len(raw); i += 2 {
		code := raw[i : i+2]
		if code == "  " {
			continue
		}
		if code == "00" && domainName != "g059_ocorrencias" {
			continue
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		var desc string
		var ok bool
		if lookupTbl != nil {
			// Strictly consult the selected table (never fall back from C047-B/C to C047-A!).
			desc, ok = lookupTbl[code]
		} else {
			desc, ok = f.Spec.LookupDomain(code)
		}
		if ok {
			decoded = append(decoded, fmt.Sprintf("%s (%s)", code, desc))
			fmt.Fprintf(&hoverRows, "- `%s` — %s\n", code, desc)
		} else {
			decoded = append(decoded, code)
			fmt.Fprintf(&hoverRows, "- `%s` — *(código não catalogado)*\n", code)
		}
	}
	if len(decoded) == 0 {
		f.Formatted = "(nenhuma ocorrência)"
		return
	}
	f.Formatted = strings.Join(decoded, "; ")
	f.ExtraHover = hoverRows.String() + "\n"
}

func validateCPFCNPJField(pl *ParsedLine, f *ParsedField, addDiag func(Severity, string, string, FixKind, string, string)) {
	raw := f.Raw
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || IsAllZeros(trimmed) {
		f.Formatted = "(não informado)"
		// In CNAB 240 Seg B Pix, CPF/CNPJ is optional unless forma_iniciacao is 03 or 05
		req := f.Spec.Required
		if pl.Spec != nil && pl.Spec.ID == "cnab240_seg_b_pix" {
			if inic := pl.Field("forma_iniciacao"); inic != nil {
				c := strings.TrimSpace(inic.Raw)
				req = (c == "03" || c == "05")
			}
		}
		if req {
			addDiag(SeverityWarning, "CNAB045", "CPF/CNPJ obrigatório está zerado ou em branco.", FixNone, "", "")
		}
		return
	}

	// Determine doc type from sibling field if available.
	docType := ""
	if f.Spec.DocTypeField != "" {
		if sib := pl.Field(f.Spec.DocTypeField); sib != nil {
			docType = strings.TrimSpace(sib.Raw)
		}
	}

	var isCPF, isCNPJ bool
	// FEBRABAN CNAB 150 officially uses 1 = CNPJ and 2 = CPF (opposite of CNAB 240/400/750!).
	if pl.Spec != nil && pl.Spec.Layout == LayoutCNAB150 && (pl.RecordType == "E" || pl.RecordType == "F" || pl.RecordType == "I") {
		if docType == "1" {
			isCNPJ = true
		} else if docType == "2" {
			isCPF = true
		}
	} else {
		isCPF = docType == "1" || docType == "01"
		isCNPJ = docType == "2" || docType == "02"
	}

	rawRunes := []rune(raw)

	if isCPF {
		if !IsAllDigits(raw) {
			addDiag(SeverityError, "CNAB046", fmt.Sprintf("CPF deve conter apenas dígitos (encontrado %q).", raw), FixNone, "", "")
			f.Formatted = trimmed
			return
		}
		cpf := raw
		if len(cpf) > 11 {
			prefix := cpf[:len(cpf)-11]
			if !IsAllZeros(prefix) {
				addDiag(SeverityError, "CNAB047", fmt.Sprintf("Tipo de inscrição é CPF, mas o número %q excede 11 dígitos.", strings.TrimLeft(cpf, "0")), FixNone, "", "")
				f.Formatted = trimmed
				return
			}
			cpf = cpf[len(cpf)-11:]
		}
		if ValidateCPF(cpf) {
			f.Formatted = FormatCPF(cpf) + " (CPF válido)"
		} else {
			f.Formatted = FormatCPF(cpf) + " (CPF inválido)"
			addDiag(SeverityError, "CNAB048", fmt.Sprintf("CPF %s com dígito verificador inválido.", FormatCPF(cpf)), FixNone, "", "")
		}
		return
	}

	if isCNPJ {
		cnpjRunes := rawRunes
		if len(cnpjRunes) > 14 {
			prefix := string(cnpjRunes[:len(cnpjRunes)-14])
			if !IsAllZeros(prefix) {
				addDiag(SeverityError, "CNAB047", fmt.Sprintf("Tipo de inscrição é CNPJ, mas o número %q excede 14 dígitos.", strings.TrimLeft(trimmed, "0")), FixNone, "", "")
				f.Formatted = trimmed
				return
			}
			cnpjRunes = cnpjRunes[len(cnpjRunes)-14:]
		}
		cnpj := string(cnpjRunes)
		if ValidateCNPJ(cnpj) {
			f.Formatted = FormatCNPJ(cnpj) + " (CNPJ válido)"
		} else {
			f.Formatted = FormatCNPJ(cnpj) + " (CNPJ inválido)"
			addDiag(SeverityError, "CNAB049", fmt.Sprintf("CNPJ %s com dígito verificador inválido.", FormatCNPJ(cnpj)), FixNone, "", "")
		}
		return
	}

	// No explicit doc type (0/empty): format if digits look like CPF or CNPJ.
	if IsAllDigits(raw) {
		noLead := strings.TrimLeft(raw, "0")
		if len(noLead) <= 11 && len(raw) >= 11 && ValidateCPF(raw[len(raw)-11:]) {
			f.Formatted = FormatCPF(raw[len(raw)-11:])
		} else if len(raw) >= 14 && ValidateCNPJ(raw[len(raw)-14:]) {
			f.Formatted = FormatCNPJ(raw[len(raw)-14:])
		} else {
			f.Formatted = noLead
		}
	} else {
		f.Formatted = trimmed
	}
}

func validateCNAB240Structure(pf *ParsedFile) {
	firstIdx, lastIdx := findFirstLastNonEmpty(pf.Lines)
	if firstIdx == -1 {
		return
	}

	if pf.Lines[firstIdx].RecordType != "0" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: firstIdx, StartCol: 0, EndCol: min(pf.Lines[firstIdx].RuneLen, 8), Severity: SeverityError, Code: "CNAB100",
			Message: "Arquivo CNAB 240 deve iniciar com Header de Arquivo (Tipo de Registro = 0 na posição 8).",
		})
	}
	if pf.Lines[lastIdx].RecordType != "9" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: lastIdx, StartCol: 0, EndCol: min(pf.Lines[lastIdx].RuneLen, 8), Severity: SeverityError, Code: "CNAB101",
			Message: "Arquivo CNAB 240 deve terminar com Trailer de Arquivo (Tipo de Registro = 9 na posição 8).",
		})
	}

	headerBank := pf.BankCode
	var currentLot *LotSummary
	expectedSeq := 0
	seenLots := make(map[string]int)
	seenNossoNum := make(map[string]int)
	trailerArquivoCount := 0
	var prevSeg, prevMov, prevCamara string
	prevLine := -1

	clamp := func(pl *ParsedLine, c int) int {
		if c > pl.RuneLen {
			return pl.RuneLen
		}
		return c
	}

	for i := range pf.Lines {
		pl := &pf.Lines[i]
		if pl.Raw == "" || (pl.HasBOM && pl.RuneLen <= 1) {
			continue
		}
		bomOff := 0
		if pl.HasBOM {
			bomOff = 1
		}

		// Bank consistency across lines.
		if headerBank != "" && pl.RuneLen >= 3+bomOff {
			if bf := pl.Field("codigo_banco"); bf != nil && bf.Raw != headerBank && IsAllDigits(bf.Raw) {
				fk := FixReplaceFieldValue
				if bf.Truncated {
					fk = FixNone
				}
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: bf.StartCol, EndCol: bf.EndCol, Severity: SeverityWarning, Code: "CNAB102",
					Message:  fmt.Sprintf("Código do banco (%s) difere do Header de Arquivo (%s).", bf.Raw, headerBank),
					FieldKey: bf.Spec.Key, FieldName: bf.Spec.Name,
					FixKind: fk, FixTitle: fmt.Sprintf("Alinhar código do banco para %s", headerBank), FixValue: headerBank,
				})
			}
		}

		switch pl.RecordType {
		case "0":
			if i != firstIdx {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 7+bomOff), EndCol: clamp(pl, 8+bomOff), Severity: SeverityError, Code: "CNAB103",
					Message: "Header de Arquivo (tipo 0) duplicado; deve aparecer apenas na primeira linha.",
				})
			}
		case "1":
			if currentLot != nil {
				openPl := &pf.Lines[currentLot.StartLine]
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: currentLot.StartLine, StartCol: clamp(openPl, 3), EndCol: clamp(openPl, 8), Severity: SeverityError, Code: "CNAB104",
					Message: fmt.Sprintf("Lote %s aberto na linha %d não foi fechado por um Trailer de Lote (tipo 5) antes do lote %s.", currentLot.LotNumber, currentLot.StartLine+1, pl.LotNumber),
				})
				pf.Lots = append(pf.Lots, *currentLot)
			}
			if pl.LotNumber == "0000" || pl.LotNumber == "9999" {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 3), EndCol: clamp(pl, 7), Severity: SeverityError, Code: "CNAB105",
					Message: fmt.Sprintf("Número de lote inválido (%s) em Header de Lote (deve ser entre 0001 e 9998).", pl.LotNumber),
				})
			} else if prevL, dup := seenLots[pl.LotNumber]; dup {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 3), EndCol: clamp(pl, 7), Severity: SeverityError, Code: "CNAB105",
					Message: fmt.Sprintf("Número de lote %s duplicado (já usado na linha %d).", pl.LotNumber, prevL+1),
				})
			}
			seenLots[pl.LotNumber] = i
			svcCode := pl.Service
			svcName := SharedDomains["tipo_servico_240"][svcCode]
			if svcName == "" {
				svcName = "Serviço " + svcCode
			}
			if pf.ServiceName == "" {
				pf.ServiceName = svcName
			}
			currentLot = &LotSummary{
				LotNumber:   pl.LotNumber,
				ServiceCode: svcCode,
				ServiceName: svcName,
				FormaCode:   pl.Forma,
				StartLine:   i,
				EndLine:     i,
				RecordCount: 1,
			}
			expectedSeq = 1
			prevSeg, prevMov, prevCamara = "", "", ""
			prevLine = -1
			clear(seenNossoNum)

		case "2", "3", "4":
			if currentLot == nil {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 3), EndCol: clamp(pl, 8), Severity: SeverityError, Code: "CNAB106",
					Message: "Registro de detalhe encontrado fora de um Lote (falta Header de Lote tipo 1).",
				})
				continue
			}
			currentLot.RecordCount++
			currentLot.EndLine = i
			if lf := pl.Field("lote_servico"); lf != nil && lf.Raw != currentLot.LotNumber {
				fk := FixReplaceFieldValue
				if lf.Truncated {
					fk = FixNone
				}
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: lf.StartCol, EndCol: lf.EndCol, Severity: SeverityError, Code: "CNAB107",
					Message:  fmt.Sprintf("Lote do registro (%s) difere do lote ativo (%s).", lf.Raw, currentLot.LotNumber),
					FieldKey: lf.Spec.Key, FieldName: lf.Spec.Name,
					FixKind: fk, FixTitle: fmt.Sprintf("Corrigir lote para %s", currentLot.LotNumber), FixValue: currentLot.LotNumber,
				})
			}

			if pl.RecordType == "3" {
				currentLot.DetailCount++
				pf.DetailCount++

				// Check sequential record number in lot (pos 9-13, max 99999!).
				if seqF := pl.Field("num_sequencial_lote"); seqF != nil && !seqF.Truncated && IsAllDigits(seqF.Raw) {
					if expectedSeq > 99999 {
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: seqF.StartCol, EndCol: seqF.EndCol, Severity: SeverityError, Code: "CNAB117",
							Message:  fmt.Sprintf("Lote %s excedeu o limite máximo FEBRABAN de 99.999 registros de detalhe (pos. 9–13 tem 5 dígitos).", currentLot.LotNumber),
							FieldKey: seqF.Spec.Key, FieldName: seqF.Spec.Name,
						})
					} else {
						gotSeq, _ := strconv.Atoi(seqF.Raw)
						if gotSeq != expectedSeq {
							expStr := fmt.Sprintf("%05d", expectedSeq)
							pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
								Line: i, StartCol: seqF.StartCol, EndCol: seqF.EndCol, Severity: SeverityError, Code: "CNAB108",
								Message:  fmt.Sprintf("Número sequencial no lote incorreto: encontrado %s, esperado %s.", seqF.Raw, expStr),
								FieldKey: seqF.Spec.Key, FieldName: seqF.Spec.Name,
								FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Corrigir sequencial do lote para %s", expStr), FixValue: expStr,
							})
						}
					}
				}
				expectedSeq++

				// Segment pairing validation (P->Q on entrada 01, T->U, J->J52, A->B on TED/DOC/Pix).
				if prevSeg == "P" && prevMov == "01" && pl.Segment != "Q" {
					prevPl := &pf.Lines[prevLine]
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB109",
						Message: "Segmento P (Entrada de Título 01) normalmente deve ser seguido imediatamente pelo Segmento Q (Dados do Pagador).",
					})
				}
				if prevSeg == "T" && pl.Segment != "U" {
					prevPl := &pf.Lines[prevLine]
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB110",
						Message: "Segmento T (Retorno Cobrança) deve ser seguido pelo Segmento U (Valores Pagos/Crédito).",
					})
				}
				if prevSeg == "J" && pl.Segment != "J52" {
					prevPl := &pf.Lines[prevLine]
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB118",
						Message: "Segmento J (Pagamento de Boleto) normalmente exige Segmento J-52 complementar (Nova Plataforma de Cobrança / Pix).",
					})
				}
				if prevSeg == "A" && (prevCamara == "018" || prevCamara == "700" || prevCamara == "009" || currentLot.FormaCode == "41" || currentLot.FormaCode == "43" || currentLot.FormaCode == "45") && pl.Segment != "B" {
					prevPl := &pf.Lines[prevLine]
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB119",
						Message: "Segmento A (TED/DOC/Pix) normalmente exige Segmento B complementar com CPF/CNPJ ou chave Pix do favorecido.",
					})
				}

				// Duplicate Nosso Número check on Entrada (01) in Cobrança
				if pl.Segment == "P" {
					if mf := pl.Field("codigo_movimento"); mf != nil && mf.Raw == "01" {
						if nn := pl.Field("nosso_numero"); nn != nil {
							cleanNN := strings.TrimSpace(nn.Raw)
							if cleanNN != "" && !IsAllZeros(cleanNN) {
								if firstL, dup := seenNossoNum[cleanNN]; dup {
									pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
										Line: i, StartCol: nn.StartCol, EndCol: nn.EndCol, Severity: SeverityWarning, Code: "CNAB120",
										Message:  fmt.Sprintf("Nosso Número %q duplicado no Lote %s (já informado na linha %d).", cleanNN, currentLot.LotNumber, firstL+1),
										FieldKey: nn.Spec.Key, FieldName: nn.Spec.Name,
									})
								} else {
									seenNossoNum[cleanNN] = i
								}
							}
						}
					}
				}

				// Accumulate financial values carefully (respecting movement type & carteira!).
				switch pl.Segment {
				case "P":
					mov := ""
					if mf := pl.Field("codigo_movimento"); mf != nil {
						mov = mf.Raw
					}
					// Only count monetary value on Entrada (01) or when unknown; Baixa/Alteração don't represent new issuance
					if mov == "01" || mov == "" {
						if vf := pl.Field("valor_titulo"); vf != nil && IsAllDigits(vf.Raw) {
							if cents, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
								currentLot.TotalCents += cents
								currentLot.TitleCount++
								pf.TotalCents += cents
								pf.CobranCents += cents
								cart := 1
								if cf := pl.Field("codigo_carteira"); cf != nil {
									switch cf.Raw {
									case "2":
										cart = 2
									case "3":
										cart = 3
									case "4":
										cart = 4
									default:
										cart = 1
									}
								}
								currentLot.CentsByCarteira[cart] += cents
								currentLot.CountByCarteira[cart]++
							}
						}
					}
				case "T":
					mov := ""
					if mf := pl.Field("codigo_movimento"); mf != nil {
						mov = mf.Raw
					}
					// Skip rejected entries (03, 26, 30) from financial totals
					if mov != "03" && mov != "26" && mov != "30" {
						if vf := pl.Field("valor_titulo"); vf != nil && IsAllDigits(vf.Raw) {
							if cents, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
								currentLot.TotalCents += cents
								currentLot.TitleCount++
								pf.TotalCents += cents
								pf.CobranCents += cents
							}
						}
					}
				case "A", "J", "N", "O":
					tpMov := ""
					if tf := pl.Field("tipo_movimento"); tf != nil {
						tpMov = tf.Raw
					}
					// Do not add Estorno (3) or Exclusão (9) as positive outgoing payment
					if tpMov != "3" && tpMov != "9" {
						if vf := pl.Field("valor_pagamento"); vf != nil && IsAllDigits(vf.Raw) {
							if cents, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
								currentLot.TotalCents += cents
								currentLot.TitleCount++
								pf.TotalCents += cents
								pf.PagamCents += cents
							}
						}
					}
				case "E":
					if vf := pl.Field("valor_lancamento"); vf != nil && IsAllDigits(vf.Raw) {
						if cents, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
							if tf := pl.Field("tipo_lancamento"); tf != nil {
								switch tf.Raw {
								case "D":
									currentLot.TotalDebitsCents += cents
								case "C":
									currentLot.TotalCreditsCents += cents
								}
							}
						}
					}
				}

				prevSeg = pl.Segment
				prevLine = i
				if mf := pl.Field("codigo_movimento"); mf != nil {
					prevMov = mf.Raw
				} else {
					prevMov = ""
				}
				if cf := pl.Field("camara_centralizadora"); cf != nil {
					prevCamara = cf.Raw
				} else {
					prevCamara = ""
				}
			}

		case "5":
			if currentLot == nil {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 3), EndCol: clamp(pl, 8), Severity: SeverityError, Code: "CNAB111",
					Message: "Trailer de Lote (tipo 5) encontrado sem um Header de Lote (tipo 1) correspondente.",
				})
				continue
			}
			// Check trailing unpaired P/T/J before closing lot.
			if prevSeg == "P" && prevMov == "01" {
				prevPl := &pf.Lines[prevLine]
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB109",
					Message: "Segmento P (Entrada de Título 01) encerrado sem Segmento Q (Dados do Pagador).",
				})
			}
			if prevSeg == "T" {
				prevPl := &pf.Lines[prevLine]
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB110",
					Message: "Segmento T encerrado sem Segmento U complementar.",
				})
			}
			if prevSeg == "J" {
				prevPl := &pf.Lines[prevLine]
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: prevLine, StartCol: clamp(prevPl, 13), EndCol: clamp(prevPl, 14), Severity: SeverityWarning, Code: "CNAB118",
					Message: "Segmento J encerrado sem Segmento J-52 complementar.",
				})
			}

			currentLot.RecordCount++
			currentLot.EndLine = i
			currentLot.HasTrailer = true
			currentLot.TrailerLine = i

			if lf := pl.Field("lote_servico"); lf != nil && lf.Raw != currentLot.LotNumber {
				fk := FixReplaceFieldValue
				if lf.Truncated {
					fk = FixNone
				}
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: lf.StartCol, EndCol: lf.EndCol, Severity: SeverityError, Code: "CNAB107",
					Message:  fmt.Sprintf("Número do lote no Trailer (%s) difere do Header de Lote (%s).", lf.Raw, currentLot.LotNumber),
					FieldKey: lf.Spec.Key, FieldName: lf.Spec.Name,
					FixKind: fk, FixTitle: fmt.Sprintf("Corrigir lote para %s", currentLot.LotNumber), FixValue: currentLot.LotNumber,
				})
			}

			// Reconcile lot record count.
			if qf := pl.Field("qtd_registros_lote"); qf != nil && !qf.Truncated && IsAllDigits(qf.Raw) {
				decl, _ := strconv.Atoi(qf.Raw)
				currentLot.DeclaredCount = decl
				if decl != currentLot.RecordCount {
					expStr := fmt.Sprintf("%0*d", qf.Spec.Length(), currentLot.RecordCount)
					fk := FixReplaceFieldValue
					if len(expStr) > qf.Spec.Length() {
						fk = FixNone
					}
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: qf.StartCol, EndCol: qf.EndCol, Severity: SeverityError, Code: "CNAB112",
						Message:  fmt.Sprintf("Quantidade de registros no Trailer de Lote (%d) diverge da contagem real do lote (%d).", decl, currentLot.RecordCount),
						FieldKey: qf.Spec.Key, FieldName: qf.Spec.Name,
						FixKind: fk, FixTitle: fmt.Sprintf("Atualizar quantidade de registros do lote para %d (%s)", currentLot.RecordCount, expStr), FixValue: expStr,
					})
				}
			}

			// Reconcile financial total in Trailer de Lote (Pagamentos).
			if sf := pl.Field("somatoria_valores"); sf != nil && !sf.Truncated && IsAllDigits(sf.Raw) {
				declCents, _ := strconv.ParseInt(sf.Raw, 10, 64)
				currentLot.DeclaredCents = declCents
				if declCents != currentLot.TotalCents {
					// In Retorno, rejected payments may reduce declared total -> warning instead of hard error
					sev := SeverityError
					if pf.Direction == DirectionRetorno {
						sev = SeverityWarning
					}
					expStr := fmt.Sprintf("%0*d", sf.Spec.Length(), currentLot.TotalCents)
					fk := FixReplaceFieldValue
					if len(expStr) > sf.Spec.Length() || pf.Direction == DirectionRetorno {
						fk = FixNone
					}
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: sf.StartCol, EndCol: sf.EndCol, Severity: sev, Code: "CNAB113",
						Message:  fmt.Sprintf("Somatória de valores no Trailer de Lote (%s) diverge da soma dos detalhes (%s).", FormatCentsBRL(declCents), FormatCentsBRL(currentLot.TotalCents)),
						FieldKey: sf.Spec.Key, FieldName: sf.Spec.Name,
						FixKind: fk, FixTitle: fmt.Sprintf("Atualizar somatória do lote para %s", FormatCentsBRL(currentLot.TotalCents)), FixValue: expStr,
					})
				}
			}

			// Reconcile Cobrança Trailer ONLY on Remessa (in Retorno banks report full portfolio balance "em ser"!).
			if pf.Direction != DirectionRetorno && pl.Spec != nil && pl.Spec.ID == "cnab240_trailer_lote_cobranca" {
				reconcileCobrancaTrailer(pf, pl, currentLot, i)
			}

			// Reconcile Extrato Trailer (debits & credits).
			if pl.Spec != nil && pl.Spec.ID == "cnab240_trailer_lote_extrato" {
				if df := pl.Field("somatoria_debitos"); df != nil && !df.Truncated && IsAllDigits(df.Raw) {
					declDeb, _ := strconv.ParseInt(df.Raw, 10, 64)
					if declDeb != currentLot.TotalDebitsCents {
						expStr := fmt.Sprintf("%0*d", df.Spec.Length(), currentLot.TotalDebitsCents)
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: df.StartCol, EndCol: df.EndCol, Severity: SeverityWarning, Code: "CNAB121",
							Message:  fmt.Sprintf("Somatória de débitos no Trailer do Extrato (%s) diverge da soma dos Segmentos E (%s).", FormatCentsBRL(declDeb), FormatCentsBRL(currentLot.TotalDebitsCents)),
							FieldKey: df.Spec.Key, FieldName: df.Spec.Name,
							FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar total de débitos para %s", FormatCentsBRL(currentLot.TotalDebitsCents)), FixValue: expStr,
						})
					}
				}
				if cf := pl.Field("somatoria_creditos"); cf != nil && !cf.Truncated && IsAllDigits(cf.Raw) {
					declCred, _ := strconv.ParseInt(cf.Raw, 10, 64)
					if declCred != currentLot.TotalCreditsCents {
						expStr := fmt.Sprintf("%0*d", cf.Spec.Length(), currentLot.TotalCreditsCents)
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: cf.StartCol, EndCol: cf.EndCol, Severity: SeverityWarning, Code: "CNAB122",
							Message:  fmt.Sprintf("Somatória de créditos no Trailer do Extrato (%s) diverge da soma dos Segmentos E (%s).", FormatCentsBRL(declCred), FormatCentsBRL(currentLot.TotalCreditsCents)),
							FieldKey: cf.Spec.Key, FieldName: cf.Spec.Name,
							FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar total de créditos para %s", FormatCentsBRL(currentLot.TotalCreditsCents)), FixValue: expStr,
						})
					}
				}
			}

			pf.Lots = append(pf.Lots, *currentLot)
			currentLot = nil
			prevSeg, prevMov, prevCamara = "", "", ""

		case "9":
			trailerArquivoCount++
			if trailerArquivoCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: clamp(pl, 7), EndCol: clamp(pl, 8), Severity: SeverityError, Code: "CNAB123",
					Message: "Trailer de Arquivo (tipo 9) duplicado; deve aparecer apenas na última linha.",
				})
			}
			if currentLot != nil {
				openPl := &pf.Lines[currentLot.StartLine]
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: currentLot.StartLine, StartCol: clamp(openPl, 3), EndCol: clamp(openPl, 8), Severity: SeverityError, Code: "CNAB104",
					Message: fmt.Sprintf("Lote %s aberto na linha %d não foi fechado antes do Trailer de Arquivo.", currentLot.LotNumber, currentLot.StartLine+1),
				})
				pf.Lots = append(pf.Lots, *currentLot)
				currentLot = nil
			}
			if ql := pl.Field("qtd_lotes_arquivo"); ql != nil && !ql.Truncated && IsAllDigits(ql.Raw) {
				declLots, _ := strconv.Atoi(ql.Raw)
				if declLots != len(pf.Lots) {
					expStr := fmt.Sprintf("%0*d", ql.Spec.Length(), len(pf.Lots))
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: ql.StartCol, EndCol: ql.EndCol, Severity: SeverityError, Code: "CNAB115",
						Message:  fmt.Sprintf("Quantidade de lotes no Trailer de Arquivo (%d) diverge do total real de lotes (%d).", declLots, len(pf.Lots)),
						FieldKey: ql.Spec.Key, FieldName: ql.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar quantidade de lotes para %d (%s)", len(pf.Lots), expStr), FixValue: expStr,
					})
				}
			}
			if qr := pl.Field("qtd_registros_arquivo"); qr != nil && !qr.Truncated && IsAllDigits(qr.Raw) {
				declRegs, _ := strconv.Atoi(qr.Raw)
				if declRegs != pf.NonEmptyLines {
					expStr := fmt.Sprintf("%0*d", qr.Spec.Length(), pf.NonEmptyLines)
					fk := FixReplaceFieldValue
					if len(expStr) > qr.Spec.Length() {
						fk = FixNone
					}
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: qr.StartCol, EndCol: qr.EndCol, Severity: SeverityError, Code: "CNAB116",
						Message:  fmt.Sprintf("Quantidade de registros no Trailer de Arquivo (%d) diverge do total real de linhas (%d).", declRegs, pf.NonEmptyLines),
						FieldKey: qr.Spec.Key, FieldName: qr.Spec.Name,
						FixKind: fk, FixTitle: fmt.Sprintf("Atualizar quantidade de registros para %d (%s)", pf.NonEmptyLines, expStr), FixValue: expStr,
					})
				}
			}
		}
	}

	if currentLot != nil {
		openPl := &pf.Lines[currentLot.StartLine]
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: currentLot.StartLine, StartCol: clamp(openPl, 3), EndCol: clamp(openPl, 8), Severity: SeverityError, Code: "CNAB104",
			Message: fmt.Sprintf("Lote %s aberto na linha %d não possui Trailer de Lote (tipo 5).", currentLot.LotNumber, currentLot.StartLine+1),
		})
		pf.Lots = append(pf.Lots, *currentLot)
	}
}

func reconcileCobrancaTrailer(pf *ParsedFile, pl *ParsedLine, lot *LotSummary, line int) {
	type cartPair struct {
		idx      int
		valKey   string
		cntKey   string
		cartName string
	}
	pairs := []cartPair{
		{1, "valor_titulos_simples", "qtd_titulos_simples", "Simples"},
		{2, "valor_titulos_vinculada", "qtd_titulos_vinculada", "Vinculada"},
		{3, "valor_titulos_caucionada", "qtd_titulos_caucionada", "Caucionada"},
		{4, "valor_titulos_descontada", "qtd_titulos_descontada", "Descontada"},
	}

	var sumDeclared int64
	for _, p := range pairs {
		if f := pl.Field(p.valKey); f != nil && IsAllDigits(f.Raw) {
			v, _ := strconv.ParseInt(f.Raw, 10, 64)
			sumDeclared += v
		}
	}
	// Many banks allow all-zero portfolio totals on Remessa; only reconcile if at least one portfolio is populated!
	if sumDeclared == 0 {
		return
	}

	for _, p := range pairs {
		vf := pl.Field(p.valKey)
		if vf == nil || vf.Truncated || !IsAllDigits(vf.Raw) {
			continue
		}
		declCents, _ := strconv.ParseInt(vf.Raw, 10, 64)
		expCents := lot.CentsByCarteira[p.idx]
		if declCents != expCents {
			expStr := fmt.Sprintf("%0*d", vf.Spec.Length(), expCents)
			fk := FixReplaceFieldValue
			if len(expStr) > vf.Spec.Length() {
				fk = FixNone
			}
			pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
				Line: line, StartCol: vf.StartCol, EndCol: vf.EndCol, Severity: SeverityWarning, Code: "CNAB114",
				Message:  fmt.Sprintf("Total Cobrança %s no Trailer de Lote (%s) difere da soma dos Segmentos P (%s).", p.cartName, FormatCentsBRL(declCents), FormatCentsBRL(expCents)),
				FieldKey: vf.Spec.Key, FieldName: vf.Spec.Name,
				FixKind: fk, FixTitle: fmt.Sprintf("Atualizar total Cobrança %s para %s", p.cartName, FormatCentsBRL(expCents)), FixValue: expStr,
			})
		}
		cf := pl.Field(p.cntKey)
		if cf != nil && !cf.Truncated && IsAllDigits(cf.Raw) {
			declCnt, _ := strconv.Atoi(cf.Raw)
			expCnt := lot.CountByCarteira[p.idx]
			if declCnt != expCnt {
				expStr := fmt.Sprintf("%0*d", cf.Spec.Length(), expCnt)
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: line, StartCol: cf.StartCol, EndCol: cf.EndCol, Severity: SeverityWarning, Code: "CNAB114",
					Message:  fmt.Sprintf("Quantidade de títulos %s no Trailer de Lote (%d) difere dos Segmentos P (%d).", p.cartName, declCnt, expCnt),
					FieldKey: cf.Spec.Key, FieldName: cf.Spec.Name,
					FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar quantidade de títulos %s para %d", p.cartName, expCnt), FixValue: expStr,
				})
			}
		}
	}
}

func validateCNAB400Structure(pf *ParsedFile) {
	firstIdx, lastIdx := findFirstLastNonEmpty(pf.Lines)
	if firstIdx == -1 {
		return
	}
	if pf.Lines[firstIdx].RecordType != "0" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: firstIdx, StartCol: 0, EndCol: min(pf.Lines[firstIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB200",
			Message: "Arquivo CNAB 400 deve iniciar com Header (Tipo de Registro = 0 na posição 1).",
		})
	}
	if pf.Lines[lastIdx].RecordType != "9" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: lastIdx, StartCol: 0, EndCol: min(pf.Lines[lastIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB201",
			Message: "Arquivo CNAB 400 deve terminar com Trailer (Tipo de Registro = 9 na posição 1).",
		})
	}

	seq := 0
	headerCount, trailerCount := 0, 0
	seenNossoNum := make(map[string]int)

	for i := range pf.Lines {
		pl := &pf.Lines[i]
		if pl.Raw == "" || (pl.HasBOM && pl.RuneLen <= 1) {
			continue
		}
		seq++
		if sf := pl.Field("numero_sequencial"); sf != nil && !sf.Truncated && IsAllDigits(sf.Raw) {
			if seq > 999999 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: sf.StartCol, EndCol: sf.EndCol, Severity: SeverityError, Code: "CNAB205",
					Message: "Arquivo CNAB 400 excedeu o limite máximo de 999.999 registros (pos. 395–400 tem 6 dígitos).",
				})
			} else {
				got, _ := strconv.Atoi(sf.Raw)
				if got != seq {
					expStr := fmt.Sprintf("%06d", seq)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: sf.StartCol, EndCol: sf.EndCol, Severity: SeverityError, Code: "CNAB202",
						Message:  fmt.Sprintf("Número sequencial do registro (pos. 395–400) incorreto: encontrado %s, esperado %s.", sf.Raw, expStr),
						FieldKey: sf.Spec.Key, FieldName: sf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Corrigir sequencial para %s", expStr), FixValue: expStr,
					})
				}
			}
		}

		switch pl.RecordType {
		case "0":
			headerCount++
			if headerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB206",
					Message: "Header de Arquivo (tipo 0) duplicado no CNAB 400.",
				})
			}
			// Itaú (341) Header DAC validation: Mod-10 of agência (4) + conta (5).
			if pf.BankCode == "341" {
				ag := pl.Field("agencia")
				ct := pl.Field("conta")
				dv := pl.Field("conta_dv")
				if ag != nil && ct != nil && dv != nil && !dv.Truncated &&
					!IsAllZeros(ag.Raw) && !IsAllZeros(ct.Raw) && IsAllDigits(dv.Raw) {
					if exp, ok := CalcItauContaDAC(ag.Raw, ct.Raw); ok && dv.Raw != exp {
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: dv.StartCol, EndCol: dv.EndCol, Severity: SeverityWarning, Code: "CNAB069",
							Message:  fmt.Sprintf("DAC da conta Itaú (pos. %s) divergente: encontrado %q, esperado %q (Módulo 10 de Agência %s + Conta %s).", dv.Spec.PosRange(), dv.Raw, exp, ag.Raw, ct.Raw),
							FieldKey: dv.Spec.Key, FieldName: dv.Spec.Name,
							FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Corrigir DAC da conta Itaú para %q", exp), FixValue: exp,
						})
					}
				}
			}
		case "1", "7":
			pf.DetailCount++
			// Bradesco (237) Remessa Nosso Número DV validation: Mod-11 (weights 2..7) of carteira (2) + nosso_numero (11).
			if pf.BankCode == "237" && pl.Spec != nil && pl.Spec.ID == "cnab400_detalhe_remessa_237" {
				idBenef := pl.Field("identificacao_empresa_banco")
				nn := pl.Field("nosso_numero")
				dv := pl.Field("nosso_numero_dv")
				if idBenef != nil && nn != nil && dv != nil && !dv.Truncated &&
					len(idBenef.Raw) >= 4 && !IsAllZeros(nn.Raw) && strings.TrimSpace(dv.Raw) != "" {
					cart2 := idBenef.Raw[2:4]
					if exp, ok := CalcBradescoNossoNumeroDV(cart2, nn.Raw); ok && strings.ToUpper(dv.Raw) != exp {
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: dv.StartCol, EndCol: dv.EndCol, Severity: SeverityWarning, Code: "CNAB068",
							Message:  fmt.Sprintf("DV do Nosso Número Bradesco (pos. %s) divergente: encontrado %q, esperado %q (Módulo 11 de Carteira %s + Nosso Número %s).", dv.Spec.PosRange(), dv.Raw, exp, cart2, nn.Raw),
							FieldKey: dv.Spec.Key, FieldName: dv.Spec.Name,
							FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Corrigir DV do Nosso Número Bradesco para %q", exp), FixValue: exp,
						})
					}
				}
			}
			oc := ""
			if of := pl.Field("codigo_ocorrencia"); of != nil {
				oc = of.Raw
			}
			// Check duplicate Nosso Número on Entrada (01)
			if pf.Direction == DirectionRemessa && oc == "01" {
				if nn := pl.Field("nosso_numero"); nn != nil {
					cleanNN := strings.TrimSpace(nn.Raw)
					if cleanNN != "" && !IsAllZeros(cleanNN) {
						if firstL, dup := seenNossoNum[cleanNN]; dup {
							pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
								Line: i, StartCol: nn.StartCol, EndCol: nn.EndCol, Severity: SeverityWarning, Code: "CNAB207",
								Message:  fmt.Sprintf("Nosso Número %q duplicado no arquivo (já informado na linha %d).", cleanNN, firstL+1),
								FieldKey: nn.Spec.Key, FieldName: nn.Spec.Name,
							})
						} else {
							seenNossoNum[cleanNN] = i
						}
					}
				}
			}
			if oc != "03" && oc != "26" && oc != "30" {
				if vf := pl.Field("valor_titulo"); vf != nil && IsAllDigits(vf.Raw) {
					if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
						pf.TotalCents += c
						pf.CobranCents += c
					}
				}
			}
		case "9":
			trailerCount++
			if trailerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB208",
					Message: "Trailer de Arquivo (tipo 9) duplicado no CNAB 400.",
				})
			}
			if qf := pl.Field("qtd_total_linhas"); qf != nil && !qf.Truncated && IsAllDigits(qf.Raw) {
				decl, _ := strconv.Atoi(qf.Raw)
				if decl != pf.NonEmptyLines {
					expStr := fmt.Sprintf("%0*d", qf.Spec.Length(), pf.NonEmptyLines)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: qf.StartCol, EndCol: qf.EndCol, Severity: SeverityError, Code: "CNAB203",
						Message:  fmt.Sprintf("Quantidade total de linhas no Trailer (%d) diverge do total real (%d).", decl, pf.NonEmptyLines),
						FieldKey: qf.Spec.Key, FieldName: qf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar total de linhas para %d", pf.NonEmptyLines), FixValue: expStr,
					})
				}
			}
			if vf := pl.Field("valor_total_titulos"); vf != nil && !vf.Truncated && IsAllDigits(vf.Raw) {
				decl, _ := strconv.ParseInt(vf.Raw, 10, 64)
				if decl != pf.TotalCents {
					expStr := fmt.Sprintf("%0*d", vf.Spec.Length(), pf.TotalCents)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: vf.StartCol, EndCol: vf.EndCol, Severity: SeverityError, Code: "CNAB204",
						Message:  fmt.Sprintf("Valor total no Trailer (%s) diverge da soma dos títulos (%s).", FormatCentsBRL(decl), FormatCentsBRL(pf.TotalCents)),
						FieldKey: vf.Spec.Key, FieldName: vf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar valor total para %s", FormatCentsBRL(pf.TotalCents)), FixValue: expStr,
					})
				}
			}
		}
	}
}

func validateCNAB150Structure(pf *ParsedFile) {
	firstIdx, lastIdx := findFirstLastNonEmpty(pf.Lines)
	if firstIdx == -1 {
		return
	}
	if pf.Lines[firstIdx].RecordType != "A" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: firstIdx, StartCol: 0, EndCol: min(pf.Lines[firstIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB300",
			Message: "Arquivo CNAB 150 deve iniciar com Registro A (Header de Arquivo).",
		})
	}
	if pf.Lines[lastIdx].RecordType != "Z" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: lastIdx, StartCol: 0, EndCol: min(pf.Lines[lastIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB301",
			Message: "Arquivo CNAB 150 deve terminar com Registro Z (Trailer de Arquivo).",
		})
	}

	headerCount, trailerCount := 0, 0
	var totalAllFCents int64
	var totalPaidFCents int64

	for i := range pf.Lines {
		pl := &pf.Lines[i]
		if pl.Raw == "" || (pl.HasBOM && pl.RuneLen <= 1) {
			continue
		}
		switch pl.RecordType {
		case "A":
			headerCount++
			if headerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB304",
					Message: "Header A duplicado no CNAB 150.",
				})
			}
		case "E":
			pf.DetailCount++
			if vf := pl.Field("valor_debito"); vf != nil && IsAllDigits(vf.Raw) {
				if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
					pf.TotalCents += c
				}
			}
		case "F":
			pf.DetailCount++
			if vf := pl.Field("valor_debito"); vf != nil && IsAllDigits(vf.Raw) {
				if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
					totalAllFCents += c
					if rf := pl.Field("codigo_retorno"); rf == nil || rf.Raw == "00" || rf.Raw == "31" {
						totalPaidFCents += c
					}
				}
			}
		case "G":
			pf.DetailCount++
			if vf := pl.Field("valor_recebido"); vf != nil && IsAllDigits(vf.Raw) {
				if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
					pf.TotalCents += c
				}
			}
		case "Z":
			trailerCount++
			if trailerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB305",
					Message: "Trailer Z duplicado no CNAB 150.",
				})
			}
			// Effective total: include F paid (or all F if Trailer declares all F, as some banks sum all F records).
			expectedTotal := pf.TotalCents + totalPaidFCents
			altTotal := pf.TotalCents + totalAllFCents
			pf.TotalCents = expectedTotal

			if qf := pl.Field("total_registros"); qf != nil && !qf.Truncated && IsAllDigits(qf.Raw) {
				decl, _ := strconv.Atoi(qf.Raw)
				if decl != pf.NonEmptyLines {
					expStr := fmt.Sprintf("%0*d", qf.Spec.Length(), pf.NonEmptyLines)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: qf.StartCol, EndCol: qf.EndCol, Severity: SeverityError, Code: "CNAB302",
						Message:  fmt.Sprintf("Total de registros no Trailer Z (%d) diverge do total real (%d).", decl, pf.NonEmptyLines),
						FieldKey: qf.Spec.Key, FieldName: qf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar total de registros para %d (%s)", pf.NonEmptyLines, expStr), FixValue: expStr,
					})
				}
			}
			if vf := pl.Field("valor_total"); vf != nil && !vf.Truncated && IsAllDigits(vf.Raw) {
				decl, _ := strconv.ParseInt(vf.Raw, 10, 64)
				if decl != expectedTotal && decl != altTotal {
					expStr := fmt.Sprintf("%0*d", vf.Spec.Length(), expectedTotal)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: vf.StartCol, EndCol: vf.EndCol, Severity: SeverityError, Code: "CNAB303",
						Message:  fmt.Sprintf("Valor total no Trailer Z (%s) diverge da soma dos lançamentos (%s).", FormatCentsBRL(decl), FormatCentsBRL(expectedTotal)),
						FieldKey: vf.Spec.Key, FieldName: vf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar valor total para %s", FormatCentsBRL(expectedTotal)), FixValue: expStr,
					})
				} else if decl == altTotal && altTotal != expectedTotal {
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: vf.StartCol, EndCol: vf.EndCol, Severity: SeverityInfo, Code: "CNAB306",
						Message:  fmt.Sprintf("Trailer Z (%s) inclui registros F não efetivados/rejeitados; total efetivado (código 00/31) é %s.", FormatCentsBRL(decl), FormatCentsBRL(expectedTotal)),
						FieldKey: vf.Spec.Key, FieldName: vf.Spec.Name,
					})
				}
			}
		default:
			pf.DetailCount++
		}
	}
}

func validateCNAB750Structure(pf *ParsedFile) {
	firstIdx, lastIdx := findFirstLastNonEmpty(pf.Lines)
	if firstIdx == -1 {
		return
	}
	if pf.Lines[firstIdx].RecordType != "0" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: firstIdx, StartCol: 0, EndCol: min(pf.Lines[firstIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB400",
			Message: "Arquivo CNAB 750 (Pix) deve iniciar com Header (Tipo de Registro = 0).",
		})
	}
	if pf.Lines[lastIdx].RecordType != "9" {
		pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
			Line: lastIdx, StartCol: 0, EndCol: min(pf.Lines[lastIdx].RuneLen, 1), Severity: SeverityError, Code: "CNAB401",
			Message: "Arquivo CNAB 750 (Pix) deve terminar com Trailer (Tipo de Registro = 9).",
		})
	}

	seq := 0
	headerCount, trailerCount := 0, 0
	var reg1Cents, reg5Cents int64
	seenTxID := make(map[string]int)

	for i := range pf.Lines {
		pl := &pf.Lines[i]
		if pl.Raw == "" || (pl.HasBOM && pl.RuneLen <= 1) {
			continue
		}
		seq++
		if sf := pl.Field("numero_sequencial"); sf != nil && !sf.Truncated && IsAllDigits(sf.Raw) {
			if seq > 999999 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: sf.StartCol, EndCol: sf.EndCol, Severity: SeverityError, Code: "CNAB405",
					Message: "Arquivo CNAB 750 excedeu o limite máximo de 999.999 registros (pos. 745–750).",
				})
			} else {
				got, _ := strconv.Atoi(sf.Raw)
				if got != seq {
					expStr := fmt.Sprintf("%06d", seq)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: sf.StartCol, EndCol: sf.EndCol, Severity: SeverityError, Code: "CNAB402",
						Message:  fmt.Sprintf("Sequencial do registro (pos. 745–750) incorreto: encontrado %s, esperado %s.", sf.Raw, expStr),
						FieldKey: sf.Spec.Key, FieldName: sf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Corrigir sequencial para %s", expStr), FixValue: expStr,
					})
				}
			}
		}

		switch pl.RecordType {
		case "0":
			headerCount++
			if headerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB406",
					Message: "Header Pix (tipo 0) duplicado no CNAB 750.",
				})
			}
		case "1":
			pf.DetailCount++
			if tx := pl.Field("txid"); tx != nil {
				cleanTx := strings.TrimSpace(tx.Raw)
				if cleanTx != "" && cleanTx != "***" {
					if firstL, dup := seenTxID[cleanTx]; dup {
						pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
							Line: i, StartCol: tx.StartCol, EndCol: tx.EndCol, Severity: SeverityWarning, Code: "CNAB407",
							Message:  fmt.Sprintf("TxId %q duplicado no arquivo CNAB 750 (já informado na linha %d).", cleanTx, firstL+1),
							FieldKey: tx.Spec.Key, FieldName: tx.Spec.Name,
						})
					} else {
						seenTxID[cleanTx] = i
					}
				}
			}
			if vf := pl.Field("valor_original"); vf != nil && IsAllDigits(vf.Raw) {
				if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
					reg1Cents += c
				}
			}
		case "5":
			pf.DetailCount++
			if vf := pl.Field("valor_pago"); vf != nil && IsAllDigits(vf.Raw) {
				if c, err := strconv.ParseInt(vf.Raw, 10, 64); err == nil {
					reg5Cents += c
				}
			}
		case "9":
			trailerCount++
			if trailerCount > 1 {
				pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
					Line: i, StartCol: 0, EndCol: 1, Severity: SeverityError, Code: "CNAB408",
					Message: "Trailer Pix (tipo 9) duplicado no CNAB 750.",
				})
			}
			// Use Reg 1 total when present; in Retorno with only Reg 5 (Liquidações), use Reg 5 total!
			expectedCents := reg1Cents
			if reg1Cents == 0 && reg5Cents > 0 {
				expectedCents = reg5Cents
			}
			pf.TotalCents = expectedCents

			if qf := pl.Field("qtd_registros_detalhe"); qf != nil && !qf.Truncated && IsAllDigits(qf.Raw) {
				decl, _ := strconv.Atoi(qf.Raw)
				if decl != pf.DetailCount {
					expStr := fmt.Sprintf("%0*d", qf.Spec.Length(), pf.DetailCount)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: qf.StartCol, EndCol: qf.EndCol, Severity: SeverityError, Code: "CNAB403",
						Message:  fmt.Sprintf("Quantidade de registros de detalhe no Trailer (%d) diverge do total real (%d).", decl, pf.DetailCount),
						FieldKey: qf.Spec.Key, FieldName: qf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar quantidade de detalhes para %d", pf.DetailCount), FixValue: expStr,
					})
				}
			}
			if vf := pl.Field("valor_total"); vf != nil && !vf.Truncated && IsAllDigits(vf.Raw) {
				decl, _ := strconv.ParseInt(vf.Raw, 10, 64)
				if decl != expectedCents {
					expStr := fmt.Sprintf("%0*d", vf.Spec.Length(), expectedCents)
					pf.Diagnostics = append(pf.Diagnostics, Diagnostic{
						Line: i, StartCol: vf.StartCol, EndCol: vf.EndCol, Severity: SeverityError, Code: "CNAB404",
						Message:  fmt.Sprintf("Valor total no Trailer Pix (%s) diverge da soma das transações (%s).", FormatCentsBRL(decl), FormatCentsBRL(expectedCents)),
						FieldKey: vf.Spec.Key, FieldName: vf.Spec.Name,
						FixKind: FixReplaceFieldValue, FixTitle: fmt.Sprintf("Atualizar valor total para %s", FormatCentsBRL(expectedCents)), FixValue: expStr,
					})
				}
			}
		default:
			pf.DetailCount++
		}
	}
	if pf.TotalCents == 0 {
		if reg1Cents > 0 {
			pf.TotalCents = reg1Cents
		} else {
			pf.TotalCents = reg5Cents
		}
	}
}

func finalizeDiagnostics(pf *ParsedFile) {
	if len(pf.Diagnostics) > 1 {
		sort.SliceStable(pf.Diagnostics, func(i, j int) bool {
			a, b := pf.Diagnostics[i], pf.Diagnostics[j]
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			if a.StartCol != b.StartCol {
				return a.StartCol < b.StartCol
			}
			if a.EndCol != b.EndCol {
				return a.EndCol < b.EndCol
			}
			return a.Code < b.Code
		})
	}
	for _, d := range pf.Diagnostics {
		if d.Line >= 0 && d.Line < len(pf.Lines) {
			switch d.Severity {
			case SeverityError:
				pf.Lines[d.Line].ErrorCount++
			case SeverityWarning:
				pf.Lines[d.Line].WarnCount++
			}
		}
	}
}

func isEmptyDisplay(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || s == "(vazio)" || s == "(não informada)" || s == "(não informado)" || s == "(nenhuma ocorrência)"
}

func buildLineSummary(pl *ParsedLine, layout LayoutType) string {
	if pl.Spec == nil {
		return ""
	}
	get := func(k string) string {
		if f := pl.Field(k); f != nil {
			return f.Formatted
		}
		return ""
	}
	parts := make([]string, 0, 5)
	add := func(s string) {
		if !isEmptyDisplay(s) {
			parts = append(parts, strings.TrimSpace(s))
		}
	}
	addPrefixed := func(prefix, val string) {
		if !isEmptyDisplay(val) {
			parts = append(parts, prefix+strings.TrimSpace(val))
		}
	}

	switch layout {
	case LayoutCNAB240:
		switch pl.RecordType {
		case "0":
			add(get("codigo_banco"))
			add(get("codigo_remessa_retorno"))
			add(get("nome_empresa"))
			add(get("data_geracao"))
		case "1":
			add("Lote " + pl.LotNumber)
			add(get("tipo_servico"))
			add(get("forma_lancamento"))
		case "3":
			switch pl.Segment {
			case "P":
				add(get("valor_titulo"))
				addPrefixed("Venc ", get("data_vencimento"))
				add(get("codigo_movimento"))
			case "Q":
				add(get("nome_pagador"))
				add(get("numero_inscricao_pagador"))
			case "R":
				if m := get("valor_multa"); m != "R$ 0,00" && m != "0,00%" {
					addPrefixed("Multa ", m)
				}
				add(get("mensagem_3"))
			case "T":
				add(get("codigo_movimento"))
				add(get("valor_titulo"))
				add(get("nome_pagador"))
				addPrefixed("Motivos: ", get("motivo_ocorrencia"))
			case "U":
				addPrefixed("Pago ", get("valor_pago"))
				addPrefixed("Líq ", get("valor_liquido"))
				addPrefixed("Créd ", get("data_credito"))
			case "Y03":
				addPrefixed("TxId ", get("txid"))
				add(get("chave_pix"))
			case "A":
				add(get("nome_favorecido"))
				add(get("valor_pagamento"))
				add(get("data_pagamento"))
				addPrefixed("Ocorr: ", get("ocorrencias"))
			case "B":
				add(get("numero_inscricao_favorecido"))
				add(get("chave_pix"))
				add(get("codigo_ispb"))
				add(get("cidade"))
			case "J":
				add(get("nome_beneficiario"))
				add(get("valor_pagamento"))
				addPrefixed("Venc ", get("data_vencimento"))
				addPrefixed("Ocorr: ", get("ocorrencias"))
			case "J52":
				addPrefixed("Benef: ", get("nome_beneficiario"))
				addPrefixed("Pag: ", get("nome_pagador"))
				addPrefixed("TxId ", get("txid"))
			case "N":
				add(get("nome_contribuinte"))
				add(get("valor_pagamento"))
				add(get("identificacao_tributo"))
				addPrefixed("Ocorr: ", get("ocorrencias"))
			case "O":
				add(get("nome_concessionaria"))
				add(get("valor_pagamento"))
				addPrefixed("Venc ", get("data_vencimento"))
				addPrefixed("Ocorr: ", get("ocorrencias"))
			case "E":
				add(get("data_lancamento"))
				add(get("valor_lancamento"))
				add(get("tipo_lancamento"))
				add(get("descricao_historico"))
			case "Z":
				if a := get("autenticacao_legislacao"); !isEmptyDisplay(a) {
					add("Autenticação " + truncateStr(a, 20))
				}
			}
		case "5":
			add("Lote " + pl.LotNumber)
			if q := get("qtd_registros_lote"); !isEmptyDisplay(q) {
				add(q + " reg")
			}
			if v := get("somatoria_valores"); !isEmptyDisplay(v) {
				add(v)
			} else if v := get("valor_titulos_simples"); !isEmptyDisplay(v) && v != "R$ 0,00" {
				add(v)
			}
		case "9":
			if l := get("qtd_lotes_arquivo"); !isEmptyDisplay(l) {
				add(l + " lote(s)")
			}
			if r := get("qtd_registros_arquivo"); !isEmptyDisplay(r) {
				add(r + " reg(s)")
			}
		}

	case LayoutCNAB400:
		switch pl.RecordType {
		case "0":
			add(get("codigo_banco"))
			add(get("tipo_operacao"))
			add(get("nome_empresa"))
			add(get("data_geracao"))
		case "1", "7":
			add(get("valor_titulo"))
			if vp := get("valor_pago"); !isEmptyDisplay(vp) && vp != "R$ 0,00" {
				addPrefixed("Pago ", vp)
			}
			addPrefixed("Venc ", get("data_vencimento"))
			add(get("nome_pagador"))
			add(get("codigo_ocorrencia"))
			addPrefixed("Motivos: ", get("motivos_rejeicao"))
		case "9":
			if v := get("valor_total_titulos"); !isEmptyDisplay(v) {
				add(v)
			} else if v := get("valor_total_cobranca"); !isEmptyDisplay(v) && v != "R$ 0,00" {
				add(v)
			}
			addPrefixed("Seq ", get("numero_sequencial"))
		}

	case LayoutCNAB150:
		switch pl.RecordType {
		case "A":
			add(get("codigo_banco"))
			add(get("codigo_remessa"))
			add(get("nome_empresa"))
			add(get("data_geracao"))
		case "E", "F":
			add(get("valor_debito"))
			add(get("data_vencimento"))
			add(get("codigo_retorno"))
			if id := get("id_cliente_empresa"); !isEmptyDisplay(id) {
				add("Cli " + truncateStr(id, 18))
			}
		case "G":
			add(get("valor_recebido"))
			addPrefixed("Pag ", get("data_pagamento"))
			addPrefixed("Créd ", get("data_credito"))
		case "Z":
			if r := get("total_registros"); !isEmptyDisplay(r) {
				add(r + " reg(s)")
			}
			add(get("valor_total"))
		}

	case LayoutCNAB750:
		switch pl.RecordType {
		case "0":
			add(get("ispb_psp"))
			add(get("tipo_operacao"))
			add(get("nome_recebedor"))
			add(get("data_geracao"))
		case "1":
			add(get("valor_original"))
			add(get("nome_devedor"))
			add(get("codigo_ocorrencia"))
		case "5":
			addPrefixed("Pago ", get("valor_pago"))
			add(get("nome_pagador"))
		case "9":
			if q := get("qtd_registros_detalhe"); !isEmptyDisplay(q) {
				add(q + " det(s)")
			}
			add(get("valor_total"))
		}
	}

	return strings.Join(parts, " • ")
}

func truncateStr(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen]) + "…"
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	return strings.Split(content, "\n")
}

func findFirstLastNonEmpty(lines []ParsedLine) (int, int) {
	first, last := -1, -1
	for i := range lines {
		if lines[i].Raw != "" && !(lines[i].HasBOM && lines[i].RuneLen <= 1) {
			if first == -1 {
				first = i
			}
			last = i
		}
	}
	return first, last
}
