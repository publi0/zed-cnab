package cnab

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// TestAllRecordSpecsTileExactly verifies all structural invariants across every RecordSpec:
// contiguous [1..Width] tiling with ZERO gaps/overlaps, unique keys, valid DomainName,
// valid DocTypeField/ModeField sibling references, valid ExpectedValue length, valid Decimals,
// and fixed 10-rune badges for aligned editor display.
func TestAllRecordSpecsTileExactly(t *testing.T) {
	var all []*RecordSpec
	all = append(all, AllCNAB240Specs()...)
	all = append(all, AllCNAB400Specs()...)
	all = append(all, AllCNAB150Specs()...)
	all = append(all, AllCNAB750Specs()...)
	all = append(all, cnab240GenericSegmentSpec("K"))

	for _, spec := range all {
		t.Run(spec.ID, func(t *testing.T) {
			if len(spec.Fields) == 0 {
				t.Fatalf("spec %s has no fields", spec.ID)
			}
			if spec.Width != spec.Layout.ExpectedWidth() {
				t.Fatalf("spec %s width=%d does not match layout width=%d", spec.ID, spec.Width, spec.Layout.ExpectedWidth())
			}
			if bLen := utf8.RuneCountInString(spec.Badge); bLen != 10 {
				t.Errorf("spec %s badge %q has %d runes, expected fixed-width 10", spec.ID, spec.Badge, bLen)
			}
			seenKeys := make(map[string]bool, len(spec.Fields))
			cur := 1
			for idx, f := range spec.Fields {
				if f.Key == "" || f.Name == "" {
					t.Fatalf("field #%d in %s has empty Key or Name", idx, spec.ID)
				}
				if seenKeys[f.Key] {
					t.Fatalf("duplicate field key %q in %s", f.Key, spec.ID)
				}
				seenKeys[f.Key] = true
				if f.Start != cur {
					t.Fatalf("spec %s field %q (%s): expected Start=%d, got Start=%d (gap or overlap!)",
						spec.ID, f.Key, f.Name, cur, f.Start)
				}
				if f.End < f.Start {
					t.Fatalf("spec %s field %q: End=%d < Start=%d", spec.ID, f.Key, f.End, f.Start)
				}
				if f.DomainName != "" {
					if _, ok := SharedDomains[f.DomainName]; !ok {
						t.Fatalf("spec %s field %q references unknown SharedDomain %q", spec.ID, f.Key, f.DomainName)
					}
				}
				if f.ExpectedValue != "" && utf8.RuneCountInString(f.ExpectedValue) != f.Length() {
					t.Fatalf("spec %s field %q ExpectedValue=%q has len %d != field length %d",
						spec.ID, f.Key, f.ExpectedValue, utf8.RuneCountInString(f.ExpectedValue), f.Length())
				}
				if f.Decimals < 0 || (f.Decimals > 0 && f.Decimals >= f.Length()) {
					t.Fatalf("spec %s field %q invalid Decimals=%d for length %d",
						spec.ID, f.Key, f.Decimals, f.Length())
				}
				cur = f.End + 1
			}
			if cur-1 != spec.Width {
				t.Fatalf("spec %s ends at position %d, expected %d", spec.ID, cur-1, spec.Width)
			}
			// Second pass: verify sibling references (DocTypeField & ModeField) exist in the spec.
			for _, f := range spec.Fields {
				if f.DocTypeField != "" && !seenKeys[f.DocTypeField] {
					t.Fatalf("spec %s field %q references missing DocTypeField %q", spec.ID, f.Key, f.DocTypeField)
				}
				if f.ModeField != "" && !seenKeys[f.ModeField] {
					t.Fatalf("spec %s field %q references missing ModeField %q", spec.ID, f.Key, f.ModeField)
				}
			}
		})
	}
}

