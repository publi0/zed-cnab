package cnab

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	reEmail         = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	rePhone         = regexp.MustCompile(`^\+[1-9][0-9]{10,14}$`)
	reUUID          = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reTxIDDynamic   = regexp.MustCompile(`^[a-zA-Z0-9]{26,35}$`)
	reTxIDStatic    = regexp.MustCompile(`^([a-zA-Z0-9]{1,25}|\*\*\*)$`)
	reE2EID         = regexp.MustCompile(`^[ED][0-9]{8}[0-9]{12}[a-zA-Z0-9]{11}$`)
	reAllSameString = func(s string) bool {
		if len(s) == 0 {
			return true
		}
		for i := 1; i < len(s); i++ {
			if s[i] != s[0] {
				return false
			}
		}
		return true
	}
)

// IsAllDigits returns true if s is non-empty and contains only ASCII '0'..'9'.
func IsAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// IsAllZeros returns true if s is non-empty and consists only of '0'.
func IsAllZeros(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

// IsAllSpaces returns true if s consists only of ASCII spaces.
func IsAllSpaces(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			return false
		}
	}
	return true
}

// ValidateCPF validates an 11-digit Brazilian CPF using Modulo 11 check digits.
func ValidateCPF(digits string) bool {
	if len(digits) != 11 || !IsAllDigits(digits) || reAllSameString(digits) {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(digits[i]-'0') * (10 - i)
	}
	d1 := (sum * 10) % 11
	if d1 == 10 {
		d1 = 0
	}
	if int(digits[9]-'0') != d1 {
		return false
	}
	sum = 0
	for i := 0; i < 10; i++ {
		sum += int(digits[i]-'0') * (11 - i)
	}
	d2 := (sum * 10) % 11
	if d2 == 10 {
		d2 = 0
	}
	return int(digits[10]-'0') == d2
}

// ValidateCNPJ validates a 14-char Brazilian CNPJ (numeric or Receita Federal 2026 alphanumeric) using Mod-11.
func ValidateCNPJ(raw string) bool {
	runes := []rune(raw)
	if len(runes) != 14 {
		return false
	}
	// Must be pure ASCII so byte len == 14
	if len(raw) != 14 || reAllSameString(raw) {
		return false
	}
	if raw[12] < '0' || raw[12] > '9' || raw[13] < '0' || raw[13] > '9' {
		return false
	}
	vals := make([]int, 14)
	for i := 0; i < 14; i++ {
		c := raw[i]
		if c >= '0' && c <= '9' {
			vals[i] = int(c - '0')
		} else if i < 12 && c >= 'A' && c <= 'Z' {
			// Receita Federal 2026 alphanumeric CNPJ: ASCII value - 48
			vals[i] = int(c) - 48
		} else {
			return false
		}
	}
	w1 := [12]int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += vals[i] * w1[i]
	}
	rem := sum % 11
	d1 := 0
	if rem >= 2 {
		d1 = 11 - rem
	}
	if vals[12] != d1 {
		return false
	}
	w2 := [13]int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := 0; i < 13; i++ {
		sum += vals[i] * w2[i]
	}
	rem = sum % 11
	d2 := 0
	if rem >= 2 {
		d2 = 11 - rem
	}
	return vals[13] == d2
}

// FormatCPF formats an 11-rune CPF as XXX.XXX.XXX-XX.
func FormatCPF(d string) string {
	r := []rune(d)
	if len(r) != 11 {
		return d
	}
	return fmt.Sprintf("%s.%s.%s-%s", string(r[0:3]), string(r[3:6]), string(r[6:9]), string(r[9:11]))
}

// FormatCNPJ formats a 14-rune CNPJ as XX.XXX.XXX/XXXX-XX.
func FormatCNPJ(d string) string {
	r := []rune(d)
	if len(r) != 14 {
		return d
	}
	return fmt.Sprintf("%s.%s.%s/%s-%s", string(r[0:2]), string(r[2:5]), string(r[5:8]), string(r[8:12]), string(r[12:14]))
}

// FormatCEP formats an 8-digit Brazilian CEP preserving leading zeros (e.g. "01310100" -> "01310-100").
func FormatCEP(raw string) string {
	if len(raw) == 8 && IsAllDigits(raw) {
		if IsAllZeros(raw) {
			return "00000-000 (não informado)"
		}
		return raw[0:5] + "-" + raw[5:8]
	}
	return strings.TrimSpace(raw)
}

