package cnab

import "strings"

// DetectionResult summarizes auto-detected metadata for a CNAB file.
type DetectionResult struct {
	Layout      LayoutType
	Direction   Direction
	BankCode    string
	BankName    string
	ISPB        string
	CompanyName string
}

// Detect inspects the non-empty lines of a file to identify CNAB layout (240, 400, 150, 750),
// direction (Remessa/Retorno), and bank/PSP.
func Detect(lines []string, opts ParseOptions) DetectionResult {
	res := DetectionResult{
		Layout:    NormalizeLayout(string(opts.ForceLayout)),
		Direction: DirectionUnknown,
		BankCode:  opts.ForceBank,
	}

	var nonEmpty []string
	lengths := make(map[int]int)
	for idx, raw := range lines {
		clean := strings.TrimRight(raw, "\r")
		if idx == 0 {
			clean = strings.TrimPrefix(clean, "\uFEFF")
		}
		if clean == "" {
			continue
		}
		nonEmpty = append(nonEmpty, clean)
		lengths[len([]rune(clean))]++
	}
	if len(nonEmpty) == 0 {
		return res
	}

	// Step 1: Detect Layout if not forced.
	if res.Layout == "" || res.Layout == LayoutUnknown {
		res.Layout = detectLayout(nonEmpty, lengths)
	}
	if res.Layout == LayoutUnknown {
		return res
	}

	// Step 2: Locate an actual Header line (within the first 10 non-empty lines) before extracting header metadata.
	headerLine := findHeaderLine(nonEmpty, res.Layout)
	if headerLine == "" {
		// Still try extracting bank code safely for CNAB 240 from any line (pos 1-3 is always COMPE).
		if res.Layout == LayoutCNAB240 && res.BankCode == "" {
			r0 := []rune(nonEmpty[0])
			if len(r0) >= 3 {
				bc := string(r0[0:3])
				if IsAllDigits(bc) {
					res.BankCode = bc
					res.BankName = BankName(bc)
				}
			}
		}
		return res
	}

	runes := []rune(headerLine)
	slice := func(start, end int) string {
		if start < 1 || start > len(runes) {
			return ""
		}
		if end > len(runes) {
			end = len(runes)
		}
		return string(runes[start-1 : end])
	}

	switch res.Layout {
	case LayoutCNAB240:
		if res.BankCode == "" {
			bc := slice(1, 3)
			if IsAllDigits(bc) {
				res.BankCode = bc
			}
		}
		dir := slice(143, 143)
		switch dir {
		case "1":
			res.Direction = DirectionRemessa
		case "2":
			res.Direction = DirectionRetorno
		}
		res.CompanyName = strings.TrimSpace(slice(73, 102))

	case LayoutCNAB400:
		if res.BankCode == "" {
			bc := slice(77, 79)
			if IsAllDigits(bc) {
				res.BankCode = bc
			}
		}
		op := slice(2, 2)
		lit := strings.ToUpper(strings.TrimSpace(slice(3, 9)))
		if op == "1" || strings.HasPrefix(lit, "REM") || strings.HasPrefix(lit, "TESTE") {
			res.Direction = DirectionRemessa
		} else if op == "2" || strings.HasPrefix(lit, "RET") {
			res.Direction = DirectionRetorno
		}
		res.CompanyName = strings.TrimSpace(slice(47, 76))

	case LayoutCNAB150:
		if res.BankCode == "" {
			bc := slice(43, 45)
			if IsAllDigits(bc) {
				res.BankCode = bc
			}
		}
		op := slice(2, 2)
		switch op {
		case "1":
			res.Direction = DirectionRemessa
		case "2":
			res.Direction = DirectionRetorno
		}
		res.CompanyName = strings.TrimSpace(slice(23, 42))

	case LayoutCNAB750:
		res.ISPB = strings.TrimSpace(slice(27, 34))
		op := slice(2, 2)
		lit := strings.ToUpper(strings.TrimSpace(slice(3, 9)))
		if op == "1" || strings.HasPrefix(lit, "REM") {
			res.Direction = DirectionRemessa
		} else if op == "2" || strings.HasPrefix(lit, "RET") {
			res.Direction = DirectionRetorno
		}
		res.CompanyName = strings.TrimSpace(slice(254, 353))
		if res.ISPB != "" {
			res.BankName = ISPBName(res.ISPB)
		}
	}

	if res.BankCode != "" && res.BankName == "" {
		res.BankName = BankName(res.BankCode)
	}
	return res
}

