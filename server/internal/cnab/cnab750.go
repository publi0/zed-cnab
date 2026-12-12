package cnab

// FEBRABAN CNAB 750 (Pix em Lote — 750 bytes per line) specifications.
// Note: Individual PSPs (BB, Itaú, Bradesco, Santander, Caixa) may vary optional fields after pos. 250.
var (
	cnab750Header = &RecordSpec{
		ID: "cnab750_header", Name: "Header de Arquivo — Pix (CNAB 750)", Badge: "0 HDR-PIX ",
		Description: "Cabeçalho obrigatório do arquivo CNAB 750 (FEBRABAN Pix em Lote).",
		Layout:      LayoutCNAB750, RecordType: "0", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "0", FieldIDNumeric, SemKeyword, "H01", "0 = Header de Arquivo Pix."),
			fEnumNum("tipo_operacao", "Tipo de Operação", "Oper", 2, 2, "remessa_retorno", true, true, "H02", "1 = Remessa, 2 = Retorno."),
			fAlpha("literal_operacao", "Literal de Remessa / Retorno", "Literal", 3, 9, true, false, "H03", "REMESSA ou RETORNO."),
			fIDNum("codigo_servico", "Código do Serviço", "Serv", 10, 11, true, false, "H04", "02 = Pix."),
			fAlpha("literal_servico", "Literal de Serviço", "LitServ", 12, 26, true, true, "H05", "PIX."),
			fISPB("ispb_psp", "ISPB do PSP Recebedor", "ISPB", 27, 34, true, true, "H06", "Código ISPB de 8 dígitos do PSP (Banco/IP) no SPI (00000000 = Banco do Brasil)."),
			fEnumNum("tipo_inscricao_recebedor", "Tipo de Inscrição do Usuário Recebedor", "TpInsc", 35, 36, "tipo_inscricao_2", true, false, "H07", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_recebedor", "CPF / CNPJ do Usuário Recebedor", "CPF/CNPJ", 37, 50, "tipo_inscricao_recebedor", true, true, "H08", "CPF ou CNPJ do recebedor."),
			fIDNum("agencia", "Agência do Usuário Recebedor", "Ag", 51, 54, false, false, "H09", "Agência."),
			withSem(fAlpha("conta", "Conta Transacional do Recebedor", "Conta", 55, 74, false, false, "H10", "Número da conta transacional (alfanumérico X(20) conforme FEBRABAN Pix)."), SemNamespace),
			fEnum("tipo_conta", "Tipo de Conta", "TpCta", 75, 78, "tipo_conta_750", false, false, "H11", "CACC=Conta Corrente, SVGS=Poupança, SLRY=Salário, TRAN=Conta Pagamento."),
			FieldSpec{Key: "chave_pix", Name: "Chave Pix Padrão do Recebedor", ShortLabel: "ChavePix", Start: 79, End: 155, Type: FieldPixKey, Important: true, Picture: "X(77)", FebrabanCode: "H12", Description: "Chave Pix principal da conta (CPF, CNPJ, E-mail, Telefone ou EVP).", Semantic: SemVariable},
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 156, 163, FieldDateYYYYMMDD, true, true, "H13", "AAAAMMDD."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio", "Convênio", 164, 193, false, false, "H14", "Código do convênio no PSP."), SemVariable),
			fAlpha("exclusivo_psp", "Uso Exclusivo do PSP / Informações Adicionais", "UsoPSP", 194, 253, false, false, "H15", "Reservado para uso exclusivo do PSP."),
			fAlpha("nome_recebedor", "Nome do Usuário Recebedor", "Recebedor", 254, 353, false, true, "H16", "Razão social ou nome do recebedor."),
			fFiller("exclusivo_febraban", "Uso Exclusivo FEBRABAN / Brancos", 354, 731, "H17"),
			fIDNum("nsa", "Número Sequencial do Arquivo (NSA)", "NSA", 732, 741, true, true, "H18", "Número sequencial de controle do arquivo."),
			fIDNum("versao_layout", "Versão do Layout CNAB 750", "Versão", 742, 744, true, false, "H19", "Ex: 001, 002, 003."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "H20", "000001."),
		},
	}

	cnab750Reg1Transacao = &RecordSpec{
		ID: "cnab750_reg1_transacao", Name: "Registro 1 — Detalhe Cobrança / Transação Pix", Badge: "1 COB-PIX ",
		Description: "Registro principal de cobrança Pix (QR Code Estático/Dinâmico/Vencimento) ou confirmação de liquidação.",
		Layout:      LayoutCNAB750, RecordType: "1", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "1", FieldIDNumeric, SemKeyword, "D01", "1 = Detalhe Cobrança Pix."),
			fEnumNum("tipo_inscricao_recebedor", "Tipo de Inscrição do Recebedor", "TpRec", 2, 3, "tipo_inscricao_2", true, false, "D02", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_recebedor", "CPF / CNPJ do Recebedor", "DocRec", 4, 17, "tipo_inscricao_recebedor", true, false, "D03", "CPF ou CNPJ do recebedor."),
			fIDNum("agencia", "Agência do Recebedor", "Ag", 18, 21, false, false, "D04", "Agência."),
			withSem(fAlpha("conta", "Conta Transacional do Recebedor", "Conta", 22, 41, false, false, "D05", "Conta transacional (alfanumérico X(20))."), SemNamespace),
			fEnum("tipo_conta", "Tipo de Conta", "TpCta", 42, 45, "tipo_conta_750", false, false, "D06", "CACC, SVGS, SLRY, TRAN."),
			FieldSpec{Key: "chave_pix", Name: "Chave Pix do Recebedor", ShortLabel: "ChavePix", Start: 46, End: 122, Type: FieldPixKey, Required: true, Important: true, Picture: "X(77)", FebrabanCode: "D07", Description: "Chave Pix vinculada à cobrança.", Semantic: SemVariable},
			fEnumNum("tipo_cobranca", "Tipo de Cobrança Pix", "TpCob", 123, 123, "tipo_cobranca_750", true, true, "D08", "1 = Imediata/Estática, 2 = Com Vencimento, 3 = Pix Automático."),
			fEnumNum("codigo_ocorrencia", "Código de Ocorrência", "Ocorr", 124, 125, "ocorrencia_750", true, true, "D09", "01 = Inclusão, 02 = Alteração, 03 = Baixa, 06 = Liquidação."),
			FieldSpec{Key: "txid", Name: "Identificador da Transação (TxId)", ShortLabel: "TxId", Start: 126, End: 160, Type: FieldTxID, Required: true, Important: true, Picture: "X(35)", FebrabanCode: "D10", Description: "TxId da cobrança Pix (1..25 chars ou '***' para Estático; 26..35 chars para Dinâmico/CobV).", Semantic: SemVariable},
			fNum("tempo_expiracao", "Tempo de Expiração do QR Code (segundos)", "Expir", 161, 175, false, false, "D11", "Tempo de vida do QR Code em segundos (padrão 86400 = 24h)."),
			fDate("data_vencimento", "Data de Vencimento / Referência", "Venc", 176, 183, FieldDateYYYYMMDD, false, true, "D12", "AAAAMMDD."),
			fNum("validade_apos_vencimento", "Validade Após Vencimento (dias)", "ValDias", 184, 187, false, false, "D13", "Quantidade de dias após vencimento em que o título pode ser pago."),
			fDec("valor_original", "Valor Original da Cobrança Pix", "Valor", 188, 204, 2, true, true, "D14", "Valor original em reais (15 inteiros + 2 decimais)."),
			fEnumNum("tipo_inscricao_devedor", "Tipo de Inscrição do Devedor (Pagador)", "TpDev", 205, 206, "tipo_inscricao_2", false, false, "D15", "01 = CPF, 02 = CNPJ."),
			fDoc("numero_inscricao_devedor", "CPF / CNPJ do Devedor", "DocDev", 207, 220, "tipo_inscricao_devedor", false, true, "D16", "CPF ou CNPJ do pagador/devedor."),
			fAlpha("nome_devedor", "Nome do Devedor (Pagador)", "Devedor", 221, 360, false, true, "D17", "Nome ou razão social do devedor (140 chars)."),
			fAlpha("solicitacao_pagador", "Solicitação ao Pagador / Descrição", "Desc", 361, 500, false, false, "D18", "Texto exibido ao pagador no aplicativo do banco (140 chars)."),
			fAlpha("exclusivo_psp", "Uso Exclusivo PSP / URL Location / EndToEndId", "Location/E2E", 501, 640, false, false, "D19", "No retorno pode conter a URL Location do QR Code ou o EndToEndId da liquidação."),
			fAlpha("codigo_status_ou_rejeicao", "Status / Motivos de Rejeição", "Status", 641, 700, false, false, "D20", "Códigos de status ou rejeição retornados pelo PSP."),
			fFiller("exclusivo_febraban", "Uso Exclusivo FEBRABAN / Brancos", 701, 744, "D21"),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "D22", "Sequencial da linha no arquivo."),
		},
	}

	cnab750Reg2InfoAdicionais = &RecordSpec{
		ID: "cnab750_reg2_info_adicionais", Name: "Registro 2 — Informações Adicionais do QR Code Dinâmico", Badge: "2 INFO-PIX",
		Description: "Pares de Nome/Valor exibidos ao pagador na tela de confirmação do Pix.",
		Layout:      LayoutCNAB750, RecordType: "2", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "2", FieldIDNumeric, SemKeyword, "I01", "2 = Informações Adicionais QR Code."),
			FieldSpec{Key: "txid", Name: "Identificador da Transação (TxId)", ShortLabel: "TxId", Start: 2, End: 36, Type: FieldTxID, Required: true, Important: true, Picture: "X(35)", FebrabanCode: "I02", Description: "TxId da cobrança principal (Registro 1).", Semantic: SemVariable},
			fAlpha("nome_campo_1", "Nome da Informação Adicional 1", "Campo1", 37, 86, false, true, "I03", "Rótulo exibido ao pagador (50 chars)."),
			fAlpha("valor_campo_1", "Valor da Informação Adicional 1", "Valor1", 87, 286, false, true, "I04", "Valor da informação 1 (200 chars)."),
			fAlpha("nome_campo_2", "Nome da Informação Adicional 2", "Campo2", 287, 336, false, false, "I05", "Rótulo da informação 2 (50 chars)."),
			fAlpha("valor_campo_2", "Valor da Informação Adicional 2", "Valor2", 337, 536, false, false, "I06", "Valor da informação 2 (200 chars)."),
			fFiller("exclusivo_febraban", "Uso Exclusivo FEBRABAN / Brancos", 537, 744, "I07"),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "I08", "Sequencial do registro."),
		},
	}

	cnab750Reg3Encargos = &RecordSpec{
		ID: "cnab750_reg3_encargos", Name: "Registro 3 — Juros, Multa, Descontos / Pix Automático", Badge: "3 ENC-PIX ",
		Description: "Parâmetros de juros, multa, desconto, abatimento ou recorrência (Pix Automático) vinculados ao TxId.",
		Layout:      LayoutCNAB750, RecordType: "3", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "3", FieldIDNumeric, SemKeyword, "E01", "3 = Encargos / Recorrência Pix."),
			FieldSpec{Key: "txid", Name: "Identificador da Transação (TxId)", ShortLabel: "TxId", Start: 2, End: 36, Type: FieldTxID, Required: true, Important: true, Picture: "X(35)", FebrabanCode: "E02", Description: "TxId da cobrança.", Semantic: SemVariable},
			withDomain(fEnumNum("modalidade_multa", "Modalidade da Multa", "ModMul", 37, 37, "", false, false, "E03", "1 = Valor Fixo, 2 = Percentual."), map[string]string{"1": "Valor Fixo", "2": "Percentual (%)"}),
			withMode(fDec("valor_multa", "Valor / Percentual da Multa", "Multa", 38, 54, 2, false, true, "E04", "Valor ou percentual de multa."), "modalidade_multa"),
			withDomain(fEnumNum("modalidade_juros", "Modalidade de Juros", "ModJur", 55, 55, "", false, false, "E05", "Modalidade BACEN CobV (1..8)."), map[string]string{
				"1": "Valor Dias Corridos", "2": "Percentual ao Dia (Dias Corridos)", "3": "Percentual ao Mês (Dias Corridos)",
				"4": "Percentual ao Ano (Dias Corridos)", "5": "Valor Dias Úteis", "6": "Percentual ao Dia (Dias Úteis)",
				"7": "Percentual ao Mês (Dias Úteis)", "8": "Percentual ao Ano (Dias Úteis)",
			}),
			withMode(fDec("valor_juros", "Valor / Percentual de Juros", "Juros", 56, 72, 2, false, true, "E06", "Valor ou taxa de juros."), "modalidade_juros"),
			withDomain(fEnumNum("modalidade_abatimento", "Modalidade do Abatimento", "ModAbat", 73, 73, "", false, false, "E07", "1 = Valor Fixo, 2 = Percentual."), map[string]string{"1": "Valor Fixo", "2": "Percentual (%)"}),
			withMode(fDec("valor_abatimento", "Valor / Percentual do Abatimento", "Abat", 74, 90, 2, false, false, "E08", "Abatimento."), "modalidade_abatimento"),
			withDomain(fEnumNum("modalidade_desconto", "Modalidade do Desconto", "ModDesc", 91, 91, "", false, false, "E09", "Modalidade BACEN CobV (1..6)."), map[string]string{
				"1": "Valor Fixo até Data", "2": "Percentual até Data", "3": "Valor por Antecipação Dia Corrido",
				"4": "Valor por Antecipação Dia Útil", "5": "Percentual Dia Corrido", "6": "Percentual Dia Útil",
			}),
			fDate("data_desconto_1", "Data Limite Desconto 1", "DtDesc1", 92, 99, FieldDateYYYYMMDD, false, false, "E10", "AAAAMMDD."),
			withMode(fDec("valor_desconto_1", "Valor / Percentual Desconto 1", "Desc1", 100, 116, 2, false, true, "E11", "Valor desconto 1."), "modalidade_desconto"),
			fDate("data_desconto_2", "Data Limite Desconto 2", "DtDesc2", 117, 124, FieldDateYYYYMMDD, false, false, "E12", "AAAAMMDD."),
			withMode(fDec("valor_desconto_2", "Valor / Percentual Desconto 2", "Desc2", 125, 141, 2, false, false, "E13", "Valor desconto 2."), "modalidade_desconto"),
			fDate("data_desconto_3", "Data Limite Desconto 3", "DtDesc3", 142, 149, FieldDateYYYYMMDD, false, false, "E14", "AAAAMMDD."),
			withMode(fDec("valor_desconto_3", "Valor / Percentual Desconto 3", "Desc3", 150, 166, 2, false, false, "E15", "Valor desconto 3."), "modalidade_desconto"),
			fAlpha("dados_recorrencia_ou_brancos", "Dados Complementares / Pix Automático / Brancos", "Compl", 167, 744, false, false, "E16", "Campos adicionais de recorrência ou brancos."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "E17", "Sequencial do registro."),
		},
	}

	cnab750Reg4Devedor = &RecordSpec{
		ID: "cnab750_reg4_devedor", Name: "Registro 4 — Endereço Completo do Devedor / QR Code EMV", Badge: "4 DEV-PIX ",
		Description: "Dados cadastrais complementares do devedor ou payload EMV (Copia e Cola) do QR Code Pix.",
		Layout:      LayoutCNAB750, RecordType: "4", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "4", FieldIDNumeric, SemKeyword, "P01", "4 = Endereço Devedor / Payload EMV."),
			FieldSpec{Key: "txid", Name: "Identificador da Transação (TxId)", ShortLabel: "TxId", Start: 2, End: 36, Type: FieldTxID, Required: true, Important: true, Picture: "X(35)", FebrabanCode: "P02", Description: "TxId da cobrança.", Semantic: SemVariable},
			fAlpha("logradouro_devedor", "Logradouro do Devedor", "End", 37, 236, false, false, "P03", "Logradouro (200 chars)."),
			fAlpha("cidade_devedor", "Cidade do Devedor", "Cidade", 237, 336, false, true, "P04", "Cidade (100 chars)."),
			fAlpha("uf_devedor", "UF do Devedor", "UF", 337, 338, false, false, "P05", "UF (2 chars)."),
			fCEP("cep_devedor", "CEP do Devedor", "CEP", 339, 346, false, false, "P06", "CEP (8 dígitos)."),
			fAlpha("email_ou_emv", "E-mail do Devedor / Payload Pix Copia e Cola (EMV)", "EMV/Email", 347, 744, false, true, "P07", "E-mail ou string EMV completa do QR Code (CRC-16 validado se iniciar com 000201)."),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "P08", "Sequencial do registro."),
		},
	}

	cnab750Reg5Liquidacao = &RecordSpec{
		ID: "cnab750_reg5_liquidacao", Name: "Registro 5 — Retorno de Liquidação / Devolução Pix", Badge: "5 LIQ-PIX ",
		Description: "Detalhamento financeiro de liquidação ou devolução Pix recebida no SPI (EndToEndId, valor pago, tarifa).",
		Layout:      LayoutCNAB750, RecordType: "5", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "5", FieldIDNumeric, SemKeyword, "L01", "5 = Liquidação / Devolução Pix."),
			FieldSpec{Key: "txid", Name: "Identificador da Transação (TxId)", ShortLabel: "TxId", Start: 2, End: 36, Type: FieldTxID, Required: true, Important: true, Picture: "X(35)", FebrabanCode: "L02", Description: "TxId da cobrança liquidada.", Semantic: SemVariable},
			FieldSpec{Key: "end_to_end_id", Name: "Identificador EndToEndId (E2EID BACEN)", ShortLabel: "E2EID", Start: 37, End: 68, Type: FieldE2EID, Required: true, Important: true, Picture: "X(32)", FebrabanCode: "L03", Description: "Identificador único da liquidação/devolução no SPI (32 chars: E/D + ISPB + YYYYMMDDHHMM + seq).", Semantic: SemVariable},
			fDate("data_pagamento", "Data da Liquidação / Pagamento", "DtPag", 69, 76, FieldDateYYYYMMDD, true, true, "L04", "AAAAMMDD."),
			fTime("hora_pagamento", "Hora da Liquidação", "Hora", 77, 82, false, false, "L05", "HHMMSS."),
			fDec("valor_pago", "Valor Efetivamente Pago", "Pago", 83, 99, 2, true, true, "L06", "Valor pago pelo pagador."),
			fDec("valor_tarifa", "Valor da Tarifa Pix", "Tarifa", 100, 116, 2, false, false, "L07", "Tarifa cobrada pelo PSP."),
			fEnumNum("tipo_inscricao_pagador", "Tipo de Inscrição do Pagador", "TpPag", 117, 118, "tipo_inscricao_2", false, false, "L08", "01=CPF, 02=CNPJ."),
			fDoc("numero_inscricao_pagador", "CPF / CNPJ do Pagador", "DocPag", 119, 132, "tipo_inscricao_pagador", false, true, "L09", "CPF ou CNPJ do pagador."),
			fAlpha("nome_pagador", "Nome do Pagador", "Pagador", 133, 272, false, true, "L10", "Nome do pagador (140 chars)."),
			fAlpha("info_pagador", "Informação Enviada pelo Pagador", "InfoPag", 273, 412, false, false, "L11", "Mensagem livre do pagador."),
			fFiller("exclusivo_febraban", "Uso Exclusivo FEBRABAN / Brancos", 413, 744, "L12"),
			fNum("numero_sequencial", "Número Sequencial do Registro", "Seq", 745, 750, true, true, "L13", "Sequencial do registro."),
		},
	}

	cnab750Trailer = &RecordSpec{
		ID: "cnab750_trailer", Name: "Trailer de Arquivo — Pix (CNAB 750)", Badge: "9 TRL-PIX ",
		Description: "Rodapé obrigatório do arquivo CNAB 750 com valor total e quantidade total de registros.",
		Layout:      LayoutCNAB750, RecordType: "9", Width: 750,
		Fields: []FieldSpec{
			fConst("tipo_registro", "Tipo de Registro", "Reg", 1, 1, "9", FieldIDNumeric, SemKeyword, "T01", "9 = Trailer de Arquivo Pix."),
			fFiller("exclusivo_febraban_1", "Uso Exclusivo FEBRABAN / Brancos", 2, 712, "T02"),
			fDec("valor_total", "Valor Total dos Registros", "Total", 713, 729, 2, true, true, "T03", "Somatório dos valores das cobranças/liquidações Pix do arquivo."),
			fNum("qtd_registros_detalhe", "Quantidade Total de Registros de Detalhe", "QtdDet", 730, 744, true, true, "T04", "Quantidade de registros detalhe no arquivo."),
			fNum("numero_sequencial", "Número Sequencial do Último Registro", "Seq", 745, 750, true, true, "T05", "Número total de linhas no arquivo."),
		},
	}
)

// MatchCNAB750Record returns the RecordSpec for a CNAB 750 line.
func MatchCNAB750Record(line string) *RecordSpec {
	if len(line) < 1 {
		return nil
	}
	switch sliceRunes(line, isPureASCII(line), 0, 1) {
	case "0":
		return cnab750Header
	case "1":
		return cnab750Reg1Transacao
	case "2":
		return cnab750Reg2InfoAdicionais
	case "3":
		return cnab750Reg3Encargos
	case "4":
		return cnab750Reg4Devedor
	case "5":
		return cnab750Reg5Liquidacao
	case "9":
		return cnab750Trailer
	default:
		return nil
	}
}

// AllCNAB750Specs returns all static CNAB 750 specs (used for invariant verification tests).
func AllCNAB750Specs() []*RecordSpec {
	return []*RecordSpec{
		cnab750Header,
		cnab750Reg1Transacao,
		cnab750Reg2InfoAdicionais,
		cnab750Reg3Encargos,
		cnab750Reg4Devedor,
		cnab750Reg5Liquidacao,
		cnab750Trailer,
	}
}
