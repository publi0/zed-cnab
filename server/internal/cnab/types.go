package cnab

import "fmt"

// LayoutType represents the CNAB standard detected or configured for a file.
type LayoutType string

const (
	LayoutUnknown LayoutType = "UNKNOWN"
	LayoutCNAB240 LayoutType = "CNAB240"
	LayoutCNAB400 LayoutType = "CNAB400"
	LayoutCNAB150 LayoutType = "CNAB150"
	LayoutCNAB750 LayoutType = "CNAB750"
)

// ExpectedWidth returns the canonical line length in characters/bytes for a layout.
func (l LayoutType) ExpectedWidth() int {
	switch l {
	case LayoutCNAB240:
		return 240
	case LayoutCNAB400:
		return 400
	case LayoutCNAB150:
		return 150
	case LayoutCNAB750:
		return 750
	default:
		return 0
	}
}

// Label returns a human-friendly display name for the layout.
func (l LayoutType) Label() string {
	switch l {
	case LayoutCNAB240:
		return "CNAB 240"
	case LayoutCNAB400:
		return "CNAB 400"
	case LayoutCNAB150:
		return "CNAB 150"
	case LayoutCNAB750:
		return "CNAB 750 (Pix)"
	default:
		return "CNAB Desconhecido"
	}
}

// NormalizeLayout normalizes user-supplied layout overrides ("240", "cnab240", etc.).
func NormalizeLayout(s string) LayoutType {
	switch s {
	case "240", "CNAB240", "CNAB 240":
		return LayoutCNAB240
	case "400", "CNAB400", "CNAB 400":
		return LayoutCNAB400
	case "150", "CNAB150", "CNAB 150":
		return LayoutCNAB150
	case "750", "CNAB750", "CNAB 750":
		return LayoutCNAB750
	default:
		return LayoutUnknown
	}
}

// Direction indicates whether a CNAB file is Remessa (company -> bank) or Retorno (bank -> company).
type Direction string

const (
	DirectionUnknown Direction = "DESCONHECIDO"
	DirectionRemessa Direction = "REMESSA"
	DirectionRetorno Direction = "RETORNO"
)

// FieldType defines the data type and validation rules for a CNAB column.
type FieldType string

const (
	FieldNumeric      FieldType = "numeric"       // Quantities/counts (formatted with thousands separators)
	FieldIDNumeric    FieldType = "id_numeric"    // Fixed numeric identifiers (Agency, Account, Nosso Número, Lot, Version — NO thousands sep!)
	FieldCEP          FieldType = "cep"           // 8-digit Brazilian CEP (formatted as 01310-100)
	FieldAlpha        FieldType = "alpha"         // Free alphanumeric text
	FieldDecimal      FieldType = "decimal"       // Monetary BRL (Decimals=2) or decimal quantity (Decimals=5)
	FieldPercent      FieldType = "percent"       // Percentage value (formatted as 2,00%)
	FieldDateDDMMYYYY FieldType = "date_ddmmyyyy" // DDMMAAAA
	FieldDateYYYYMMDD FieldType = "date_yyyymmdd" // AAAAMMDD
	FieldDateDDMMYY   FieldType = "date_ddmmyy"   // DDMMAA
	FieldTimeHHMMSS   FieldType = "time_hhmmss"   // HHMMSS
	FieldCPFCNPJ      FieldType = "cpf_cnpj"      // CPF/CNPJ with Mod-11 validation
	FieldBankCode     FieldType = "bank_code"     // 3-digit COMPE bank code
	FieldISPB         FieldType = "ispb"          // 8-digit BACEN ISPB (including 00000000 for BB!)
	FieldBarcode      FieldType = "barcode"       // 44-digit Boleto / Concessionária barcode with DAC
	FieldPixKey       FieldType = "pix_key"       // Pix addressing key (CPF/CNPJ/email/phone/EVP)
	FieldTxID         FieldType = "txid"          // Pix TxId (static 1..25 or dynamic 26..35)
	FieldE2EID        FieldType = "e2eid"         // BACEN EndToEndId (32 chars starting with E or D)
	FieldMultiCode    FieldType = "multi_code"    // Packed 2-char occurrence/rejection codes (C047 / G059 / CNAB 400)
	FieldFiller       FieldType = "filler"        // Reserved spaces/zeros
	FieldEnum         FieldType = "enum"          // Single coded domain field
)

// SemanticCategory maps CNAB fields to LSP semantic token types.
type SemanticCategory int

const (
	SemKeyword SemanticCategory = iota
	SemNamespace
	SemNumber
	SemString
	SemType
	SemVariable
	SemEnum
	SemComment
	SemOperator
	SemProperty // Alternate number/value contrast category
)