func TestValidators(t *testing.T) {
	// CPF
	if !ValidateCPF("52998224725") {
		t.Error("expected valid CPF 52998224725")
	}
	if ValidateCPF("52998224726") {
		t.Error("expected invalid CPF 52998224726")
	}
	if ValidateCPF("11111111111") {
		t.Error("expected repeated digits CPF to fail")
	}

	// CNPJ numeric & alphanumeric (Receita Federal 2026)
	if !ValidateCNPJ("11222333000181") {
		t.Error("expected valid CNPJ 11222333000181")
	}
	if ValidateCNPJ("11222333000182") {
		t.Error("expected invalid CNPJ 11222333000182")
	}
	if !ValidateCNPJ("12ABC34501DE35") {
		t.Error("expected valid alphanumeric CNPJ 12ABC34501DE35")
	}
	if ValidateCNPJ("12ÁBC34501DE35") {
		t.Error("expected multibyte non-ASCII CNPJ to fail cleanly without panic")
	}

	// Dates + due-date sentinels
	if fmtDate, ok, empty := ParseDate("29022024", FieldDateDDMMYYYY, false); !ok || empty || fmtDate != "29/02/2024" {
		t.Errorf("leap year 29/02/2024 failed: %s ok=%v empty=%v", fmtDate, ok, empty)
	}
	if _, ok, _ := ParseDate("29022026", FieldDateDDMMYYYY, false); ok {
		t.Error("non-leap year 29/02/2026 should fail")
	}
	if fmtDate, ok, _ := ParseDate("20261225", FieldDateYYYYMMDD, false); !ok || fmtDate != "25/12/2026" {
		t.Errorf("YYYYMMDD failed: %s ok=%v", fmtDate, ok)
	}
	if fmtDate, ok, _ := ParseDate("251226", FieldDateDDMMYY, false); !ok || fmtDate != "25/12/2026" {
		t.Errorf("DDMMYY failed: %s ok=%v", fmtDate, ok)
	}
	if s, ok, _ := ParseDate("11111111", FieldDateDDMMYYYY, true); !ok || !strings.Contains(s, "À Vista") {
		t.Errorf("expected À Vista sentinel, got %q ok=%v", s, ok)
	}
	if s, ok, _ := ParseDate("99999999", FieldDateDDMMYYYY, true); !ok || !strings.Contains(s, "Contra Apresentação") {
		t.Errorf("expected Contra Apresentação sentinel, got %q ok=%v", s, ok)
	}
	if _, ok, _ := ParseDate("11111111", FieldDateDDMMYYYY, false); ok {
		t.Error("sentinel 11111111 should fail when allowSentinels=false")
	}

	// Time, BRL, CEP, Percent
	if ft, ok, _ := ParseTimeHHMMSS("143509"); !ok || ft != "14:35:09" {
		t.Errorf("valid time failed: %s ok=%v", ft, ok)
	}
	if _, ok, _ := ParseTimeHHMMSS("250000"); ok {
		t.Error("invalid hour 25 should fail")
	}
	if s, cents, ok := FormatBRL("000000000125050", 2); !ok || cents != 125050 || s != "R$ 1.250,50" {
		t.Errorf("FormatBRL got %q cents=%d ok=%v", s, cents, ok)
	}
	if s := FormatCEP("01310100"); s != "01310-100" {
		t.Errorf("FormatCEP got %q", s)
	}
	if s, ok := FormatPercent("0200", 2); !ok || s != "2,00%" {
		t.Errorf("FormatPercent got %q ok=%v", s, ok)
	}

	// Post-2025 & Pre-2025 Fator de Vencimento disambiguation (using deterministic ref date so tests never rot)
	ref2026 := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	if d, isPre := DecodeFatorVencimentoCycle(1000, ref2026); d != "22/02/2025" || isPre {
		t.Errorf("fator 1000 expected 22/02/2025 post-reset, got %q isPre=%v", d, isPre)
	}
	if d, isPre := DecodeFatorVencimentoCycle(1666, ref2026); d != "20/12/2026" || isPre {
		t.Errorf("fator 1666 expected 20/12/2026 post-reset, got %q isPre=%v", d, isPre)
	}
	if d, isPre := DecodeFatorVencimentoCycle(9999, ref2026); d != "21/02/2025" || !isPre {
		t.Errorf("fator 9999 expected pre-reset 21/02/2025 (not 2049), got %q isPre=%v", d, isPre)
	}
	if post, pre := DecodeFatorVencimentoBoth(9999); post != "13/10/2049" || pre != "21/02/2025" {
		t.Errorf("DecodeFatorVencimentoBoth(9999) got post=%q pre=%q", post, pre)
	}

	// Hardcoded independently verified Boleto Mod-11 + Linha Digitável (factor 1666 = 20/12/2026, R$ 125,00, Itaú 341)
	barcode := "34194166600000125001090000123456789012345000"
	info := InspectBarcode44(barcode)
	if !info.Valid || info.IsConcessionaria || info.DueDate != "20/12/2026" || info.ValueCents != 12500 {
		t.Errorf("InspectBarcode44 boleto unexpected: %+v", info)
	}
	if len(strings.ReplaceAll(strings.ReplaceAll(info.LinhaDigitavel, ".", ""), " ", "")) != 47 {
		t.Errorf("expected 47-digit linha digitável, got %q", info.LinhaDigitavel)
	}
	if _, ok := ValidateBarcode44("34195166600000125001090000123456789012345000"); ok {
		t.Error("corrupted boleto barcode (DAC 5 instead of 4) should fail")
	}

	// Hardcoded independently verified Concessionária Mod-10 & Mod-11 barcodes
	c10Info := InspectBarcode44("83600000001899001232026121100000000000000001")
	if !c10Info.Valid || !c10Info.IsConcessionaria || c10Info.ValueCents != 18990 {
		t.Errorf("concessionária Mod-10 failed: %+v", c10Info)
	}
	c11Info := InspectBarcode44("84830000005000001232026121100000000000000001")
	if !c11Info.Valid || !c11Info.IsConcessionaria || c11Info.ValueCents != 50000 {
		t.Errorf("concessionária Mod-11 failed: %+v", c11Info)
	}

	// Bank-specific DVs (independently verified against Bradesco & Itaú manuals)
	if dv, ok := CalcBradescoNossoNumeroDV("09", "00000001234"); !ok || dv != "6" {
		t.Errorf("Bradesco NN DV expected 6, got %q ok=%v", dv, ok)
	}
	if dac, ok := CalcItauContaDAC("1234", "12345"); !ok || dac != "1" {
		t.Errorf("Itaú DAC expected 1, got %q ok=%v", dac, ok)
	}

	// Pix keys (including 2026 alphanumeric CNPJ & 77-char email limit)
	for _, k := range []string{"52998224725", "11222333000181", "12ABC34501DE35", "pagamentos@empresa.com.br", "+5511999998888", "123e4567-e89b-12d3-a456-426614174000"} {
		if _, ok := ValidatePixKey(k); !ok {
			t.Errorf("expected valid Pix key %q", k)
		}
	}
	if _, ok := ValidatePixKey(strings.Repeat("a", 70) + "@b.com.br"); ok {
		t.Error("expected >77-char email Pix key to fail")
	}
	if _, ok := ValidatePixKey("invalid-key"); ok {
		t.Error("expected invalid Pix key to fail")
	}

	// TxId & E2EID & Hardcoded independently verified EMV CRC-16/CCITT-FALSE (F4C4)
	if !ValidateTxID("***", true) || !ValidateTxID("PEDIDO123", true) || ValidateTxID("PEDIDO123", false) {
		t.Error("TxId static vs dynamic rules failed")
	}
	if !ValidateTxID("TXID202612110000000000000001", false) {
		t.Error("valid dynamic TxId failed")
	}
	if !ValidateE2EID("E6070119020261211143012345678901") || ValidateE2EID("INVALID") {
		t.Error("E2EID validation failed")
	}
	emvBase := "00020126330014br.gov.bcb.pix0111529982247255204000053039865802BR5904ACME6009SAO PAULO62070503***6304"
	if isEMV, ok, exp := ValidateEMVCRC16(emvBase + "F4C4"); !isEMV || !ok || exp != "F4C4" {
		t.Errorf("valid EMV CRC16 (F4C4) failed: isEMV=%v ok=%v exp=%q", isEMV, ok, exp)
	}
	if isEMV, ok, _ := ValidateEMVCRC16(emvBase + "FFFF"); !isEMV || ok {
		t.Error("corrupted EMV CRC16 should fail")
	}

	// NormalizeFEBRABANASCII: case-preserving, NFD combining marks, Win-1252, BOM stripping
	if got := NormalizeFEBRABANASCII("João da Conceição – ÁGUA"); got != "Joao da Conceicao - AGUA" {
		t.Errorf("NormalizeFEBRABANASCII case/Win1252 got %q", got)
	}
	if got := NormalizeFEBRABANASCII("Cafe\u0301"); got != "Cafe" {
		t.Errorf("NormalizeFEBRABANASCII NFD got %q", got)
	}
	if got := NormalizeFEBRABANASCII("\uFEFF341"); got != "341" {
		t.Errorf("NormalizeFEBRABANASCII BOM got %q", got)
	}
}

// buildRecord constructs a fixed-width CNAB line from a RecordSpec and field overrides.
func buildRecord(t *testing.T, spec *RecordSpec, overrides map[string]string) string {
	t.Helper()
	var b strings.Builder
	for _, f := range spec.Fields {
		val, ok := overrides[f.Key]
		if !ok {
			if f.ExpectedValue != "" {
				val = f.ExpectedValue
			} else if f.Type == FieldNumeric || f.Type == FieldIDNumeric || f.Type == FieldDecimal ||
				f.Type == FieldPercent || f.Type == FieldCEP || f.Type == FieldDateDDMMYYYY ||
				f.Type == FieldDateYYYYMMDD || f.Type == FieldDateDDMMYY || f.Type == FieldTimeHHMMSS ||
				f.Type == FieldCPFCNPJ || f.Type == FieldBankCode || f.Type == FieldISPB {
				val = strings.Repeat("0", f.Length())
			} else {
				val = strings.Repeat(" ", f.Length())
			}
		}
		if len([]rune(val)) < f.Length() {
			if f.Type == FieldNumeric || f.Type == FieldIDNumeric || f.Type == FieldDecimal ||
				f.Type == FieldPercent || f.Type == FieldCEP || f.Type == FieldCPFCNPJ ||
				f.Type == FieldBankCode || f.Type == FieldISPB {
				val = strings.Repeat("0", f.Length()-len([]rune(val))) + val
			} else {
				val = val + strings.Repeat(" ", f.Length()-len([]rune(val)))
			}
		} else if len([]rune(val)) > f.Length() {
			val = string([]rune(val)[:f.Length()])
		}
		b.WriteString(val)
	}
	res := b.String()
	if len([]rune(res)) != spec.Width {
		t.Fatalf("built line length %d != %d", len([]rune(res)), spec.Width)
	}
	return res
}

