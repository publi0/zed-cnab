package cnab

// CNAB 400 specifications:
// - Dedicated Remessa & Retorno specs: Itaú (341), Bradesco (237), Banco do Brasil (001 — Tipo 1 e Tipo 7).
// - Dedicated Remessa & Trailer specs: Santander (033).
// - Dedicated Header specs: Sicredi (748), Sicoob (756).
// - Honest FEBRABAN Genérico fallback for other banks (e.g., Caixa 104, bancos regionais),
//   plus complementary records (2 Mensagem, 3 Rateio, 4 Pix QR Code, 5 Complemento).

var (
	cnab400HeaderRemessaGeneric = &RecordSpec{
		ID: "cnab400_header_remessa_generic", Name: "Header de Arquivo — Remessa (CNAB 400)", Badge: "0 HDR-REM ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 (padrão Itaú 341 / FEBRABAN Genérico).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header de Arquivo."),
			fEnumNum("tipo_operacao", "Tipo de Operação", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa, 2 = Retorno."),
			fAlpha("literal_remessa", "Identificação por Extenso (REMESSA)", "Literal", 3, 9, true, false, "", "Literal REMESSA (ou TESTE)."),
			fIDNum("codigo_servico", "Código do Tipo de Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Identificação por Extenso do Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 27, 30, false, false, "", "Agência (4 dígitos)."),
			fIDNum("zeros_1", "Complemento de Registro (Zeros)", "Zeros", 31, 32, false, false, "", "Zeros."),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 33, 37, false, false, "", "Número da conta corrente (5 dígitos)."),
			withSem(fIDNum("conta_dv", "DAC / Dígito Verificador da Conta", "DAC", 38, 38, false, false, "", "Dígito verificador."), SemOperator),
			fFiller("brancos_1", "Complemento de Registro (Brancos)", 39, 46, ""),
			fAlpha("nome_empresa", "Nome da Empresa Beneficiária", "Empresa", 47, 76, true, true, "", "Razão social da empresa."),
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco por Extenso", "NomeBco", 80, 94, false, false, "", "Nome do banco."),
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "Data de geração (DDMMAA)."),
			fFiller("brancos_2", "Complemento de Registro (Brancos / Dados do Banco)", 101, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Número sequencial da linha no arquivo (000001)."),
		},
	}

	cnab400HeaderRemessaBradesco = &RecordSpec{
		ID: "cnab400_header_remessa_237", Name: "Header de Arquivo — Remessa Bradesco (237)", Badge: "0 HDR-237 ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 específico do Banco Bradesco (237).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Identificação do Arquivo Remessa", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa."),
			fAlpha("literal_remessa", "Literal Remessa", "Literal", 3, 9, true, false, "", "REMESSA."),
			fIDNum("codigo_servico", "Código de Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			withSem(fIDNum("codigo_empresa", "Código da Empresa no Bradesco", "CodEmp", 27, 46, true, true, "", "Código fornecido pelo Bradesco (20 dígitos)."), SemVariable),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 47, 76, true, true, "", "Razão social da empresa."),
			fBank("codigo_banco", "Número do Bradesco na Câmara de Compensação", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco por Extenso", "NomeBco", 80, 94, false, false, "", "BRADESCO."),
			fDate("data_geracao", "Data da Gravação do Arquivo", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "Data de geração (DDMMAA)."),
			fFiller("brancos_1", "Brancos", 101, 108, ""),
			fAlpha("identificacao_sistema", "Identificação do Sistema", "Sist", 109, 110, false, false, "", "MX."),
			fIDNum("numero_sequencial_remessa", "Nº Sequencial de Remessa", "SeqRem", 111, 117, true, true, "", "Número sequencial da remessa."),
			fFiller("brancos_2", "Brancos", 118, 394, ""),
			fNum("numero_sequencial", "Nº Sequencial do Registro de Um em Um", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRemessaBB = &RecordSpec{
		ID: "cnab400_header_remessa_001", Name: "Header de Arquivo — Remessa Banco do Brasil (001)", Badge: "0 HDR-001 ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 específico do Banco do Brasil (001).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Tipo de Operação", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa."),
			fAlpha("literal_remessa", "Identificação por Extenso do Movimento", "Literal", 3, 9, true, false, "", "REMESSA ou TESTE."),
			fIDNum("codigo_servico", "Identificação do Tipo de Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Identificação por Extenso do Tipo de Serviço", "LitServ", 12, 19, true, false, "", "COBRANCA."),
			fFiller("brancos_1", "Complemento do Registro", 20, 26, ""),
			fIDNum("agencia", "Prefixo da Agência", "Ag", 27, 30, true, false, "", "Prefixo da agência."),
			withSem(fAlpha("agencia_dv", "Dígito Verificador da Agência", "DVAg", 31, 31, false, false, "", "DV da agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente do Cedente", "Conta", 32, 39, true, false, "", "Conta corrente (8 dígitos)."),
			withSem(fAlpha("conta_dv", "Dígito Verificador da Conta", "DVCta", 40, 40, false, false, "", "DV da conta."), SemOperator),
			fIDNum("zeros_1", "Complemento do Registro (000000)", "Zeros", 41, 46, false, false, "", "Zeros."),
			fAlpha("nome_empresa", "Nome do Cedente", "Empresa", 47, 76, true, true, "", "Nome da empresa."),
			fBank("codigo_banco", "Código do Banco (001)", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco", "NomeBco", 80, 94, false, false, "", "BANCODOBRASIL."),
			fDate("data_geracao", "Data da Gravação", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fIDNum("numero_sequencial_remessa", "Sequencial da Remessa", "SeqRem", 101, 107, true, true, "", "Número sequencial da remessa."),
			fFiller("brancos_2", "Complemento do Registro", 108, 129, ""),
			withSem(fIDNum("numero_convenio", "Número do Convênio Líder (7 dígitos)", "Convênio", 130, 136, false, true, "", "Convênio de 7 posições no BB."), SemVariable),
			fFiller("brancos_3", "Complemento do Registro", 137, 394, ""),
			fNum("numero_sequencial", "Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRemessaSantander = &RecordSpec{
		ID: "cnab400_header_remessa_033", Name: "Header de Arquivo — Remessa Santander (033)", Badge: "0 HDR-033 ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 específico do Banco Santander (033).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Código do Registro", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Código da Remessa", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa."),
			fAlpha("literal_remessa", "Literal de Transmissão", "Literal", 3, 9, true, false, "", "REMESSA."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal de Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			withSem(fAlpha("codigo_transmissao", "Código de Transmissão Santander", "CodTrans", 27, 46, true, true, "", "Código de transmissão fornecido pelo Santander (20 chars)."), SemVariable),
			fAlpha("nome_empresa", "Nome do Beneficiário", "Empresa", 47, 76, true, true, "", "Razão social."),
			fBank("codigo_banco", "Código do Banco (033)", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco", "NomeBco", 80, 94, false, false, "", "SANTANDER."),
			fDate("data_geracao", "Data de Gravação", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fIDNum("zeros_1", "Zeros", "Zeros", 101, 116, false, false, "", "Zeros."),
			fAlpha("mensagem_1", "Mensagem 1", "Msg1", 117, 163, false, false, "", "Mensagem 1."),
			fAlpha("mensagem_2", "Mensagem 2", "Msg2", 164, 210, false, false, "", "Mensagem 2."),
			fAlpha("mensagem_3", "Mensagem 3", "Msg3", 211, 257, false, false, "", "Mensagem 3."),
			fAlpha("mensagem_4", "Mensagem 4", "Msg4", 258, 304, false, false, "", "Mensagem 4."),
			fAlpha("mensagem_5", "Mensagem 5", "Msg5", 305, 351, false, false, "", "Mensagem 5."),
			fFiller("brancos_1", "Brancos", 352, 391, ""),
			fIDNum("versao_remessa", "Número da Versão da Remessa", "Versão", 392, 394, false, false, "", "Opcional."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRemessaSicredi = &RecordSpec{
		ID: "cnab400_header_remessa_748", Name: "Header de Arquivo — Remessa Sicredi (748)", Badge: "0 HDR-748 ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 do Banco Sicredi (748 — data AAAAMMDD em 95–102).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Identificação do Arquivo Remessa", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa."),
			fAlpha("literal_remessa", "Literal Remessa", "Literal", 3, 9, true, false, "", "REMESSA."),
			fIDNum("codigo_servico", "Código de Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			withSem(fIDNum("codigo_beneficiario", "Código do Beneficiário", "CodBen", 27, 31, true, true, "", "Código do beneficiário no Sicredi (5 dígitos)."), SemVariable),
			fDoc("cpf_cnpj_beneficiario", "CPF/CNPJ do Beneficiário", "DocBen", 32, 45, "", false, true, "", "CPF ou CNPJ do beneficiário."),
			fFiller("brancos_1", "Brancos", 46, 76, ""),
			fBank("codigo_banco", "Número do Sicredi (748)", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Literal SICREDI", "NomeBco", 80, 94, false, false, "", "SICREDI."),
			fDate("data_geracao", "Data de Gravação do Arquivo (AAAAMMDD)", "Data", 95, 102, FieldDateYYYYMMDD, true, true, "", "Data no formato AAAAMMDD (exclusivo Sicredi)."),
			fFiller("brancos_2", "Brancos", 103, 110, ""),
			fIDNum("numero_remessa", "Número da Remessa", "SeqRem", 111, 117, true, true, "", "Número sequencial da remessa."),
			fFiller("brancos_3", "Brancos", 118, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRemessaSicoob = &RecordSpec{
		ID: "cnab400_header_remessa_756", Name: "Header de Arquivo — Remessa Sicoob (756)", Badge: "0 HDR-756 ",
		Description: "Cabeçalho de arquivo Remessa CNAB 400 do Banco Cooperativo Sicoob (756).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Tipo de Operação", "Oper", 2, 2, "remessa_retorno", true, true, "", "1 = Remessa."),
			fAlpha("literal_remessa", "Literal Remessa", "Literal", 3, 9, true, false, "", "REMESSA."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal Serviço", "LitServ", 12, 19, true, false, "", "COBRANÇA."),
			fFiller("brancos_1", "Complemento", 20, 26, ""),
			fIDNum("cooperativa", "Prefixo da Cooperativa", "Coop", 27, 30, true, false, "", "Prefixo da cooperativa."),
			withSem(fAlpha("cooperativa_dv", "Dígito Verificador do Prefixo", "DV", 31, 31, false, false, "", "DV cooperativa."), SemOperator),
			withSem(fIDNum("codigo_cliente", "Código do Cliente / Beneficiário", "CodCli", 32, 39, true, true, "", "Código do beneficiário no Sicoob."), SemVariable),
			withSem(fAlpha("codigo_cliente_dv", "DV do Código do Cliente", "DVCli", 40, 40, false, false, "", "DV cliente."), SemOperator),
			fIDNum("convenio_lider", "Número do Convênio Líder (Brancos/Zeros)", "Conv", 41, 46, false, false, "", "Brancos ou zeros."),
			fAlpha("nome_empresa", "Nome do Beneficiário", "Empresa", 47, 76, true, true, "", "Razão social."),
			fBank("codigo_banco", "Código do Banco (756)", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco", "NomeBco", 80, 94, false, false, "", "BANCOOBCED."),
			fDate("data_geracao", "Data de Gravação", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fIDNum("numero_sequencial_remessa", "Sequencial da Remessa", "SeqRem", 101, 107, true, true, "", "Número sequencial."),
			fFiller("brancos_2", "Complemento do Registro", 108, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRetornoItau = &RecordSpec{
		ID: "cnab400_header_retorno_341", Name: "Header de Arquivo — Retorno Itaú (341)", Badge: "0 HDR-RET ",
		Description: "Cabeçalho de arquivo Retorno CNAB 400 do Itaú (341 — data crédito em 114–119).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Código de Retorno", "Oper", 2, 2, "remessa_retorno", true, true, "", "2 = Retorno."),
			fAlpha("literal_retorno", "Literal de Retorno", "Literal", 3, 9, true, false, "", "RETORNO."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal de Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 27, 30, false, false, "", "Agência."),
			fIDNum("zeros_1", "Zeros", "Zeros", 31, 32, false, false, "", "Zeros."),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 33, 37, false, false, "", "Conta."),
			withSem(fIDNum("conta_dv", "DAC da Agência/Conta", "DAC", 38, 38, false, false, "", "DAC."), SemOperator),
			fFiller("brancos_1", "Brancos", 39, 46, ""),
			fAlpha("nome_empresa", "Nome da Empresa Beneficiária", "Empresa", 47, 76, true, true, "", "Nome da empresa."),
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco por Extenso", "NomeBco", 80, 94, false, false, "", "BANCO ITAU SA."),
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fIDNum("densidade", "Densidade de Gravação", "Dens", 101, 105, false, false, "", "01600."),
			fAlpha("unidade_densidade", "Unidade de Densidade", "Unid", 106, 108, false, false, "", "BPI."),
			fIDNum("numero_aviso_bancario", "Nº Sequencial do Arquivo Retorno", "SeqRet", 109, 113, false, true, "", "Sequencial do retorno."),
			fDate("data_credito", "Data do Crédito", "DtCréd", 114, 119, FieldDateDDMMYY, false, true, "", "Data de crédito dos valores (Itaú pos. 114–119)."),
			fFiller("brancos_2", "Complemento do Registro", 120, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRetornoBradesco = &RecordSpec{
		ID: "cnab400_header_retorno_237", Name: "Header de Arquivo — Retorno Bradesco (237)", Badge: "0 HDR-RET ",
		Description: "Cabeçalho de arquivo Retorno CNAB 400 do Bradesco (237 — data crédito em 380–385).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Código de Retorno", "Oper", 2, 2, "remessa_retorno", true, true, "", "2 = Retorno."),
			fAlpha("literal_retorno", "Literal de Retorno", "Literal", 3, 9, true, false, "", "RETORNO."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal de Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			withSem(fIDNum("codigo_empresa", "Código da Empresa no Bradesco", "CodEmp", 27, 46, false, true, "", "Código da empresa."), SemVariable),
			fAlpha("nome_empresa", "Nome da Empresa por Extenso", "Empresa", 47, 76, true, true, "", "Razão social."),
			fBank("codigo_banco", "Número do Bradesco (237)", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco por Extenso", "NomeBco", 80, 94, false, false, "", "BRADESCO."),
			fDate("data_geracao", "Data da Gravação do Arquivo", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fIDNum("densidade", "Densidade de Gravação", "Dens", 101, 108, false, false, "", "01600000."),
			fIDNum("numero_aviso_bancario", "Nº Aviso Bancário", "Aviso", 109, 113, false, true, "", "Número do aviso bancário."),
			fFiller("brancos_1", "Brancos", 114, 379, ""),
			fDate("data_credito", "Data do Crédito", "DtCréd", 380, 385, FieldDateDDMMYY, false, true, "", "Data do crédito (Bradesco pos. 380–385)."),
			fFiller("brancos_2", "Brancos", 386, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400HeaderRetornoGeneric = &RecordSpec{
		ID: "cnab400_header_retorno_generic", Name: "Header de Arquivo — Retorno (CNAB 400 Genérico)", Badge: "0 HDR-RET ",
		Description: "Cabeçalho genérico de arquivo Retorno CNAB 400 (BB / Santander / Outros bancos).",
		Layout:      LayoutCNAB400, RecordType: "0", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Header", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "", "0 = Header."),
			fEnumNum("tipo_operacao", "Código de Retorno", "Oper", 2, 2, "remessa_retorno", true, true, "", "2 = Retorno."),
			fAlpha("literal_retorno", "Literal de Retorno", "Literal", 3, 9, true, false, "", "RETORNO."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "", "01 = Cobrança."),
			fAlpha("literal_servico", "Literal de Serviço", "LitServ", 12, 26, true, false, "", "COBRANCA."),
			withSem(fAlpha("identificacao_empresa", "Identificação da Empresa no Banco (Agência/Conta/Convênio)", "IdEmp", 27, 46, false, false, "", "Agência, conta e convênio conforme banco."), SemNamespace),
			fAlpha("nome_empresa", "Nome da Empresa Beneficiária", "Empresa", 47, 76, true, true, "", "Nome da empresa."),
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 77, 79, true, true, ""),
			fAlpha("nome_banco", "Nome do Banco por Extenso", "NomeBco", 80, 94, false, false, "", "Nome do banco."),
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 95, 100, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fAlpha("complemento_banco", "Sequencial Retorno / Densidade / Dados do Banco", "ComplBco", 101, 394, false, false, "", "Dados específicos de cabeçalho conforme manual do banco."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "000001."),
		},
	}

	cnab400DetalheRemessaItau = &RecordSpec{
		ID: "cnab400_detalhe_remessa_341", Name: "Detalhe — Remessa Cobrança (Itaú 341 / Padrão CNAB 400)", Badge: "1 DET-REM ",
		Description: "Registro Detalhe Tipo 1 de Remessa CNAB 400 (padrão Itaú 341 / FEBRABAN Genérico).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Registro Detalhe."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição da Empresa", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "Nº de Inscrição da Empresa (CPF/CNPJ)", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF ou CNPJ do beneficiário."),
			fIDNum("agencia", "Agência Mantenedora da Conta", "Ag", 18, 21, false, false, "", "Agência."),
			fIDNum("zeros_1", "Zeros", "Zeros", 22, 23, false, false, "", "Zeros."),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 24, 28, false, false, "", "Conta corrente."),
			withSem(fIDNum("conta_dv", "DAC da Agência/Conta", "DAC", 29, 29, false, false, "", "Dígito verificador."), SemOperator),
			fFiller("brancos_1", "Brancos", 30, 33, ""),
			fIDNum("instrucao_alegacao", "Código da Instrução / Alegação", "InstrAl", 34, 37, false, false, "", "Instrução a ser cancelada."),
			withSem(fAlpha("uso_empresa", "Identificação do Título na Empresa (Uso Empresa)", "UsoEmp", 38, 62, false, false, "", "Controle interno da empresa."), SemVariable),
			withSem(fIDNum("nosso_numero", "Identificação do Título no Banco (Nosso Número)", "NossoNº", 63, 70, true, true, "", "Nosso Número (8 dígitos no Itaú)."), SemVariable),
			fDec("qtde_moeda", "Quantidade de Moeda Variável", "QtdMoed", 71, 83, 5, false, false, "", "Quantidade de moeda."),
			fIDNum("numero_carteira", "Número da Carteira no Banco", "Cart", 84, 86, true, false, "", "Ex: 109 (Itaú Direta Eletrônica)."),
			fAlpha("uso_banco", "Identificação da Operação no Banco", "UsoBco", 87, 107, false, false, "", "Uso do banco."),
			fAlpha("codigo_carteira", "Código da Carteira", "CdCart", 108, 108, false, false, "", "I = Direta, etc."),
			fEnumNum("codigo_ocorrencia", "Código de Ocorrência (Movimento)", "Ocorr", 109, 110, "movimento_cobranca_remessa", true, true, "", "01 = Remessa/Entrada, 02 = Pedido de Baixa, etc."),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança (Seu Número)", "Doc", 111, 120, false, true, "", "Número do documento."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 121, 126, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 127, 139, 2, true, true, "", "Valor do boleto (11 inteiros + 2 decimais)."),
			fBank("codigo_banco", "Número do Banco na Compensação", "Banco", 140, 142, true, false, ""),
			fIDNum("agencia_cobradora", "Agência Cobradora", "AgCob", 143, 147, false, false, "", "Agência onde o título será cobrado (zeros na remessa)."),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 148, 149, "especie_titulo_400", false, false, "", "01 = DM (Duplicata Mercantil), 02 = NP, 05 = RC, etc."),
			fEnum("aceite", "Identificação de Título Aceito/Não Aceito", "Ac", 150, 150, "aceite", false, false, "", "A = Aceite, N = Não Aceite."),
			fDate("data_emissao", "Data de Emissão do Título", "Emiss", 151, 156, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fAlpha("instrucao_1", "1ª Instrução de Cobrança", "Inst1", 157, 158, false, false, "", "Primeira instrução."),
			fAlpha("instrucao_2", "2ª Instrução de Cobrança", "Inst2", 159, 160, false, false, "", "Segunda instrução."),
			fDec("juros_um_dia", "Valor de Mora por Dia de Atraso", "Juros", 161, 173, 2, false, false, "", "Juros diários."),
			fDate("data_desconto", "Data Limite para Concessão de Desconto", "DtDesc", 174, 179, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fDec("valor_desconto", "Valor do Desconto a ser Concedido", "Desc", 180, 192, 2, false, false, "", "Valor do desconto."),
			fDec("valor_iof", "Valor do IOF", "IOF", 193, 205, 2, false, false, "", "Valor do IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 206, 218, 2, false, false, "", "Valor do abatimento."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 219, 220, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº de Inscrição do Pagador (CPF/CNPJ)", "CPF/CNPJ", 221, 234, "tipo_inscricao_pagador", true, true, "", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 235, 264, true, true, "", "Nome do pagador (30 chars)."),
			fFiller("brancos_2", "Complemento de Registro (Brancos)", 265, 274, ""),
			fAlpha("logradouro_pagador", "Rua, Número e Complemento do Pagador", "End", 275, 314, false, false, "", "Endereço do pagador."),
			fAlpha("bairro_pagador", "Bairro do Pagador", "Bairro", 315, 326, false, false, "", "Bairro."),
			fCEP("cep_pagador", "CEP do Pagador", "CEP", 327, 334, false, false, "", "CEP (8 dígitos)."),
			fAlpha("cidade_pagador", "Cidade do Pagador", "Cidade", 335, 349, false, false, "", "Cidade."),
			fAlpha("uf_pagador", "Estado (UF) do Pagador", "UF", 350, 351, false, false, "", "UF."),
			fAlpha("sacador_avalista", "Nome do Sacador ou Avalista", "Avalista", 352, 381, false, false, "", "Sacador/Avalista."),
			fFiller("brancos_3", "Complemento de Registro (Brancos)", 382, 385, ""),
			fDate("data_mora", "Data de Mora", "DtMora", 386, 391, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fNum("prazo_dias", "Quantidade de Dias (Protesto/Baixa)", "Prazo", 392, 393, false, false, "", "Prazo em dias."),
			fFiller("brancos_4", "Complemento de Registro (Brancos)", 394, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro no arquivo."),
		},
	}

	cnab400DetalheRemessaGeneric = &RecordSpec{
		ID: "cnab400_detalhe_remessa_generic", Name: "Detalhe — Remessa Cobrança (CNAB 400 Genérico)", Badge: "1 DET-GEN ",
		Description: "Registro Detalhe Tipo 1 de Remessa CNAB 400 (layout FEBRABAN genérico para bancos sem especificação própria).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
	}

	cnab400DetalheRemessaBradesco = &RecordSpec{
		ID: "cnab400_detalhe_remessa_237", Name: "Detalhe — Remessa Cobrança Bradesco (237)", Badge: "1 DET-237 ",
		Description: "Registro Detalhe Tipo 1 de Remessa CNAB 400 específico do Banco Bradesco (237).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Registro Transação."),
			fIDNum("agencia_debito", "Agência de Débito (Opcional)", "AgDeb", 2, 6, false, false, "", "Agência para débito automático."),
			withSem(fAlpha("agencia_debito_dv", "Dígito da Agência de Débito", "DV", 7, 7, false, false, "", "DV."), SemOperator),
			fIDNum("razao_conta", "Razão da Conta Corrente (Opcional)", "Razão", 8, 12, false, false, "", "Razão da conta."),
			fIDNum("conta_debito", "Conta Corrente (Opcional)", "CtaDeb", 13, 19, false, false, "", "Conta de débito."),
			withSem(fAlpha("conta_debito_dv", "Dígito da Conta Corrente", "DV", 20, 20, false, false, "", "DV."), SemOperator),
			withSem(fAlpha("identificacao_empresa_banco", "Identificação da Empresa Beneficiária (Zero + Carteira + Agência + Conta)", "IdBenef", 21, 37, true, false, "", "0 + CCC + AAAAA + CCCCCCC + D."), SemNamespace),
			withSem(fAlpha("uso_empresa", "Nº Controle do Participante", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			fBank("codigo_banco_debito", "Código do Banco a ser Debitado na Compensação", "BcoDeb", 63, 65, false, false, ""),
			withDomain(fEnumNum("campo_multa", "Campo de Multa", "IndMul", 66, 66, "", false, false, "", "0 = Sem Multa, 2 = Considera Percentual de Multa."), map[string]string{"0": "Sem Multa", "2": "Percentual de Multa"}),
			fPct("percentual_multa", "Percentual de Multa", "Multa%", 67, 70, 2, false, false, "", "Percentual de multa (ex: 0200 = 2,00%)."),
			withSem(fIDNum("nosso_numero", "Identificação do Título no Banco (Nosso Número)", "NossoNº", 71, 81, true, true, "", "Nosso Número Bradesco (11 dígitos)."), SemVariable),
			withSem(fAlpha("nosso_numero_dv", "Dígito de Autoconferência do Nosso Número", "DV-NN", 82, 82, false, false, "", "DV do Nosso Número (0–9 ou P)."), SemOperator),
			fDec("desconto_bonificacao_dia", "Desconto Bonificação por Dia", "Bonif", 83, 92, 2, false, false, "", "Desconto bonificação."),
			fIDNum("condicao_emissao", "Condição para Emissão da Papeleta", "Emiss", 93, 93, false, false, "", "1 = Banco Emite, 2 = Cliente Emite."),
			fAlpha("ident_debito_auto", "Identifica se Emite Boleto para Débito Automático", "DebAut", 94, 94, false, false, "", "N = Não registra débito automático."),
			fFiller("identificacao_operacao", "Identificação da Operação do Banco (Brancos)", 95, 104, ""),
			fAlpha("indicador_rateio", "Indicador Rateio de Crédito", "Rateio", 105, 105, false, false, "", "R = Rateio."),
			fIDNum("enderecamento_aviso", "Endereçamento para Aviso do Débito Automático", "Aviso", 106, 106, false, false, "", "Aviso débito."),
			fAlpha("quantidade_pagamentos", "Quantidade Possível de Pagamentos", "QtdPag", 107, 108, false, false, "", "Quantidade de pagamentos."),
			fEnumNum("codigo_ocorrencia", "Identificação da Ocorrência", "Ocorr", 109, 110, "movimento_cobranca_remessa", true, true, "", "01 = Remessa, 02 = Baixa, etc."),
			withSem(fAlpha("numero_documento", "Nº do Documento", "Doc", 111, 120, false, true, "", "Número do documento."), SemVariable),
			fDueDate("data_vencimento", "Data do Vencimento do Título", "Venc", 121, 126, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor do Título", "Valor", 127, 139, 2, true, true, "", "Valor nominal do boleto."),
			fBank("codigo_banco", "Banco Encarregado da Cobrança", "Banco", 140, 142, false, false, ""),
			fIDNum("agencia_depositaria", "Agência Depositária", "AgDep", 143, 147, false, false, "", "00000."),
			fEnumNum("especie_titulo", "Espécie de Título", "Esp", 148, 149, "especie_titulo_400", false, false, "", "01 = Duplicata Mercantil, 02 = Nota Promissória, etc."),
			fEnum("aceite", "Identificação (Sempre N)", "Ac", 150, 150, "aceite", false, false, "", "N."),
			fDate("data_emissao", "Data da Emissão do Título", "Emiss", 151, 156, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fAlpha("instrucao_1", "1ª Instrução", "Inst1", 157, 158, false, false, "", "1ª instrução."),
			fAlpha("instrucao_2", "2ª Instrução", "Inst2", 159, 160, false, false, "", "2ª instrução."),
			fDec("juros_um_dia", "Valor a ser Cobrado por Dia de Atraso", "Juros", 161, 173, 2, false, false, "", "Juros diários."),
			fDate("data_desconto", "Data Limite para Concessão de Desconto", "DtDesc", 174, 179, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fDec("valor_desconto", "Valor do Desconto", "Desc", 180, 192, 2, false, false, "", "Valor do desconto."),
			fDec("valor_iof", "Valor do IOF", "IOF", 193, 205, 2, false, false, "", "Valor do IOF."),
			fDec("valor_abatimento", "Valor do Abatimento a ser Concedido", "Abat", 206, 218, 2, false, false, "", "Abatimento."),
			fEnumNum("tipo_inscricao_pagador", "Identificação do Tipo de Inscrição do Pagador", "TpPag", 219, 220, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº Inscrição do Pagador (CPF/CNPJ)", "CPF/CNPJ", 221, 234, "tipo_inscricao_pagador", true, true, "", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 235, 274, true, true, "", "Nome do pagador (40 chars no Bradesco)."),
			fAlpha("logradouro_pagador", "Endereço Completo do Pagador", "End", 275, 314, false, false, "", "Endereço completo."),
			fAlpha("mensagem_1", "1ª Mensagem", "Msg1", 315, 326, false, false, "", "1ª mensagem."),
			fCEP("cep_pagador", "CEP do Pagador", "CEP", 327, 334, false, false, "", "CEP (5+3 dígitos)."),
			fAlpha("sacador_ou_mensagem_2", "Sacador/Avalista ou 2ª Mensagem", "Msg2/Aval", 335, 394, false, false, "", "Sacador/Avalista ou 2ª mensagem (60 chars)."),
			fNum("numero_sequencial", "Nº Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	// Santander 033 Remessa Detalhe Tipo 1 (distinct layout at 18-37, 71-107, 235-274, 386-394!)
	cnab400DetalheRemessaSantander = &RecordSpec{
		ID: "cnab400_detalhe_remessa_033", Name: "Detalhe — Remessa Cobrança Santander (033)", Badge: "1 DET-033 ",
		Description: "Registro Detalhe Tipo 1 de Remessa CNAB 400 específico do Banco Santander (033).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Código do Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Movimento Remessa."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição do Beneficiário", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "CPF/CNPJ do Beneficiário", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF ou CNPJ do beneficiário."),
			withSem(fAlpha("codigo_transmissao", "Código de Transmissão Santander", "CodTrans", 18, 37, true, false, "", "Código de transmissão (20 chars) no Santander."), SemNamespace),
			withSem(fAlpha("uso_empresa", "Número Controle do Participante", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fIDNum("nosso_numero", "Nosso Número Santander (8 dígitos)", "NossoNº", 63, 70, true, true, "", "Nosso Número (7 dígitos + DV)."), SemVariable),
			fDate("data_segundo_desconto", "Data do Segundo Desconto", "DtDesc2", 71, 76, FieldDateDDMMYY, false, false, "", "DDMMAA ou zeros."),
			fFiller("brancos_1", "Branco", 77, 77, ""),
			withDomain(fEnumNum("informacao_multa", "Informação de Multa", "IndMul", 78, 78, "", false, false, "", "0 = Sem Multa, 4 = Percentual de Multa."), map[string]string{"0": "Sem Multa", "4": "Percentual de Multa"}),
			fPct("percentual_multa", "Percentual Multa por Atraso", "Multa%", 79, 82, 2, false, false, "", "Percentual de multa (2 decimais)."),
			fIDNum("unidade_valor_moeda", "Unidade de Valor Moeda Corrente", "Moeda", 83, 84, false, false, "", "00 = Real."),
			fDec("valor_titulo_outra_unidade", "Valor do Título em Outra Unidade", "VlOutr", 85, 97, 5, false, false, "", "Valor em outra unidade."),
			fFiller("brancos_2", "Brancos", 98, 101, ""),
			fDate("data_multa", "Data para Cobrança de Multa", "DtMulta", 102, 107, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fIDNum("codigo_carteira", "Código da Carteira", "Cart", 108, 108, true, false, "", "1 = Eletrônica Simples, 3 = Caucionada, 5 = Rápida."),
			fEnumNum("codigo_ocorrencia", "Código da Ocorrência", "Ocorr", 109, 110, "movimento_cobranca_remessa", true, true, "", "01 = Entrada de Título, 02 = Baixa, etc."),
			withSem(fAlpha("numero_documento", "Seu Número", "Doc", 111, 120, false, true, "", "Seu número."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 121, 126, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 127, 139, 2, true, true, "", "Valor nominal do boleto."),
			fBank("codigo_banco", "Número do Banco Cobrador (033)", "Banco", 140, 142, true, false, ""),
			fIDNum("agencia_cobradora", "Código da Agência Cobradora", "AgCob", 143, 147, false, false, "", "00000."),
			fEnumNum("especie_titulo", "Espécie de Documento", "Esp", 148, 149, "especie_titulo_400", false, false, "", "01 = Duplicata, 02 = Nota Promissória, etc."),
			fEnum("aceite", "Tipo de Aceite", "Ac", 150, 150, "aceite", false, false, "", "N = Não Aceite."),
			fDate("data_emissao", "Data da Emissão do Título", "Emiss", 151, 156, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fAlpha("instrucao_1", "Primeira Instrução Cobrança", "Inst1", 157, 158, false, false, "", "1ª instrução."),
			fAlpha("instrucao_2", "Segunda Instrução Cobrança", "Inst2", 159, 160, false, false, "", "2ª instrução."),
			fDec("juros_um_dia", "Valor de Mora a ser Cobrado por Dia de Atraso", "Juros", 161, 173, 2, false, false, "", "Juros diários."),
			fDate("data_desconto", "Data Limite para Concessão de Desconto", "DtDesc", 174, 179, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fDec("valor_desconto", "Valor do Desconto a ser Concedido", "Desc", 180, 192, 2, false, false, "", "Desconto."),
			fDec("valor_iof", "Valor do IOF", "IOF", 193, 205, 2, false, false, "", "IOF."),
			fDec("valor_abatimento", "Valor do Abatimento / Segundo Desconto", "Abat", 206, 218, 2, false, false, "", "Abatimento."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 219, 220, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_pagador", "CPF / CNPJ do Pagador", "CPF/CNPJ", 221, 234, "tipo_inscricao_pagador", true, true, "", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 235, 274, true, true, "", "Nome do pagador (40 chars no Santander)."),
			fAlpha("logradouro_pagador", "Endereço do Pagador", "End", 275, 314, false, false, "", "Endereço."),
			fAlpha("bairro_pagador", "Bairro do Pagador", "Bairro", 315, 326, false, false, "", "Bairro."),
			fCEP("cep_pagador", "CEP do Pagador", "CEP", 327, 334, false, false, "", "CEP (8 dígitos)."),
			fAlpha("cidade_pagador", "Município do Pagador", "Cidade", 335, 349, false, false, "", "Município."),
			fAlpha("uf_pagador", "UF do Pagador", "UF", 350, 351, false, false, "", "UF."),
			fAlpha("sacador_avalista", "Nome do Sacador / Avalista", "Avalista", 352, 381, false, false, "", "Sacador/Avalista."),
			fAlpha("identificador_complemento", "Identificador do Complemento", "IdCompl", 382, 382, false, false, "", "I = Complemento conta."),
			fAlpha("complemento_conta", "Complemento da Conta Corrente", "ComplCta", 383, 384, false, false, "", "Complemento."),
			fFiller("brancos_3", "Brancos", 385, 391, ""),
			fNum("dias_protesto", "Número de Dias para Protesto", "DiasPr", 392, 393, false, false, "", "Dias para protesto."),
			fFiller("brancos_4", "Branco", 394, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial da linha."),
		},
	}

	// Banco do Brasil (001) Tipo 1 — Convênio 6 dígitos (distinct from Tipo 7!)
	cnab400DetalheRemessaBB1 = &RecordSpec{
		ID: "cnab400_detalhe_remessa_001_1", Name: "Detalhe — Remessa Banco do Brasil (Tipo 1 / Convênio 6 dígitos)", Badge: "1 DET-001 ",
		Description: "Registro Detalhe Tipo 1 de Remessa CNAB 400 do Banco do Brasil (convênio 6 dígitos).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Detalhe", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Detalhe Convênio 6 dígitos."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição do Cedente", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "CPF/CNPJ do Cedente", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF/CNPJ do cedente."),
			fIDNum("agencia", "Prefixo da Agência", "Ag", 18, 21, true, false, "", "Prefixo agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DVAg", 22, 22, false, false, "", "DV agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente", "Conta", 23, 30, true, false, "", "Conta corrente (8 dígitos)."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DVCta", 31, 31, false, false, "", "DV conta."), SemOperator),
			withSem(fIDNum("numero_convenio", "Número do Convênio de Cobrança (6 dígitos)", "Conv", 32, 37, true, false, "", "Convênio de 6 dígitos."), SemVariable),
			withSem(fAlpha("uso_empresa", "Código de Controle da Empresa", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fIDNum("nosso_numero", "Nosso Número (11 dígitos)", "NossoNº", 63, 73, true, true, "", "Nosso Número BB convênio 6 dígitos."), SemVariable),
			withSem(fAlpha("nosso_numero_dv", "DV do Nosso Número", "DV-NN", 74, 74, false, false, "", "DV Nosso Número."), SemOperator),
			fIDNum("numero_prestacao", "Número da Prestação", "Prest", 75, 76, false, false, "", "00."),
			fIDNum("grupo_valor", "Grupo de Valor", "GrpVl", 77, 78, false, false, "", "00."),
			fFiller("brancos_1", "Complemento do Registro", 79, 82, ""),
			fAlpha("indicativo_mensagem", "Indicativo de Mensagem ou Sacador/Avalista", "IndMsg", 83, 83, false, false, "", "A = Avalista."),
			fFiller("prefixo_titulo", "Prefixo do Título", 84, 86, ""),
			fIDNum("variacao_carteira", "Variação da Carteira", "VarCart", 87, 89, false, false, "", "Ex: 019."),
			fIDNum("conta_caucao", "Conta Caução", "Cauc", 90, 90, false, false, "", "0."),
			fIDNum("numero_bordero", "Número do Borderô / Contrato", "Bord", 91, 95, false, false, "", "00000."),
			fAlpha("tipo_cobranca", "Tipo de Cobrança / Complemento", "TpCob", 96, 106, false, false, "", "Tipo cobrança."),
			fIDNum("numero_carteira", "Carteira de Cobrança", "Cart", 107, 108, true, false, "", "Carteira BB."),
			fEnumNum("codigo_ocorrencia", "Comando / Ocorrência", "Cmd", 109, 110, "movimento_cobranca_remessa", true, true, "", "01 = Registro de Títulos."),
			withSem(fAlpha("numero_documento", "Seu Número / Nº do Título", "Doc", 111, 120, false, true, "", "Número do documento."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento", "Venc", 121, 126, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor do Título", "Valor", 127, 139, 2, true, true, "", "Valor nominal."),
			fBank("codigo_banco", "Número do Banco (001)", "Banco", 140, 142, true, false, ""),
			fIDNum("agencia_cobradora", "Prefixo da Agência Cobradora", "AgCob", 143, 146, false, false, "", "0000."),
			withSem(fAlpha("agencia_cobradora_dv", "DV Prefixo Agência Cobradora", "DV", 147, 147, false, false, "", "DV."), SemOperator),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 148, 149, "especie_titulo_400", false, false, "", "01 = Duplicata Mercantil."),
			fEnum("aceite", "Aceite do Título", "Ac", 150, 150, "aceite", false, false, "", "A ou N."),
			fDate("data_emissao", "Data de Emissão", "Emiss", 151, 156, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fIDNum("instrucao_1", "Instrução Codificada 1", "Inst1", 157, 158, false, false, "", "1ª instrução."),
			fIDNum("instrucao_2", "Instrução Codificada 2", "Inst2", 159, 160, false, false, "", "2ª instrução."),
			fDec("juros_um_dia", "Juros de Mora por Dia de Atraso", "Juros", 161, 173, 2, false, false, "", "Juros diários."),
			fDate("data_desconto", "Data Limite para Desconto", "DtDesc", 174, 179, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fDec("valor_desconto", "Valor do Desconto", "Desc", 180, 192, 2, false, false, "", "Desconto."),
			fDec("valor_iof", "Valor do IOF", "IOF", 193, 205, 2, false, false, "", "IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 206, 218, 2, false, false, "", "Abatimento."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 219, 220, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº CPF/CNPJ do Pagador", "CPF/CNPJ", 221, 234, "tipo_inscricao_pagador", true, true, "", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 235, 271, true, true, "", "Nome do pagador (37 chars)."),
			fFiller("brancos_2", "Complemento do Registro", 272, 274, ""),
			fAlpha("logradouro_pagador", "Endereço do Pagador", "End", 275, 314, false, false, "", "Endereço."),
			fAlpha("bairro_pagador", "Bairro do Pagador", "Bairro", 315, 326, false, false, "", "Bairro."),
			fCEP("cep_pagador", "CEP do Endereço do Pagador", "CEP", 327, 334, false, false, "", "CEP."),
			fAlpha("cidade_pagador", "Cidade do Pagador", "Cidade", 335, 349, false, false, "", "Cidade."),
			fAlpha("uf_pagador", "UF da Cidade do Pagador", "UF", 350, 351, false, false, "", "UF."),
			fAlpha("observacoes_avalista", "Observações / Mensagem / Sacador Avalista", "Obs/Aval", 352, 391, false, false, "", "Observações ou avalista."),
			fAlpha("dias_protesto", "Número de Dias para Protesto", "DiasPr", 392, 393, false, false, "", "Dias para protesto."),
			fFiller("brancos_3", "Complemento do Registro", 394, 394, ""),
			fNum("numero_sequencial", "Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial da linha."),
		},
	}

	cnab400DetalheRemessaBB7 = &RecordSpec{
		ID: "cnab400_detalhe_remessa_001_7", Name: "Detalhe — Remessa Banco do Brasil (Tipo 7 / Convênio 7 dígitos)", Badge: "7 DET-001 ",
		Description: "Registro Detalhe Tipo 7 de Remessa CNAB 400 do Banco do Brasil (convênio 7 dígitos).",
		Layout:      LayoutCNAB400, RecordType: "7", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Detalhe", "Reg", 1, 1, "7", FieldIDNumeric, SemKeyword, "", "7 = Detalhe Convênio 7 dígitos."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição do Cedente", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "CPF/CNPJ do Cedente", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF/CNPJ do cedente."),
			fIDNum("agencia", "Prefixo da Agência", "Ag", 18, 21, true, false, "", "Prefixo agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DVAg", 22, 22, false, false, "", "DV agência."), SemOperator),
			fIDNum("conta", "Número da Conta Corrente do Cedente", "Conta", 23, 30, true, false, "", "Conta corrente (8 dígitos)."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DVCta", 31, 31, false, false, "", "DV conta."), SemOperator),
			withSem(fIDNum("numero_convenio", "Número do Convênio de Cobrança", "Conv", 32, 38, true, false, "", "Convênio de 7 dígitos."), SemVariable),
			withSem(fAlpha("uso_empresa", "Código de Controle da Empresa", "UsoEmp", 39, 63, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fIDNum("nosso_numero", "Nosso Número (17 posições)", "NossoNº", 64, 80, true, true, "", "Convênio (7) + Sequencial (10)."), SemVariable),
			fIDNum("numero_prestacao", "Número da Prestação", "Prest", 81, 82, false, false, "", "00."),
			fIDNum("grupo_valor", "Grupo de Valor", "GrpVl", 83, 84, false, false, "", "00."),
			fFiller("brancos_1", "Complemento do Registro", 85, 87, ""),
			fAlpha("indicativo_mensagem", "Indicativo de Mensagem ou Sacador/Avalista", "IndMsg", 88, 88, false, false, "", "A = Sacador/Avalista, Branco = Mensagem."),
			fFiller("prefixo_titulo", "Prefixo do Título (Brancos)", 89, 91, ""),
			fIDNum("variacao_carteira", "Variação da Carteira", "VarCart", 92, 94, true, false, "", "Ex: 019."),
			fIDNum("conta_caucao", "Conta Caução", "Cauc", 95, 95, false, false, "", "0."),
			fIDNum("numero_bordero", "Número do Borderô", "Bord", 96, 101, false, false, "", "000000."),
			fAlpha("tipo_cobranca", "Tipo de Cobrança", "TpCob", 102, 106, false, false, "", "Tipo cobrança."),
			fIDNum("numero_carteira", "Carteira de Cobrança", "Cart", 107, 108, true, false, "", "Ex: 17."),
			fEnumNum("codigo_ocorrencia", "Comando / Ocorrência", "Cmd", 109, 110, "movimento_cobranca_remessa", true, true, "", "01 = Registro de Títulos."),
			withSem(fAlpha("numero_documento", "Seu Número / Nº do Título", "Doc", 111, 120, false, true, "", "Número do documento."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento", "Venc", 121, 126, FieldDateDDMMYY, true, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor do Título", "Valor", 127, 139, 2, true, true, "", "Valor nominal do boleto."),
			fBank("codigo_banco", "Número do Banco (001)", "Banco", 140, 142, true, false, ""),
			fIDNum("agencia_cobradora", "Prefixo da Agência Cobradora", "AgCob", 143, 146, false, false, "", "0000."),
			withSem(fAlpha("agencia_cobradora_dv", "DV Prefixo Agência Cobradora", "DV", 147, 147, false, false, "", "DV."), SemOperator),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 148, 149, "especie_titulo_400", false, false, "", "01 = Duplicata Mercantil."),
			fEnum("aceite", "Aceite do Título", "Ac", 150, 150, "aceite", false, false, "", "A ou N."),
			fDate("data_emissao", "Data de Emissão", "Emiss", 151, 156, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fIDNum("instrucao_1", "Instrução Codificada 1", "Inst1", 157, 158, false, false, "", "1ª instrução."),
			fIDNum("instrucao_2", "Instrução Codificada 2", "Inst2", 159, 160, false, false, "", "2ª instrução."),
			fDec("juros_um_dia", "Juros de Mora por Dia de Atraso", "Juros", 161, 173, 2, false, false, "", "Juros diários."),
			fDate("data_desconto", "Data Limite para Concessão de Desconto", "DtDesc", 174, 179, FieldDateDDMMYY, false, false, "", "DDMMAA."),
			fDec("valor_desconto", "Valor do Desconto", "Desc", 180, 192, 2, false, false, "", "Valor do desconto."),
			fDec("valor_iof", "Valor do IOF", "IOF", 193, 205, 2, false, false, "", "Valor do IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 206, 218, 2, false, false, "", "Valor do abatimento."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 219, 220, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_pagador", "Nº CPF/CNPJ do Pagador", "CPF/CNPJ", 221, 234, "tipo_inscricao_pagador", true, true, "", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 235, 271, true, true, "", "Nome do pagador (37 chars)."),
			fFiller("brancos_2", "Complemento do Registro", 272, 274, ""),
			fAlpha("logradouro_pagador", "Endereço do Pagador", "End", 275, 314, false, false, "", "Endereço."),
			fAlpha("bairro_pagador", "Bairro do Pagador", "Bairro", 315, 326, false, false, "", "Bairro."),
			fCEP("cep_pagador", "CEP do Endereço do Pagador", "CEP", 327, 334, false, false, "", "CEP."),
			fAlpha("cidade_pagador", "Cidade do Pagador", "Cidade", 335, 349, false, false, "", "Cidade."),
			fAlpha("uf_pagador", "UF da Cidade do Pagador", "UF", 350, 351, false, false, "", "UF."),
			fAlpha("observacoes_avalista", "Observações / Mensagem / Sacador Avalista", "Obs/Aval", 352, 391, false, false, "", "Observações ou avalista."),
			fAlpha("dias_protesto", "Número de Dias para Protesto", "DiasPr", 392, 393, false, false, "", "Dias para protesto."),
			fFiller("brancos_3", "Complemento do Registro", 394, 394, ""),
			fNum("numero_sequencial", "Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial da linha."),
		},
	}

	cnab400DetalheRetornoItau = &RecordSpec{
		ID: "cnab400_detalhe_retorno_341", Name: "Detalhe — Retorno Cobrança Itaú (341)", Badge: "1 DET-RET ",
		Description: "Registro Detalhe Tipo 1 de Retorno CNAB 400 do Itaú (341 — pagador 325–354, motivos 378–385).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Registro Detalhe Retorno."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição da Empresa", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "Nº de Inscrição da Empresa", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF/CNPJ da empresa."),
			fIDNum("agencia", "Agência Mantenedora", "Ag", 18, 21, false, false, "", "Agência."),
			fIDNum("zeros_1", "Zeros", "Zeros", 22, 23, false, false, "", "Zeros."),
			fIDNum("conta", "Conta Corrente", "Conta", 24, 28, false, false, "", "Conta."),
			withSem(fIDNum("conta_dv", "DAC", "DAC", 29, 29, false, false, "", "DAC."), SemOperator),
			fFiller("brancos_1", "Brancos", 30, 37, ""),
			withSem(fAlpha("uso_empresa", "Identificação do Título na Empresa", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fAlpha("nosso_numero", "Nosso Número", "NossoNº", 63, 70, true, true, "", "Nosso Número (8 dígitos)."), SemVariable),
			fFiller("brancos_2", "Brancos", 71, 82, ""),
			fIDNum("carteira", "Número da Carteira", "Cart", 83, 85, false, false, "", "Carteira."),
			withSem(fAlpha("nosso_numero_dup", "Confirmação Nosso Número", "NN2", 86, 93, false, false, "", "Nosso Número."), SemVariable),
			withSem(fAlpha("dac_nosso_numero", "DAC Nosso Número", "DV-NN", 94, 94, false, false, "", "DAC."), SemOperator),
			fFiller("brancos_3", "Brancos", 95, 107, ""),
			fAlpha("codigo_carteira", "Código da Carteira", "CdCart", 108, 108, false, false, "", "Código da carteira."),
			fEnumNum("codigo_ocorrencia", "Código de Ocorrência Retorno", "Ocorr", 109, 110, "movimento_cobranca_retorno", true, true, "", "02 = Entrada, 03 = Rejeição, 06 = Liquidação, 09 = Baixa."),
			fDate("data_ocorrencia", "Data da Ocorrência no Banco", "DtOcorr", 111, 116, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança", "Doc", 117, 126, false, true, "", "Número do documento."), SemVariable),
			withSem(fAlpha("nosso_numero_confirmacao", "Nosso Número Confirmação", "ConfNN", 127, 134, false, false, "", "Nosso Número."), SemVariable),
			fFiller("brancos_4", "Brancos", 135, 146, ""),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 147, 152, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 153, 165, 2, true, true, "", "Valor nominal do boleto."),
			fBank("codigo_banco", "Banco Cobrador", "BcoCob", 166, 168, false, false, ""),
			fIDNum("agencia_cobradora", "Agência Cobradora", "AgCob", 169, 172, false, false, "", "Agência cobradora."),
			withSem(fAlpha("agencia_cobradora_dv", "DAC Agência Cobradora", "DV", 173, 173, false, false, "", "DAC."), SemOperator),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 174, 175, "especie_titulo_400", false, false, "", "01 = DM, 02 = NP, etc."),
			fDec("valor_tarifa", "Tarifa de Cobrança", "Tarifa", 176, 188, 2, false, false, "", "Tarifa bancária."),
			fFiller("brancos_5", "Brancos / Despesas", 189, 214, ""),
			fDec("valor_iof", "Valor do IOF", "IOF", 215, 227, 2, false, false, "", "IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 228, 240, 2, false, false, "", "Abatimento."),
			fDec("valor_desconto", "Valor do Desconto Concedido", "Desc", 241, 253, 2, false, false, "", "Desconto."),
			fDec("valor_pago", "Valor Principal / Creditado", "Pago", 254, 266, 2, false, true, "", "Valor efetivamente pago / creditado."),
			fDec("valor_mora_multa", "Juros de Mora e Multas", "Mora", 267, 279, 2, false, false, "", "Mora/multa."),
			fDec("valor_outros_creditos", "Outros Créditos", "OutCréd", 280, 292, 2, false, false, "", "Outros créditos."),
			fAlpha("boleto_dda", "Indicador Boleto DDA", "DDA", 293, 293, false, false, "", "S = DDA."),
			fFiller("brancos_6", "Brancos", 294, 295, ""),
			fDate("data_credito", "Data do Crédito", "DtCréd", 296, 301, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fIDNum("instrucao_cancelada", "Código da Instrução Cancelada", "InstrCan", 302, 305, false, false, "", "Instrução cancelada."),
			fFiller("brancos_7", "Brancos", 306, 311, ""),
			fIDNum("zeros_2", "Zeros", "Zeros", 312, 324, false, false, "", "Zeros."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 325, 354, false, true, "", "Nome do pagador (30 chars no Itaú)."),
			fFiller("brancos_8", "Brancos", 355, 377, ""),
			fMultiCode("motivos_rejeicao", "Motivos de Rejeição / Ocorrências (Itaú)", "Motivos", 378, 385, "itau400_rejeicoes", true, "", "Até 4 códigos de motivo de rejeição/ocorrência Itaú CNAB 400 (2 chars cada)."),
			fFiller("brancos_9", "Brancos", 386, 392, ""),
			fAlpha("codigo_liquidacao", "Código de Liquidação (Canal)", "Canal", 393, 394, false, false, "", "Meio de liquidação do boleto."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400DetalheRetornoBradesco = &RecordSpec{
		ID: "cnab400_detalhe_retorno_237", Name: "Detalhe — Retorno Cobrança Bradesco (237)", Badge: "1 DET-RET ",
		Description: "Registro Detalhe Tipo 1 de Retorno CNAB 400 do Bradesco (237 — motivos rejeição em 319–328).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "", "1 = Transação Retorno."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição da Empresa", "TpEmp", 2, 3, "tipo_inscricao_2", true, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "CPF/CNPJ da Empresa", "DocEmp", 4, 17, "tipo_inscricao_empresa", true, false, "", "CPF/CNPJ."),
			fIDNum("zeros_1", "Zeros", "Zeros", 18, 20, false, false, "", "Zeros."),
			withSem(fAlpha("identificacao_empresa_banco", "Identificação da Empresa Beneficiária (0+Carteira+Ag+Conta)", "IdBenef", 21, 37, false, false, "", "Carteira + Agência + Conta."), SemNamespace),
			withSem(fAlpha("uso_empresa", "Nº Controle do Participante", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			fIDNum("zeros_2", "Zeros", "Zeros", 63, 70, false, false, "", "Zeros."),
			withSem(fAlpha("nosso_numero", "Identificação do Título no Banco (Nosso Número)", "NossoNº", 71, 82, true, true, "", "Nosso Número Bradesco (11 + DV)."), SemVariable),
			fIDNum("uso_banco", "Uso do Banco", "UsoBco", 83, 104, false, false, "", "Uso do banco."),
			fAlpha("indicador_rateio", "Indicador de Rateio Crédito", "Rateio", 105, 105, false, false, "", "R = Rateio."),
			fIDNum("pagamento_parcial", "Pagamento Parcial", "Parc", 106, 107, false, false, "", "Pagamento parcial."),
			fIDNum("carteira", "Carteira", "Cart", 108, 108, false, false, "", "Carteira."),
			fEnumNum("codigo_ocorrencia", "Identificação de Ocorrência", "Ocorr", 109, 110, "movimento_cobranca_retorno", true, true, "", "02 = Entrada Confirmada, 03 = Entrada Rejeitada, 06 = Liquidação, etc."),
			fDate("data_ocorrencia", "Data Ocorrência no Banco", "DtOcorr", 111, 116, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			withSem(fAlpha("numero_documento", "Número do Documento", "Doc", 117, 126, false, true, "", "Número do documento."), SemVariable),
			withSem(fAlpha("nosso_numero_confirmacao", "Identificação do Título no Banco (Confirmação)", "ConfNN", 127, 146, false, false, "", "Nosso Número."), SemVariable),
			fDueDate("data_vencimento", "Data Vencimento do Título", "Venc", 147, 152, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor do Título", "Valor", 153, 165, 2, true, true, "", "Valor nominal."),
			fBank("codigo_banco", "Banco Cobrador", "BcoCob", 166, 168, false, false, ""),
			fIDNum("agencia_cobradora", "Agência Cobradora", "AgCob", 169, 173, false, false, "", "Agência cobradora."),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 174, 175, "especie_titulo_400", false, false, "", "Espécie do título."),
			fDec("valor_tarifa", "Despesas de Cobrança", "Tarifa", 176, 188, 2, false, false, "", "Tarifa de cobrança."),
			fDec("outras_despesas", "Outras Despesas / Custas de Protesto", "OutDesp", 189, 201, 2, false, false, "", "Outras despesas."),
			fDec("juros_atraso", "Juros Operação em Atraso", "JurOp", 202, 214, 2, false, false, "", "Juros atraso."),
			fDec("valor_iof", "IOF Devido", "IOF", 215, 227, 2, false, false, "", "IOF."),
			fDec("valor_abatimento", "Abatimento Concedido", "Abat", 228, 240, 2, false, false, "", "Abatimento."),
			fDec("valor_desconto", "Desconto Concedido", "Desc", 241, 253, 2, false, false, "", "Desconto."),
			fDec("valor_pago", "Valor Pago", "Pago", 254, 266, 2, false, true, "", "Valor efetivamente pago."),
			fDec("valor_mora_multa", "Juros de Mora", "Mora", 267, 279, 2, false, false, "", "Juros de mora."),
			fDec("valor_outros_creditos", "Outros Créditos", "OutCréd", 280, 292, 2, false, false, "", "Outros créditos."),
			fFiller("brancos_1", "Brancos", 293, 294, ""),
			fAlpha("motivo_codigo_ocorrencia", "Motivo do Código de Ocorrência (Confirmação Protesto)", "MotProt", 295, 295, false, false, "", "A = Aceito, D = Desprezado."),
			fDate("data_credito", "Data do Crédito", "DtCréd", 296, 301, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fIDNum("origem_pagamento", "Origem Pagamento", "Orig", 302, 304, false, false, "", "Origem do pagamento."),
			fFiller("brancos_2", "Brancos", 305, 314, ""),
			fIDNum("codigo_banco_cheque", "Código do Banco (Quando Cheque Bradesco)", "BcoChq", 315, 318, false, false, "", "Banco cheque."),
			fMultiCode("motivos_rejeicao", "Motivos das Rejeições (Bradesco — 5 ocorrências de 2 dígitos)", "Motivos", 319, 328, "bradesco400_rejeicoes", true, "", "Até 5 códigos de motivo de rejeição Bradesco CNAB 400 (pos. 319–328)."),
			fFiller("brancos_3", "Brancos", 329, 368, ""),
			fIDNum("numero_cartorio", "Número do Cartório", "Cartór", 369, 370, false, false, "", "Cartório."),
			fAlpha("numero_protocolo", "Número do Protocolo", "Protoc", 371, 380, false, false, "", "Protocolo."),
			fFiller("brancos_4", "Brancos", 381, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400DetalheRetornoBB = &RecordSpec{
		ID: "cnab400_detalhe_retorno_001", Name: "Detalhe — Retorno Cobrança Banco do Brasil (001)", Badge: "7 DET-RET ",
		Description: "Registro Detalhe Tipo 7 (ou 1) de Retorno CNAB 400 do Banco do Brasil (data crédito em 176–181).",
		Layout:      LayoutCNAB400, RecordType: "7", Width: 400,
		Fields: []FieldSpec{
			fEnumNum("tipo_registro", "Identificação do Registro Detalhe", "Reg", 1, 1, "", true, false, "", "7 = Retorno Convênio 7 dígitos (ou 1 = 6 dígitos)."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição do Cedente", "TpEmp", 2, 3, "tipo_inscricao_2", false, false, "", "01 = CPF, 02 = CNPJ (pode vir 00 no BB)."),
			fDoc("numero_inscricao_empresa", "CPF/CNPJ do Cedente", "DocEmp", 4, 17, "tipo_inscricao_empresa", false, false, "", "CPF/CNPJ."),
			fIDNum("agencia", "Prefixo da Agência", "Ag", 18, 21, false, false, "", "Agência."),
			withSem(fAlpha("agencia_dv", "DV da Agência", "DVAg", 22, 22, false, false, "", "DV."), SemOperator),
			fIDNum("conta", "Conta Corrente do Cedente", "Conta", 23, 30, false, false, "", "Conta."),
			withSem(fAlpha("conta_dv", "DV da Conta", "DVCta", 31, 31, false, false, "", "DV."), SemOperator),
			withSem(fIDNum("numero_convenio", "Número do Convênio de Cobrança", "Conv", 32, 38, false, false, "", "Convênio BB."), SemVariable),
			withSem(fAlpha("uso_empresa", "Número de Controle do Participante", "UsoEmp", 39, 63, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fAlpha("nosso_numero", "Nosso Número (17 posições)", "NossoNº", 64, 80, true, true, "", "Nosso Número BB."), SemVariable),
			fIDNum("tipo_cobranca", "Tipo de Cobrança / Comando", "TpCob", 81, 108, false, false, "", "Modalidade e carteira BB."),
			fEnumNum("codigo_ocorrencia", "Comando / Ocorrência Retorno", "Ocorr", 109, 110, "movimento_cobranca_retorno", true, true, "", "02 = Entrada, 03 = Rejeição, 06 = Liquidação, 09 = Baixa."),
			fDate("data_ocorrencia", "Data da Liquidação / Ocorrência", "DtOcorr", 111, 116, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			withSem(fAlpha("numero_documento", "Número do Título Dado pelo Cedente", "Doc", 117, 126, false, true, "", "Seu número."), SemVariable),
			fFiller("brancos_1", "Complemento", 127, 146, ""),
			fDueDate("data_vencimento", "Data de Vencimento", "Venc", 147, 152, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor do Título", "Valor", 153, 165, 2, true, true, "", "Valor nominal."),
			fBank("codigo_banco", "Código do Banco Recebedor", "BcoCob", 166, 168, false, false, ""),
			fIDNum("agencia_cobradora", "Prefixo da Agência Recebedora", "AgCob", 169, 173, false, false, "", "Agência recebedora."),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 174, 175, "especie_titulo_400", false, false, "", "Espécie do título."),
			fDate("data_credito", "Data do Crédito", "DtCréd", 176, 181, FieldDateDDMMYY, false, true, "", "Data do crédito (BB pos. 176–181)."),
			fDec("valor_tarifa", "Valor da Tarifa", "Tarifa", 182, 188, 2, false, false, "", "Valor da tarifa (BB pos. 182–188)."),
			fDec("outras_despesas", "Outras Despesas", "OutDesp", 189, 201, 2, false, false, "", "Outras despesas."),
			fDec("juros_desconto", "Juros do Desconto", "JurDesc", 202, 214, 2, false, false, "", "Juros desconto."),
			fDec("valor_iof", "IOF do Desconto", "IOF", 215, 227, 2, false, false, "", "IOF."),
			fDec("valor_abatimento", "Valor do Abatimento", "Abat", 228, 240, 2, false, false, "", "Abatimento."),
			fDec("valor_desconto", "Desconto Concedido", "Desc", 241, 253, 2, false, false, "", "Desconto."),
			fDec("valor_pago", "Valor Recebido (Parcial/Total)", "Pago", 254, 266, 2, false, true, "", "Valor recebido."),
			fDec("valor_mora_multa", "Juros de Mora", "Mora", 267, 279, 2, false, false, "", "Juros/multa."),
			fDec("valor_outros_creditos", "Outros Recebimentos", "OutCréd", 280, 292, 2, false, false, "", "Outros recebimentos."),
			fAlpha("complemento_bb", "Abatimento Não Aproveitado / Lançamento / Canal / Motivos", "ComplBB", 293, 394, false, false, "", "Campos complementares do retorno BB."),
			fNum("numero_sequencial", "Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400DetalheRetornoGeneric = &RecordSpec{
		ID: "cnab400_detalhe_retorno_generic", Name: "Detalhe — Retorno Cobrança (CNAB 400 Genérico)", Badge: "1 DET-RET ",
		Description: "Registro Detalhe Tipo 1 de Retorno CNAB 400 genérico (Santander / Sicoob / Sicredi / Caixa / Banrisul).",
		Layout:      LayoutCNAB400, RecordType: "1", Width: 400,
		Fields: []FieldSpec{
			fEnumNum("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "", true, false, "", "1 = Registro Detalhe Retorno."),
			fEnumNum("tipo_inscricao_empresa", "Tipo de Inscrição da Empresa", "TpEmp", 2, 3, "tipo_inscricao_2", false, false, "", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_empresa", "Nº de Inscrição da Empresa (CPF/CNPJ)", "DocEmp", 4, 17, "tipo_inscricao_empresa", false, false, "", "CPF/CNPJ da empresa."),
			withSem(fAlpha("identificacao_conta", "Agência / Conta / Convênio do Beneficiário", "Conta", 18, 37, false, false, "", "Identificação da conta no banco."), SemNamespace),
			withSem(fAlpha("uso_empresa", "Número Controle do Participante (Uso Empresa)", "UsoEmp", 38, 62, false, false, "", "Uso da empresa."), SemVariable),
			withSem(fAlpha("nosso_numero", "Identificação do Título no Banco (Nosso Número)", "NossoNº", 63, 82, true, true, "", "Nosso Número."), SemVariable),
			fAlpha("carteira_e_complemento", "Carteira / Identificação Complementar", "Cart", 83, 108, false, false, "", "Carteira e dados complementares."),
			fEnumNum("codigo_ocorrencia", "Código de Ocorrência Retorno", "Ocorr", 109, 110, "movimento_cobranca_retorno", true, true, "", "02 = Entrada, 03 = Rejeição, 06 = Liquidação, 09 = Baixa."),
			fDate("data_ocorrencia", "Data da Ocorrência no Banco", "DtOcorr", 111, 116, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			withSem(fAlpha("numero_documento", "Número do Documento de Cobrança", "Doc", 117, 126, false, true, "", "Número do documento."), SemVariable),
			withSem(fAlpha("nosso_numero_confirmacao", "Confirmação Nosso Número / Brancos", "ConfNN", 127, 146, false, false, "", "Confirmação do Nosso Número."), SemVariable),
			fDueDate("data_vencimento", "Data de Vencimento do Título", "Venc", 147, 152, FieldDateDDMMYY, false, true, "", "DDMMAA."),
			fDec("valor_titulo", "Valor Nominal do Título", "Valor", 153, 165, 2, true, true, "", "Valor nominal do boleto."),
			fBank("codigo_banco", "Banco Cobrador / Recebedor", "BcoCob", 166, 168, false, false, ""),
			fIDNum("agencia_cobradora", "Agência Cobradora / Recebedora", "AgCob", 169, 173, false, false, "", "Agência + DV."),
			fEnumNum("especie_titulo", "Espécie do Título", "Esp", 174, 175, "especie_titulo_400", false, false, "", "Espécie do título."),
			fDec("valor_tarifa", "Valor da Tarifa de Cobrança", "Tarifa", 176, 188, 2, false, false, "", "Despesas/tarifa."),
			fDec("outras_despesas", "Outras Despesas / Custas", "OutDesp", 189, 201, 2, false, false, "", "Outras despesas."),
			fDec("juros_atraso_operacao", "Juros Operação em Atraso", "JurOp", 202, 214, 2, false, false, "", "Juros ou brancos."),
			fDec("valor_iof", "Valor do IOF Devido", "IOF", 215, 227, 2, false, false, "", "Valor do IOF."),
			fDec("valor_abatimento", "Valor do Abatimento Concedido", "Abat", 228, 240, 2, false, false, "", "Abatimento."),
			fDec("valor_desconto", "Valor do Desconto Concedido", "Desc", 241, 253, 2, false, false, "", "Desconto."),
			fDec("valor_pago", "Valor Pago / Creditado", "Pago", 254, 266, 2, false, true, "", "Valor efetivamente pago / creditado."),
			fDec("valor_mora_multa", "Valor de Juros de Mora e Multas", "Mora", 267, 279, 2, false, false, "", "Juros/Multa."),
			fDec("valor_outros_creditos", "Valor de Outros Créditos", "OutCréd", 280, 292, 2, false, false, "", "Outros créditos."),
			fAlpha("complemento_retorno", "Data Crédito / Pagador / Motivos de Rejeição (Específico do Banco)", "ComplRet", 293, 394, false, false, "", "Campos específicos do banco (data crédito, motivos de rejeição, canal)."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400Registro2Mensagem = &RecordSpec{
		ID: "cnab400_reg2_mensagem", Name: "Registro Complementar Tipo 2 (Mensagens / Multa)", Badge: "2 MSG/MUL ",
		Description: "Registro opcional Tipo 2 do CNAB 400 para mensagens adicionais ou parâmetros de multa (Itaú / Bradesco).",
		Layout:      LayoutCNAB400, RecordType: "2", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "2", FieldIDNumeric, SemKeyword, "", "2 = Mensagens / Multa."),
			fAlpha("mensagem_1", "Mensagem 1 / Código e Dados de Multa", "Msg1", 2, 81, false, true, "", "1ª mensagem (80 chars) ou bloco de multa no Itaú."),
			fAlpha("mensagem_2", "Mensagem 2", "Msg2", 82, 161, false, false, "", "2ª mensagem (80 chars)."),
			fAlpha("mensagem_3", "Mensagem 3", "Msg3", 162, 241, false, false, "", "3ª mensagem (80 chars)."),
			fAlpha("mensagem_4", "Mensagem 4", "Msg4", 242, 321, false, false, "", "4ª mensagem (80 chars)."),
			fAlpha("complemento_descontos", "Descontos 2/3 e Identificação do Título", "Compl", 322, 394, false, false, "", "Dados complementares (descontos 2/3, carteira, agência, conta, nosso número)."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400Registro3Rateio = &RecordSpec{
		ID: "cnab400_reg3_rateio", Name: "Registro Complementar Tipo 3 (Rateio de Crédito)", Badge: "3 RATEIO  ",
		Description: "Registro opcional Tipo 3 do CNAB 400 para rateio de crédito entre beneficiários.",
		Layout:      LayoutCNAB400, RecordType: "3", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "3", FieldIDNumeric, SemKeyword, "", "3 = Rateio de Crédito."),
			withSem(fAlpha("identificacao_empresa", "Identificação da Empresa no Banco", "IdEmp", 2, 17, false, false, "", "Carteira + Agência + Conta."), SemNamespace),
			withSem(fAlpha("nosso_numero", "Identificação do Título no Banco", "NossoNº", 18, 29, false, true, "", "Nosso número."), SemVariable),
			fIDNum("codigo_calculo_rateio", "Código para Cálculo do Rateio", "Calc", 30, 30, false, false, "", "1 = Valor Cobrado, 2 = Valor do Registro, 3 = Rateio pelo Menor Valor."),
			fIDNum("tipo_valor_informado", "Tipo de Valor Informado", "TpVl", 31, 31, false, false, "", "1 = Percentual, 2 = Valor."),
			fAlpha("dados_beneficiarios_rateio", "Dados dos Beneficiários do Rateio (1º, 2º e 3º Beneficiários)", "Rateio", 32, 394, false, true, "", "Contas, percentuais/valores e nomes dos beneficiários do rateio."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400Registro4Pix = &RecordSpec{
		ID: "cnab400_reg4_pix", Name: "Registro Complementar Tipo 4 (QR Code Pix / Boleto Híbrido)", Badge: "4 PIX-QR  ",
		Description: "Registro opcional Tipo 4 do CNAB 400 para dados de QR Code Pix (Payload EMV com validação CRC-16 ou Location/TxId).",
		Layout:      LayoutCNAB400, RecordType: "4", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "4", FieldIDNumeric, SemKeyword, "", "4 = QR Code Pix / Complementar."),
			withSem(fAlpha("dados_qrcode_pix", "Payload EMV / URL Location / TxId do QR Code Pix", "QRCodePix", 2, 394, false, true, "", "Payload EMV Pix Copia e Cola (validado com CRC-16 CCITT se iniciar com 000201) ou URL/TxId."), SemVariable),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400Registro5Complemento = &RecordSpec{
		ID: "cnab400_reg5_complemento", Name: "Registro Complementar Tipo 5 (Beneficiário / E-mail / Sacador)", Badge: "5 COMPL   ",
		Description: "Registro opcional Tipo 5 do CNAB 400 (dados adicionais de e-mail, sacador/avalista ou boleto).",
		Layout:      LayoutCNAB400, RecordType: "5", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "5", FieldIDNumeric, SemKeyword, "", "5 = Registro Complementar."),
			fAlpha("dados_complementares", "Dados Complementares (E-mail / Sacador / Endereço)", "Compl", 2, 394, false, true, "", "Informações complementares do registro 5."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do registro."),
		},
	}

	cnab400TrailerRemessa = &RecordSpec{
		ID: "cnab400_trailer_remessa", Name: "Trailer de Arquivo — Remessa (CNAB 400)", Badge: "9 TRL-REM ",
		Description: "Rodapé de encerramento de arquivo Remessa CNAB 400.",
		Layout:      LayoutCNAB400, RecordType: "9", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Trailer", "Reg", 1, 1, "9", FieldIDNumeric, SemKeyword, "", "9 = Trailer de Arquivo."),
			fFiller("brancos_1", "Complemento de Registro (Brancos ou Totais Específicos do Banco)", 2, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Último Registro", "Seq", 395, 400, true, true, "", "Número total de registros do arquivo."),
		},
	}

	cnab400TrailerRemessaSantander = &RecordSpec{
		ID: "cnab400_trailer_remessa_033", Name: "Trailer de Arquivo — Remessa Santander (033)", Badge: "9 TRL-033 ",
		Description: "Rodapé de Remessa CNAB 400 Santander com quantidade total de linhas e valor total dos títulos.",
		Layout:      LayoutCNAB400, RecordType: "9", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Código do Registro", "Reg", 1, 1, "9", FieldIDNumeric, SemKeyword, "", "9 = Trailer."),
			fNum("qtd_total_linhas", "Quantidade Total de Linhas no Arquivo", "QtdLin", 2, 7, true, true, "", "Total de registros no arquivo."),
			fDec("valor_total_titulos", "Valor Total dos Títulos", "Total", 8, 20, 2, true, true, "", "Somatório do valor nominal de todos os títulos."),
			fIDNum("zeros_1", "Zeros", "Zeros", 21, 394, false, false, "", "Zeros."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do último registro."),
		},
	}

	cnab400TrailerRetorno = &RecordSpec{
		ID: "cnab400_trailer_retorno", Name: "Trailer de Arquivo — Retorno (CNAB 400)", Badge: "9 TRL-RET ",
		Description: "Rodapé de Retorno CNAB 400 contendo totalizadores de títulos e valores.",
		Layout:      LayoutCNAB400, RecordType: "9", Width: 400,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Identificação do Registro Trailer", "Reg", 1, 1, "9", FieldIDNumeric, SemKeyword, "", "9 = Trailer."),
			fEnumNum("codigo_retorno", "Identificação do Arquivo Retorno", "Oper", 2, 2, "remessa_retorno", false, false, "", "2 = Retorno."),
			fIDNum("codigo_servico", "Identificação Tipo de Registro / Serviço", "Serv", 3, 4, false, false, "", "01 = Cobrança."),
			fBank("codigo_banco", "Código do Banco na Compensação", "Banco", 5, 7, false, false, ""),
			fFiller("brancos_1", "Brancos", 8, 17, ""),
			fNum("qtd_titulos_cobranca", "Quantidade de Títulos em Cobrança", "QtdTit", 18, 25, false, true, "", "Quantidade de títulos em cobrança simples."),
			fDec("valor_total_cobranca", "Valor Total em Cobrança", "VlTotal", 26, 39, 2, false, true, "", "Valor total em cobrança simples."),
			fIDNum("numero_aviso_bancario", "Nº do Aviso Bancário", "Aviso", 40, 47, false, false, "", "Número do aviso bancário."),
			fFiller("totais_complementares", "Totalizadores Complementares / Ocorrências / Brancos", 48, 394, ""),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 395, 400, true, true, "", "Sequencial do último registro."),
		},
	}
)

func init() {
	cnab400DetalheRemessaGeneric.Fields = cnab400DetalheRemessaItau.Fields
}

// MatchCNAB400Record selects the appropriate CNAB 400 RecordSpec based on record type, direction, and bank code.
func MatchCNAB400Record(line string, dir Direction, bankCode string) *RecordSpec {
	if len(line) < 1 {
		return nil
	}
	regType := sliceRunes(line, isPureASCII(line), 0, 1)
	switch regType {
	case "0":
		if dir == DirectionRetorno {
			switch bankCode {
			case "341":
				return cnab400HeaderRetornoItau
			case "237":
				return cnab400HeaderRetornoBradesco
			default:
				return cnab400HeaderRetornoGeneric
			}
		}
		switch bankCode {
		case "237":
			return cnab400HeaderRemessaBradesco
		case "001":
			return cnab400HeaderRemessaBB
		case "033":
			return cnab400HeaderRemessaSantander
		case "748":
			return cnab400HeaderRemessaSicredi
		case "756":
			return cnab400HeaderRemessaSicoob
		default:
			return cnab400HeaderRemessaGeneric
		}
	case "1":
		if dir == DirectionRetorno {
			switch bankCode {
			case "341":
				return cnab400DetalheRetornoItau
			case "237":
				return cnab400DetalheRetornoBradesco
			case "001":
				return cnab400DetalheRetornoBB
			default:
				return cnab400DetalheRetornoGeneric
			}
		}
		switch bankCode {
		case "341":
			return cnab400DetalheRemessaItau
		case "237":
			return cnab400DetalheRemessaBradesco
		case "033":
			return cnab400DetalheRemessaSantander
		case "001":
			return cnab400DetalheRemessaBB1
		default:
			return cnab400DetalheRemessaGeneric
		}
	case "7":
		if dir == DirectionRetorno {
			return cnab400DetalheRetornoBB
		}
		return cnab400DetalheRemessaBB7
	case "2":
		return cnab400Registro2Mensagem
	case "3":
		return cnab400Registro3Rateio
	case "4":
		return cnab400Registro4Pix
	case "5":
		return cnab400Registro5Complemento
	case "9":
		if dir == DirectionRetorno {
			return cnab400TrailerRetorno
		}
		if bankCode == "033" {
			return cnab400TrailerRemessaSantander
		}
		return cnab400TrailerRemessa
	default:
		return nil
	}
}

// AllCNAB400Specs returns all static CNAB 400 specs (used for invariant verification tests).
func AllCNAB400Specs() []*RecordSpec {
	return []*RecordSpec{
		cnab400HeaderRemessaGeneric,
		cnab400HeaderRemessaBradesco,
		cnab400HeaderRemessaBB,
		cnab400HeaderRemessaSantander,
		cnab400HeaderRemessaSicredi,
		cnab400HeaderRemessaSicoob,
		cnab400HeaderRetornoItau,
		cnab400HeaderRetornoBradesco,
		cnab400HeaderRetornoGeneric,
		cnab400DetalheRemessaItau,
		cnab400DetalheRemessaGeneric,
		cnab400DetalheRemessaBradesco,
		cnab400DetalheRemessaSantander,
		cnab400DetalheRemessaBB1,
		cnab400DetalheRemessaBB7,
		cnab400DetalheRetornoItau,
		cnab400DetalheRetornoBradesco,
		cnab400DetalheRetornoBB,
		cnab400DetalheRetornoGeneric,
		cnab400Registro2Mensagem,
		cnab400Registro3Rateio,
		cnab400Registro4Pix,
		cnab400Registro5Complemento,
		cnab400TrailerRemessa,
		cnab400TrailerRemessaSantander,
		cnab400TrailerRetorno,
	}
}