// FormatPercent formats a numeric decimal string with `decimals` decimal places as "2,00%".
func FormatPercent(raw string, decimals int) (string, bool) {
	if !IsAllDigits(raw) {
		return raw, false
	}
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return raw, false
	}
	if decimals <= 0 {
		return fmt.Sprintf("%d%%", val), true
	}
	div := int64(1)
	for i := 0; i < decimals; i++ {
		div *= 10
	}
	return fmt.Sprintf("%s,%0*d%%", formatIntThousands(val/div), decimals, val%div), true
}

// FormatBRL formats a decimal numeric string with `decimals` decimal places as Brazilian currency or decimal.
func FormatBRL(raw string, decimals int) (string, int64, bool) {
	if !IsAllDigits(raw) {
		return raw, 0, false
	}
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return raw, 0, false
	}
	if decimals == 2 {
		reais := val / 100
		cents := val % 100
		return fmt.Sprintf("R$ %s,%02d", formatIntThousands(reais), cents), val, true
	}
	if decimals > 0 {
		div := int64(1)
		for i := 0; i < decimals; i++ {
			div *= 10
		}
		intPart := val / div
		fracPart := val % div
		return fmt.Sprintf("%s,%0*d", formatIntThousands(intPart), decimals, fracPart), val, true
	}
	return formatIntThousands(val), val, true
}

// FormatCentsBRL formats an integer cent value as "R$ 1.234,56".
func FormatCentsBRL(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	reais := cents / 100
	rem := cents % 100
	prefix := "R$ "
	if neg {
		prefix = "-R$ "
	}
	return fmt.Sprintf("%s%s,%02d", prefix, formatIntThousands(reais), rem)
}

func formatIntThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte('.')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// ParseDate parses DDMMAAAA, AAAAMMDD, or DDMMAA and returns formatted DD/MM/AAAA plus validity.
// When allowSentinels is true, FEBRABAN due-date sentinels (11111111 À Vista, 99999999 Contra Apresentação) are accepted.
func ParseDate(raw string, ft FieldType, allowSentinels bool) (formatted string, valid bool, empty bool) {
	if IsAllZeros(raw) || IsAllSpaces(raw) {
		return "(não informada)", true, true
	}
	if allowSentinels {
		switch raw {
		case "11111111", "111111":
			return "À Vista (sentinela FEBRABAN)", true, false
		case "99999999", "999999", "888888":
			return "Contra Apresentação (sentinela FEBRABAN)", true, false
		}
	}
	if !IsAllDigits(raw) {
		return raw, false, false
	}
	var day, month, year int
	switch ft {
	case FieldDateDDMMYYYY:
		if len(raw) != 8 {
			return raw, false, false
		}
		day, _ = strconv.Atoi(raw[0:2])
		month, _ = strconv.Atoi(raw[2:4])
		year, _ = strconv.Atoi(raw[4:8])
	case FieldDateYYYYMMDD:
		if len(raw) != 8 {
			return raw, false, false
		}
		year, _ = strconv.Atoi(raw[0:4])
		month, _ = strconv.Atoi(raw[4:6])
		day, _ = strconv.Atoi(raw[6:8])
	case FieldDateDDMMYY:
		if len(raw) != 6 {
			return raw, false, false
		}
		day, _ = strconv.Atoi(raw[0:2])
		month, _ = strconv.Atoi(raw[2:4])
		yy, _ := strconv.Atoi(raw[4:6])
		if yy >= 80 {
			year = 1900 + yy
		} else {
			year = 2000 + yy
		}
	default:
		return raw, false, false
	}
	if year < 1900 || year > 2199 || month < 1 || month > 12 || day < 1 || day > 31 {
		return fmt.Sprintf("%02d/%02d/%04d (inválida)", day, month, year), false, false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return fmt.Sprintf("%02d/%02d/%04d (inválida)", day, month, year), false, false
	}
	return fmt.Sprintf("%02d/%02d/%04d", day, month, year), true, false
}

// ParseTimeHHMMSS validates and formats HHMMSS as HH:MM:SS.
func ParseTimeHHMMSS(raw string) (formatted string, valid bool, empty bool) {
	if IsAllSpaces(raw) {
		return "(não informada)", true, true
	}
	if IsAllZeros(raw) {
		return "00:00:00 (ou não informada)", true, true
	}
	if len(raw) != 6 || !IsAllDigits(raw) {
		return raw, false, false
	}
	h, _ := strconv.Atoi(raw[0:2])
	m, _ := strconv.Atoi(raw[2:4])
	s, _ := strconv.Atoi(raw[4:6])
	if h > 23 || m > 59 || s > 59 {
		return fmt.Sprintf("%02d:%02d:%02d (inválida)", h, m, s), false, false
	}
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s), true, false
}