// Severity mirrors LSP diagnostic severity (1=Error, 2=Warning, 3=Info, 4=Hint).
type Severity int

const (
	SeverityError   Severity = 1
	SeverityWarning Severity = 2
	SeverityInfo    Severity = 3
	SeverityHint    Severity = 4
)

// FieldSpec describes a single positional column inside a CNAB record.
// Start and End are 1-based inclusive FEBRABAN positions.
type FieldSpec struct {
	Key            string
	Name           string
	ShortLabel     string
	Start          int // 1-based inclusive
	End            int // 1-based inclusive
	Type           FieldType
	Decimals       int
	Required       bool
	Important      bool
	Picture        string
	FebrabanCode   string
	Description    string
	DomainName     string            // References a shared domain map in banks.go
	Domain         map[string]string // Optional inline enum values
	ExpectedValue  string            // Optional fixed constant value
	DocTypeField   string            // Sibling field key holding CPF/CNPJ type indicator
	ModeField      string            // Sibling field key deciding currency vs percentage (e.g. codigo_multa/juros/desconto)
	AllowSentinels bool              // Allows FEBRABAN due-date sentinels (11111111 À Vista, 99999999 Contra Apresentação)
	Semantic       SemanticCategory
}

// Length returns the exact character width of the column.
func (f FieldSpec) Length() int {
	return f.End - f.Start + 1
}

// PosRange returns the canonical 1-based FEBRABAN position string (e.g. "086–100" or "008").
func (f FieldSpec) PosRange() string {
	if f.Start == f.End {
		return fmt.Sprintf("%03d", f.Start)
	}
	return fmt.Sprintf("%03d–%03d", f.Start, f.End)
}

// LookupDomain looks up a code description in the field's inline or shared domain table.
func (f FieldSpec) LookupDomain(code string) (string, bool) {
	if f.Domain != nil {
		if v, ok := f.Domain[code]; ok {
			return v, true
		}
	}
	if f.DomainName != "" {
		if tbl, ok := SharedDomains[f.DomainName]; ok {
			if v, ok := tbl[code]; ok {
				return v, true
			}
		}
	}
	return "", false
}

// AllDomainEntries returns all known code->description pairs for this field (used for completion).
func (f FieldSpec) AllDomainEntries() map[string]string {
	if f.Domain != nil {
		return f.Domain
	}
	if f.DomainName != "" {
		if tbl, ok := SharedDomains[f.DomainName]; ok {
			return tbl
		}
	}
	return nil
}

// RecordSpec defines the complete column layout of a specific CNAB record type.
type RecordSpec struct {
	ID          string
	Name        string
	Badge       string // Compact fixed-width badge for inlay hints (e.g. "0 HDR-ARQ ")
	Description string
	Layout      LayoutType
	RecordType  string // e.g. "0", "1", "3", "5", "9", "A", "E", "Z"
	Segment     string // e.g. "P", "Q", "A", "J", "J52", ""
	Width       int
	Fields      []FieldSpec
}

// FixKind identifies automated Quick Fixes that the LSP server can apply.
type FixKind string

const (
	FixNone              FixKind = ""
	FixRemoveBOM         FixKind = "remove_bom"
	FixPadLine           FixKind = "pad_line"
	FixTrimLine          FixKind = "trim_line"
	FixZeroPadNumeric    FixKind = "zero_pad_numeric"
	FixNormalizeASCII    FixKind = "normalize_ascii"
	FixReplaceFieldValue FixKind = "replace_field_value"
)

// Diagnostic represents a validation error, warning, or hint attached to a specific file location.
type Diagnostic struct {
	Line        int // 0-based line index
	StartCol    int // 0-based rune/char column in actual document line (inclusive)
	EndCol      int // 0-based rune/char column in actual document line (exclusive)
	Severity    Severity
	Code        string
	Message     string
	FieldKey    string
	FieldName   string
	FixKind     FixKind
	FixTitle    string
	FixValue    string // Replacement text when applicable
	ExpectedLen int    // Used for pad/trim line fixes
}

// ParsedField holds the extracted raw text, decoded human value, and validation state for one column.
type ParsedField struct {
	Spec        *FieldSpec
	Raw         string
	Formatted   string
	DomainDesc  string
	ExtraHover  string // Optional extra markdown section (e.g., Barcode Linha Digitável or MultiCode table)
	StartCol    int    // 0-based rune offset in actual document line (accounts for BOM offset if present)
	EndCol      int    // 0-based rune offset in actual document line (exclusive)
	Truncated   bool
	Diagnostics []Diagnostic
}