func findHeaderLine(nonEmpty []string, layout LayoutType) string {
	limit := min(len(nonEmpty), 10)
	for i := 0; i < limit; i++ {
		r := []rune(nonEmpty[i])
		switch layout {
		case LayoutCNAB240:
			if len(r) >= 8 && IsAllDigits(string(r[0:3])) && string(r[3:7]) == "0000" && r[7] == '0' {
				return nonEmpty[i]
			}
		case LayoutCNAB400:
			if len(r) >= 2 && r[0] == '0' && (r[1] == '1' || r[1] == '2') {
				return nonEmpty[i]
			}
		case LayoutCNAB150:
			if len(r) >= 2 && (r[0] == 'A' || r[0] == 'a') && (r[1] == '1' || r[1] == '2') {
				return nonEmpty[i]
			}
		case LayoutCNAB750:
			if len(r) >= 2 && r[0] == '0' && (r[1] == '1' || r[1] == '2') {
				return nonEmpty[i]
			}
		}
	}
	return ""
}

func detectLayout(nonEmpty []string, lengths map[int]int) LayoutType {
	total := len(nonEmpty)
	first := nonEmpty[0]
	sig := detectByHeaderSignature(first)

	// 1. Check exact canonical width majority (>= 50% of lines).
	bestWidth := 0
	bestCount := 0
	for _, candidate := range []int{240, 400, 150, 750} {
		if c := lengths[candidate]; c > bestCount {
			bestCount = c
			bestWidth = candidate
		}
	}
	if bestCount > 0 && bestCount*2 >= total {
		candLayout := widthToLayout(bestWidth)
		// Guard against false positives on plain-text files whose lines happen to be 150/240/400/750 chars:
		// Require either an explicit header signature OR at least one of the first 5 lines matching structural CNAB syntax.
		if sig != LayoutUnknown || anyLooksLikeCNABLine(nonEmpty[:min(total, 5)], candLayout) {
			return candLayout
		}
	}

	// 2. Header signature match (works even when lines have missing/extra chars!).
	if sig != LayoutUnknown {
		return sig
	}

	// 3. Check if any line in the first 5 has a strong CNAB signature (e.g. snippet or broken header).
	for i := 1; i < min(total, 5); i++ {
		if s := detectByHeaderSignature(nonEmpty[i]); s != LayoutUnknown {
			return s
		}
	}

	// 4. Snippets without a header: check if majority of lines look like CNAB 240/400/150/750 details.
	for _, candidate := range []int{240, 400, 150, 750} {
		if c := lengths[candidate]; c > 0 && c*2 >= total {
			cl := widthToLayout(candidate)
			if looksLikeCNABLine(first, cl) {
				return cl
			}
		}
	}

	return LayoutUnknown
}

func widthToLayout(w int) LayoutType {
	switch w {
	case 240:
		return LayoutCNAB240
	case 400:
		return LayoutCNAB400
	case 150:
		return LayoutCNAB150
	case 750:
		return LayoutCNAB750
	default:
		return LayoutUnknown
	}
}