// BarcodeInfo holds decoded details of a 44-digit Brazilian barcode.
type BarcodeInfo struct {
	Valid            bool
	Empty            bool
	IsConcessionaria bool
	BankCode         string
	BankName         string
	ValueCents       int64
	DueFactor        int
	DueDate          string // Disambiguated DD/MM/AAAA (closest to reference / today)
	DueDatePostReset string // Post-22/02/2025 cycle DD/MM/AAAA
	DueDatePreReset  string // Pre-22/02/2025 legacy cycle DD/MM/AAAA
	LinhaDigitavel   string
	Summary          string
	ErrorMsg         string
}

// DecodeFatorVencimentoBoth returns both FEBRABAN cycle interpretations for a 4-digit due factor:
// postReset (cycle starting 22/02/2025 = factor 1000) and preReset (legacy cycle from 07/10/1997).
func DecodeFatorVencimentoBoth(factor int) (postReset string, preReset string) {
	if factor <= 0 {
		return "", ""
	}
	legacyBase := time.Date(1997, 10, 7, 0, 0, 0, 0, time.UTC)
	pre := legacyBase.AddDate(0, 0, factor).Format("02/01/2006")
	if factor < 1000 {
		return pre, pre
	}
	resetBase := time.Date(2025, 2, 22, 0, 0, 0, 0, time.UTC)
	post := resetBase.AddDate(0, 0, factor-1000).Format("02/01/2006")
	return post, pre
}

// DecodeFatorVencimentoCycle picks the FEBRABAN cycle (pre- vs post-22/02/2025 reset)
// closest to ref (defaults to time.Now() if ref is zero), avoiding 2049 false decodes on legacy factors like 9999.
func DecodeFatorVencimentoCycle(factor int, ref time.Time) (dateStr string, isPreReset bool) {
	if factor <= 0 {
		return "", false
	}
	legacyBase := time.Date(1997, 10, 7, 0, 0, 0, 0, time.UTC)
	preDt := legacyBase.AddDate(0, 0, factor)
	if factor < 1000 {
		return preDt.Format("02/01/2006"), true
	}
	resetBase := time.Date(2025, 2, 22, 0, 0, 0, 0, time.UTC)
	postDt := resetBase.AddDate(0, 0, factor-1000)
	if ref.IsZero() {
		ref = time.Now().UTC()
	}
	diffPre := ref.Sub(preDt)
	if diffPre < 0 {
		diffPre = -diffPre
	}
	diffPost := ref.Sub(postDt)
	if diffPost < 0 {
		diffPost = -diffPost
	}
	if diffPre < diffPost {
		return preDt.Format("02/01/2006"), true
	}
	return postDt.Format("02/01/2006"), false
}

// DecodeFatorVencimento converts a FEBRABAN 4-digit due factor to DD/MM/AAAA,
// selecting the cycle (pre- vs post-22/02/2025 reset) closest to the current date.
func DecodeFatorVencimento(factor int) string {
	d, _ := DecodeFatorVencimentoCycle(factor, time.Time{})
	return d
}

// BoletoLinhaDigitavel converts a valid 44-digit Brazilian Boleto barcode into the 47-digit formatted Linha Digitável.
func BoletoLinhaDigitavel(bc string) string {
	if len(bc) != 44 || !IsAllDigits(bc) || bc[0] == '8' {
		return ""
	}
	// Campo 1: Banco(3) + Moeda(1) + CampoLivre[0:5](5) + DV1(Mod10)
	c1 := bc[0:4] + bc[19:24]
	dv1 := mod10Febraban(c1)
	// Campo 2: CampoLivre[5:15](10) + DV2(Mod10)
	c2 := bc[24:34]
	dv2 := mod10Febraban(c2)
	// Campo 3: CampoLivre[15:25](10) + DV3(Mod10)
	c3 := bc[34:44]
	dv3 := mod10Febraban(c3)
	// Campo 4: DAC geral (pos 5, index 4)
	c4 := bc[4:5]
	// Campo 5: Fator(4) + Valor(10)
	c5 := bc[5:19]

	return fmt.Sprintf("%s.%s%d %s.%s%d %s.%s%d %s %s",
		c1[0:5], c1[5:9], dv1,
		c2[0:5], c2[5:10], dv2,
		c3[0:5], c3[5:10], dv3,
		c4, c5)
}