// HasErrors returns true if this field has any error-level diagnostics.
func (pf ParsedField) HasErrors() bool {
	for _, d := range pf.Diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasWarnings returns true if this field has any warning-level diagnostics.
func (pf ParsedField) HasWarnings() bool {
	for _, d := range pf.Diagnostics {
		if d.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

// ParsedLine holds the parsed structure for a single line in the CNAB file.
type ParsedLine struct {
	LineNumber    int // 0-based
	Raw           string
	RuneLen       int
	ByteLen       int
	HasCR         bool
	HasBOM        bool // True on line 0 when file starts with UTF-8 BOM
	BOMOffset     int  // 1 on line 0 when HasBOM is true, 0 otherwise
	Spec          *RecordSpec
	Fields        []ParsedField
	RecordType    string
	Segment       string
	LotNumber     string // CNAB 240 lot (0000..9999)
	Service       string // CNAB 240 service code (01, 20, etc.)
	Forma         string // CNAB 240 forma de lançamento (01, 41, 45, 47, etc.)
	Summary       string // Concise human summary for end-of-line inlay hint / outline
	ErrorCount    int
	WarnCount     int
	HasFieldDiags bool
}

// Field returns the ParsedField matching key, or nil. Uses a fast linear scan (specs have ~15–45 fields, zero map alloc!).
func (pl *ParsedLine) Field(key string) *ParsedField {
	if pl == nil {
		return nil
	}
	for i := range pl.Fields {
		if pl.Fields[i].Spec.Key == key {
			return &pl.Fields[i]
		}
	}
	return nil
}

// FieldAtCol returns the ParsedField covering a 0-based rune column (and its index), or nil if outside.
func (pl *ParsedLine) FieldAtCol(col int) (*ParsedField, int) {
	if pl == nil || len(pl.Fields) == 0 {
		return nil, -1
	}
	lo, hi := 0, len(pl.Fields)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		f := &pl.Fields[mid]
		if col < f.StartCol {
			hi = mid - 1
		} else if col >= f.EndCol {
			lo = mid + 1
		} else {
			return f, mid
		}
	}
	return nil, -1
}

// LastNonEmptyField returns the last ParsedField that actually has characters in the line (handles truncated lines).
func (pl *ParsedLine) LastNonEmptyField() (*ParsedField, int) {
	if pl == nil {
		return nil, -1
	}
	for i := len(pl.Fields) - 1; i >= 0; i-- {
		if pl.Fields[i].EndCol > pl.Fields[i].StartCol {
			return &pl.Fields[i], i
		}
	}
	return nil, -1
}

// LotSummary tracks structure and financial totals of a CNAB 240 lot.
type LotSummary struct {
	LotNumber         string
	ServiceCode       string
	ServiceName       string
	FormaCode         string
	StartLine         int
	EndLine           int
	RecordCount       int
	DetailCount       int
	TitleCount        int
	TotalCents        int64
	CentsByCarteira   [5]int64 // 1=Simples, 2=Vinculada, 3=Caucionada, 4=Descontada
	CountByCarteira   [5]int
	TotalDebitsCents  int64
	TotalCreditsCents int64
	HasTrailer        bool
	TrailerLine       int
	DeclaredCount     int
	DeclaredCents     int64
}

// ParsedFile is the complete parsed and validated representation of a CNAB document.
type ParsedFile struct {
	Layout         LayoutType
	Direction      Direction
	BankCode       string
	BankName       string
	ISPB           string
	CompanyName    string
	ServiceName    string
	HasBOM         bool
	HasInvalidUTF8 bool
	TotalLines     int
	NonEmptyLines  int
	DetailCount    int
	TotalCents     int64
	CobranCents    int64
	PagamCents     int64
	Lines          []ParsedLine
	Lots           []LotSummary
	Diagnostics    []Diagnostic
	LineEnding     string // "CRLF", "LF", "MIXED", ""
	Opts           ParseOptions
}

// CountDiagnostics returns the number of error and warning diagnostics in the file.
func (pf *ParsedFile) CountDiagnostics() (errors int, warnings int) {
	for _, d := range pf.Diagnostics {
		switch d.Severity {
		case SeverityError:
			errors++
		case SeverityWarning:
			warnings++
		}
	}
	return errors, warnings
}

// ParseOptions allows overriding auto-detection (from Zed LSP settings or CLI flags).
type ParseOptions struct {
	ForceLayout LayoutType
	ForceBank   string
	StrictASCII bool // Warn on accented or non-ASCII characters (default true)
}
