package cnab

import "strings"

// Helper constructors to keep field specs concise, self-documenting, and invariant-checked.
func fNum(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldNumeric, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemNumber,
	}
}

func fIDNum(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldIDNumeric, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemNamespace,
	}
}

func fCEP(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldCEP, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemVariable,
	}
}

func fAlpha(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldAlpha, Required: req, Important: imp,
		Picture: picAlpha(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemString,
	}
}

func fDec(key, name, short string, start, end, dec int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldDecimal, Decimals: dec, Required: req, Important: imp,
		Picture: picDec(end-start+1, dec), FebrabanCode: code, Description: desc,
		Semantic: SemNumber,
	}
}

func fPct(key, name, short string, start, end, dec int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldPercent, Decimals: dec, Required: req, Important: imp,
		Picture: picDec(end-start+1, dec), FebrabanCode: code, Description: desc,
		Semantic: SemNumber,
	}
}

func fDate(key, name, short string, start, end int, ft FieldType, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: ft, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemType,
	}
}

func fDueDate(key, name, short string, start, end int, ft FieldType, req, imp bool, code, desc string) FieldSpec {
	f := fDate(key, name, short, start, end, ft, req, imp, code, desc)
	f.AllowSentinels = true
	return f
}

func fTime(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldTimeHHMMSS, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemType,
	}
}

func fEnum(key, name, short string, start, end int, domain string, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldEnum, DomainName: domain, Required: req, Important: imp,
		Picture: picAlpha(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemEnum,
	}
}

func fEnumNum(key, name, short string, start, end int, domain string, req, imp bool, code, desc string) FieldSpec {
	f := fEnum(key, name, short, start, end, domain, req, imp, code, desc)
	f.Picture = picNum(end - start + 1)
	return f
}

func fMultiCode(key, name, short string, start, end int, domain string, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldMultiCode, DomainName: domain, Important: imp,
		Picture: picAlpha(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemEnum,
	}
}

func fFiller(key, name string, start, end int, code string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, Start: start, End: end,
		Type: FieldFiller, Picture: picAlpha(end - start + 1), FebrabanCode: code,
		Description: "Campo reservado / uso exclusivo (normalmente preenchido com brancos).",
		Semantic:    SemComment,
	}
}

func fBank(key, name, short string, start, end int, req, imp bool, code string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldBankCode, DomainName: "banco", Required: req, Important: imp,
		Picture: "9(03)", FebrabanCode: code,
		Description: "Código do banco na Câmara de Compensação (COMPE).",
		Semantic:    SemNamespace,
	}
}

func fISPB(key, name, short string, start, end int, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldISPB, DomainName: "ispb", Required: req, Important: imp,
		Picture: "9(08)", FebrabanCode: code, Description: desc,
		Semantic: SemNamespace,
	}
}

func fDoc(key, name, short string, start, end int, docTypeField string, req, imp bool, code, desc string) FieldSpec {
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: FieldCPFCNPJ, DocTypeField: docTypeField, Required: req, Important: imp,
		Picture: picNum(end - start + 1), FebrabanCode: code, Description: desc,
		Semantic: SemVariable,
	}
}

func fConst(key, name, short string, start, end int, expected string, ft FieldType, sem SemanticCategory, code, desc string) FieldSpec {
	pic := picAlpha(end - start + 1)
	if ft == FieldNumeric || ft == FieldIDNumeric {
		pic = picNum(end - start + 1)
	}
	return FieldSpec{
		Key: key, Name: name, ShortLabel: short, Start: start, End: end,
		Type: ft, ExpectedValue: expected, Required: true,
		Picture: pic, FebrabanCode: code, Description: desc,
		Semantic: sem,
	}
}

func withSem(f FieldSpec, s SemanticCategory) FieldSpec {
	f.Semantic = s
	return f
}

func withDomain(f FieldSpec, dom map[string]string) FieldSpec {
	f.Domain = dom
	return f
}

func withMode(f FieldSpec, modeKey string) FieldSpec {
	f.ModeField = modeKey
	return f
}

func picNum(n int) string   { return "9(" + itoa2(n) + ")" }
func picAlpha(n int) string { return "X(" + itoa2(n) + ")" }
func picDec(n, dec int) string {
	return "9(" + itoa2(n-dec) + ")V9(" + itoa2(dec) + ")"
}

func itoa2(n int) string {
	if n < 0 {
		return "00"
	}
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// Common 14-byte prefix for CNAB 240 detail records (Type 3).
func cnab240DetailPrefix(segment string) []FieldSpec {
	return []FieldSpec{
		fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
		fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, false, "G002", "Número sequencial do lote dentro do arquivo."),
		fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "3", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 3 = Detalhe."),
		fNum("num_sequencial_lote", "Nº Sequencial do Registro no Lote", "Seq", 9, 13, true, false, "G038", "Número sequencial do registro dentro do lote (inicia em 00001)."),
		fConst("codigo_segmento", "Código do Segmento do Registro Detalhe", "Seg", 14, 14, segment, FieldAlpha, SemKeyword, "G039", "Letra identificadora do segmento do registro detalhe."),
	}
}