func TestGoldenExamples(t *testing.T) {
	exDir := filepath.Join("..", "..", "..", "examples")
	entries, err := os.ReadDir(exDir)
	if err != nil {
		t.Fatalf("failed to read examples dir %s: %v", exDir, err)
	}
	checked := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".rem") && !strings.HasSuffix(name, ".ret") {
			continue
		}
		checked++
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(exDir, name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			pf := Parse(string(data), ParseOptions{StrictASCII: true})
			if pf.Layout == LayoutUnknown {
				t.Fatalf("%s detected as UNKNOWN", name)
			}
			errs, warns := pf.CountDiagnostics()
			if name == "cnab240_com_erros_validacao.rem" {
				if errs < 5 {
					t.Fatalf("expected >=5 errors in error demo file, got %d (%+v)", errs, pf.Diagnostics)
				}
				return
			}
			if errs != 0 || warns != 0 {
				for _, d := range pf.Diagnostics {
					t.Logf("diag L%d [%d..%d] sev=%d %s: %s", d.Line+1, d.StartCol+1, d.EndCol, d.Severity, d.Code, d.Message)
				}
				t.Fatalf("example %s expected 0 errors & 0 warnings, got %d errors, %d warnings", name, errs, warns)
			}
			// Specific golden assertions
			switch name {
			case "cnab400_cobranca_itau_retorno.ret":
				esp := pf.Lines[1].Field("especie_titulo")
				if esp == nil || !strings.Contains(esp.Formatted, "Duplicata Mercantil") {
					t.Fatalf("Itaú CNAB 400 espécie 01 must decode as DM - Duplicata Mercantil, got %+v", esp)
				}
			case "cnab240_cobranca_retorno_rejeicao.ret":
				mot := pf.Lines[2].Field("motivo_ocorrencia")
				if mot == nil || !strings.Contains(mot.Formatted, "Data de Vencimento") || !strings.Contains(mot.Formatted, "Valor do Título") {
					t.Fatalf("expected decoded C047 rejection reasons, got %+v", mot)
				}
				if pf.TotalCents != 0 {
					t.Fatalf("rejected title (mov 03) should not add to TotalCents, got %d", pf.TotalCents)
				}
			case "cnab400_cobranca_santander_remessa.rem":
				if pf.Lines[1].Spec.ID != "cnab400_detalhe_remessa_033" || pf.Lines[2].Spec.ID != "cnab400_trailer_remessa_033" {
					t.Fatalf("Santander 033 should match dedicated specs, got %s / %s", pf.Lines[1].Spec.ID, pf.Lines[2].Spec.ID)
				}
			case "cnab150_arrecadacao_retorno.ret":
				if pf.Lines[1].Spec.ID != "cnab150_reg_g" || pf.TotalCents != 18990 {
					t.Fatalf("CNAB 150 Reg G unexpected: spec=%s total=%d", pf.Lines[1].Spec.ID, pf.TotalCents)
				}
			}
		})
	}
	if checked < 10 {
		t.Fatalf("expected at least 10 example files, found %d", checked)
	}
}

func TestParseValidCNAB240Cobranca(t *testing.T) {
	lines := []string{
		buildRecord(t, cnab240HeaderArquivo, map[string]string{
			"codigo_banco": "341", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
			"nome_empresa": "ACME TECNOLOGIA LTDA", "nome_banco": "ITAU UNIBANCO SA",
			"codigo_remessa_retorno": "1", "data_geracao": "11122026", "hora_geracao": "143000",
			"nsa": "1", "versao_layout": "103",
		}),
		buildRecord(t, cnab240HeaderLoteCobranca, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
			"versao_layout_lote": "060", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
			"nome_empresa": "ACME TECNOLOGIA LTDA", "data_gravacao": "11122026",
		}),
		buildRecord(t, cnab240SegP, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "num_sequencial_lote": "1",
			"codigo_movimento": "01", "nosso_numero": "109000001234", "codigo_carteira": "1",
			"forma_cadastramento": "1", "tipo_documento": "1", "identificacao_emissao": "2",
			"identificacao_distribuicao": "2", "numero_documento": "NF-2026-001",
			"data_vencimento": "25122026", "valor_titulo": "125050", "especie_titulo": "02",
			"aceite": "N", "data_emissao": "11122026", "codigo_juros": "3", "codigo_desconto_1": "0",
			"codigo_protesto": "3", "codigo_baixa": "2", "codigo_moeda": "09",
		}),
		buildRecord(t, cnab240SegQ, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "num_sequencial_lote": "2",
			"codigo_movimento": "01", "tipo_inscricao_pagador": "1", "numero_inscricao_pagador": "52998224725",
			"nome_pagador": "MARIA SILVA SANTOS", "endereco_pagador": "AV PAULISTA 1000",
			"bairro_pagador": "BELA VISTA", "cep_pagador": "01310100",
			"cidade_pagador": "SAO PAULO", "uf_pagador": "SP", "tipo_inscricao_avalista": "0",
		}),
		buildRecord(t, cnab240TrailerLoteCobranca, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "qtd_registros_lote": "4",
			"qtd_titulos_simples": "1", "valor_titulos_simples": "125050",
		}),
		buildRecord(t, cnab240TrailerArquivo, map[string]string{
			"codigo_banco": "341", "qtd_lotes_arquivo": "1", "qtd_registros_arquivo": "6",
		}),
	}

	// Test CRLF without trailing newline -> must be "CRLF", NOT "MIXED"!
	pf := Parse(strings.Join(lines, "\r\n"), ParseOptions{StrictASCII: true})
	if pf.LineEnding != "CRLF" {
		t.Fatalf("expected LineEnding CRLF without trailing newline, got %q", pf.LineEnding)
	}
	if pf.Layout != LayoutCNAB240 || pf.BankCode != "341" || pf.Direction != DirectionRemessa {
		t.Fatalf("unexpected metadata: layout=%s bank=%s dir=%s", pf.Layout, pf.BankCode, pf.Direction)
	}
	if errs, warns := pf.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("expected 0 errors & 0 warnings, got %d errors, %d warnings: %+v", errs, warns, pf.Diagnostics)
	}
	f, _ := pf.Lines[2].FieldAtCol(90)
	if f == nil || f.Spec.Key != "valor_titulo" || f.Formatted != "R$ 1.250,50" {
		t.Fatalf("expected valor_titulo R$ 1.250,50 at col 90, got %+v", f)
	}
}

func TestBOMAndInvalidUTF8AndDetectSafety(t *testing.T) {
	// 1. Plain text / non-CNAB must NOT blindly match a CNAB layout
	plain := strings.Repeat("This is just a regular prose line in a text file.\n", 5)
	if det := Detect(splitLines(plain), ParseOptions{}); det.Layout != LayoutUnknown {
		t.Fatalf("plain text should be LayoutUnknown, got %s", det.Layout)
	}

	// 2. UTF-8 BOM on valid CNAB 240 must emit CNAB007 without shifting header columns!
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "cnab240_cobranca_itau_remessa.rem"))
	if err != nil {
		t.Fatal(err)
	}
	pfBOM := Parse("\uFEFF"+string(data), ParseOptions{StrictASCII: true})
	if !pfBOM.HasBOM || pfBOM.BankCode != "341" || pfBOM.Direction != DirectionRemessa {
		t.Fatalf("BOM broke metadata: hasBOM=%v bank=%s dir=%s", pfBOM.HasBOM, pfBOM.BankCode, pfBOM.Direction)
	}
	errs, _ := pfBOM.CountDiagnostics()
	if errs != 1 || pfBOM.Diagnostics[0].Code != "CNAB007" || pfBOM.Diagnostics[0].FixKind != FixRemoveBOM {
		t.Fatalf("expected single CNAB007 FixRemoveBOM error, got %+v", pfBOM.Diagnostics)
	}
	// Column 0 is BOM; column 1..4 is codigo_banco (shifted by bomOffset=1)
	bf := pfBOM.Lines[0].Field("codigo_banco")
	if bf == nil || bf.Raw != "341" || bf.StartCol != 1 || bf.EndCol != 4 {
		t.Fatalf("expected codigo_banco at [1..4] with BOM offset, got %+v", bf)
	}

	// 3. Invalid UTF-8 (Latin-1 byte 0xE7 = 'ç') must emit CNAB008
	latin1 := strings.Replace(string(data), "ACME TECNOLOGIA LTDA", "ACME CONCEI\xe7AO LTDA ", 1)
	pfLatin := Parse(latin1, ParseOptions{StrictASCII: true})
	if !pfLatin.HasInvalidUTF8 {
		t.Fatal("expected HasInvalidUTF8=true on Latin-1 byte")
	}
	found008 := false
	for _, d := range pfLatin.Diagnostics {
		if d.Code == "CNAB008" {
			found008 = true
		}
	}
	if !found008 {
		t.Fatalf("expected CNAB008 diagnostic, got %+v", pfLatin.Diagnostics)
	}
}