func detectByHeaderSignature(line string) LayoutType {
	runes := []rune(line)
	n := len(runes)
	// CNAB 240 Header: 3 digits bank + "0000" + "0" (works even if truncated down to 8 chars)
	if n >= 8 && IsAllDigits(string(runes[0:3])) && string(runes[3:7]) == "0000" && runes[7] == '0' {
		return LayoutCNAB240
	}
	// CNAB 750 Pix Header: "0" + ("1"|"2") + (REMESSA|RETORNO) + "02" + "PIX" (or width >= 550)
	if n >= 15 && runes[0] == '0' && (runes[1] == '1' || runes[1] == '2') {
		lit := strings.ToUpper(strings.TrimSpace(string(runes[2:min(n, 9)])))
		svcCode := ""
		if n >= 11 {
			svcCode = string(runes[9:11])
		}
		svcLit := ""
		if n >= 15 {
			svcLit = strings.ToUpper(strings.TrimSpace(string(runes[11:min(n, 26)])))
		}
		if (lit == "REMESSA" || lit == "RETORNO") && ((svcCode == "02" && strings.HasPrefix(svcLit, "PIX")) || n >= 550) {
			return LayoutCNAB750
		}
		if lit == "REMESSA" || lit == "RETORNO" || lit == "TESTE" || strings.HasPrefix(svcLit, "COBRAN") {
			return LayoutCNAB400
		}
	}
	// CNAB 150 Header: "A" + ("1"|"2") + length near 150 and COMPE digits at 43..45 (or DEBITO/ARREC)
	if n >= 45 && (runes[0] == 'A' || runes[0] == 'a') && (runes[1] == '1' || runes[1] == '2') {
		if IsAllDigits(string(runes[42:45])) && n >= 120 && n <= 180 {
			return LayoutCNAB150
		}
	}
	return LayoutUnknown
}

func anyLooksLikeCNABLine(lines []string, layout LayoutType) bool {
	for _, l := range lines {
		if looksLikeCNABLine(l, layout) {
			return true
		}
	}
	return false
}

func looksLikeCNABLine(line string, layout LayoutType) bool {
	r := []rune(line)
	switch layout {
	case LayoutCNAB240:
		// Strict structural check per record type (avoids false positives on 240-char timestamp logs like "20261211 INFO...")
		if len(r) != 240 || !IsAllDigits(string(r[0:7])) {
			return false
		}
		lot := string(r[3:7])
		switch r[7] {
		case '0':
			return lot == "0000" && (r[142] == '1' || r[142] == '2' || IsAllSpaces(string(r[8:17])))
		case '1':
			// Header de Lote: op(9) + serv(10-11) + forma/brancos(12-13) + versao_lote(14-16 digits) + brancos(17)
			return lot != "0000" &&
				strings.ContainsRune("RCDETIG", r[8]) &&
				IsAllDigits(string(r[9:11])) &&
				(IsAllDigits(string(r[11:13])) || IsAllSpaces(string(r[11:13]))) &&
				IsAllDigits(string(r[13:16])) &&
				r[16] == ' '
		case '3':
			return lot != "0000" && IsAllDigits(string(r[8:13])) && r[13] >= 'A' && r[13] <= 'Z'
		case '5':
			return lot != "0000" && IsAllDigits(string(r[17:23]))
		case '9':
			return lot == "9999" && IsAllDigits(string(r[17:29]))
		case '2', '4':
			return lot != "0000" && IsAllSpaces(string(r[8:11]))
		}
		return false
	case LayoutCNAB400:
		// Starts with 0/1/2/3/4/5/7/9 and ends with 6-digit sequential number at 395..400
		return len(r) == 400 && strings.ContainsRune("01234579", r[0]) && IsAllDigits(string(r[394:400]))
	case LayoutCNAB150:
		if len(r) != 150 {
			return false
		}
		switch r[0] {
		case 'A':
			return r[1] == '1' || r[1] == '2'
		case 'Z':
			return IsAllDigits(string(r[1:7]))
		case 'E', 'F':
			return IsAllDigits(string(r[44:67]))
		case 'G':
			return IsAllDigits(string(r[21:29]))
		case 'B', 'C', 'D', 'H', 'I', 'J', 'K', 'L', 'T', 'X':
			return r[1] != ' ' && strings.ContainsRune("01259 ", r[149])
		}
		return false
	case LayoutCNAB750:
		return len(r) == 750 && strings.ContainsRune("0123459", r[0]) && IsAllDigits(string(r[744:750]))
	}
	return false
}