var (
	cnab240HeaderArquivo = &RecordSpec{
		ID: "cnab240_header_arquivo", Name: "Header de Arquivo", Badge: "0 HDR-ARQ ",
		Description: "Cabeçalho principal do arquivo CNAB 240 (Registro 0).",
		Layout:      LayoutCNAB240, RecordType: "0", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fConst("lote_servico", "Lote de Serviço", "Lote", 4, 7, "0000", FieldIDNumeric, SemNamespace, "G002", "No Header de Arquivo deve ser sempre 0000."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "0", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 0 = Header de Arquivo."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 9, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa (CPF/CNPJ)", "CPF/CNPJ", 19, 32, "tipo_inscricao", true, true, "G006", "CNPJ ou CPF da empresa titular do convênio."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Código de convênio/cedente fornecido pelo banco."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Número da agência mantenedora da conta."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DV Ag", 58, 58, false, false, "G009", "Dígito verificador da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Número da conta corrente."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DV Cta", 71, 71, false, false, "G011", "Dígito verificador da conta corrente."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "Dígito Verificador da Agência/Conta", "DV Ag/Cta", 72, 72, false, false, "G012", "Dígito verificador conjunto da agência/conta."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, true, true, "G013", "Razão social ou nome da empresa."),
			fAlpha("nome_banco", "Nome do Banco", "Nome Banco", 103, 132, false, false, "G014", "Nome por extenso do banco."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 133, 142, "G004"),
			fEnumNum("codigo_remessa_retorno", "Código Remessa / Retorno", "Tipo", 143, 143, "remessa_retorno", true, true, "G015", "1 = Remessa (Cliente -> Banco), 2 = Retorno (Banco -> Cliente)."),
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 144, 151, FieldDateDDMMYYYY, true, true, "G016", "Data de geração do arquivo no formato DDMMAAAA."),
			fTime("hora_geracao", "Hora de Geração do Arquivo", "Hora", 152, 157, false, false, "G017", "Hora de geração do arquivo no formato HHMMSS."),
			fIDNum("nsa", "Número Sequencial do Arquivo (NSA)", "NSA", 158, 163, true, true, "G018", "Número sequencial adotado para controle de arquivos."),
			fIDNum("versao_layout", "Nº da Versão do Layout do Arquivo", "Versão", 164, 166, true, false, "G019", "Número da versão do layout FEBRABAN (ex: 081, 089, 103)."),
			fIDNum("densidade", "Densidade de Gravação do Arquivo", "Dens", 167, 171, false, false, "G020", "Densidade de gravação (BPI)."),
			fFiller("reservado_banco", "Para Uso Reservado do Banco", 172, 191, "G021"),
			fFiller("reservado_empresa", "Para Uso Reservado da Empresa", 192, 211, "G022"),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 212, 240, "G004"),
		},
	}

	cnab240HeaderLoteCobranca = &RecordSpec{
		ID: "cnab240_header_lote_cobranca", Name: "Header de Lote — Cobrança", Badge: "1 LOTE COB",
		Description: "Cabeçalho de lote de Cobrança CNAB 240 (Registro 1, Serviço 01/03/29).",
		Layout:      LayoutCNAB240, RecordType: "1", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número sequencial do lote (0001..9998)."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "1", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 1 = Header de Lote."),
			fEnum("tipo_operacao", "Tipo de Operação", "Oper", 9, 9, "tipo_operacao_240", true, true, "G028", "R = Remessa, T = Retorno, I = Informações."),
			fEnumNum("tipo_servico", "Tipo de Serviço", "Serviço", 10, 11, "tipo_servico_240", true, true, "G025", "Código do tipo de serviço do lote (01 = Cobrança)."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 12, 13, "G004"),
			fIDNum("versao_layout_lote", "Nº da Versão do Layout do Lote", "Versão", 14, 16, true, false, "G030", "Número da versão do layout do lote (ex: 040, 042, 060)."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 33, "tipo_inscricao", true, false, "G006", "CNPJ ou CPF da empresa beneficiária (15 posições FEBRABAN)."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 34, 53, false, false, "G007", "Código do convênio no banco."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 54, 58, false, false, "G008", "Agência mantenedora da conta."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DV Ag", 59, 59, false, false, "G009", "Dígito verificador da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 60, 71, false, false, "G010", "Número da conta corrente."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DV Cta", 72, 72, false, false, "G011", "Dígito verificador da conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "Dígito Verificador da Agência/Conta", "DV Ag/Cta", 73, 73, false, false, "G012", "Dígito verificador da agência/conta."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 74, 103, true, true, "G013", "Nome da empresa beneficiária."),
			fAlpha("mensagem_1", "Mensagem 1", "Msg1", 104, 143, false, false, "C073", "Primeira mensagem de instrução do lote."),
			fAlpha("mensagem_2", "Mensagem 2", "Msg2", 144, 183, false, false, "C073", "Segunda mensagem de instrução do lote."),
			fIDNum("num_remessa_retorno", "Número Remessa/Retorno", "Nº Rem", 184, 191, false, false, "G079", "Número sequencial de remessa/retorno."),
			fDate("data_gravacao", "Data de Gravação Remessa/Retorno", "Data", 192, 199, FieldDateDDMMYYYY, false, true, "G068", "Data de gravação no formato DDMMAAAA."),
			fDate("data_credito", "Data do Crédito", "Dt Créd", 200, 207, FieldDateDDMMYYYY, false, false, "C003", "Data de crédito (utilizada no retorno)."),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 208, 240, "G004"),
		},
	}

	// Itaú 341 CNAB 240 Cobrança Header de Lote variant (14-digit CPF/CNPJ at 19-32 instead of 15-digit 19-33).
	cnab240HeaderLoteCobrancaItau = &RecordSpec{
		ID: "cnab240_header_lote_cobranca_341", Name: "Header de Lote — Cobrança (Dialeto 14 dígitos Itaú)", Badge: "1 LOTE COB",
		Description: "Cabeçalho de lote de Cobrança CNAB 240 no dialeto Itaú (CPF/CNPJ 14 posições em 19–32).",
		Layout:      LayoutCNAB240, RecordType: "1", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número sequencial do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "1", FieldIDNumeric, SemKeyword, "G003", "1 = Header de Lote."),
			fEnum("tipo_operacao", "Tipo de Operação", "Oper", 9, 9, "tipo_operacao_240", true, true, "G028", "R = Remessa, T = Retorno."),
			fEnumNum("tipo_servico", "Tipo de Serviço", "Serviço", 10, 11, "tipo_servico_240", true, true, "G025", "01 = Cobrança."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 12, 13, "G004"),
			fIDNum("versao_layout_lote", "Nº da Versão do Layout do Lote", "Versão", 14, 16, true, false, "G030", "Versão do layout do lote."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", true, false, "G006", "CNPJ ou CPF da empresa (14 posições no dialeto Itaú)."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Código do convênio no banco."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência mantenedora."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DV Ag", 58, 58, false, false, "G009", "DV agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Conta corrente."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DV Cta", 71, 71, false, false, "G011", "DV conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "Dígito Verificador da Agência/Conta", "DV Ag/Cta", 72, 72, false, false, "G012", "DV conjunto."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, true, true, "G013", "Nome da empresa."),
			fAlpha("mensagem_1", "Mensagem 1", "Msg1", 103, 142, false, false, "C073", "Mensagem 1."),
			fAlpha("mensagem_2", "Mensagem 2", "Msg2", 143, 182, false, false, "C073", "Mensagem 2."),
			fIDNum("num_remessa_retorno", "Número Remessa/Retorno", "Nº Rem", 183, 190, false, false, "G079", "Número remessa/retorno."),
			fDate("data_gravacao", "Data de Gravação", "Data", 191, 198, FieldDateDDMMYYYY, false, true, "G068", "DDMMAAAA."),
			fDate("data_credito", "Data do Crédito", "Dt Créd", 199, 206, FieldDateDDMMYYYY, false, false, "C003", "DDMMAAAA."),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 207, 240, "G004"),
		},
	}

	cnab240HeaderLotePagamentos = &RecordSpec{
		ID: "cnab240_header_lote_pagamentos", Name: "Header de Lote — Pagamentos", Badge: "1 LOTE PAG",
		Description: "Cabeçalho de lote de Pagamentos / Transferências / Tributos CNAB 240 (Registro 1).",
		Layout:      LayoutCNAB240, RecordType: "1", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número sequencial do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "1", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 1 = Header de Lote."),
			fEnum("tipo_operacao", "Tipo de Operação", "Oper", 9, 9, "tipo_operacao_240", true, true, "G028", "C = Crédito, D = Débito, R = Remessa, T = Retorno."),
			fEnumNum("tipo_servico", "Tipo de Serviço", "Serviço", 10, 11, "tipo_servico_240", true, true, "G025", "Tipo de pagamento (20 = Fornecedor, 22 = Tributos, 30 = Salários, 98 = Diversos)."),
			fEnumNum("forma_lancamento", "Forma de Lançamento", "Forma", 12, 13, "forma_lancamento_240", true, true, "G029", "Meio de pagamento (01 = CC, 03 = DOC/TED, 11 = Concessionárias, 30/31 = Boletos, 41/43 = TED, 45/47 = Pix)."),
			fIDNum("versao_layout_lote", "Nº da Versão do Layout do Lote", "Versão", 14, 16, true, false, "G030", "Número da versão do layout do lote (ex: 040, 045)."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", true, false, "G006", "CNPJ ou CPF da empresa pagadora."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Código do convênio no banco."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência da conta debitada."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DV Ag", 58, 58, false, false, "G009", "DV da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Número da conta corrente."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DV Cta", 71, 71, false, false, "G011", "DV da conta corrente."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "Dígito Verificador da Agência/Conta", "DV Ag/Cta", 72, 72, false, false, "G012", "DV agência/conta."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, true, true, "G013", "Razão social da empresa pagadora."),
			fAlpha("mensagem", "Mensagem / Informação 1", "Msg", 103, 142, false, false, "G031", "Mensagem livre do lote."),
			fAlpha("logradouro", "Logradouro da Empresa", "Lograd", 143, 172, false, false, "G032", "Endereço da empresa."),
			fIDNum("numero_endereco", "Número do Local", "Nº", 173, 177, false, false, "G032", "Número do endereço."),
			fAlpha("complemento", "Complemento", "Compl", 178, 192, false, false, "G032", "Complemento do endereço."),
			fAlpha("cidade", "Cidade", "Cidade", 193, 212, false, false, "G033", "Cidade da empresa."),
			fCEP("cep", "CEP da Empresa", "CEP", 213, 220, false, false, "G034", "CEP completo da empresa (8 dígitos)."),
			fAlpha("uf", "Estado (UF)", "UF", 221, 222, false, false, "G036", "Sigla da Unidade Federativa."),
			fAlpha("indicativo_forma_pagamento", "Indicativo da Forma de Pagamento", "IndPag", 223, 224, false, false, "P014", "Indicativo da forma de pagamento do serviço."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 225, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", false, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		},
	}

	cnab240HeaderLoteGenerico = &RecordSpec{
		ID: "cnab240_header_lote_generico", Name: "Header de Lote — Genérico FEBRABAN", Badge: "1 LOTE GEN",
		Description: "Cabeçalho de lote genérico CNAB 240 para serviços específicos (Débitos, Custódia de Cheques, Consignação, etc.).",
		Layout:      LayoutCNAB240, RecordType: "1", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número sequencial do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "1", FieldIDNumeric, SemKeyword, "G003", "1 = Header de Lote."),
			fEnum("tipo_operacao", "Tipo de Operação", "Oper", 9, 9, "tipo_operacao_240", true, true, "G028", "Operação do lote."),
			fEnumNum("tipo_servico", "Tipo de Serviço", "Serviço", 10, 11, "tipo_servico_240", true, true, "G025", "Tipo de serviço FEBRABAN."),
			fAlpha("forma_ou_febraban", "Forma de Lançamento / Uso FEBRABAN", "Forma", 12, 13, false, false, "G029", "Forma de lançamento ou brancos conforme o serviço."),
			fIDNum("versao_layout_lote", "Versão do Layout do Lote", "Versão", 14, 16, true, false, "G030", "Versão do layout do lote."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", true, false, "G006", "CNPJ ou CPF da empresa."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Convênio."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV", 58, 58, false, false, "G009", "DV agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Conta corrente."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV", 71, 71, false, false, "G011", "DV conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV", 72, 72, false, false, "G012", "DV conjunto."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, true, true, "G013", "Nome da empresa."),
			fAlpha("dados_especificos_lote", "Informações Específicas do Serviço / Uso FEBRABAN", "Dados", 103, 230, false, false, "G031", "Dados complementares específicos do serviço."),
			fMultiCode("ocorrencias", "Códigos de Ocorrência / Uso FEBRABAN", "Ocorr", 231, 240, "g059_ocorrencias", false, "G059", "Códigos de ocorrência."),
		},
	}

	cnab240HeaderLoteExtrato = &RecordSpec{
		ID: "cnab240_header_lote_extrato", Name: "Header de Lote — Extrato / Conciliação", Badge: "1 LOTE EXT",
		Description: "Cabeçalho de lote de Extrato de Conta Corrente / Conciliação Bancária (Registro 1, Serviço 04/07).",
		Layout:      LayoutCNAB240, RecordType: "1", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "1", FieldIDNumeric, SemKeyword, "G003", "1 = Header de Lote."),
			fEnum("tipo_operacao", "Tipo de Operação", "Oper", 9, 9, "tipo_operacao_240", true, true, "G028", "E = Extrato para Conciliação, G = Gestão de Caixa."),
			fEnumNum("tipo_servico", "Tipo de Serviço", "Serviço", 10, 11, "tipo_servico_240", true, true, "G025", "04 = Conciliação Bancária."),
			fEnumNum("forma_lancamento", "Forma de Lançamento", "Forma", 12, 13, "forma_lancamento_240", false, false, "G029", "40 = Extrato Conta Corrente."),
			fIDNum("versao_layout_lote", "Versão do Layout do Lote", "Versão", 14, 16, true, false, "G030", "Versão do layout de extrato."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", true, false, "G006", "CNPJ ou CPF do titular."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Código do convênio."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV Ag", 58, 58, false, false, "G009", "DV da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Conta corrente."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV Cta", 71, 71, false, false, "G011", "DV da conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV Ag/Cta", 72, 72, false, false, "G012", "DV conjunto."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, true, true, "G013", "Titular da conta."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 103, 142, "G004"),
			fDate("data_saldo_inicial", "Data do Saldo Inicial", "Dt Saldo", 143, 150, FieldDateDDMMYYYY, false, true, "E001", "Data do saldo inicial."),
			fDec("valor_saldo_inicial", "Valor do Saldo Inicial", "Saldo Ini", 151, 168, 2, false, true, "E002", "Valor do saldo inicial da conta."),
			withDomain(fEnum("situacao_saldo_inicial", "Situação do Saldo Inicial", "Sit", 169, 169, "", false, false, "E003", "D = Devedor, C = Credor."), map[string]string{"C": "Credor", "D": "Devedor"}),
			withDomain(fEnum("status_saldo_inicial", "Posição do Saldo Inicial", "Pos", 170, 170, "", false, false, "E004", "P = Parcial, F = Final, I = Intra-dia."), map[string]string{"P": "Parcial", "F": "Final", "I": "Intra-dia"}),
			fAlpha("tipo_moeda", "Tipo de Moeda", "Moeda", 171, 173, false, false, "G040", "BRL = Real."),
			fIDNum("sequencia_extrato", "Sequência do Extrato", "SeqExt", 174, 178, false, false, "E005", "Número sequencial do extrato."),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 179, 240, "G004"),
		},
	}

	cnab240SegP = &RecordSpec{
		ID: "cnab240_seg_p", Name: "Detalhe — Segmento P (Cobrança: Dados do Título)", Badge: "3 SEG-P   ",
		Description: "Registro detalhe obrigatório de remessa de Cobrança contendo identificação, vencimento, valor, juros, desconto e protesto.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "P", Width: 240,
		Fields: append(cnab240DetailPrefix("P"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, true, "C004", "Instrução da remessa (01 = Entrada de Títulos, 02 = Pedido de Baixa, etc.)."),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 18, 22, false, false, "G008", "Agência mantenedora da conta."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DV Ag", 23, 23, false, false, "G009", "Dígito verificador da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 24, 35, false, false, "G010", "Número da conta corrente / código do cedente."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DV Cta", 36, 36, false, false, "G011", "Dígito verificador da conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "Dígito Verificador da Agência/Conta", "DV Ag/Cta", 37, 37, false, false, "G012", "Dígito verificador agência/conta."), SemOperator),
			withSem(fAlpha("nosso_numero", "Identificação do Título no Banco (Nosso Número)", "NossoNº", 38, 57, true, true, "G069", "Identificação única do título no banco (20 posições)."), SemVariable),
			fEnumNum("codigo_carteira", "Código da Carteira", "Cart", 58, 58, "codigo_carteira_240", false, false, "C006", "1 = Simples, 2 = Vinculada, 3 = Caucionada, 4 = Descontada, 7 = Simples BB/Santander."),
			withDomain(fEnumNum("forma_cadastramento", "Forma de Cadastramento do Título", "Cad", 59, 59, "", false, false, "C007", "1 = Com Cadastramento (Registrada), 2 = Sem Cadastramento."), map[string]string{"1": "Com Cadastramento (Registrada)", "2": "Sem Cadastramento (Sem Registro)"}),
			withDomain(fEnumNum("tipo_documento", "Tipo de Documento", "TpDoc", 60, 60, "", false, false, "C008", "1 = Tradicional, 2 = Escritural."), map[string]string{"1": "Tradicional", "2": "Escritural"}),
			withDomain(fEnumNum("identificacao_emissao", "Identificação da Emissão do Boleto", "Emiss", 61, 61, "", false, false, "C009", "Quem emite o boleto (1 = Banco, 2 = Cliente)."), map[string]string{"1": "Banco Emite", "2": "Cliente Emite", "3": "Banco Pré-emite e Cliente Complementa", "4": "Banco Reemite", "5": "Banco Não Reemite"}),
			withDomain(fEnumNum("identificacao_distribuicao", "Identificação da Distribuição", "Dist", 62, 62, "", false, false, "C010", "Quem distribui o boleto (1 = Banco, 2 = Cliente)."), map[string]string{"1": "Banco Distribui", "2": "Cliente Distribui", "3": "Banco Envia E-mail", "4": "Banco Envia SMS"}),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança (Seu Número)", "Doc", 63, 77, false, true, "C011", "Número do documento de cobrança atribuído pela empresa."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 78, 85, FieldDateDDMMYYYY, false, true, "C012", "Data de vencimento (DDMMAAAA; 11111111 = À Vista; 99999999 = Contra Apresentação)."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 86, 100, 2, true, true, "G070", "Valor nominal do título com 2 casas decimais."),
			fIDNum("agencia_cobradora", "Agência Encarregada da Cobrança", "AgCob", 101, 105, false, false, "C014", "Agência cobradora (00000 para escolha automática)."),
			withSem(fAlpha("agencia_cobradora_dv", "DV da Agência Cobradora", "DV", 106, 106, false, false, "G009", "Dígito verificador da agência cobradora."), SemOperator),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 107, 108, "especie_titulo_240", true, false, "C015", "Código da espécie do título (02 = DM, 04 = DS, etc.)."),
			fEnum("aceite", "Identificação de Título Aceito / Não Aceito", "Ac", 109, 109, "aceite", false, false, "C016", "A = Aceite, N = Não Aceite."),
			fDate("data_emissao", "Data da Emissão do Título", "Emissão", 110, 117, FieldDateDDMMYYYY, false, false, "G071", "Data de emissão do título no formato DDMMAAAA."),
			fEnumNum("codigo_juros", "Código do Juros de Mora", "CdJur", 118, 118, "codigo_juros_240", false, false, "C018", "1 = Valor por Dia, 2 = Taxa Mensal (%), 3 = Isento."),
			fDate("data_juros", "Data do Juros de Mora", "DtJur", 119, 126, FieldDateDDMMYYYY, false, false, "C019", "Data a partir da qual incidem juros de mora."),
			withMode(fDec("valor_juros", "Juros de Mora por Dia / Taxa", "Juros", 127, 141, 2, false, false, "C020", "Valor por dia ou taxa mensal/diária conforme Código do Juros."), "codigo_juros"),
			fEnumNum("codigo_desconto_1", "Código do Desconto 1", "CdDesc", 142, 142, "codigo_desconto_240", false, false, "C021", "Modalidade do primeiro desconto."),
			fDate("data_desconto_1", "Data do Desconto 1", "DtDesc", 143, 150, FieldDateDDMMYYYY, false, false, "C022", "Data limite para concessão do desconto 1."),
			withMode(fDec("valor_desconto_1", "Valor / Percentual do Desconto 1", "Desc1", 151, 165, 2, false, false, "C023", "Valor ou percentual do desconto 1."), "codigo_desconto_1"),
			fDec("valor_iof", "Valor do IOF a ser Recolhido", "IOF", 166, 180, 2, false, false, "C024", "Valor do IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 181, 195, 2, false, false, "G045", "Valor do abatimento concedido sobre o título."),
			withSem(fAlpha("identificacao_titulo_empresa", "Identificação do Título na Empresa", "UsoEmp", 196, 220, false, false, "G072", "Campo livre para controle interno da empresa."), SemVariable),
			fEnumNum("codigo_protesto", "Código para Protesto", "Prot", 221, 221, "codigo_protesto_240", false, false, "C026", "Instrução de protesto ou negativação."),
			fNum("prazo_protesto", "Número de Dias para Protesto", "DiasPr", 222, 223, false, false, "C027", "Prazo em dias para protesto."),
			withDomain(fEnumNum("codigo_baixa", "Código para Baixa / Devolução", "Baixa", 224, 224, "", false, false, "C028", "1 = Baixar/Devolver, 2 = Não Baixar/Não Devolver."), map[string]string{"0": "Não Informado", "1": "Baixar / Devolver", "2": "Não Baixar / Não Devolver", "3": "Cancelar Prazo para Baixa"}),
			fNum("prazo_baixa", "Número de Dias para Baixa / Devolução", "DiasBx", 225, 227, false, false, "C029", "Prazo em dias após vencimento para baixa automática."),
			fEnumNum("codigo_moeda", "Código da Moeda", "Moeda", 228, 229, "codigo_moeda_240", false, false, "G065", "09 = Real (BRL)."),
			fIDNum("numero_contrato", "Nº do Contrato da Operação de Crédito", "Contr", 230, 239, false, false, "C030", "Número do contrato (quando aplicável)."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 240, 240, "G004"),
		),
	}

	cnab240SegQ = &RecordSpec{
		ID: "cnab240_seg_q", Name: "Detalhe — Segmento Q (Cobrança: Dados do Pagador)", Badge: "3 SEG-Q   ",
		Description: "Registro detalhe complementar ao Segmento P com dados cadastrais do pagador (sacado) e sacador/avalista.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "Q", Width: 240,
		Fields: append(cnab240DetailPrefix("Q"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, false, "C004", "Código de movimento (deve coincidir com o Segmento P)."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Número de Inscrição do Pagador (CPF/CNPJ)", "CPF/CNPJ", 19, 33, "tipo_inscricao_pagador", true, true, "G006", "CPF ou CNPJ do pagador (sacado)."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 34, 73, true, true, "G013", "Nome completo ou razão social do pagador."),
			fAlpha("endereco_pagador", "Endereço do Pagador", "End", 74, 113, false, false, "G032", "Logradouro e número do pagador."),
			fAlpha("bairro_pagador", "Bairro do Pagador", "Bairro", 114, 128, false, false, "G032", "Bairro do pagador."),
			fCEP("cep_pagador", "CEP do Pagador", "CEP", 129, 136, false, false, "G034", "CEP completo do pagador (5 + 3 dígitos)."),
			fAlpha("cidade_pagador", "Cidade do Pagador", "Cidade", 137, 151, false, true, "G033", "Cidade do pagador."),
			fAlpha("uf_pagador", "UF do Pagador", "UF", 152, 153, false, false, "G036", "Sigla do estado (UF)."),
			fEnumNum("tipo_inscricao_avalista", "Tipo de Inscrição Sacador/Avalista", "TpAval", 154, 154, "tipo_inscricao_1", false, false, "G005", "Tipo de inscrição do sacador/avalista (0 se não houver)."),
			fDoc("numero_inscricao_avalista", "Nº Inscrição Sacador/Avalista", "DocAval", 155, 169, "tipo_inscricao_avalista", false, false, "G006", "CPF ou CNPJ do sacador/avalista."),
			fAlpha("nome_avalista", "Nome do Sacador/Avalista", "Avalista", 170, 209, false, false, "G013", "Nome do sacador/avalista."),
			fBank("banco_correspondente", "Cód. Banco Correspondente na Compensação", "BcoCorr", 210, 212, false, false, "C031"),
			withSem(fAlpha("nosso_numero_correspondente", "Nosso Nº no Banco Correspondente", "NNCorr", 213, 232, false, false, "C032", "Nosso número no banco correspondente."), SemVariable),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 233, 240, "G004"),
		),
	}

	cnab240SegR = &RecordSpec{
		ID: "cnab240_seg_r", Name: "Detalhe — Segmento R (Cobrança: Multa, Descontos 2/3 e Mensagens)", Badge: "3 SEG-R   ",
		Description: "Registro opcional de Cobrança contendo descontos adicionais, multa, informações ao pagador e débito automático.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "R", Width: 240,
		Fields: append(cnab240DetailPrefix("R"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, false, "C004", "Código de movimento."),
			fEnumNum("codigo_desconto_2", "Código do Desconto 2", "CdDesc2", 18, 18, "codigo_desconto_240", false, false, "C021", "Modalidade do desconto 2."),
			fDate("data_desconto_2", "Data do Desconto 2", "DtDesc2", 19, 26, FieldDateDDMMYYYY, false, false, "C022", "Data do desconto 2."),
			withMode(fDec("valor_desconto_2", "Valor / Percentual do Desconto 2", "Desc2", 27, 41, 2, false, false, "C023", "Valor ou percentual do desconto 2."), "codigo_desconto_2"),
			fEnumNum("codigo_desconto_3", "Código do Desconto 3", "CdDesc3", 42, 42, "codigo_desconto_240", false, false, "C021", "Modalidade do desconto 3."),
			fDate("data_desconto_3", "Data do Desconto 3", "DtDesc3", 43, 50, FieldDateDDMMYYYY, false, false, "C022", "Data do desconto 3."),
			withMode(fDec("valor_desconto_3", "Valor / Percentual do Desconto 3", "Desc3", 51, 65, 2, false, false, "C023", "Valor ou percentual do desconto 3."), "codigo_desconto_3"),
			fEnumNum("codigo_multa", "Código da Multa", "CdMulta", 66, 66, "codigo_multa_240", false, true, "G073", "0 = Sem Multa, 1 = Valor Fixo, 2 = Percentual (%)."),
			fDate("data_multa", "Data da Multa", "DtMulta", 67, 74, FieldDateDDMMYYYY, false, true, "G074", "Data de início da multa."),
			withMode(fDec("valor_multa", "Valor / Percentual da Multa", "Multa", 75, 89, 2, false, true, "G075", "Valor fixo ou percentual conforme Código da Multa."), "codigo_multa"),
			fAlpha("informacao_pagador", "Informação ao Pagador", "InfoPag", 90, 99, false, false, "C036", "Informação complementar ao pagador."),
			fAlpha("mensagem_3", "Mensagem 3", "Msg3", 100, 139, false, true, "C037", "Mensagem 3 impressa no boleto."),
			fAlpha("mensagem_4", "Mensagem 4", "Msg4", 140, 179, false, false, "C037", "Mensagem 4 impressa no boleto."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 180, 199, "G004"),
			fIDNum("codigo_ocorrencia_pagador", "Código de Ocorrência do Pagador", "OcPag", 200, 207, false, false, "C038", "Código de ocorrência do pagador."),
			fBank("banco_conta_debito", "Código do Banco na Conta de Débito", "BcoDeb", 208, 210, false, false, "G001"),
			fIDNum("agencia_debito", "Código da Agência do Débito", "AgDeb", 211, 215, false, false, "G008", "Agência de débito automático."),
			withSem(fAlpha("agencia_debito_dv", "DV da Agência do Débito", "DVAg", 216, 216, false, false, "G009", "DV agência débito."), SemOperator),
			fIDNum("conta_debito", "Conta Corrente para Débito", "CtaDeb", 217, 228, false, false, "G010", "Conta de débito automático."),
			withSem(fAlpha("conta_debito_dv", "DV da Conta de Débito", "DVCta", 229, 229, false, false, "G011", "DV conta débito."), SemOperator),
			withSem(fAlpha("agencia_conta_debito_dv", "DV Agência/Conta de Débito", "DV", 230, 230, false, false, "G012", "DV agência/conta débito."), SemOperator),
			fIDNum("aviso_debito_automatico", "Aviso para Débito Automático", "Aviso", 231, 231, false, false, "C039", "Emissão de aviso de débito automático."),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 232, 240, "G004"),
		),
	}

	cnab240SegS = &RecordSpec{
		ID: "cnab240_seg_s", Name: "Detalhe — Segmento S (Cobrança: Mensagens Tipo 3)", Badge: "3 SEG-S   ",
		Description: "Registro opcional de Cobrança com linhas livres de impressão no corpo do boleto (Tipo de Impressão 3).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "S", Width: 240,
		Fields: append(cnab240DetailPrefix("S"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, false, "C004", "Código de movimento."),
			withDomain(fEnumNum("tipo_impressao", "Identificação da Impressão", "TpImp", 18, 18, "", true, true, "C040", "1 = Frente, 2 = Verso, 3 = Mensagens 5 a 9."), map[string]string{"1": "Frente do Bloqueto", "2": "Verso do Bloqueto", "3": "Corpo de Instruções (Mensagens 5 a 9)"}),
			fAlpha("informacao_5", "Informação 5 / Linha 1", "Msg5", 19, 58, false, true, "C042", "Linha de mensagem 5."),
			fAlpha("informacao_6", "Informação 6 / Linha 2", "Msg6", 59, 98, false, false, "C042", "Linha de mensagem 6."),
			fAlpha("informacao_7", "Informação 7 / Linha 3", "Msg7", 99, 138, false, false, "C042", "Linha de mensagem 7."),
			fAlpha("informacao_8", "Informação 8 / Linha 4", "Msg8", 139, 178, false, false, "C042", "Linha de mensagem 8."),
			fAlpha("informacao_9", "Informação 9 / Linha 5", "Msg9", 179, 218, false, false, "C042", "Linha de mensagem 9."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 219, 240, "G004"),
		),
	}

	cnab240SegSTipo12 = &RecordSpec{
		ID: "cnab240_seg_s_12", Name: "Detalhe — Segmento S (Cobrança: Frente/Verso Tipo 1/2)", Badge: "3 SEG-S   ",
		Description: "Registro opcional de Cobrança para impressão Frente/Verso do bloqueto (Tipos de Impressão 1 e 2).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "S", Width: 240,
		Fields: append(cnab240DetailPrefix("S"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, false, "C004", "Código de movimento."),
			withDomain(fEnumNum("tipo_impressao", "Identificação da Impressão", "TpImp", 18, 18, "", true, true, "C040", "1 = Frente, 2 = Verso."), map[string]string{"1": "Frente do Bloqueto", "2": "Verso do Bloqueto", "3": "Corpo de Instruções (Mensagens 5 a 9)"}),
			fNum("numero_linha", "Número da Linha a ser Impressa", "Linha", 19, 20, true, true, "C041", "Número da linha (01 a 22)."),
			fAlpha("mensagem", "Mensagem a ser Impressa", "Mensagem", 21, 160, false, true, "C042", "Texto a imprimir na linha especificada (140 chars)."),
			fIDNum("tipo_fonte", "Tipo do Caractere a ser Impresso", "Fonte", 161, 162, false, false, "C043", "01 = Normal, 02 = Itálico, 03 = Normal Negrito, 04 = Itálico Negrito."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 163, 240, "G004"),
		),
	}

	cnab240SegT = &RecordSpec{
		ID: "cnab240_seg_t", Name: "Detalhe — Segmento T (Retorno Cobrança: Identificação do Título)", Badge: "3 SEG-T   ",
		Description: "Registro obrigatório de Retorno de Cobrança contendo ocorrência, nosso número, vencimento, valor, pagador, tarifa e motivos de rejeição (C047).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "T", Width: 240,
		Fields: append(cnab240DetailPrefix("T"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Retorno", "Ocorr", 16, 17, "movimento_cobranca_retorno", true, true, "C044", "Código da ocorrência no retorno (02 = Entrada Confirmada, 03 = Rejeitada, 06 = Liquidação, 09 = Baixa)."),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 18, 22, false, false, "G008", "Agência mantenedora."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV Ag", 23, 23, false, false, "G009", "DV da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 24, 35, false, false, "G010", "Número da conta corrente."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV Cta", 36, 36, false, false, "G011", "DV da conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV", 37, 37, false, false, "G012", "DV agência/conta."), SemOperator),
			withSem(fAlpha("nosso_numero", "Identificação do Título (Nosso Número)", "NossoNº", 38, 57, true, true, "G069", "Nosso Número no banco."), SemVariable),
			fEnumNum("codigo_carteira", "Código da Carteira", "Cart", 58, 58, "codigo_carteira_240", false, false, "C006", "Código da carteira."),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança", "Doc", 59, 73, false, false, "C011", "Número do documento."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 74, 81, FieldDateDDMMYYYY, false, true, "C012", "Data de vencimento."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 82, 96, 2, true, true, "G070", "Valor nominal do título."),
			fBank("banco_cobrador", "Número do Banco Cobrador/Recebedor", "BcoCob", 97, 99, false, false, "C045"),
			fIDNum("agencia_cobradora", "Agência Cobradora/Recebedora", "AgCob", 100, 104, false, false, "C046", "Agência recebedora."),
			withSem(fAlpha("agencia_cobradora_dv", "DV da Agência Cobradora", "DV", 105, 105, false, false, "G009", "DV agência cobradora."), SemOperator),
			withSem(fAlpha("identificacao_titulo_empresa", "Identificação do Título na Empresa", "UsoEmp", 106, 130, false, false, "G072", "Uso da empresa."), SemVariable),
			fEnumNum("codigo_moeda", "Código da Moeda", "Moeda", 131, 132, "codigo_moeda_240", false, false, "G065", "09 = Real."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpInsc", 133, 133, "tipo_inscricao_1", false, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº Inscrição do Pagador (CPF/CNPJ)", "CPF/CNPJ", 134, 148, "tipo_inscricao_pagador", false, false, "G006", "CPF/CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 149, 188, false, true, "G013", "Nome do pagador."),
			fIDNum("numero_contrato", "Nº do Contrato da Operação de Crédito", "Contr", 189, 198, false, false, "C030", "Número do contrato."),
			fDec("valor_tarifa", "Valor da Tarifa / Custas", "Tarifa", 199, 213, 2, false, true, "G076", "Valor das tarifas e custas bancárias."),
			fMultiCode("motivo_ocorrencia", "Motivos de Rejeição / Tarifas / Liquidação", "Motivos", 214, 223, "c047_rejeicoes", true, "C047", "Até 5 códigos de motivo/rejeição de 2 caracteres (tabela FEBRABAN C047)."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 224, 240, "G004"),
		),
	}

	cnab240SegU = &RecordSpec{
		ID: "cnab240_seg_u", Name: "Detalhe — Segmento U (Retorno Cobrança: Valores Pagos e Crédito)", Badge: "3 SEG-U   ",
		Description: "Registro obrigatório complementar ao Segmento T com valores pagos, acréscimos, descontos, valor líquido e datas de ocorrência e crédito.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "U", Width: 240,
		Fields: append(cnab240DetailPrefix("U"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Retorno", "Ocorr", 16, 17, "movimento_cobranca_retorno", true, false, "C044", "Código de movimento retorno (igual ao Segmento T)."),
			fDec("valor_acrescimos", "Juros / Multa / Encargos", "Acrésc", 18, 32, 2, false, false, "C048", "Valor total de juros, multa e encargos."),
			fDec("valor_desconto", "Valor do Desconto Concedido", "Desc", 33, 47, 2, false, false, "C049", "Valor do desconto concedido."),
			fDec("valor_abatimento", "Valor do Abatimento Concedido", "Abat", 48, 62, 2, false, false, "C050", "Valor do abatimento."),
			fDec("valor_iof", "Valor do IOF Recolhido", "IOF", 63, 77, 2, false, false, "C051", "Valor do IOF."),
			fDec("valor_pago", "Valor Pago pelo Pagador", "Pago", 78, 92, 2, true, true, "C052", "Valor efetivamente pago pelo pagador."),
			fDec("valor_liquido", "Valor Líquido a ser Creditado", "Líquido", 93, 107, 2, true, true, "C053", "Valor líquido creditado ao beneficiário."),
			fDec("valor_outras_despesas", "Valor de Outras Despesas", "OutDesp", 108, 122, 2, false, false, "C054", "Valor de outras despesas."),
			fDec("valor_outros_creditos", "Valor de Outros Créditos", "OutCréd", 123, 137, 2, false, false, "C055", "Valor de outros créditos."),
			fDate("data_ocorrencia", "Data da Ocorrência", "DtOcorr", 138, 145, FieldDateDDMMYYYY, false, true, "C056", "Data efetiva da ocorrência (pagamento/baixa)."),
			fDate("data_credito", "Data da Efetivação do Crédito", "DtCréd", 146, 153, FieldDateDDMMYYYY, false, true, "C057", "Data do crédito em conta."),
			fAlpha("ocorrencia_pagador_codigo", "Código da Ocorrência do Pagador", "OcPag", 154, 157, false, false, "C058", "Código de alegação/ocorrência do pagador."),
			fDate("ocorrencia_pagador_data", "Data da Ocorrência do Pagador", "DtOcPag", 158, 165, FieldDateDDMMYYYY, false, false, "C059", "Data da ocorrência do pagador."),
			fDec("ocorrencia_pagador_valor", "Valor da Ocorrência do Pagador", "VlOcPag", 166, 180, 2, false, false, "C060", "Valor associado à ocorrência do pagador."),
			fAlpha("ocorrencia_pagador_compl", "Complemento da Ocorrência do Pagador", "Compl", 181, 210, false, false, "C061", "Texto complementar da ocorrência."),
			fBank("banco_correspondente", "Cód. Banco Correspondente Compensação", "BcoCorr", 211, 213, false, false, "C031"),
			withSem(fAlpha("nosso_numero_correspondente", "Nosso Nº Banco Correspondente", "NNCorr", 214, 233, false, false, "C032", "Nosso número no banco correspondente."), SemVariable),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 234, 240, "G004"),
		),
	}

	cnab240SegY = &RecordSpec{
		ID: "cnab240_seg_y", Name: "Detalhe — Segmento Y (Cobrança: Complementar)", Badge: "3 SEG-Y   ",
		Description: "Registro opcional complementar de Cobrança (Remessa: Y-01 Sacador, Y-03 Pix, Y-04 Cheques, Y-53 NF-e).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "Y", Width: 240,
		Fields: append(cnab240DetailPrefix("Y"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "movimento_cobranca_remessa", true, false, "C004", "Código de movimento."),
			withDomain(fEnumNum("identificacao_registro", "Identificação do Registro Opcional (Sub-segmento Y)", "SubY", 18, 19, "", true, true, "G067", "Subtipo do Segmento Y (01=Sacador, 03=Pix/QRCode, 04=Cheques, 53=NF-e)."), map[string]string{
				"01": "Dados do Sacador/Avalista",
				"03": "Dados do QR Code Pix (Boleto Híbrido)",
				"04": "Dados de Cheques",
				"05": "Dados de Nota Fiscal / Documentos",
				"50": "Dados de Rateio / Composição",
				"53": "Dados de Nota Fiscal (Chave NF-e)",
			}),
			fAlpha("conteudo_segmento_y", "Dados Específicos do Sub-segmento Y", "DadosY", 20, 240, false, true, "G067", "Conteúdo específico conforme código de identificação (pos. 18–19)."),
		),
	}

	cnab240SegYRetorno = &RecordSpec{
		ID: "cnab240_seg_y_retorno", Name: "Detalhe — Segmento Y (Retorno Cobrança: Complementar)", Badge: "3 SEG-Y   ",
		Description: "Registro opcional complementar de Retorno de Cobrança (Y-01, Y-03 Pix, Y-04 Cheques).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "Y", Width: 240,
		Fields: append(cnab240DetailPrefix("Y"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento Retorno", "Ocorr", 16, 17, "movimento_cobranca_retorno", true, false, "C044", "Código de movimento retorno."),
			withDomain(fEnumNum("identificacao_registro", "Identificação do Registro Opcional (Sub-segmento Y)", "SubY", 18, 19, "", true, true, "G067", "Subtipo do Segmento Y."), map[string]string{
				"01": "Dados do Sacador/Avalista",
				"03": "Dados do QR Code Pix (Boleto Híbrido)",
				"04": "Dados de Cheques",
				"05": "Dados de Nota Fiscal / Documentos",
				"50": "Dados de Rateio / Composição",
				"53": "Dados de Nota Fiscal (Chave NF-e)",
			}),
			fAlpha("conteudo_segmento_y", "Dados Específicos do Sub-segmento Y", "DadosY", 20, 240, false, true, "G067", "Conteúdo específico conforme código de identificação (pos. 18–19)."),
		),
	}

	cnab240SegY03Pix = &RecordSpec{
		ID: "cnab240_seg_y03_pix", Name: "Detalhe — Segmento Y-03 (Boleto Híbrido: QR Code Pix)", Badge: "3 SEG-Y03 ",
		Description: "Registro complementar de Cobrança contendo URL Location, TxId e Chave Pix do Boleto Híbrido.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "Y03", Width: 240,
		Fields: append(cnab240DetailPrefix("Y"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 16, 17, "movimento_cobranca_retorno", false, false, "C044", "Código de movimento."),
			fConst("identificacao_registro", "Identificação do Registro Opcional", "SubY", 18, 19, "03", FieldIDNumeric, SemKeyword, "G067", "03 = Dados de QR Code Pix."),
			withSem(fAlpha("url_qrcode_pix", "URL / Location do QR Code Pix", "URLPix", 20, 96, false, true, "G101", "URL Location do QR Code dinâmico no SPI (77 posições)."), SemVariable),
			FieldSpec{Key: "txid", Name: "Identificador da Transação Pix (TxId)", ShortLabel: "TxId", Start: 97, End: 131, Type: FieldTxID, Important: true, Picture: "X(35)", FebrabanCode: "G102", Description: "TxId vinculado ao boleto híbrido (26 a 35 chars alfanuméricos).", Semantic: SemVariable},
			FieldSpec{Key: "chave_pix", Name: "Chave Pix do Recebedor", ShortLabel: "ChavePix", Start: 132, End: 208, Type: FieldPixKey, Important: true, Picture: "X(77)", FebrabanCode: "G103", Description: "Chave Pix do recebedor (opcional no retorno).", Semantic: SemVariable},
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 209, 240, "G004"),
		),
	}

	cnab240SegA = &RecordSpec{
		ID: "cnab240_seg_a", Name: "Detalhe — Segmento A (Pagamentos: Crédito em Conta / TED / DOC / Pix)", Badge: "3 SEG-A   ",
		Description: "Registro obrigatório de Pagamentos para crédito em conta, TED, DOC, OP e Pix Transferência.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "A", Width: 240,
		Fields: append(cnab240DetailPrefix("A"),
			fEnumNum("tipo_movimento", "Tipo de Movimento", "TpMov", 15, 15, "tipo_movimento_pag_240", true, false, "G060", "0 = Inclusão, 3 = Estorno, 5 = Alteração, 9 = Exclusão."),
			fEnumNum("codigo_instrucao", "Código da Instrução para Movimento", "Instr", 16, 17, "instrucao_movimento_pag_240", true, true, "G061", "00 = Inclusão Liberada, 09 = Bloqueada, 99 = Exclusão."),
			withDomain(fEnumNum("camara_centralizadora", "Código da Câmara Centralizadora", "Câmara", 18, 20, "", false, true, "P001", "018 = TED, 700 = DOC, 009 = Pix, 000 = Mesmo Banco."), map[string]string{
				"000": "Crédito no Mesmo Banco",
				"009": "SPI / Pix",
				"018": "STR / CIP (TED)",
				"700": "DOC / Compe",
				"888": "Boletos / STR",
			}),
			fBank("banco_favorecido", "Código do Banco do Favorecido", "BcoFav", 21, 23, true, true, "P002"),
			fIDNum("agencia_favorecido", "Agência Mantenedora da Conta do Favorecido", "AgFav", 24, 28, false, false, "G008", "Agência do favorecido."),
			withSem(fAlpha("agencia_favorecido_dv", "DV da Agência do Favorecido", "DVAg", 29, 29, false, false, "G009", "DV da agência."), SemOperator),
			fIDNum("conta_favorecido", "Número da Conta Corrente do Favorecido", "CtaFav", 30, 41, false, false, "G010", "Conta corrente do favorecido."),
			withSem(fAlpha("conta_favorecido_dv", "DV da Conta do Favorecido", "DVCta", 42, 42, false, false, "G011", "DV da conta."), SemOperator),
			withSem(fAlpha("agencia_conta_fav_dv", "DV Agência/Conta do Favorecido", "DV", 43, 43, false, false, "G012", "DV agência/conta."), SemOperator),
			fAlpha("nome_favorecido", "Nome do Favorecido", "Favorecido", 44, 73, true, true, "G013", "Nome ou razão social do favorecido."),
			withSem(fAlpha("numero_documento_empresa", "Nº do Documento Atribuído pela Empresa (Seu Número)", "SeuNº", 74, 93, false, false, "G064", "Identificação do pagamento na empresa."), SemVariable),
			fDate("data_pagamento", "Data do Pagamento", "DtPag", 94, 101, FieldDateDDMMYYYY, true, true, "P009", "Data agendada para o pagamento (DDMMAAAA)."),
			fAlpha("tipo_moeda", "Tipo da Moeda", "Moeda", 102, 104, false, false, "G040", "BRL = Real."),
			fDec("quantidade_moeda", "Quantidade da Moeda", "QtdMoeda", 105, 119, 5, false, false, "G041", "Quantidade da moeda (5 decimais)."),
			fDec("valor_pagamento", "Valor do Pagamento", "Valor", 120, 134, 2, true, true, "P010", "Valor nominal do pagamento em reais."),
			withSem(fAlpha("nosso_numero", "Nº do Documento Atribuído pelo Banco (Nosso Número)", "NossoNº", 135, 154, false, false, "G043", "Identificação atribuída pelo banco."), SemVariable),
			fDate("data_real", "Data Real da Efetivação do Pagamento", "DtReal", 155, 162, FieldDateDDMMYYYY, false, false, "P003", "Data efetiva do pagamento (retorno)."),
			fDec("valor_real", "Valor Real da Efetivação do Pagamento", "VlReal", 163, 177, 2, false, false, "P004", "Valor efetivamente pago (retorno)."),
			fAlpha("informacao_2", "Outras Informações / Finalidade", "Info2", 178, 217, false, false, "G031", "Informações complementares."),
			fAlpha("finalidade_doc", "Complemento Tipo Serviço (Finalidade DOC)", "FinDOC", 218, 219, false, false, "P005", "Código de finalidade DOC / Status funcionário."),
			fAlpha("finalidade_ted", "Código Finalidade da TED", "FinTED", 220, 224, false, false, "P011", "Código de finalidade da TED (ex: 00010 = Crédito em Conta)."),
			fAlpha("finalidade_complementar", "Complemento de Finalidade de Pagamento", "FinCompl", 225, 226, false, false, "P013", "CC = Conta Corrente, PP = Poupança."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 227, 229, "G004"),
			fIDNum("aviso_favorecido", "Aviso ao Favorecido", "Aviso", 230, 230, false, false, "P006", "0 = Não Emite Aviso, 2 = Emite Aviso ao Remetente, etc."),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", true, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		),
	}

	cnab240SegB = &RecordSpec{
		ID: "cnab240_seg_b", Name: "Detalhe — Segmento B (Pagamentos: Dados Complementares do Favorecido)", Badge: "3 SEG-B   ",
		Description: "Registro complementar ao Segmento A contendo CPF/CNPJ, endereço completo, vencimento, valores acessórios e ISPB.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "B", Width: 240,
		Fields: append(cnab240DetailPrefix("B"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 17, "G004"),
			fEnumNum("tipo_inscricao_favorecido", "Tipo de Inscrição do Favorecido", "TpInsc", 18, 18, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_favorecido", "Nº de Inscrição do Favorecido (CPF/CNPJ)", "CPF/CNPJ", 19, 32, "tipo_inscricao_favorecido", true, true, "G006", "CPF ou CNPJ do favorecido."),
			fAlpha("logradouro", "Logradouro do Favorecido", "Lograd", 33, 62, false, false, "G032", "Logradouro."),
			fIDNum("numero_endereco", "Número do Local", "Nº", 63, 67, false, false, "G032", "Número do endereço."),
			fAlpha("complemento", "Complemento", "Compl", 68, 82, false, false, "G032", "Complemento."),
			fAlpha("bairro", "Bairro", "Bairro", 83, 97, false, false, "G032", "Bairro."),
			fAlpha("cidade", "Cidade", "Cidade", 98, 117, false, true, "G033", "Cidade."),
			fCEP("cep", "CEP do Favorecido", "CEP", 118, 125, false, false, "G034", "CEP completo do favorecido (8 dígitos)."),
			fAlpha("uf", "Estado (UF)", "UF", 126, 127, false, false, "G036", "Sigla da UF."),
			fDate("data_vencimento", "Data do Vencimento (Nominal)", "Venc", 128, 135, FieldDateDDMMYYYY, false, false, "G044", "Data de vencimento."),
			fDec("valor_documento", "Valor do Documento (Nominal)", "VlDoc", 136, 150, 2, false, false, "G042", "Valor nominal do documento."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 151, 165, 2, false, false, "G045", "Valor de abatimento."),
			fDec("valor_desconto", "Valor do Desconto", "Desc", 166, 180, 2, false, false, "G046", "Valor de desconto."),
			fDec("valor_mora", "Valor da Mora", "Mora", 181, 195, 2, false, false, "G047", "Valor de juros/mora."),
			fDec("valor_multa", "Valor da Multa", "Multa", 196, 210, 2, false, false, "G048", "Valor de multa."),
			withSem(fAlpha("codigo_doc_favorecido", "Código / Documento do Favorecido", "CodFav", 211, 225, false, false, "P008", "Código do documento do favorecido."), SemVariable),
			fIDNum("aviso_favorecido", "Aviso ao Favorecido", "Aviso", 226, 226, false, false, "P006", "Aviso ao favorecido."),
			fIDNum("codigo_ug_centralizadora", "Código UG Centralizadora (SIAPE)", "UG", 227, 232, false, false, "P012", "Uso exclusivo para SIAPE."),
			fISPB("codigo_ispb", "Identificação do Banco no SPB (ISPB)", "ISPB", 233, 240, false, true, "P015", "Código ISPB de 8 dígitos da instituição financeira."),
		),
	}

	cnab240SegBPix = &RecordSpec{
		ID: "cnab240_seg_b_pix", Name: "Detalhe — Segmento B Pix (Pagamentos: Chave Pix / Dados SPI)", Badge: "3 SEG-BPIX",
		Description: "Registro complementar ao Segmento A para transferências Pix (Forma de Lançamento 45).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "B", Width: 240,
		Fields: append(cnab240DetailPrefix("B"),
			withDomain(fEnumNum("forma_iniciacao", "Forma de Iniciação Pix", "Inic", 15, 16, "", true, true, "P015", "01=Telefone, 02=E-mail, 03=CPF/CNPJ, 04=Chave Aleatória, 05=Dados Bancários."), map[string]string{
				"01": "Telefone",
				"02": "E-mail",
				"03": "CPF / CNPJ",
				"04": "Chave Aleatória (EVP)",
				"05": "Dados Bancários",
			}),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 17, 17, "G004"),
			fEnumNum("tipo_inscricao_favorecido", "Tipo de Inscrição do Favorecido", "TpInsc", 18, 18, "tipo_inscricao_1", false, false, "G005", "1 = CPF, 2 = CNPJ (obrigatório para forma 03 ou 05)."),
			fDoc("numero_inscricao_favorecido", "Nº de Inscrição do Favorecido (CPF/CNPJ)", "CPF/CNPJ", 19, 32, "tipo_inscricao_favorecido", false, true, "G006", "CPF ou CNPJ do recebedor Pix."),
			withSem(fAlpha("txid", "Informação entre Usuários / TxId", "TxId", 33, 67, false, true, "P016", "Identificador da transação Pix ou mensagem."), SemVariable),
			fAlpha("uso_febraban_info", "Informações Adicionais / Uso FEBRABAN", "Info", 68, 127, false, false, "G004", "Informações adicionais entre usuários."),
			FieldSpec{Key: "chave_pix", Name: "Chave de Endereçamento Pix / Tipo Conta", ShortLabel: "ChavePix", Start: 128, End: 226, Type: FieldPixKey, Important: true, Picture: "X(99)", FebrabanCode: "P017", Description: "Chave Pix do recebedor (ou Tipo de Conta quando Forma de Iniciação = 05).", Semantic: SemVariable},
			fIDNum("codigo_ug", "Código UG Centralizadora", "UG", 227, 232, false, false, "P012", "Uso exclusivo SIAPE."),
			fISPB("codigo_ispb", "Código ISPB do PSP Recebedor", "ISPB", 233, 240, false, false, "P015", "ISPB de 8 dígitos da instituição recebedora no SPI."),
		),
	}

	cnab240SegC = &RecordSpec{
		ID: "cnab240_seg_c", Name: "Detalhe — Segmento C (Pagamentos: Tributos / Impostos Retidos)", Badge: "3 SEG-C   ",
		Description: "Registro opcional complementar ao Segmento A com valores de IR, ISS, IOF, deduções e acréscimos.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "C", Width: 240,
		Fields: append(cnab240DetailPrefix("C"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 17, "G004"),
			fDec("valor_ir", "Valor do Imposto de Renda (IR)", "IR", 18, 32, 2, false, true, "G050", "Valor do IR retido."),
			fDec("valor_iss", "Valor do ISS", "ISS", 33, 47, 2, false, true, "G051", "Valor do ISS retido."),
			fDec("valor_iof", "Valor do IOF", "IOF", 48, 62, 2, false, false, "G052", "Valor do IOF."),
			fDec("valor_outras_deducoes", "Valor de Outras Deduções", "Deduç", 63, 77, 2, false, false, "G053", "Outras deduções."),
			fDec("valor_outros_acrescimos", "Valor de Outros Acréscimos", "Acrésc", 78, 92, 2, false, false, "G054", "Outros acréscimos."),
			fIDNum("agencia_favorecido", "Agência Favorecido (Conta Substituta)", "Ag", 93, 97, false, false, "G008", "Agência substituta."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV", 98, 98, false, false, "G009", "DV agência."), SemOperator),
			fIDNum("conta_favorecido", "Conta Corrente Substituta", "Conta", 99, 110, false, false, "G010", "Conta corrente."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV", 111, 111, false, false, "G011", "DV conta."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV", 112, 112, false, false, "G012", "DV agência/conta."), SemOperator),
			fDec("valor_inss", "Valor do INSS", "INSS", 113, 127, 2, false, true, "G055", "Valor de INSS retido."),
			fAlpha("numero_conta_pagamento", "Número Conta Pagamento Creditada", "CtaPag", 128, 147, false, false, "G010", "Número da conta pagamento."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 148, 240, "G004"),
		),
	}

	cnab240SegJ = &RecordSpec{
		ID: "cnab240_seg_j", Name: "Detalhe — Segmento J (Pagamento de Títulos de Cobrança / Boletos)", Badge: "3 SEG-J   ",
		Description: "Registro obrigatório para liquidação de boletos bancários (com código de barras de 44 dígitos, ou zerado em Pix QR Code forma 47).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "J", Width: 240,
		Fields: append(cnab240DetailPrefix("J"),
			fEnumNum("tipo_movimento", "Tipo de Movimento", "TpMov", 15, 15, "tipo_movimento_pag_240", true, false, "G060", "0 = Inclusão, 9 = Exclusão."),
			fEnumNum("codigo_instrucao", "Código da Instrução para Movimento", "Instr", 16, 17, "instrucao_movimento_pag_240", true, false, "G061", "00 = Inclusão Liberada."),
			FieldSpec{Key: "codigo_barras", Name: "Código de Barras do Boleto", ShortLabel: "CodBarras", Start: 18, End: 61, Type: FieldBarcode, Required: true, Important: true, Picture: "9(44)", FebrabanCode: "G063", Description: "Código de barras do boleto com 44 dígitos (DAC Mod-11 + Fator de Vencimento + Linha Digitável).", Semantic: SemVariable},
			fAlpha("nome_beneficiario", "Nome do Beneficiário (Cedente)", "Benef", 62, 91, true, true, "G013", "Nome ou razão social do beneficiário."),
			fDueDate("data_vencimento", "Data do Vencimento (Nominal)", "Venc", 92, 99, FieldDateDDMMYYYY, true, true, "G044", "Data de vencimento do título."),
			fDec("valor_titulo", "Valor do Título (Nominal)", "VlTit", 100, 114, 2, true, false, "G042", "Valor nominal do boleto."),
			fDec("valor_desconto", "Valor do Desconto + Abatimento", "Desc", 115, 129, 2, false, false, "L002", "Valor total de desconto e abatimento."),
			fDec("valor_mora_multa", "Valor da Mora + Multa", "Mora", 130, 144, 2, false, false, "L003", "Valor total de juros e multa."),
			fDate("data_pagamento", "Data do Pagamento", "DtPag", 145, 152, FieldDateDDMMYYYY, true, true, "P009", "Data do pagamento."),
			fDec("valor_pagamento", "Valor do Pagamento", "Valor", 153, 167, 2, true, true, "P010", "Valor efetivo a pagar."),
			fDec("quantidade_moeda", "Quantidade da Moeda", "QtdMoeda", 168, 182, 5, false, false, "G041", "Quantidade da moeda."),
			withSem(fAlpha("referencia_sacado", "Nº Documento Atribuído pela Empresa (Seu Número)", "SeuNº", 183, 202, false, false, "G064", "Identificação na empresa."), SemVariable),
			withSem(fAlpha("nosso_numero", "Nº Documento Atribuído pelo Banco (Nosso Número)", "NossoNº", 203, 222, false, false, "G043", "Identificação no banco."), SemVariable),
			fEnumNum("codigo_moeda", "Código de Moeda", "Moeda", 223, 224, "codigo_moeda_240", false, false, "G065", "09 = Real."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 225, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", true, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		),
	}

	cnab240SegJ52 = &RecordSpec{
		ID: "cnab240_seg_j52", Name: "Detalhe — Segmento J-52 (Identificação Pagador / Beneficiário / Sacador)", Badge: "3 SEG-J52 ",
		Description: "Registro complementar obrigatório ao Segmento J identificando Pagador, Beneficiário e Sacador/Avalista.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "J52", Width: 240,
		Fields: append(cnab240DetailPrefix("J"),
			fAlpha("tipo_movimento_ou_branco", "Uso Exclusivo FEBRABAN / Tipo de Movimento", "TpMov", 15, 15, false, false, "G004", "Branco (FEBRABAN) ou tipo de movimento em alguns bancos."),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "instrucao_movimento_pag_240", true, false, "G061", "00 = Inclusão Liberada ou 01 = Entrada."),
			fConst("identificacao_registro", "Identificação de Registro Opcional", "Sub", 18, 19, "52", FieldIDNumeric, SemKeyword, "G067", "52 = Segmento J-52."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 20, 20, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº Inscrição do Pagador", "DocPag", 21, 35, "tipo_inscricao_pagador", true, false, "G006", "CPF/CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 36, 75, true, true, "G013", "Nome do pagador."),
			fEnumNum("tipo_inscricao_beneficiario", "Tipo de Inscrição do Beneficiário", "TpBen", 76, 76, "tipo_inscricao_1", true, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_beneficiario", "Nº Inscrição do Beneficiário", "DocBen", 77, 91, "tipo_inscricao_beneficiario", true, true, "G006", "CPF/CNPJ do beneficiário."),
			fAlpha("nome_beneficiario", "Nome do Beneficiário", "Benef", 92, 131, true, true, "G013", "Nome do beneficiário."),
			fEnumNum("tipo_inscricao_sacador", "Tipo de Inscrição do Sacador/Avalista", "TpSac", 132, 132, "tipo_inscricao_1", false, false, "G005", "Tipo de inscrição do sacador/avalista."),
			fDoc("numero_inscricao_sacador", "Nº Inscrição do Sacador/Avalista", "DocSac", 133, 147, "tipo_inscricao_sacador", false, false, "G006", "CPF/CNPJ do sacador/avalista."),
			fAlpha("nome_sacador", "Nome do Sacador/Avalista", "Sacador", 148, 187, false, false, "G013", "Nome do sacador/avalista."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 188, 240, "G004"),
		),
	}

	cnab240SegJ52Pix = &RecordSpec{
		ID: "cnab240_seg_j52_pix", Name: "Detalhe — Segmento J-52 Pix (Pagamento QR Code Pix)", Badge: "3 SEG-J52P",
		Description: "Registro complementar obrigatório ao Segmento J para pagamento de QR Code Pix (Forma de Lançamento 47).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "J52", Width: 240,
		Fields: append(cnab240DetailPrefix("J"),
			fAlpha("tipo_movimento_ou_branco", "Uso Exclusivo FEBRABAN / Tipo de Movimento", "TpMov", 15, 15, false, false, "G004", "Branco ou tipo de movimento."),
			fEnumNum("codigo_movimento", "Código de Movimento Remessa", "Mov", 16, 17, "instrucao_movimento_pag_240", true, false, "G061", "00 ou 01."),
			fConst("identificacao_registro", "Identificação de Registro Opcional", "Sub", 18, 19, "52", FieldIDNumeric, SemKeyword, "G067", "52 = Segmento J-52 Pix."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 20, 20, "tipo_inscricao_1", false, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº Inscrição do Pagador", "DocPag", 21, 35, "tipo_inscricao_pagador", false, false, "G006", "CPF/CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 36, 75, false, false, "G013", "Nome do pagador."),
			fEnumNum("tipo_inscricao_beneficiario", "Tipo de Inscrição do Recebedor Pix", "TpRec", 76, 76, "tipo_inscricao_1", false, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao_beneficiario", "Nº Inscrição do Recebedor Pix", "DocRec", 77, 91, "tipo_inscricao_beneficiario", false, true, "G006", "CPF/CNPJ do recebedor."),
			fAlpha("nome_beneficiario", "Nome do Recebedor Pix", "Recebedor", 92, 131, false, true, "G013", "Nome do recebedor."),
			withSem(fAlpha("url_chave_pix", "URL Location / Chave de Pagamento QR Code Pix", "URLPix", 132, 210, true, true, "G101", "URL Location ou Chave Pix do QR Code (79 posições)."), SemVariable),
			FieldSpec{Key: "txid", Name: "Código de Identificação QR Code (TxId)", ShortLabel: "TxId", Start: 211, End: 240, Type: FieldTxID, Important: true, Picture: "X(30)", FebrabanCode: "G102", Description: "TxId do QR Code Pix (até 30/35 chars).", Semantic: SemVariable},
		),
	}

	cnab240SegN = &RecordSpec{
		ID: "cnab240_seg_n", Name: "Detalhe — Segmento N (Pagamento de Tributos sem Código de Barras)", Badge: "3 SEG-N   ",
		Description: "Registro para pagamento de tributos sem código de barras (GPS, DARF Normal, DARF Simples, GARE, IPVA, DPVAT, FGTS).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "N", Width: 240,
		Fields: append(cnab240DetailPrefix("N"),
			fEnumNum("tipo_movimento", "Tipo de Movimento", "TpMov", 15, 15, "tipo_movimento_pag_240", true, false, "G060", "0 = Inclusão, 9 = Exclusão."),
			fEnumNum("codigo_instrucao", "Código da Instrução para Movimento", "Instr", 16, 17, "instrucao_movimento_pag_240", true, false, "G061", "00 = Inclusão."),
			withSem(fAlpha("numero_documento_empresa", "Nº Documento Atribuído pela Empresa (Seu Número)", "SeuNº", 18, 37, false, false, "G064", "Identificação na empresa."), SemVariable),
			withSem(fAlpha("nosso_numero", "Nº Documento Atribuído pelo Banco (Nosso Número)", "NossoNº", 38, 57, false, false, "G043", "Identificação no banco."), SemVariable),
			fAlpha("nome_contribuinte", "Nome do Contribuinte", "Contrib", 58, 87, true, true, "G013", "Nome do contribuinte."),
			fDate("data_pagamento", "Data do Pagamento", "DtPag", 88, 95, FieldDateDDMMYYYY, true, true, "P009", "Data do pagamento do tributo."),
			fDec("valor_pagamento", "Valor Total do Pagamento", "Valor", 96, 110, 2, true, true, "P010", "Valor total do tributo."),
			fAlpha("codigo_receita_tributo", "Código da Receita do Tributo", "CodRec", 111, 116, false, true, "N002", "Código de receita da Receita Federal / GPS / GARE."),
			fEnumNum("tipo_inscricao_contribuinte", "Tipo de Inscrição do Contribuinte", "TpCont", 117, 118, "tipo_inscricao_2", false, false, "N003", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_contribuinte", "CPF / CNPJ do Contribuinte", "DocCont", 119, 132, "tipo_inscricao_contribuinte", false, false, "N004", "CPF ou CNPJ do contribuinte."),
			fEnumNum("identificacao_tributo", "Código de Identificação do Tributo", "Tributo", 133, 134, "forma_lancamento_240", false, true, "N005", "16=DARF, 17=GPS, 18=DARF Simples, 22-24=GARE, 25=IPVA."),
			fAlpha("detalhes_especificos_tributo", "Dados Específicos do Tributo (Competência / Referência / Multa / Juros)", "DetTrib", 135, 230, false, false, "N001", "Campos específicos do tributo conforme Código de Identificação (pos. 133–134)."),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", true, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		),
	}

	cnab240SegO = &RecordSpec{
		ID: "cnab240_seg_o", Name: "Detalhe — Segmento O (Contas de Concessionárias e Tributos c/ Cód. Barras)", Badge: "3 SEG-O   ",
		Description: "Registro para pagamento de contas de consumo (água, luz, gás, telefone) e tributos com código de barras.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "O", Width: 240,
		Fields: append(cnab240DetailPrefix("O"),
			fEnumNum("tipo_movimento", "Tipo de Movimento", "TpMov", 15, 15, "tipo_movimento_pag_240", true, false, "G060", "0 = Inclusão, 9 = Exclusão."),
			fEnumNum("codigo_instrucao", "Código da Instrução para Movimento", "Instr", 16, 17, "instrucao_movimento_pag_240", true, false, "G061", "00 = Inclusão."),
			FieldSpec{Key: "codigo_barras", Name: "Código de Barras (Concessionária/Tributo)", ShortLabel: "CodBarras", Start: 18, End: 61, Type: FieldBarcode, Required: true, Important: true, Picture: "9(44)", FebrabanCode: "N001", Description: "Código de barras de 44 dígitos de concessionária/tributo (deve iniciar com 8).", Semantic: SemVariable},
			fAlpha("nome_concessionaria", "Nome da Concessionária / Órgão Público", "Órgão", 62, 91, true, true, "G013", "Nome da concessionária ou órgão."),
			fDate("data_vencimento", "Data do Vencimento (Nominal)", "Venc", 92, 99, FieldDateDDMMYYYY, true, true, "G044", "Data de vencimento."),
			fDate("data_pagamento", "Data do Pagamento", "DtPag", 100, 107, FieldDateDDMMYYYY, true, true, "P009", "Data do pagamento."),
			fDec("valor_pagamento", "Valor do Pagamento", "Valor", 108, 122, 2, true, true, "P010", "Valor do pagamento."),
			withSem(fAlpha("numero_documento_empresa", "Nº Documento Atribuído pela Empresa", "SeuNº", 123, 142, false, false, "G064", "Seu número."), SemVariable),
			withSem(fAlpha("nosso_numero", "Nº Documento Atribuído pelo Banco", "NossoNº", 143, 162, false, false, "G043", "Nosso número."), SemVariable),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 163, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", true, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		),
	}

	cnab240SegW = &RecordSpec{
		ID: "cnab240_seg_w", Name: "Detalhe — Segmento W (Informações Complementares / Tributos FGTS)", Badge: "3 SEG-W   ",
		Description: "Registro complementar aos Segmentos N e O contendo informações adicionais, FGTS ou dados fiscais.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "W", Width: 240,
		Fields: append(cnab240DetailPrefix("W"),
			fIDNum("complemento_registro", "Número Sequencial Registro Complementar", "Compl", 15, 15, false, false, "N023", "Sequência do registro complementar."),
			fAlpha("identificacao_info_compl", "Identifica o Uso das Informações Complementares", "IdInfo", 16, 16, false, false, "N024", "Indicador de uso das informações."),
			fAlpha("informacao_1", "Informação Complementar 1", "Info1", 17, 56, false, true, "N025", "Informação complementar 1."),
			fAlpha("informacao_2", "Informação Complementar 2", "Info2", 57, 96, false, false, "N025", "Informação complementar 2."),
			fAlpha("informacao_tributo", "Informação Complementar de Tributo (FGTS / Identificador / Lacre)", "InfoTrib", 97, 146, false, false, "N026", "Dados adicionais de tributo / FGTS."),
			fFiller("uso_febraban_1", "Reservado Uso FEBRABAN/CNAB", 147, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", true, "G059", "Até 5 códigos de ocorrência/rejeição (tabela FEBRABAN G059)."),
		),
	}

	cnab240SegZ = &RecordSpec{
		ID: "cnab240_seg_z", Name: "Detalhe — Segmento Z (Autenticação de Pagamento — Retorno)", Badge: "3 SEG-Z   ",
		Description: "Registro de Retorno de Pagamentos contendo código de autenticação bancária / controle bancário.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "Z", Width: 240,
		Fields: append(cnab240DetailPrefix("Z"),
			withSem(fAlpha("autenticacao_legislacao", "Autenticação para Atendimento à Legislação", "Autentic", 15, 78, true, true, "Z001", "Código de autenticação bancária do pagamento."), SemVariable),
			withSem(fAlpha("controle_bancario", "Autenticação Bancária / Protocolo", "Protoc", 79, 103, false, true, "Z002", "Número de controle / protocolo bancário."), SemVariable),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 104, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", false, "G059", "Códigos de ocorrência."),
		),
	}

	cnab240SegE = &RecordSpec{
		ID: "cnab240_seg_e", Name: "Detalhe — Segmento E (Extrato de Conta Corrente / Conciliação)", Badge: "3 SEG-E   ",
		Description: "Registro detalhe de lançamentos em extrato bancário para conciliação CNAB 240.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "E", Width: 240,
		Fields: append(cnab240DetailPrefix("E"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", false, false, "G005", "1 = CPF, 2 = CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", false, false, "G006", "CPF/CNPJ."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Código do convênio."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV", 58, 58, false, false, "G009", "DV."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Conta corrente."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV", 71, 71, false, false, "G011", "DV."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV", 72, 72, false, false, "G012", "DV."), SemOperator),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 73, 102, false, false, "G013", "Nome da empresa."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 103, 108, "G004"),
			fAlpha("natureza_lancamento", "Natureza do Lançamento", "Nat", 109, 111, false, false, "E006", "DPV=Disponível, SCR=Vinculado, SSR=Bloqueado, etc."),
			fIDNum("tipo_complemento", "Tipo de Complemento do Lançamento", "TpCompl", 112, 113, false, false, "E007", "00=Sem complemento, 01=Identificação origem."),
			fAlpha("complemento_lancamento", "Complemento do Lançamento", "Compl", 114, 133, false, false, "E008", "Complemento do lançamento."),
			withDomain(fEnum("identificacao_cpmf", "Identificação de Isenção CPMF", "CPMF", 134, 134, "", false, false, "E009", "S=Isento, N=Não isento."), map[string]string{"S": "Isento", "N": "Não Isento"}),
			fDate("data_contabil", "Data Contábil", "DtCont", 135, 142, FieldDateDDMMYYYY, false, false, "E010", "Data contábil."),
			fDate("data_lancamento", "Data do Lançamento", "DtLanc", 143, 150, FieldDateDDMMYYYY, true, true, "E011", "Data efetiva do lançamento."),
			fDec("valor_lancamento", "Valor do Lançamento", "Valor", 151, 168, 2, true, true, "E012", "Valor do lançamento."),
			withDomain(fEnum("tipo_lancamento", "Tipo do Lançamento (Débito/Crédito)", "D/C", 169, 169, "", true, true, "E013", "D = Débito, C = Crédito."), map[string]string{"D": "Débito", "C": "Crédito"}),
			fIDNum("categoria_lancamento", "Categoria do Lançamento", "Cat", 170, 172, false, false, "E014", "Categoria FEBRABAN do lançamento."),
			fAlpha("codigo_historico", "Código Histórico no Banco", "CodHist", 173, 176, false, false, "E015", "Código interno de histórico do banco."),
			fAlpha("descricao_historico", "Descrição do Histórico do Lançamento", "Histórico", 177, 201, false, true, "E016", "Descrição legível do lançamento."),
			withSem(fAlpha("numero_documento", "Número Documento / Complemento", "Doc", 202, 240, false, false, "E017", "Número do documento / complemento."), SemVariable),
		),
	}

	cnab240SegG = &RecordSpec{
		ID: "cnab240_seg_g", Name: "Detalhe — Segmento G (Alegação do Pagador / Captura de Títulos)", Badge: "3 SEG-G   ",
		Description: "Registro de Alegação do Pagador / Títulos Capturados em Cobrança (Segmento G).",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "G", Width: 240,
		Fields: append(cnab240DetailPrefix("G"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 16, 17, "movimento_cobranca_retorno", true, false, "C044", "Código de movimento."),
			FieldSpec{Key: "codigo_barras", Name: "Código de Barras", ShortLabel: "CodBarras", Start: 18, End: 61, Type: FieldBarcode, Important: true, Picture: "9(44)", FebrabanCode: "G063", Description: "Código de barras do título.", Semantic: SemVariable},
			fEnumNum("tipo_inscricao_cedente", "Tipo de Inscrição do Cedente", "TpCed", 62, 62, "tipo_inscricao_1", false, false, "G005", "1=CPF, 2=CNPJ."),
			fDoc("numero_inscricao_cedente", "Nº Inscrição do Cedente", "DocCed", 63, 77, "tipo_inscricao_cedente", false, false, "G006", "CPF/CNPJ do cedente."),
			fAlpha("nome_cedente", "Nome do Cedente", "Cedente", 78, 107, false, true, "G013", "Nome do cedente."),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 108, 115, FieldDateDDMMYYYY, false, true, "C012", "Data de vencimento."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 116, 130, 2, false, true, "G070", "Valor do título."),
			fDec("quantidade_moeda", "Quantidade da Moeda", "QtdMoeda", 131, 145, 5, false, false, "G041", "Quantidade da moeda."),
			fEnumNum("codigo_moeda", "Código da Moeda", "Moeda", 146, 147, "codigo_moeda_240", false, false, "G065", "09=Real."),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança", "Doc", 148, 162, false, false, "C011", "Número do documento."), SemVariable),
			fIDNum("agencia_cobradora", "Agência Cobradora", "AgCob", 163, 167, false, false, "C014", "Agência cobradora."),
			withSem(fAlpha("agencia_cobradora_dv", "DV Agência Cobradora", "DV", 168, 168, false, false, "G009", "DV."), SemOperator),
			fAlpha("praca_cobradora", "Praça Cobradora", "Praça", 169, 178, false, false, "C062", "Praça cobradora."),
			fEnumNum("codigo_carteira", "Código da Carteira", "Cart", 179, 179, "codigo_carteira_240", false, false, "C006", "Carteira."),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 180, 181, "especie_titulo_240", false, false, "C015", "Espécie do título."),
			fDate("data_emissao", "Data de Emissão do Título", "Emissão", 182, 189, FieldDateDDMMYYYY, false, false, "G071", "Data de emissão."),
			withMode(fDec("valor_juros", "Juros de Mora por Dia", "Juros", 190, 204, 2, false, false, "C020", "Juros de mora."), "codigo_juros"),
			fEnumNum("codigo_desconto_1", "Código do Desconto 1", "CdDesc", 205, 205, "codigo_desconto_240", false, false, "C021", "Código desconto."),
			fDate("data_desconto_1", "Data do Desconto 1", "DtDesc", 206, 213, FieldDateDDMMYYYY, false, false, "C022", "Data desconto."),
			withMode(fDec("valor_desconto_1", "Valor/Percentual Desconto 1", "Desc1", 214, 228, 2, false, false, "C023", "Valor desconto."), "codigo_desconto_1"),
			fEnumNum("codigo_protesto", "Código para Protesto", "Prot", 229, 229, "codigo_protesto_240", false, false, "C026", "Código protesto."),
			fNum("prazo_protesto", "Prazo para Protesto", "DiasPr", 230, 231, false, false, "C027", "Prazo protesto."),
			fDate("data_limite_pagamento", "Data Limite para Pagamento", "DtLim", 232, 239, FieldDateDDMMYYYY, false, false, "C063", "Data limite."),
			fEnumNum("codigo_juros", "Código Juros de Mora", "CdJur", 240, 240, "codigo_juros_240", false, false, "C018", "Código juros."),
		),
	}

	cnab240SegH = &RecordSpec{
		ID: "cnab240_seg_h", Name: "Detalhe — Segmento H (Complemento Alegação / Avalista)", Badge: "3 SEG-H   ",
		Description: "Registro complementar ao Segmento G com dados do avalista e descontos adicionais.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: "H", Width: 240,
		Fields: append(cnab240DetailPrefix("H"),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 15, 15, "G004"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 16, 17, "movimento_cobranca_retorno", true, false, "C044", "Código de movimento."),
			fEnumNum("tipo_inscricao_avalista", "Tipo de Inscrição Sacador/Avalista", "TpAval", 18, 18, "tipo_inscricao_1", false, false, "G005", "Tipo inscrição avalista."),
			fDoc("numero_inscricao_avalista", "Nº Inscrição Sacador/Avalista", "DocAval", 19, 33, "tipo_inscricao_avalista", false, false, "G006", "CPF/CNPJ avalista."),
			fAlpha("nome_avalista", "Nome do Sacador/Avalista", "Avalista", 34, 73, false, true, "G013", "Nome do avalista."),
			fEnumNum("codigo_desconto_2", "Código do Desconto 2", "CdDesc2", 74, 74, "codigo_desconto_240", false, false, "C021", "Desconto 2."),
			fDate("data_desconto_2", "Data do Desconto 2", "DtDesc2", 75, 82, FieldDateDDMMYYYY, false, false, "C022", "Data desconto 2."),
			withMode(fDec("valor_desconto_2", "Valor/Percentual Desconto 2", "Desc2", 83, 97, 2, false, false, "C023", "Valor desconto 2."), "codigo_desconto_2"),
			fEnumNum("codigo_desconto_3", "Código do Desconto 3", "CdDesc3", 98, 98, "codigo_desconto_240", false, false, "C021", "Desconto 3."),
			fDate("data_desconto_3", "Data do Desconto 3", "DtDesc3", 99, 106, FieldDateDDMMYYYY, false, false, "C022", "Data desconto 3."),
			withMode(fDec("valor_desconto_3", "Valor/Percentual Desconto 3", "Desc3", 107, 121, 2, false, false, "C023", "Valor desconto 3."), "codigo_desconto_3"),
			fEnumNum("codigo_multa", "Código da Multa", "CdMulta", 122, 122, "codigo_multa_240", false, false, "G073", "Código multa."),
			fDate("data_multa", "Data da Multa", "DtMulta", 123, 130, FieldDateDDMMYYYY, false, false, "G074", "Data multa."),
			withMode(fDec("valor_multa", "Valor/Percentual da Multa", "Multa", 131, 145, 2, false, false, "G075", "Valor multa."), "codigo_multa"),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 146, 160, 2, false, false, "G045", "Valor abatimento."),
			fAlpha("instrucao_1", "Informação 1 / Mensagem", "Msg1", 161, 200, false, true, "C037", "Informação 1."),
			fAlpha("instrucao_2", "Informação 2 / Mensagem", "Msg2", 201, 240, false, false, "C037", "Informação 2."),
		),
	}

	cnab240TrailerLoteCobranca = &RecordSpec{
		ID: "cnab240_trailer_lote_cobranca", Name: "Trailer de Lote — Cobrança", Badge: "5 TRL-COB ",
		Description: "Rodapé de lote de Cobrança CNAB 240 com totalizadores de registros e carteiras.",
		Layout:      LayoutCNAB240, RecordType: "5", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote encerrado."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "5", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 5 = Trailer de Lote."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 9, 17, "G004"),
			fNum("qtd_registros_lote", "Quantidade de Registros do Lote", "QtdReg", 18, 23, true, true, "G057", "Total de registros no lote (inclui Header 1, Detalhes 3 e Trailer 5)."),
			fNum("qtd_titulos_simples", "Quantidade de Títulos em Cobrança Simples", "QtdSimp", 24, 29, false, true, "C070", "Quantidade de títulos em cobrança simples."),
			fDec("valor_titulos_simples", "Valor Total dos Títulos em Cobrança Simples", "VlSimp", 30, 46, 2, false, true, "C071", "Somatório dos valores em cobrança simples."),
			fNum("qtd_titulos_vinculada", "Quantidade de Títulos em Cobrança Vinculada", "QtdVinc", 47, 52, false, false, "C070", "Quantidade em cobrança vinculada."),
			fDec("valor_titulos_vinculada", "Valor Total dos Títulos em Cobrança Vinculada", "VlVinc", 53, 69, 2, false, false, "C071", "Valor total em cobrança vinculada."),
			fNum("qtd_titulos_caucionada", "Quantidade de Títulos em Cobrança Caucionada", "QtdCauc", 70, 75, false, false, "C070", "Quantidade em cobrança caucionada."),
			fDec("valor_titulos_caucionada", "Valor Total dos Títulos em Cobrança Caucionada", "VlCauc", 76, 92, 2, false, false, "C071", "Valor total em cobrança caucionada."),
			fNum("qtd_titulos_descontada", "Quantidade de Títulos em Cobrança Descontada", "QtdDesc", 93, 98, false, false, "C070", "Quantidade em cobrança descontada."),
			fDec("valor_titulos_descontada", "Valor Total dos Títulos em Cobrança Descontada", "VlDesc", 99, 115, 2, false, false, "C071", "Valor total em cobrança descontada."),
			fAlpha("numero_aviso_lancamento", "Número do Aviso de Lançamento", "Aviso", 116, 123, false, false, "C072", "Número do aviso de lançamento."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 124, 240, "G004"),
		},
	}

	cnab240TrailerLotePagamentos = &RecordSpec{
		ID: "cnab240_trailer_lote_pagamentos", Name: "Trailer de Lote — Pagamentos", Badge: "5 TRL-PAG ",
		Description: "Rodapé de lote de Pagamentos CNAB 240 com somatório financeiro e contagem de registros.",
		Layout:      LayoutCNAB240, RecordType: "5", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote encerrado."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "5", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 5 = Trailer de Lote."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 9, 17, "G004"),
			fNum("qtd_registros_lote", "Quantidade de Registros do Lote", "QtdReg", 18, 23, true, true, "G057", "Total de registros no lote (inclui Header 1, Detalhes 3 e Trailer 5)."),
			fDec("somatoria_valores", "Somatória dos Valores", "Total", 24, 41, 2, true, true, "P007", "Somatória dos valores de pagamento do lote."),
			fDec("somatoria_qtd_moedas", "Somatória de Quantidade de Moedas", "QtdMoed", 42, 59, 5, false, false, "G058", "Somatória das quantidades de moeda."),
			fIDNum("numero_aviso_debito", "Número Aviso de Débito", "Aviso", 60, 65, false, false, "G066", "Número do aviso de débito."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 66, 230, "G004"),
			fMultiCode("ocorrencias", "Códigos das Ocorrências para Retorno", "Ocorr", 231, 240, "g059_ocorrencias", false, "G059", "Códigos de ocorrência."),
		},
	}

	cnab240TrailerLoteExtrato = &RecordSpec{
		ID: "cnab240_trailer_lote_extrato", Name: "Trailer de Lote — Extrato / Conciliação", Badge: "5 TRL-EXT ",
		Description: "Rodapé de lote de Extrato Bancário com saldo final, total de débitos e créditos.",
		Layout:      LayoutCNAB240, RecordType: "5", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "5", FieldIDNumeric, SemKeyword, "G003", "5 = Trailer de Lote."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 9, 17, "G004"),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição da Empresa", "TpInsc", 18, 18, "tipo_inscricao_1", false, false, "G005", "1=CPF, 2=CNPJ."),
			fDoc("numero_inscricao", "Número de Inscrição da Empresa", "CPF/CNPJ", 19, 32, "tipo_inscricao", false, false, "G006", "CPF/CNPJ."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio no Banco", "Convênio", 33, 52, false, false, "G007", "Convênio."), SemVariable),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 53, 57, false, false, "G008", "Agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DV", 58, 58, false, false, "G009", "DV."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 59, 70, false, false, "G010", "Conta."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DV", 71, 71, false, false, "G011", "DV."), SemOperator),
			withSem(fAlpha("agencia_conta_dv", "DV Agência/Conta", "DV", 72, 72, false, false, "G012", "DV."), SemOperator),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 73, 88, "G004"),
			fDec("valor_bloqueado_acima_24h", "Saldo Bloqueado Acima de 24h", "Bloq24+", 89, 106, 2, false, false, "E018", "Valor bloqueado > 24h."),
			fDec("limite_conta", "Limite da Conta", "Limite", 107, 124, 2, false, false, "E019", "Limite de cheque especial/conta."),
			fDec("valor_bloqueado_ate_24h", "Saldo Bloqueado Até 24h", "Bloq24", 125, 142, 2, false, false, "E020", "Valor bloqueado <= 24h."),
			fDate("data_saldo_final", "Data do Saldo Final", "DtFinal", 143, 150, FieldDateDDMMYYYY, false, true, "E021", "Data do saldo final."),
			fDec("valor_saldo_final", "Valor do Saldo Final", "SaldoFin", 151, 168, 2, false, true, "E022", "Valor do saldo final."),
			withDomain(fEnum("situacao_saldo_final", "Situação do Saldo Final", "Sit", 169, 169, "", false, false, "E023", "C=Credor, D=Devedor."), map[string]string{"C": "Credor", "D": "Devedor"}),
			withDomain(fEnum("status_saldo_final", "Posição do Saldo Final", "Pos", 170, 170, "", false, false, "E024", "P=Parcial, F=Final, I=Intra-dia."), map[string]string{"P": "Parcial", "F": "Final", "I": "Intra-dia"}),
			fNum("qtd_registros_lote", "Quantidade de Registros do Lote", "QtdReg", 171, 176, true, true, "G057", "Total de registros no lote."),
			fDec("somatoria_debitos", "Somatória dos Valores a Débito", "Débitos", 177, 194, 2, false, true, "E025", "Total de débitos do extrato."),
			fDec("somatoria_creditos", "Somatória dos Valores a Crédito", "Créditos", 195, 212, 2, false, true, "E026", "Total de créditos do extrato."),
			fFiller("uso_febraban_3", "Uso Exclusivo FEBRABAN/CNAB", 213, 240, "G004"),
		},
	}

	cnab240TrailerArquivo = &RecordSpec{
		ID: "cnab240_trailer_arquivo", Name: "Trailer de Arquivo", Badge: "9 TRL-ARQ ",
		Description: "Rodapé principal do arquivo CNAB 240 (Registro 9) com totais de lotes e registros.",
		Layout:      LayoutCNAB240, RecordType: "9", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fConst("lote_servico", "Lote de Serviço", "Lote", 4, 7, "9999", FieldIDNumeric, SemNamespace, "G002", "No Trailer de Arquivo deve ser sempre 9999."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "9", FieldIDNumeric, SemKeyword, "G003", "Tipo de registro: 9 = Trailer de Arquivo."),
			fFiller("uso_febraban_1", "Uso Exclusivo FEBRABAN/CNAB", 9, 17, "G004"),
			fNum("qtd_lotes_arquivo", "Quantidade de Lotes do Arquivo", "Lotes", 18, 23, true, true, "G049", "Total de lotes (registros tipo 1) no arquivo."),
			fNum("qtd_registros_arquivo", "Quantidade de Registros do Arquivo", "Registros", 24, 29, true, true, "G056", "Total geral de linhas/registros do arquivo (inclui Header 0 e Trailer 9)."),
			fNum("qtd_contas_conciliacao", "Quantidade de Contas para Conciliação (Lotes)", "Contas", 30, 35, false, false, "G037", "Utilizado apenas em arquivos de conciliação bancária."),
			fFiller("uso_febraban_2", "Uso Exclusivo FEBRABAN/CNAB", 36, 240, "G004"),
		},
	}

	cnab240RegInicialLote = &RecordSpec{
		ID: "cnab240_reg_inicial_lote", Name: "Registro Inicial de Lote (Tipo 2)", Badge: "2 INI-LOTE",
		Description: "Registro opcional de informações iniciais do lote CNAB 240.",
		Layout:      LayoutCNAB240, RecordType: "2", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "2", FieldIDNumeric, SemKeyword, "G003", "2 = Registro Inicial de Lote."),
			fAlpha("dados_iniciais_lote", "Dados Iniciais do Lote", "Dados", 9, 240, false, false, "G004", "Conteúdo específico do registro inicial de lote."),
		},
	}

	cnab240RegFinalLote = &RecordSpec{
		ID: "cnab240_reg_final_lote", Name: "Registro Final de Lote (Tipo 4)", Badge: "4 FIN-LOTE",
		Description: "Registro opcional de informações finais do lote CNAB 240.",
		Layout:      LayoutCNAB240, RecordType: "4", Width: 240,
		Fields: []FieldSpec{
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 1, 3, true, false, "G001"),
			fIDNum("lote_servico", "Lote de Serviço", "Lote", 4, 7, true, true, "G002", "Número do lote."),
			fConst("tipo_registro", "Tipo de Registro", "Reg", 8, 8, "4", FieldIDNumeric, SemKeyword, "G003", "4 = Registro Final de Lote."),
			fAlpha("dados_finais_lote", "Dados Finais do Lote", "Dados", 9, 240, false, false, "G004", "Conteúdo específico do registro final de lote."),
		},
	}
)