func TestCNAB240RetornoPortfolioNoFalsePositiveAndDuplicateNN(t *testing.T) {
	// Return file with portfolio total = R$ 999.999,99 (overall bank balance) != file sum R$ 1.250,50
	// Must NOT trigger CNAB114!
	lines := []string{
		buildRecord(t, cnab240HeaderArquivo, map[string]string{
			"codigo_banco": "001", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
			"nome_empresa": "ACME LTDA", "nome_banco": "BANCO DO BRASIL",
			"codigo_remessa_retorno": "2", "data_geracao": "11122026", "hora_geracao": "143000",
			"nsa": "1", "versao_layout": "103",
		}),
		buildRecord(t, cnab240HeaderLoteCobranca, map[string]string{
			"codigo_banco": "001", "lote_servico": "1", "tipo_operacao": "T", "tipo_servico": "01",
			"versao_layout_lote": "060", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
			"nome_empresa": "ACME LTDA", "data_gravacao": "11122026",
		}),
		buildRecord(t, cnab240SegT, map[string]string{
			"codigo_banco": "001", "lote_servico": "1", "num_sequencial_lote": "1",
			"codigo_movimento": "06", "nosso_numero": "0001234567890", "codigo_carteira": "1",
			"data_vencimento": "25122026", "valor_titulo": "125050", "codigo_moeda": "09",
			"tipo_inscricao_pagador": "1", "numero_inscricao_pagador": "52998224725",
			"nome_pagador": "MARIA SILVA",
		}),
		buildRecord(t, cnab240SegU, map[string]string{
			"codigo_banco": "001", "lote_servico": "1", "num_sequencial_lote": "2",
			"codigo_movimento": "06", "valor_pago": "125050", "data_ocorrencia": "11122026",
		}),
		buildRecord(t, cnab240TrailerLoteCobranca, map[string]string{
			"codigo_banco": "001", "lote_servico": "1", "qtd_registros_lote": "4",
			"qtd_titulos_simples": "500", "valor_titulos_simples": "99999999",
		}),
		buildRecord(t, cnab240TrailerArquivo, map[string]string{
			"codigo_banco": "001", "qtd_lotes_arquivo": "1", "qtd_registros_arquivo": "6",
		}),
	}
	pf := Parse(strings.Join(lines, "\r\n"), ParseOptions{StrictASCII: true})
	for _, d := range pf.Diagnostics {
		if d.Code == "CNAB114" {
			t.Fatalf("unexpected CNAB114 false positive on Retorno file: %+v", d)
		}
	}
}

func TestParseCNAB400DialectsAnd150And750(t *testing.T) {
	// 1. Caixa 104 CNAB 400 must use generic detail (NOT Itaú!)
	h104 := buildRecord(t, cnab400HeaderRemessaGeneric, map[string]string{
		"tipo_operacao": "1", "literal_remessa": "REMESSA", "codigo_servico": "01",
		"literal_servico": "COBRANCA", "nome_empresa": "EMPRESA CAIXA",
		"codigo_banco": "104", "nome_banco": "CAIXA ECONOMICA", "data_geracao": "111226",
		"numero_sequencial": "1",
	})
	d104 := buildRecord(t, cnab400DetalheRemessaGeneric, map[string]string{
		"tipo_inscricao_empresa": "02", "numero_inscricao_empresa": "11222333000181",
		"codigo_ocorrencia": "01", "data_vencimento": "251226", "valor_titulo": "10000",
		"tipo_inscricao_pagador": "01", "numero_inscricao_pagador": "52998224725",
		"nome_pagador": "JOAO", "numero_sequencial": "2",
	})
	t104 := buildRecord(t, cnab400TrailerRemessa, map[string]string{"numero_sequencial": "3"})
	pf104 := Parse(strings.Join([]string{h104, d104, t104}, "\r\n"), ParseOptions{StrictASCII: true})
	if pf104.Lines[1].Spec == nil || pf104.Lines[1].Spec.ID != "cnab400_detalhe_remessa_generic" {
		t.Fatalf("Caixa 104 should match cnab400_detalhe_remessa_generic, got %+v", pf104.Lines[1].Spec)
	}

	// 2. BB 001 TESTE header + Tipo 1 vs Tipo 7
	hBB := buildRecord(t, cnab400HeaderRemessaBB, map[string]string{
		"tipo_operacao": "1", "literal_remessa": "TESTE", "codigo_servico": "01",
		"literal_servico": "COBRANCA", "nome_empresa": "EMPRESA BB",
		"codigo_banco": "001", "nome_banco": "BANCO DO BRASIL", "data_geracao": "111226",
		"numero_sequencial": "1",
	})
	dBB1 := buildRecord(t, cnab400DetalheRemessaBB1, map[string]string{
		"tipo_inscricao_empresa": "02", "numero_inscricao_empresa": "11222333000181",
		"codigo_ocorrencia": "01", "data_vencimento": "251226", "valor_titulo": "10000",
		"codigo_banco": "001", "tipo_inscricao_pagador": "01", "numero_inscricao_pagador": "52998224725",
		"nome_pagador": "MARIA", "numero_sequencial": "2",
	})
	dBB7 := buildRecord(t, cnab400DetalheRemessaBB7, map[string]string{
		"tipo_inscricao_empresa": "02", "numero_inscricao_empresa": "11222333000181",
		"codigo_ocorrencia": "01", "data_vencimento": "251226", "valor_titulo": "20000",
		"codigo_banco": "001", "tipo_inscricao_pagador": "01", "numero_inscricao_pagador": "52998224725",
		"nome_pagador": "JOSE", "numero_sequencial": "3",
	})
	tBB := buildRecord(t, cnab400TrailerRemessa, map[string]string{"numero_sequencial": "4"})
	pfBB := Parse(strings.Join([]string{hBB, dBB1, dBB7, tBB}, "\r\n"), ParseOptions{StrictASCII: true})
	if pfBB.Direction != DirectionRemessa || pfBB.Lines[1].Spec.ID != "cnab400_detalhe_remessa_001_1" || pfBB.Lines[2].Spec.ID != "cnab400_detalhe_remessa_001_7" {
		t.Fatalf("BB CNAB 400 TESTE/Tipo1/Tipo7 failed: dir=%s s1=%s s2=%s", pfBB.Direction, pfBB.Lines[1].Spec.ID, pfBB.Lines[2].Spec.ID)
	}

	// 3. CNAB 150 with official 1=CNPJ, 2=CPF and rejected Reg F excluded from total
	c150 := []string{
		buildRecord(t, cnab150RegA, map[string]string{
			"codigo_remessa": "2", "codigo_convenio": "CONV12345", "nome_empresa": "ENERGIA SA",
			"codigo_banco": "001", "nome_banco": "BANCO DO BRASIL", "data_geracao": "20261211",
			"nsa": "10", "versao_layout": "05", "identificacao_servico": "DEBITO AUTOMATICO",
		}),
		buildRecord(t, cnab150RegF, map[string]string{
			"id_cliente_empresa": "CLI-1", "agencia_debito": "1234", "id_cliente_banco": "0000123456",
			"data_vencimento": "20261220", "valor_debito": "10000",
			"codigo_retorno": "00", "tipo_inscricao": "2", "numero_inscricao": "52998224725", "codigo_movimento": "0",
		}),
		buildRecord(t, cnab150RegF, map[string]string{
			"id_cliente_empresa": "CLI-2", "agencia_debito": "1234", "id_cliente_banco": "0000654321",
			"data_vencimento": "20261220", "valor_debito": "50000",
			"codigo_retorno": "01", // Insuficiência de fundos -> excluded from total!
			"tipo_inscricao": "1", "numero_inscricao": "11222333000181", "codigo_movimento": "0",
		}),
		buildRecord(t, cnab150RegZ, map[string]string{"total_registros": "4", "valor_total": "10000"}),
	}
	pf150 := Parse(strings.Join(c150, "\r\n"), ParseOptions{StrictASCII: true})
	if errs, warns := pf150.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("CNAB 150 expected 0 diags, got %+v", pf150.Diagnostics)
	}
	if pf150.TotalCents != 10000 {
		t.Fatalf("CNAB 150 should only sum efetivado (00) Reg F = 10000, got %d", pf150.TotalCents)
	}

	// 4. CNAB 750 Pix: ISPB 00000000 (Banco do Brasil) valid, Reg 5 E2EID, duplicate TxId warning
	c750 := []string{
		buildRecord(t, cnab750Header, map[string]string{
			"tipo_operacao": "1", "literal_operacao": "REMESSA", "codigo_servico": "02",
			"literal_servico": "PIX", "ispb_psp": "00000000", "tipo_inscricao_recebedor": "02",
			"numero_inscricao_recebedor": "11222333000181", "tipo_conta": "CACC",
			"conta": "00012345X", "chave_pix": "11222333000181", "data_geracao": "20261211",
			"nome_recebedor": "ACME PAGAMENTOS LTDA", "nsa": "1", "versao_layout": "002",
			"numero_sequencial": "1",
		}),
		buildRecord(t, cnab750Reg1Transacao, map[string]string{
			"tipo_inscricao_recebedor": "02", "numero_inscricao_recebedor": "11222333000181",
			"tipo_conta": "CACC", "chave_pix": "pagamentos@acme.com.br",
			"tipo_cobranca": "1", "codigo_ocorrencia": "01",
			"txid": "TXID202612110000000000000001", "tempo_expiracao": "86400",
			"data_vencimento": "20261220", "valor_original": "35000",
			"tipo_inscricao_devedor": "01", "numero_inscricao_devedor": "52998224725",
			"nome_devedor": "MARIA SILVA", "numero_sequencial": "2",
		}),
		buildRecord(t, cnab750Reg1Transacao, map[string]string{
			"tipo_inscricao_recebedor": "02", "numero_inscricao_recebedor": "11222333000181",
			"tipo_conta": "CACC", "chave_pix": "pagamentos@acme.com.br",
			"tipo_cobranca": "1", "codigo_ocorrencia": "01",
			"txid": "TXID202612110000000000000001", "tempo_expiracao": "86400", // duplicate!
			"data_vencimento": "20261220", "valor_original": "15000",
			"tipo_inscricao_devedor": "01", "numero_inscricao_devedor": "52998224725",
			"nome_devedor": "JOSE", "numero_sequencial": "3",
		}),
		buildRecord(t, cnab750Trailer, map[string]string{
			"valor_total": "50000", "qtd_registros_detalhe": "2", "numero_sequencial": "4",
		}),
	}
	pf750 := Parse(strings.Join(c750, "\r\n"), ParseOptions{StrictASCII: true})
	if pf750.Layout != LayoutCNAB750 || pf750.ISPB != "00000000" {
		t.Fatalf("CNAB 750 BB ISPB failed: layout=%s ispb=%s", pf750.Layout, pf750.ISPB)
	}
	errs, warns := pf750.CountDiagnostics()
	if errs != 0 || warns != 1 || pf750.Diagnostics[0].Code != "CNAB407" {
		t.Fatalf("expected 0 errors & 1 CNAB407 duplicate TxId warning, got errs=%d warns=%d %+v", errs, warns, pf750.Diagnostics)
	}
}