// InspectBarcode44 validates and decodes a 44-digit Brazilian Boleto or Concessionária barcode.
func InspectBarcode44(raw string) BarcodeInfo {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || IsAllZeros(trimmed) {
		return BarcodeInfo{Valid: true, Empty: true, Summary: "(vazio)"}
	}
	if len(trimmed) != 44 || !IsAllDigits(trimmed) {
		return BarcodeInfo{Valid: false, ErrorMsg: "Código de barras deve ter 44 dígitos numéricos"}
	}
	// Concessionária / Tributo starts with '8'
	if trimmed[0] == '8' {
		idVal := trimmed[2]
		dv := int(trimmed[3] - '0')
		payload := trimmed[:3] + trimmed[4:]
		valCents, _ := strconv.ParseInt(trimmed[4:15], 10, 64)
		switch idVal {
		case '6', '7':
			calc := mod10Febraban(payload)
			if calc != dv {
				return BarcodeInfo{
					Valid: false, IsConcessionaria: true, ValueCents: valCents,
					ErrorMsg: fmt.Sprintf("Concessionária (Mod-10): DAC esperado %d, encontrado %d", calc, dv),
				}
			}
			return BarcodeInfo{
				Valid: true, IsConcessionaria: true, ValueCents: valCents,
				Summary: fmt.Sprintf("Concessionária/Tributo • %s • DAC Mod-10 válido", FormatCentsBRL(valCents)),
			}
		case '8', '9':
			calc := mod11Concessionaria(payload)
			if calc != dv {
				return BarcodeInfo{
					Valid: false, IsConcessionaria: true, ValueCents: valCents,
					ErrorMsg: fmt.Sprintf("Concessionária (Mod-11): DAC esperado %d, encontrado %d", calc, dv),
				}
			}
			return BarcodeInfo{
				Valid: true, IsConcessionaria: true, ValueCents: valCents,
				Summary: fmt.Sprintf("Concessionária/Tributo • %s • DAC Mod-11 válido", FormatCentsBRL(valCents)),
			}
		default:
			return BarcodeInfo{
				Valid: false, IsConcessionaria: true,
				ErrorMsg: "Concessionária: identificador de valor/referência inválido na posição 3 (esperado 6, 7, 8 ou 9)",
			}
		}
	}

	// Boleto bancário: pos 5 (index 4) is general DAC Mod-11
	dv := int(trimmed[4] - '0')
	payload := trimmed[:4] + trimmed[5:]
	calc := mod11Boleto(payload)
	bank := trimmed[0:3]
	bn := BankName(bank)
	factor, _ := strconv.Atoi(trimmed[5:9])
	dueDate := DecodeFatorVencimento(factor)
	duePost, duePre := DecodeFatorVencimentoBoth(factor)
	valCents, _ := strconv.ParseInt(trimmed[9:19], 10, 64)
	if calc != dv {
		return BarcodeInfo{
			Valid: false, BankCode: bank, BankName: bn, ValueCents: valCents,
			DueFactor: factor, DueDate: dueDate, DueDatePostReset: duePost, DueDatePreReset: duePre,
			ErrorMsg: fmt.Sprintf("Boleto Banco %s: DAC esperado %d, encontrado %d", bank, calc, dv),
		}
	}
	ld := BoletoLinhaDigitavel(trimmed)
	bankLabel := "Banco " + bank
	if bn != "" {
		bankLabel = fmt.Sprintf("%s (%s)", bank, bn)
	}
	parts := []string{"Boleto " + bankLabel, FormatCentsBRL(valCents)}
	if dueDate != "" {
		parts = append(parts, "Venc "+dueDate)
	}
	parts = append(parts, "DAC válido")
	return BarcodeInfo{
		Valid:            true,
		BankCode:         bank,
		BankName:         bn,
		ValueCents:       valCents,
		DueFactor:        factor,
		DueDate:          dueDate,
		DueDatePostReset: duePost,
		DueDatePreReset:  duePre,
		LinhaDigitavel:   ld,
		Summary:          strings.Join(parts, " • "),
	}
}