func cnab240GenericSegmentSpec(seg string) *RecordSpec {
	return &RecordSpec{
		ID: "cnab240_seg_" + strings.ToLower(seg), Name: "Detalhe — Segmento " + seg + " (Específico do Banco)", Badge: "3 SEG-" + seg + "   ",
		Description: "Registro detalhe CNAB 240 com segmento específico de instituição financeira.",
		Layout:      LayoutCNAB240, RecordType: "3", Segment: seg, Width: 240,
		Fields: append(cnab240DetailPrefix(seg),
			fAlpha("tipo_movimento_ou_branco", "Movimento / Uso FEBRABAN", "Mov", 15, 17, false, false, "G060", "Indicador de movimento ou uso FEBRABAN."),
			fAlpha("dados_segmento", "Dados do Segmento "+seg, "Dados", 18, 230, false, false, "", "Corpo de dados específico do segmento "+seg+"."),
			fMultiCode("ocorrencias", "Códigos de Ocorrência / Uso FEBRABAN", "Ocorr", 231, 240, "g059_ocorrencias", false, "G059", "Códigos de ocorrência ou uso reservado."),
		),
	}
}

func isCNPJShape14(s string) bool {
	if len(s) != 14 || IsAllZeros(s) {
		return false
	}
	for i := 0; i < 12; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	for i := 12; i < 14; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isItau14HeaderLote disambiguates Itaú 341's 14-digit CPF/CNPJ Header de Lote dialect (pos 19–32, convenio 33–52,
// agencia 53–57, conta 59–70, data_gravacao 191–198) from standard FEBRABAN 15-digit layout (pos 19–33, convenio 34–53,
// agencia 54–58, conta 60–71, data_gravacao 192–199) using multi-signal structural scoring so populated codigo_convenio,
// 1-digit typos, or partially-typed documents never misalign downstream columns.
func isItau14HeaderLote(n int, sub func(int, int) string, at func(int) rune) bool {
	if n < 33 {
		return false
	}
	tipo := at(17)
	if tipo != '1' && tipo != '2' {
		return false
	}
	scoreItau, scoreStd := 0, 0

	// Signal 1: Document shape (14-char pos 19–32 vs 15-char pos 19–33) + DV tie-breaker when exactly one is valid
	doc14 := sub(18, 32)
	doc15 := sub(18, 33)
	pos33 := at(32)
	if tipo == '2' {
		if isCNPJShape14(doc14) && (pos33 == ' ' || !IsAllDigits(doc15) || doc14[0] != '0') {
			scoreItau += 3
		} else if doc14[0] != '0' && pos33 == ' ' && strings.TrimSpace(doc14) != "" {
			// Partially-typed CNPJ with trailing spaces in 14-char slot
			scoreItau += 2
		}
		if doc15[0] == '0' && isCNPJShape14(doc15[1:]) {
			scoreStd += 3
		}
		v14 := ValidateCNPJ(doc14)
		v15 := doc15[0] == '0' && ValidateCNPJ(doc15[1:])
		if v14 && !v15 {
			scoreItau += 4
		} else if v15 && !v14 {
			scoreStd += 4
		}
	} else { // tipo == '1' (CPF)
		if strings.HasPrefix(doc14, "000") && !strings.HasPrefix(doc15, "0000") && (pos33 == ' ' || !IsAllDigits(doc15) || IsAllDigits(doc14)) {
			scoreItau += 3
		} else if strings.HasPrefix(doc14, "000") && pos33 == ' ' {
			scoreItau += 2
		}
		if strings.HasPrefix(doc15, "0000") && IsAllDigits(doc15) {
			scoreStd += 3
		}
		v14 := strings.HasPrefix(doc14, "000") && ValidateCPF(doc14[3:])
		v15 := strings.HasPrefix(doc15, "0000") && ValidateCPF(doc15[4:])
		if v14 && !v15 {
			scoreItau += 4
		} else if v15 && !v14 {
			scoreStd += 4
		}
	}

	// Signal 2: Agência (5 digits) & Conta (12 digits) alignment
	if n >= 71 {
		if IsAllDigits(sub(52, 57)) && IsAllDigits(sub(58, 70)) {
			scoreItau += 2
		}
		if IsAllDigits(sub(53, 58)) && IsAllDigits(sub(59, 71)) {
			scoreStd += 2
		}
	}

	// Signal 3: Data de Gravação (DDMMAAAA) at 191–198 vs 192–199
	if n >= 199 {
		if _, ok, empty := ParseDate(sub(190, 198), FieldDateDDMMYYYY, false); ok && !empty {
			scoreItau += 3
		}
		if _, ok, empty := ParseDate(sub(191, 199), FieldDateDDMMYYYY, false); ok && !empty {
			scoreStd += 3
		}
	}

	// Signal 4: Data do Crédito (DDMMAAAA or zeros) at 199–206 vs 200–207
	if n >= 207 {
		if _, ok, _ := ParseDate(sub(198, 206), FieldDateDDMMYYYY, false); ok {
			scoreItau++
		}
		if _, ok, _ := ParseDate(sub(199, 207), FieldDateDDMMYYYY, false); ok {
			scoreStd++
		}
	}

	return scoreItau > scoreStd
}

func isPaymentService240(svc string) bool {
	switch svc {
	case "10", "20", "22", "23", "30", "32", "33", "34", "50", "60", "70", "75", "77", "80", "90", "98":
		return true
	default:
		return false
	}
}

// MatchCNAB240Record selects the exact RecordSpec for a CNAB 240 line given direction, bank, active lot service & launch form.
func MatchCNAB240Record(line string, dir Direction, bankCode, lotService, lotForma string) *RecordSpec {
	ascii := isPureASCII(line)
	var runes []rune
	n := len(line)
	if !ascii {
		runes = []rune(line)
		n = len(runes)
	}
	if n < 8 {
		return nil
	}
	sub := func(start, end int) string {
		if ascii {
			return line[start:end]
		}
		return string(runes[start:end])
	}
	at := func(i int) rune {
		if ascii {
			return rune(line[i])
		}
		return runes[i]
	}

	regType := sub(7, 8)
	switch regType {
	case "0":
		return cnab240HeaderArquivo
	case "1":
		svc := ""
		if n >= 11 {
			svc = sub(9, 11)
		}
		switch {
		case svc == "01" || svc == "03" || svc == "29":
			if bankCode == "341" && isItau14HeaderLote(n, sub, at) {
				return cnab240HeaderLoteCobrancaItau
			}
			return cnab240HeaderLoteCobranca
		case svc == "04" || svc == "07":
			return cnab240HeaderLoteExtrato
		case isPaymentService240(svc):
			return cnab240HeaderLotePagamentos
		default:
			return cnab240HeaderLoteGenerico
		}
	case "2":
		return cnab240RegInicialLote
	case "4":
		return cnab240RegFinalLote
	case "3":
		if n < 14 {
			return nil
		}
		seg := strings.ToUpper(sub(13, 14))
		switch seg {
		case "P":
			return cnab240SegP
		case "Q":
			return cnab240SegQ
		case "R":
			return cnab240SegR
		case "S":
			if n >= 18 && (at(17) == '1' || at(17) == '2') {
				return cnab240SegSTipo12
			}
			return cnab240SegS
		case "T":
			return cnab240SegT
		case "U":
			return cnab240SegU
		case "Y":
			if n >= 19 && sub(17, 19) == "03" {
				return cnab240SegY03Pix
			}
			if dir == DirectionRetorno {
				return cnab240SegYRetorno
			}
			return cnab240SegY
		case "A":
			return cnab240SegA
		case "B":
			if lotForma == "45" {
				return cnab240SegBPix
			}
			// Detect Pix Segmento B by initiation code at pos 15-16 (01..05) followed by space at pos 17
			if n >= 17 && at(16) == ' ' {
				inic := sub(14, 16)
				if inic == "01" || inic == "02" || inic == "03" || inic == "04" || inic == "05" {
					return cnab240SegBPix
				}
			}
			return cnab240SegB
		case "C":
			return cnab240SegC
		case "J":
			if n >= 19 && sub(17, 19) == "52" &&
				(at(14) == ' ' || !IsAllDigits(sub(17, min(n, 61)))) {
				if lotForma == "47" {
					return cnab240SegJ52Pix
				}
				return cnab240SegJ52
			}
			return cnab240SegJ
		case "N":
			return cnab240SegN
		case "O":
			return cnab240SegO
		case "W":
			return cnab240SegW
		case "Z":
			return cnab240SegZ
		case "E":
			return cnab240SegE
		case "G":
			return cnab240SegG
		case "H":
			return cnab240SegH
		default:
			return cnab240GenericSegmentSpec(seg)
		}
	case "5":
		switch {
		case lotService == "01" || lotService == "03" || lotService == "29":
			return cnab240TrailerLoteCobranca
		case lotService == "04" || lotService == "07":
			return cnab240TrailerLoteExtrato
		default:
			return cnab240TrailerLotePagamentos
		}
	case "9":
		return cnab240TrailerArquivo
	default:
		return nil
	}
}

// AllCNAB240Specs returns all static CNAB 240 specs (used for invariant verification tests).
func AllCNAB240Specs() []*RecordSpec {
	return []*RecordSpec{
		cnab240HeaderArquivo,
		cnab240HeaderLoteCobranca,
		cnab240HeaderLoteCobrancaItau,
		cnab240HeaderLotePagamentos,
		cnab240HeaderLoteGenerico,
		cnab240HeaderLoteExtrato,
		cnab240RegInicialLote,
		cnab240RegFinalLote,
		cnab240SegP, cnab240SegQ, cnab240SegR, cnab240SegS, cnab240SegSTipo12,
		cnab240SegT, cnab240SegU, cnab240SegY, cnab240SegYRetorno, cnab240SegY03Pix,
		cnab240SegA, cnab240SegB, cnab240SegBPix, cnab240SegC,
		cnab240SegJ, cnab240SegJ52, cnab240SegJ52Pix, cnab240SegN, cnab240SegO,
		cnab240SegW, cnab240SegZ, cnab240SegE, cnab240SegG, cnab240SegH,
		cnab240TrailerLoteCobranca,
		cnab240TrailerLotePagamentos,
		cnab240TrailerLoteExtrato,
		cnab240TrailerArquivo,
	}
}