func TestParseWithPrevMatchesFreshParse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "cnab240_cobranca_itau_remessa.rem"))
	if err != nil {
		t.Fatal(err)
	}
	orig := string(data)
	opts := ParseOptions{StrictASCII: true}
	prev := Parse(orig, opts)

	// Edit a middle line (change valor_titulo on line 2)
	lines := strings.Split(orig, "\r\n")
	l2 := lines[2]
	lines[2] = l2[:85] + "000000000999999" + l2[100:]
	edited := strings.Join(lines, "\r\n")

	inc := ParseWithPrev(edited, opts, prev)
	fresh := Parse(edited, opts)

	if !reflect.DeepEqual(inc.Diagnostics, fresh.Diagnostics) {
		t.Fatalf("incremental edit diagnostics differ:\ninc:   %+v\nfresh: %+v", inc.Diagnostics, fresh.Diagnostics)
	}
	if inc.TotalCents != fresh.TotalCents || len(inc.Lines) != len(fresh.Lines) {
		t.Fatalf("incremental edit totals differ: %d vs %d", inc.TotalCents, fresh.TotalCents)
	}

	// Insert a line in the middle (shifts suffix line numbers!)
	lines2 := append([]string{}, lines[:4]...)
	lines2 = append(lines2, lines[2])
	lines2 = append(lines2, lines[4:]...)
	inserted := strings.Join(lines2, "\r\n")

	incIns := ParseWithPrev(inserted, opts, prev)
	freshIns := Parse(inserted, opts)
	if !reflect.DeepEqual(incIns.Diagnostics, freshIns.Diagnostics) {
		t.Fatalf("incremental insert diagnostics differ:\ninc:   %+v\nfresh: %+v", incIns.Diagnostics, freshIns.Diagnostics)
	}
}

// TestExternalRealBankGoldenFiles verifies conformance against independently authored,
// anonymized real Brazilian bank return files (MIT-licensed eduardokum/laravel-boleto).
func TestExternalRealBankGoldenFiles(t *testing.T) {
	// 1. Real Bradesco 237 CNAB 400 Return
	b400, err := os.ReadFile(filepath.Join("testdata", "bradesco_cnab400_retorno.ret"))
	if err != nil {
		t.Fatal(err)
	}
	pfB := Parse(string(b400), ParseOptions{StrictASCII: true})
	if pfB.Layout != LayoutCNAB400 || pfB.BankCode != "237" || pfB.Direction != DirectionRetorno || pfB.NonEmptyLines != 9 || pfB.TotalCents != 1010 {
		t.Fatalf("real Bradesco 400 unexpected metadata: layout=%s bank=%s dir=%s lines=%d total=%d",
			pfB.Layout, pfB.BankCode, pfB.Direction, pfB.NonEmptyLines, pfB.TotalCents)
	}
	if errs, warns := pfB.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("real Bradesco 400 expected 0 diags, got %+v", pfB.Diagnostics)
	}

	// 2. Real Banco do Brasil 001 CNAB 400 Return (Tipo 7)
	bb400, err := os.ReadFile(filepath.Join("testdata", "bb_cnab400_retorno.ret"))
	if err != nil {
		t.Fatal(err)
	}
	pfBB := Parse(string(bb400), ParseOptions{StrictASCII: true})
	if pfBB.Layout != LayoutCNAB400 || pfBB.BankCode != "001" || pfBB.Direction != DirectionRetorno || pfBB.TotalCents != 10000 {
		t.Fatalf("real BB 400 unexpected metadata: layout=%s bank=%s dir=%s total=%d",
			pfBB.Layout, pfBB.BankCode, pfBB.Direction, pfBB.TotalCents)
	}
	if errs, warns := pfBB.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("real BB 400 expected 0 diags, got %+v", pfBB.Diagnostics)
	}

	// 3. Real Caixa 104 CNAB 240 SIGCB Return (22 lines, 10 T/U pairs, R$ 1.120,00)
	c240, err := os.ReadFile(filepath.Join("testdata", "caixa_cnab240_retorno.ret"))
	if err != nil {
		t.Fatal(err)
	}
	pfC := Parse(string(c240), ParseOptions{StrictASCII: true})
	if pfC.Layout != LayoutCNAB240 || pfC.BankCode != "104" || pfC.Direction != DirectionRetorno || pfC.NonEmptyLines != 22 || pfC.TotalCents != 112000 {
		t.Fatalf("real Caixa 240 unexpected metadata: layout=%s bank=%s dir=%s lines=%d total=%d",
			pfC.Layout, pfC.BankCode, pfC.Direction, pfC.NonEmptyLines, pfC.TotalCents)
	}
	// Verify ONLY the 2 anonymized fake CNPJ check digits trigger errors (zero alignment/structural errors!)
	for _, d := range pfC.Diagnostics {
		if d.Code != "CNAB049" {
			t.Fatalf("unexpected non-CNPJ diagnostic on real Caixa 240 file: %+v", d)
		}
	}
	// Verify context-sensitive C047-C decoding on Line 3 (Seg T, mov 06 = Liquidação, motivo 02/01 -> Por Conta / Por Saldo!)
	mot := pfC.Lines[2].Field("motivo_ocorrencia")
	if mot == nil || !strings.Contains(mot.Formatted, "Por Conta") || !strings.Contains(mot.Formatted, "Por Saldo") {
		t.Fatalf("expected C047-C liquidation motifs (Por Conta / Por Saldo) on real Caixa Seg T mov=06, got %+v", mot)
	}
}