// ValidateBarcode44 is a convenience wrapper returning summary/error and validity.
func ValidateBarcode44(raw string) (desc string, valid bool) {
	info := InspectBarcode44(raw)
	if !info.Valid {
		return info.ErrorMsg, false
	}
	return info.Summary, true
}

func mod11Boleto(payload string) int {
	sum := 0
	weight := 2
	for i := len(payload) - 1; i >= 0; i-- {
		sum += int(payload[i]-'0') * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	rem := sum % 11
	dv := 11 - rem
	if dv == 0 || dv == 10 || dv == 11 {
		return 1
	}
	return dv
}

func mod11Concessionaria(payload string) int {
	sum := 0
	weight := 2
	for i := len(payload) - 1; i >= 0; i-- {
		sum += int(payload[i]-'0') * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	rem := sum % 11
	if rem == 0 || rem == 1 {
		return 0
	}
	if rem == 10 {
		return 1
	}
	return 11 - rem
}

func mod10Febraban(payload string) int {
	sum := 0
	mult := 2
	for i := len(payload) - 1; i >= 0; i-- {
		p := int(payload[i]-'0') * mult
		if p >= 10 {
			p = (p / 10) + (p % 10)
		}
		sum += p
		if mult == 2 {
			mult = 1
		} else {
			mult = 2
		}
	}
	rem := sum % 10
	if rem == 0 {
		return 0
	}
	return 10 - rem
}

// ValidatePixKey checks whether a non-empty Pix key matches CPF, CNPJ (numeric or 2026 alphanumeric), E.164 phone, Email (<=77 chars), or EVP UUID.
func ValidatePixKey(raw string) (kind string, valid bool) {
	k := strings.TrimSpace(raw)
	if k == "" {
		return "(não informada)", true
	}
	if reUUID.MatchString(k) {
		return "Chave Aleatória (EVP)", true
	}
	if rePhone.MatchString(k) {
		return "Telefone (E.164)", true
	}
	if reEmail.MatchString(k) {
		if len(k) > 77 {
			return "E-mail excede o limite DICT de 77 caracteres", false
		}
		return "E-mail", true
	}
	if len(k) == 11 && IsAllDigits(k) {
		if ValidateCPF(k) {
			return "CPF (" + FormatCPF(k) + ")", true
		}
		return "CPF com dígito verificador inválido", false
	}
	if len([]rune(k)) == 14 {
		upper := strings.ToUpper(k)
		if ValidateCNPJ(upper) {
			return "CNPJ (" + FormatCNPJ(upper) + ")", true
		}
		if IsAllDigits(k) {
			return "CNPJ com dígito verificador inválido", false
		}
	}
	return "Formato de chave Pix não reconhecido", false
}

// ValidateTxID validates a BACEN Pix TxId.
// If isStatic is true (QR Code Estático), accepts 1..25 alphanumeric chars or "***".
// Otherwise accepts 26..35 alphanumeric chars (Dynamic/CobV) — or 1..35 when unknown.
func ValidateTxID(raw string, isStatic bool) bool {
	t := strings.TrimSpace(raw)
	if t == "" {
		return true
	}
	if isStatic {
		return reTxIDStatic.MatchString(t) || reTxIDDynamic.MatchString(t)
	}
	return reTxIDDynamic.MatchString(t)
}

// ValidateE2EID validates a BACEN SPI EndToEndId (32 chars: E/D + ISPB(8) + yyyyMMddHHmm(12) + seq(11)).
func ValidateE2EID(raw string) bool {
	t := strings.TrimSpace(raw)
	if t == "" {
		return true
	}
	return reE2EID.MatchString(t)
}

// ValidateEMVCRC16 checks whether a Pix EMV Copia-e-Cola string (starting with "000201") has a valid CRC-16 CCITT (6304XXXX).
func ValidateEMVCRC16(payload string) (isEMV bool, valid bool, expected string) {
	p := strings.TrimSpace(payload)
	if !strings.HasPrefix(p, "000201") || len(p) < 12 {
		return false, true, ""
	}
	idx := strings.LastIndex(p, "6304")
	if idx < 0 || idx+8 != len(p) {
		return true, false, ""
	}
	data := p[:idx+4]
	got := strings.ToUpper(p[idx+4:])
	crc := uint16(0xFFFF)
	for i := 0; i < len(data); i++ {
		crc ^= uint16(data[i]) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	exp := fmt.Sprintf("%04X", crc)
	return true, got == exp, exp
}

// CalcBradescoNossoNumeroDV calculates the official Bradesco (237) Módulo 11 check digit
// for carteira (2 digits) + nosso número (11 digits), weights 2..7 right-to-left.
// Returns "0" for remainder 0, "P" for remainder 1, else 11-remainder ("2".."9" / "1").
func CalcBradescoNossoNumeroDV(carteira2, nossoNum11 string) (string, bool) {
	if len(carteira2) != 2 || len(nossoNum11) != 11 || !IsAllDigits(carteira2) || !IsAllDigits(nossoNum11) {
		return "", false
	}
	base := carteira2 + nossoNum11
	sum := 0
	weight := 2
	for i := len(base) - 1; i >= 0; i-- {
		sum += int(base[i]-'0') * weight
		weight++
		if weight > 7 {
			weight = 2
		}
	}
	rem := sum % 11
	switch rem {
	case 0:
		return "0", true
	case 1:
		return "P", true
	default:
		return strconv.Itoa(11 - rem), true
	}
}

// CalcItauContaDAC calculates the official Itaú (341) Módulo 10 DAC for agência (4 digits) + conta (5 digits).
func CalcItauContaDAC(agencia4, conta5 string) (string, bool) {
	if len(agencia4) != 4 || len(conta5) != 5 || !IsAllDigits(agencia4) || !IsAllDigits(conta5) {
		return "", false
	}
	return strconv.Itoa(mod10Febraban(agencia4 + conta5)), true
}

// HasNonASCIIOrControl checks for characters disallowed in strict FEBRABAN text files.
// Uses raw UTF-8 byte scanning (valid because ASCII < 0x80 never appears inside multibyte sequences).
func HasNonASCIIOrControl(s string) (hasNonASCII bool, hasControl bool) {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7F {
			hasControl = true
		} else if b >= 0x80 {
			hasNonASCII = true
		}
	}
	return hasNonASCII, hasControl
}

// Case-preserving Latin accent & Windows-1252 punctuation normalization map.
var accentMap = map[rune]byte{
	'Á': 'A', 'À': 'A', 'Â': 'A', 'Ã': 'A', 'Ä': 'A', 'Å': 'A',
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'É': 'E', 'È': 'E', 'Ê': 'E', 'Ë': 'E',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'Í': 'I', 'Ì': 'I', 'Î': 'I', 'Ï': 'I',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'Ó': 'O', 'Ò': 'O', 'Ô': 'O', 'Õ': 'O', 'Ö': 'O',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'Ú': 'U', 'Ù': 'U', 'Û': 'U', 'Ü': 'U',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'Ç': 'C', 'ç': 'c',
	'Ñ': 'N', 'ñ': 'n',
	'Ý': 'Y', 'ý': 'y', 'ÿ': 'y',
	// Windows-1252 punctuation & symbols
	'–': '-', '—': '-',
	'‘': '\'', '’': '\'', '´': '\'',
	'“': '"', '”': '"',
	'º': 'o', 'ª': 'a', '°': ' ', '§': ' ',
	'¹': '1', '²': '2', '³': '3',
	'\u00A0': ' ',
}

// NormalizeFEBRABANASCII converts accented/non-ASCII characters to single-byte ASCII,
// preserving letter case and stripping NFD combining marks cleanly.
func NormalizeFEBRABANASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\uFEFF' {
			continue // Never replace BOM with a space!
		}
		if unicode.Is(unicode.Mn, r) {
			continue // Strip NFD combining diacritics without inserting a space
		}
		if r >= 0x20 && r <= 0x7E {
			b.WriteByte(byte(r))
		} else if repl, ok := accentMap[r]; ok {
			b.WriteByte(repl)
		} else if unicode.IsSpace(r) {
			b.WriteByte(' ')
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// NormalizeFEBRABANASCIIFixedWidth normalizes text to ASCII (stripping accents, NFD combining marks, and BOM)
// while STRICTLY preserving targetWidth characters so fixed-width CNAB columns/lines NEVER shrink or shift.
func NormalizeFEBRABANASCIIFixedWidth(s string, targetWidth int, leftZeroPad bool) string {
	norm := NormalizeFEBRABANASCII(s)
	if targetWidth <= 0 {
		return norm
	}
	if len(norm) == targetWidth {
		return norm
	}
	if len(norm) > targetWidth {
		return norm[:targetWidth]
	}
	pad := targetWidth - len(norm)
	if leftZeroPad {
		return strings.Repeat("0", pad) + norm
	}
	return norm + strings.Repeat(" ", pad)
}