func TestRound2Regressions(t *testing.T) {
	// 1. G059 "00        " (Crédito ou Débito Efetivado) MUST decode, NOT show "(nenhuma ocorrência)"!
	segA := buildRecord(t, cnab240SegA, map[string]string{
		"codigo_banco": "237", "lote_servico": "1", "num_sequencial_lote": "1",
		"tipo_movimento": "0", "codigo_instrucao": "00", "camara_centralizadora": "018",
		"banco_favorecido": "341", "nome_favorecido": "FORNECEDOR LTDA",
		"data_pagamento": "11122026", "tipo_moeda": "BRL", "valor_pagamento": "50000",
		"ocorrencias": "00        ",
	})
	pfA := Parse(segA, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: true})
	oc := pfA.Lines[0].Field("ocorrencias")
	if oc == nil || !strings.Contains(oc.Formatted, "Crédito ou Débito Efetivado") {
		t.Fatalf("G059 '00        ' must decode as Crédito ou Débito Efetivado, got %+v", oc)
	}

	// 2. Itaú 14-digit dialect with company CPF (tipo_inscricao = "1", "000" + valid CPF, pos 33 = ' ')
	hItauCPF := buildRecord(t, cnab240HeaderLoteCobrancaItau, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
		"versao_layout_lote": "060", "tipo_inscricao": "1", "numero_inscricao": "00052998224725",
		"nome_empresa": "ACME TECNOLOGIA LTDA", "data_gravacao": "11122026",
	})
	h0Itau := buildRecord(t, cnab240HeaderArquivo, map[string]string{
		"codigo_banco": "341", "tipo_inscricao": "1", "numero_inscricao": "00052998224725",
		"nome_empresa": "ACME TECNOLOGIA LTDA", "nome_banco": "ITAU UNIBANCO SA",
		"codigo_remessa_retorno": "1", "data_geracao": "11122026", "hora_geracao": "143000",
		"nsa": "1", "versao_layout": "103",
	})
	t5Itau := buildRecord(t, cnab240TrailerLoteCobranca, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "qtd_registros_lote": "2",
	})
	t9Itau := buildRecord(t, cnab240TrailerArquivo, map[string]string{
		"codigo_banco": "341", "qtd_lotes_arquivo": "1", "qtd_registros_arquivo": "4",
	})
	pfItauCPF := Parse(strings.Join([]string{h0Itau, hItauCPF, t5Itau, t9Itau}, "\r\n"), ParseOptions{StrictASCII: true})
	if pfItauCPF.Lines[1].Spec == nil || pfItauCPF.Lines[1].Spec.ID != "cnab240_header_lote_cobranca_341" {
		t.Fatalf("Itaú 14-digit CPF header lote should match cnab240_header_lote_cobranca_341, got %+v", pfItauCPF.Lines[1].Spec)
	}
	if errs, warns := pfItauCPF.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("Itaú 14-digit CPF expected 0 diags, got %+v", pfItauCPF.Diagnostics)
	}
	if emp := pfItauCPF.Lines[1].Field("nome_empresa"); emp == nil || strings.TrimSpace(emp.Raw) != "ACME TECNOLOGIA LTDA" {
		t.Fatalf("Itaú 14-digit CPF misread nome_empresa: %+v", emp)
	}

	// 3. Pre-reset barcode factor 9999 with explicit Segmento J vencimento = 21/02/2025 -> NO CNAB059!
	segJPre := buildRecord(t, cnab240SegJ, map[string]string{
		"codigo_banco": "237", "lote_servico": "1", "num_sequencial_lote": "1",
		"tipo_movimento": "0", "codigo_instrucao": "00",
		"codigo_barras": "34197999900000890001090000123456789012345000",
		"nome_cedente":  "ENERGIA SA", "data_vencimento": "21022025",
		"valor_titulo": "89000", "data_pagamento": "20022025", "valor_pagamento": "89000",
		"codigo_moeda": "09",
	})
	pfPre := Parse(segJPre, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: true})
	for _, d := range pfPre.Diagnostics {
		if d.Code == "CNAB059" {
			t.Fatalf("unexpected CNAB059 on valid pre-reset factor 9999 / 21/02/2025: %+v", d)
		}
	}
	if bc := pfPre.Lines[0].Field("codigo_barras"); bc == nil || !strings.Contains(bc.Formatted, "21/02/2025") {
		t.Fatalf("expected pre-reset 21/02/2025 in barcode formatted, got %+v", bc)
	}

	// 4. Plain prose of 3 lines x 240 chars MUST be LayoutUnknown (not false CNAB 240!)
	prose240 := "Lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore magna aliqua ut enim ad minim veniam quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat duis aute!!!!"
	if len(prose240) != 240 {
		t.Fatalf("test setup error: prose240 len=%d", len(prose240))
	}
	pfProse := Parse(strings.Join([]string{prose240, prose240, prose240}, "\n"), ParseOptions{})
	if pfProse.Layout != LayoutUnknown {
		t.Fatalf("3x240 plain prose should be LayoutUnknown, got %s", pfProse.Layout)
	}

	// 5. BOM-only file MUST emit CNAB007
	pfBOMOnly := Parse("\uFEFF", ParseOptions{})
	if !pfBOMOnly.HasBOM || len(pfBOMOnly.Diagnostics) != 1 || pfBOMOnly.Diagnostics[0].Code != "CNAB007" {
		t.Fatalf("BOM-only file should emit single CNAB007, got %+v", pfBOMOnly.Diagnostics)
	}

	// 6. Malformed ForceBank ("34") must be sanitized/ignored without producing CNAB102 mass errors
	pfBadBank := Parse(strings.Join([]string{h0Itau, hItauCPF, t5Itau, t9Itau}, "\r\n"), ParseOptions{ForceBank: "34", StrictASCII: true})
	if pfBadBank.BankCode != "341" {
		t.Fatalf("invalid ForceBank '34' should be ignored, got BankCode=%q", pfBadBank.BankCode)
	}
	if errs, warns := pfBadBank.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("invalid ForceBank '34' caused diagnostics: %+v", pfBadBank.Diagnostics)
	}

	// 7. CNAB 150 Trailer Z including rejected Reg F emits CNAB306 Info (transparent, not silent!)
	c150Alt := []string{
		buildRecord(t, cnab150RegA, map[string]string{
			"codigo_remessa": "2", "codigo_convenio": "CONV12345", "nome_empresa": "ENERGIA SA",
			"codigo_banco": "001", "nome_banco": "BANCO DO BRASIL", "data_geracao": "20261211",
			"nsa": "10", "versao_layout": "05", "identificacao_servico": "DEBITO AUTOMATICO",
		}),
		buildRecord(t, cnab150RegF, map[string]string{
			"id_cliente_empresa": "CLI-1", "agencia_debito": "1234", "id_cliente_banco": "0000123456",
			"data_vencimento": "20261220", "valor_debito": "10000", "codigo_retorno": "00",
			"tipo_inscricao": "2", "numero_inscricao": "52998224725", "codigo_movimento": "0",
		}),
		buildRecord(t, cnab150RegF, map[string]string{
			"id_cliente_empresa": "CLI-2", "agencia_debito": "1234", "id_cliente_banco": "0000654321",
			"data_vencimento": "20261220", "valor_debito": "50000", "codigo_retorno": "01",
			"tipo_inscricao": "1", "numero_inscricao": "11222333000181", "codigo_movimento": "0",
		}),
		buildRecord(t, cnab150RegZ, map[string]string{"total_registros": "4", "valor_total": "60000"}),
	}
	pf150Alt := Parse(strings.Join(c150Alt, "\r\n"), ParseOptions{StrictASCII: true})
	found306 := false
	for _, d := range pf150Alt.Diagnostics {
		if d.Code == "CNAB306" && d.Severity == SeverityInfo {
			found306 = true
		}
	}
	if !found306 {
		t.Fatalf("expected CNAB306 Info when Trailer Z sums rejected Reg F, got %+v", pf150Alt.Diagnostics)
	}
}

func TestRound3Regressions(t *testing.T) {
	// 1. C047-C (mov 06) and C047-B (mov 28) MUST NOT fall back to C047-A (rejeições)!
	segT06 := buildRecord(t, cnab240SegT, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "num_sequencial_lote": "1",
		"codigo_movimento": "06", "nosso_numero": "10900001", "codigo_carteira": "1",
		"data_vencimento": "25122026", "valor_titulo": "10000", "codigo_moeda": "09",
		"motivo_ocorrencia": "16        ", // 16 is NOT in C047-C; must NOT say "Data de Vencimento Inválida"!
	})
	pfT06 := Parse(segT06, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: true})
	mot06 := pfT06.Lines[0].Field("motivo_ocorrencia")
	if mot06 == nil || strings.Contains(mot06.Formatted, "Data de Vencimento") || !strings.Contains(mot06.ExtraHover, "não catalogado") {
		t.Fatalf("mov 06 + motivo 16 must NOT fall back to C047-A, got formatted=%q hover=%q", mot06.Formatted, mot06.ExtraHover)
	}

	segT28 := buildRecord(t, cnab240SegT, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "num_sequencial_lote": "1",
		"codigo_movimento": "28", "nosso_numero": "10900001", "codigo_carteira": "1",
		"data_vencimento": "25122026", "valor_titulo": "10000", "codigo_moeda": "09",
		"motivo_ocorrencia": "63        ", // 63 is NOT in C047-B; must NOT say "Entrada para Título Já Cadastrado"!
	})
	pfT28 := Parse(segT28, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: true})
	mot28 := pfT28.Lines[0].Field("motivo_ocorrencia")
	if mot28 == nil || strings.Contains(mot28.Formatted, "Já Cadastrado") || !strings.Contains(mot28.ExtraHover, "não catalogado") {
		t.Fatalf("mov 28 + motivo 63 must NOT fall back to C047-A, got formatted=%q hover=%q", mot28.Formatted, mot28.ExtraHover)
	}

	// 2. Itaú 14-digit Header de Lote Cobrança MUST stay on cnab240_header_lote_cobranca_341 even with 1-digit-corrupted CPF or CNPJ!
	h0Itau := buildRecord(t, cnab240HeaderArquivo, map[string]string{
		"codigo_banco": "341", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
		"nome_empresa": "ACME TECNOLOGIA LTDA", "nome_banco": "ITAU UNIBANCO SA",
		"codigo_remessa_retorno": "1", "data_geracao": "11122026", "hora_geracao": "143000",
		"nsa": "1", "versao_layout": "103",
	})
	t5Itau := buildRecord(t, cnab240TrailerLoteCobranca, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "qtd_registros_lote": "2",
	})
	t9Itau := buildRecord(t, cnab240TrailerArquivo, map[string]string{
		"codigo_banco": "341", "qtd_lotes_arquivo": "1", "qtd_registros_arquivo": "4",
	})
	for _, tc := range []struct {
		name, tipo, doc, expCode string
	}{
		{"BadCPF", "1", "00052998224726", "CNAB048"},
		{"BadCNPJ", "2", "11222333000182", "CNAB049"},
	} {
		h1 := buildRecord(t, cnab240HeaderLoteCobrancaItau, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
			"versao_layout_lote": "060", "tipo_inscricao": tc.tipo, "numero_inscricao": tc.doc,
			"nome_empresa": "ACME TECNOLOGIA LTDA", "data_gravacao": "11122026",
		})
		pf := Parse(strings.Join([]string{h0Itau, h1, t5Itau, t9Itau}, "\r\n"), ParseOptions{StrictASCII: true})
		if pf.Lines[1].Spec == nil || pf.Lines[1].Spec.ID != "cnab240_header_lote_cobranca_341" {
			t.Fatalf("%s: expected cnab240_header_lote_cobranca_341, got %+v", tc.name, pf.Lines[1].Spec)
		}
		if emp := pf.Lines[1].Field("nome_empresa"); emp == nil || strings.TrimSpace(emp.Raw) != "ACME TECNOLOGIA LTDA" {
			t.Fatalf("%s: nome_empresa shifted: %+v", tc.name, emp)
		}
		if len(pf.Diagnostics) != 1 || pf.Diagnostics[0].Code != tc.expCode {
			t.Fatalf("%s: expected single %s error, got %+v", tc.name, tc.expCode, pf.Diagnostics)
		}
	}

	// 3. StrictASCII: false MUST suppress BOTH CNAB004 and CNAB011!
	segQAcc := buildRecord(t, cnab240SegQ, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "num_sequencial_lote": "1",
		"codigo_movimento": "01", "tipo_inscricao_pagador": "1", "numero_inscricao_pagador": "52998224725",
		"nome_pagador": "JOSÉ DA CONCEIÇÃO", "endereco_pagador": "RUA SÃO JOÃO 10",
		"bairro_pagador": "CENTRO", "cep_pagador": "01310100", "cidade_pagador": "SÃO PAULO", "uf_pagador": "SP",
	})
	pfNoStrict := Parse(segQAcc, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: false})
	for _, d := range pfNoStrict.Diagnostics {
		if d.Code == "CNAB004" || d.Code == "CNAB011" {
			t.Fatalf("StrictASCII=false should suppress CNAB004/CNAB011, got %+v", d)
		}
	}

	// 4. Timestamped 240-char log lines ("20261211 INFO ...") MUST return LayoutUnknown!
	logLine := "20261211 INFO server started listening on 127.0.0.1:8080 " + strings.Repeat("x", 183)
	if len(logLine) != 240 {
		t.Fatalf("setup error: logLine len=%d", len(logLine))
	}
	if pfLog := Parse(strings.Join([]string{logLine, logLine, logLine}, "\n"), ParseOptions{}); pfLog.Layout != LayoutUnknown {
		t.Fatalf("240-char timestamp log should be LayoutUnknown, got %s", pfLog.Layout)
	}

	// 5. G059 "0000      " must deduplicate repeated "00" (show once, not twice!)
	segADup := buildRecord(t, cnab240SegA, map[string]string{
		"codigo_banco": "237", "lote_servico": "1", "num_sequencial_lote": "1",
		"tipo_movimento": "0", "codigo_instrucao": "00", "camara_centralizadora": "018",
		"banco_favorecido": "341", "nome_favorecido": "FORNECEDOR LTDA",
		"data_pagamento": "11122026", "tipo_moeda": "BRL", "valor_pagamento": "50000",
		"ocorrencias": "0000      ",
	})
	pfADup := Parse(segADup, ParseOptions{ForceLayout: LayoutCNAB240, StrictASCII: true})
	if oc := pfADup.Lines[0].Field("ocorrencias"); oc == nil || strings.Count(oc.Formatted, "Crédito ou Débito Efetivado") != 1 {
		t.Fatalf("G059 '0000      ' should deduplicate to single occurrence, got %+v", oc)
	}

	// 6. Itaú 14-digit dialect WITH populated codigo_convenio ("CONV123") at pos 33 MUST stay aligned (0 errors!)
	h1Conv := buildRecord(t, cnab240HeaderLoteCobrancaItau, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
		"versao_layout_lote": "060", "tipo_inscricao": "2", "numero_inscricao": "11222333000181",
		"codigo_convenio": "CONV123", "agencia": "01234", "conta": "000000123456",
		"nome_empresa": "ACME TECNOLOGIA LTDA", "data_gravacao": "11122026",
	})
	pfConv := Parse(strings.Join([]string{h0Itau, h1Conv, t5Itau, t9Itau}, "\r\n"), ParseOptions{StrictASCII: true})
	if pfConv.Lines[1].Spec == nil || pfConv.Lines[1].Spec.ID != "cnab240_header_lote_cobranca_341" {
		t.Fatalf("Itaú 14-digit with CONV123 expected cnab240_header_lote_cobranca_341, got %+v", pfConv.Lines[1].Spec)
	}
	if errs, warns := pfConv.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("Itaú 14-digit with CONV123 expected 0 diags, got %+v", pfConv.Diagnostics)
	}

	// 7. Itaú 14-digit dialect with partially-typed CPF/CNPJ (trailing spaces) MUST NOT shift downstream columns!
	for _, partial := range []struct{ tipo, doc string }{
		{"2", "1122233300    "},
		{"1", "00052998224   "},
	} {
		h1Part := buildRecord(t, cnab240HeaderLoteCobrancaItau, map[string]string{
			"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
			"versao_layout_lote": "060", "tipo_inscricao": partial.tipo, "numero_inscricao": partial.doc,
			"agencia": "01234", "conta": "000000123456",
			"nome_empresa": "ACME TECNOLOGIA LTDA", "data_gravacao": "11122026",
		})
		pfPart := Parse(strings.Join([]string{h0Itau, h1Part, t5Itau, t9Itau}, "\r\n"), ParseOptions{StrictASCII: true})
		if pfPart.Lines[1].Spec == nil || pfPart.Lines[1].Spec.ID != "cnab240_header_lote_cobranca_341" {
			t.Fatalf("partial %q expected cnab240_header_lote_cobranca_341, got %+v", partial.doc, pfPart.Lines[1].Spec)
		}
		if ag := pfPart.Lines[1].Field("agencia"); ag == nil || ag.Raw != "01234" {
			t.Fatalf("partial %q shifted agencia: %+v", partial.doc, ag)
		}
		if emp := pfPart.Lines[1].Field("nome_empresa"); emp == nil || strings.TrimSpace(emp.Raw) != "ACME TECNOLOGIA LTDA" {
			t.Fatalf("partial %q shifted nome_empresa: %+v", partial.doc, emp)
		}
	}

	// 8. ISO-8601 basic timestamp logs of 240 chars MUST return LayoutUnknown!
	for _, prefix := range []string{"20261211T143000.123 INFO ", "20261211T143000Z INFO "} {
		isoLog := prefix + strings.Repeat("x", 240-len(prefix))
		if pfISO := Parse(strings.Join([]string{isoLog, isoLog, isoLog}, "\n"), ParseOptions{}); pfISO.Layout != LayoutUnknown {
			t.Fatalf("ISO-8601 basic log %q should be LayoutUnknown, got %s", prefix, pfISO.Layout)
		}
	}

	// 9. Itaú 14-digit CNPJ starting with '0' (00000000000191) + numeric convenio + zeroed data_gravacao
	h1ZeroCNPJ := buildRecord(t, cnab240HeaderLoteCobrancaItau, map[string]string{
		"codigo_banco": "341", "lote_servico": "1", "tipo_operacao": "R", "tipo_servico": "01",
		"versao_layout_lote": "060", "tipo_inscricao": "2", "numero_inscricao": "00000000000191",
		"codigo_convenio": "1234567890", "agencia": "01234", "agencia_dv": "7", "conta": "000000123456",
		"nome_empresa": "BANCO DO BRASIL SA", "data_gravacao": "00000000",
	})
	pfZeroCNPJ := Parse(strings.Join([]string{h0Itau, h1ZeroCNPJ, t5Itau, t9Itau}, "\r\n"), ParseOptions{StrictASCII: true})
	if pfZeroCNPJ.Lines[1].Spec == nil || pfZeroCNPJ.Lines[1].Spec.ID != "cnab240_header_lote_cobranca_341" {
		t.Fatalf("Itaú 14-digit CNPJ starting with 0 expected cnab240_header_lote_cobranca_341, got %+v", pfZeroCNPJ.Lines[1].Spec)
	}
	if errs, warns := pfZeroCNPJ.CountDiagnostics(); errs != 0 || warns != 0 {
		t.Fatalf("Itaú 14-digit CNPJ starting with 0 expected 0 diags, got %+v", pfZeroCNPJ.Diagnostics)
	}

	// 10. Single-line CNAB 240 Pagamentos Header de Lote snippet with tipo_operacao = 'D' (Débito)
	h1Deb := buildRecord(t, cnab240HeaderLotePagamentos, map[string]string{
		"codigo_banco": "237", "lote_servico": "1", "tipo_operacao": "D", "tipo_servico": "20",
		"forma_lancamento": "01", "versao_layout_lote": "045", "tipo_inscricao": "2",
		"numero_inscricao": "11222333000181", "nome_empresa": "ACME LTDA",
	})
	if pfDeb := Parse(h1Deb, ParseOptions{}); pfDeb.Layout != LayoutCNAB240 {
		t.Fatalf("CNAB 240 Pagamentos snippet with op 'D' expected LayoutCNAB240, got %s", pfDeb.Layout)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("")
	f.Add("\uFEFF34100000")
	f.Add(strings.Repeat("0", 240) + "\r\n" + strings.Repeat("9", 240))
	f.Add(strings.Repeat("A", 150) + "\n" + strings.Repeat("Z", 150))
	f.Add("01REMESSA01COBRANCA" + strings.Repeat(" ", 381))
	f.Add("\xff\xfe\xfd\x80\x00\uFFFD" + strings.Repeat("á", 80))

	f.Fuzz(func(t *testing.T, input string) {
		pf := Parse(input, ParseOptions{StrictASCII: true})
		if pf == nil {
			t.Fatal("Parse returned nil")
		}
		for i := range pf.Lines {
			pl := &pf.Lines[i]
			_, _ = pl.FieldAtCol(0)
			_, _ = pl.FieldAtCol(pl.RuneLen)
			_, _ = pl.LastNonEmptyField()
		}
	})
}
