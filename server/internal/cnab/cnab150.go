package cnab

import "strings"

// FEBRABAN CNAB 150 (Débito Automático / Arrecadação SIACC — 150 bytes per line) specifications.
// Note: Per FEBRABAN CNAB 150 official standard, Tipo de Identificação uses 1 = CNPJ and 2 = CPF.
var (
	cnab150RegA = &RecordSpec{
		ID: "cnab150_reg_a", Name: "Registro A — Header de Arquivo (Débito Automático / Arrecadação)", Badge: "A HDR-150 ",
		Description: "Cabeçalho obrigatório do arquivo CNAB 150 (FEBRABAN Débito Automático / Arrecadação).",
		Layout:      LayoutCNAB150, RecordType: "A", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "A", FieldAlpha, SemKeyword, "A01", "A = Header de Arquivo."),
			fEnumNum("codigo_remessa", "Código de Remessa / Retorno", "Tipo", 2, 2, "remessa_retorno", true, true, "A02", "1 = Remessa (Empresa -> Banco), 2 = Retorno (Banco -> Empresa)."),
			withSem(fAlpha("codigo_convenio", "Código do Convênio", "Convênio", 3, 22, true, true, "A03", "Código do convênio firmado entre empresa e banco."), SemVariable),
			fAlpha("nome_empresa", "Nome da Empresa", "Empresa", 23, 42, true, true, "A04", "Nome/razão social da empresa conveniada."),
			fBank("codigo_banco", "Código do Banco", "Banco", 43, 45, true, true, "A05"),
			fAlpha("nome_banco", "Nome do Banco", "NomeBco", 46, 65, false, false, "A06", "Nome do banco depositário."),
			fDate("data_geracao", "Data de Geração do Arquivo", "Data", 66, 73, FieldDateYYYYMMDD, true, true, "A07", "Data de geração no formato AAAAMMDD."),
			fIDNum("nsa", "Número Sequencial do Arquivo (NSA)", "NSA", 74, 79, true, true, "A08", "Número sequencial do arquivo (incrementado a cada envio)."),
			fIDNum("versao_layout", "Versão do Layout", "Versão", 80, 81, true, false, "A09", "Versão do layout FEBRABAN (04, 05, 06 ou 08)."),
			fAlpha("identificacao_servico", "Identificação do Serviço", "Serviço", 82, 98, true, true, "A10", "DEBITO AUTOMATICO ou CODIGO DE BARRAS."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 99, 150, "A11"),
		},
	}

	cnab150RegB = &RecordSpec{
		ID: "cnab150_reg_b", Name: "Registro B — Cadastramento / Exclusão de Débito Automático", Badge: "B CAD-DEB ",
		Description: "Inclusão ou exclusão de optante no débito automático (Banco -> Empresa).",
		Layout:      LayoutCNAB150, RecordType: "B", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "B", FieldAlpha, SemKeyword, "B01", "B = Cadastramento / Exclusão."),
			withSem(fAlpha("id_cliente_empresa", "Identificação do Cliente na Empresa", "IdCli", 2, 26, true, true, "B02", "Identificador único do cliente/consumidor na empresa."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, true, false, "B03", "Agência do correntista."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco (Conta)", "Conta", 31, 44, true, true, "B04", "Número da conta para débito."), SemNamespace),
			fDate("data_opcao_exclusao", "Data da Opção / Exclusão", "Data", 45, 52, FieldDateYYYYMMDD, true, true, "B05", "Data da opção ou exclusão (AAAAMMDD)."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 53, 149, "B06"),
			withDomain(fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "", true, true, "B07", "1 = Exclusão de Optante, 2 = Inclusão de Optante."), map[string]string{"1": "Exclusão de Optante", "2": "Inclusão de Optante"}),
		},
	}

	cnab150RegC = &RecordSpec{
		ID: "cnab150_reg_c", Name: "Registro C — Ocorrências no Cadastramento", Badge: "C OC-CAD  ",
		Description: "Retorno da empresa sobre ocorrências ou rejeições no cadastramento de débito automático.",
		Layout:      LayoutCNAB150, RecordType: "C", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "C", FieldAlpha, SemKeyword, "C01", "C = Ocorrências no Cadastramento."),
			withSem(fAlpha("id_cliente_empresa", "Identificação do Cliente na Empresa", "IdCli", 2, 26, true, true, "C02", "Identificador do cliente na empresa."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, false, false, "C03", "Agência."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco", "Conta", 31, 44, false, false, "C04", "Conta do cliente."), SemNamespace),
			fAlpha("ocorrencia_1", "Ocorrência 1", "Ocorr1", 45, 84, false, true, "C05", "Descrição da ocorrência 1."),
			fAlpha("ocorrencia_2", "Ocorrência 2", "Ocorr2", 85, 124, false, false, "C06", "Descrição da ocorrência 2."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 125, 149, "C07"),
			withDomain(fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "", true, true, "C08", "1 = Exclusão de Optante, 2 = Inclusão de Optante."), map[string]string{"1": "Exclusão de Optante", "2": "Inclusão de Optante"}),
		},
	}

	cnab150RegD = &RecordSpec{
		ID: "cnab150_reg_d", Name: "Registro D — Alteração da Identificação do Cliente", Badge: "D ALT-CLI ",
		Description: "Solicitação de alteração de cadastro/identificação do cliente na empresa.",
		Layout:      LayoutCNAB150, RecordType: "D", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "D", FieldAlpha, SemKeyword, "D01", "D = Alteração da Identificação."),
			withSem(fAlpha("id_cliente_anterior", "Identificação do Cliente na Empresa — Anterior", "IdAnt", 2, 26, true, true, "D02", "Identificador anterior."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, false, false, "D03", "Agência."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco", "Conta", 31, 44, false, false, "D04", "Conta."), SemNamespace),
			withSem(fAlpha("id_cliente_atual", "Identificação do Cliente na Empresa — Atual", "IdAtual", 45, 69, true, true, "D05", "Novo identificador."), SemVariable),
			fAlpha("ocorrencia", "Ocorrência / Motivo", "Ocorr", 70, 129, false, false, "D06", "Motivo da alteração."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 130, 149, "D07"),
			withDomain(fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "", true, true, "D08", "0 = Alteração, 1 = Exclusão."), map[string]string{"0": "Alteração de Identificação", "1": "Exclusão de Optante"}),
		},
	}

	cnab150RegE = &RecordSpec{
		ID: "cnab150_reg_e", Name: "Registro E — Lançamento de Débito em Conta", Badge: "E DÉBITO  ",
		Description: "Registro principal de remessa de cobrança para débito em conta corrente (Empresa -> Banco).",
		Layout:      LayoutCNAB150, RecordType: "E", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "E", FieldAlpha, SemKeyword, "E01", "E = Débito em Conta."),
			withSem(fAlpha("id_cliente_empresa", "Identificação do Cliente na Empresa", "IdCli", 2, 26, true, true, "E02", "Identificação do cliente/contrato na empresa."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, true, false, "E03", "Agência do cliente."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco (Conta)", "Conta", 31, 44, true, false, "E04", "Conta corrente para débito."), SemNamespace),
			fDate("data_vencimento", "Data do Vencimento / Débito", "Venc", 45, 52, FieldDateYYYYMMDD, true, true, "E05", "Data prevista do débito (AAAAMMDD)."),
			fDec("valor_debito", "Valor do Débito", "Valor", 53, 67, 2, true, true, "E06", "Valor a debitar (13 inteiros + 2 decimais)."),
			withDomain(fEnumNum("codigo_moeda", "Código da Moeda", "Moeda", 68, 69, "", true, false, "E07", "01 = UFIR, 03 = Real (BRL)."), map[string]string{"01": "UFIR", "03": "Real (BRL)"}),
			withSem(fAlpha("uso_empresa", "Uso da Empresa", "UsoEmp", 70, 129, false, false, "E08", "Controle interno da empresa."), SemVariable),
			fEnumNum("tipo_inscricao", "Tipo de Identificação (FEBRABAN 150: 1=CNPJ, 2=CPF)", "TpInsc", 130, 130, "tipo_inscricao_150", false, false, "E09", "No padrão oficial FEBRABAN CNAB 150: 1 = CNPJ, 2 = CPF."),
			fDoc("numero_inscricao", "CPF / CNPJ do Cliente", "CPF/CNPJ", 131, 145, "tipo_inscricao", false, false, "E10", "CNPJ ou CPF do titular (conforme pos. 130)."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 146, 149, "E11"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "movimento_cnab150", true, true, "E12", "0 = Débito Normal, 1 = Cancelamento, 5 = Inclusão."),
		},
	}

	cnab150RegF = &RecordSpec{
		ID: "cnab150_reg_f", Name: "Registro F — Retorno do Débito Automático", Badge: "F RET-DEB ",
		Description: "Resultado do processamento do débito automático enviado pelo banco (Banco -> Empresa).",
		Layout:      LayoutCNAB150, RecordType: "F", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "F", FieldAlpha, SemKeyword, "F01", "F = Retorno de Débito."),
			withSem(fAlpha("id_cliente_empresa", "Identificação do Cliente na Empresa", "IdCli", 2, 26, true, true, "F02", "Identificação do cliente na empresa."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, true, false, "F03", "Agência."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco (Conta)", "Conta", 31, 44, true, false, "F04", "Conta corrente."), SemNamespace),
			fDate("data_vencimento", "Data Original de Vencimento / Efetivação", "Data", 45, 52, FieldDateYYYYMMDD, true, true, "F05", "Data do débito (AAAAMMDD)."),
			fDec("valor_debito", "Valor Original / Debitado", "Valor", 53, 67, 2, true, true, "F06", "Valor debitado ou tentado."),
			fEnumNum("codigo_retorno", "Código de Retorno / Ocorrência", "Ret", 68, 69, "ocorrencia_cnab150", true, true, "F07", "00 = Débito Efetuado, 01 = Insuficiência de Fundos, etc."),
			withSem(fAlpha("uso_empresa", "Uso da Empresa", "UsoEmp", 70, 129, false, false, "F08", "Identificação enviada na remessa."), SemVariable),
			fEnumNum("tipo_inscricao", "Tipo de Identificação (FEBRABAN 150: 1=CNPJ, 2=CPF)", "TpInsc", 130, 130, "tipo_inscricao_150", false, false, "F09", "1 = CNPJ, 2 = CPF."),
			fDoc("numero_inscricao", "CPF / CNPJ do Cliente", "CPF/CNPJ", 131, 145, "tipo_inscricao", false, false, "F10", "CNPJ ou CPF do titular."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 146, 149, "F11"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "movimento_cnab150", true, false, "F12", "Código de movimento."),
		},
	}

	// Registro G — FEBRABAN 150 Retorno de Arrecadação com Código de Barras (Concessionárias / Tributos)
	cnab150RegG = &RecordSpec{
		ID: "cnab150_reg_g", Name: "Registro G — Retorno de Arrecadação com Código de Barras", Badge: "G ARREC   ",
		Description: "Registro oficial FEBRABAN 150 de retorno de recebimentos de arrecadação/tributos com código de barras.",
		Layout:      LayoutCNAB150, RecordType: "G", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "G", FieldAlpha, SemKeyword, "G01", "G = Recebimento com Código de Barras."),
			withSem(fAlpha("id_agencia_conta", "Identificação da Agência / Conta / Convênio", "Ag/Cta", 2, 21, false, false, "G02", "Identificação da agência/conta creditada."), SemNamespace),
			fDate("data_pagamento", "Data do Pagamento", "DtPag", 22, 29, FieldDateYYYYMMDD, true, true, "G03", "Data do pagamento pelo contribuinte (AAAAMMDD)."),
			fDate("data_credito", "Data do Crédito", "DtCréd", 30, 37, FieldDateYYYYMMDD, false, true, "G04", "Data do crédito à concessionária/órgão (AAAAMMDD)."),
			FieldSpec{Key: "codigo_barras", Name: "Código de Barras (Arrecadação/Concessionária)", ShortLabel: "CodBarras", Start: 38, End: 81, Type: FieldBarcode, Required: true, Important: true, Picture: "9(44)", FebrabanCode: "G05", Description: "Código de barras de 44 dígitos da guia arrecadada (inicia com 8).", Semantic: SemVariable},
			fDec("valor_recebido", "Valor Recebido", "Valor", 82, 93, 2, true, true, "G06", "Valor recebido (10 inteiros + 2 decimais)."),
			fDec("valor_tarifa", "Valor da Tarifa", "Tarifa", 94, 100, 2, false, false, "G07", "Valor da tarifa cobrada pelo banco (5 inteiros + 2 decimais)."),
			fIDNum("nsr", "Número Sequencial do Registro (NSR)", "NSR", 101, 108, false, false, "G08", "Número sequencial do registro."),
			withSem(fAlpha("codigo_agencia_arrecadadora", "Código da Agência Arrecadadora", "AgArrec", 109, 116, false, false, "G09", "Agência arrecadadora."), SemNamespace),
			withDomain(fEnumNum("forma_arrecadacao", "Forma de Arrecadação / Captura", "Forma", 117, 117, "", false, false, "G10", "1=Guichê, 2=Arrecadação Eletrônica, 3=Internet, 4=Outros."), map[string]string{"1": "Guichê de Caixa", "2": "Arrecadação Eletrônica / ATM", "3": "Internet / Home Banking", "4": "Outros", "5": "Correspondente Bancário", "6": "Telefone", "7": "Arquivo Eletrônico", "8": "Débito em Conta"}),
			withSem(fAlpha("numero_autenticacao", "Número de Autenticação / Código de Transação", "Autentic", 118, 140, false, false, "G11", "Autenticação bancária."), SemVariable),
			withDomain(fEnumNum("forma_pagamento", "Forma de Pagamento", "MeioPag", 141, 141, "", false, false, "G12", "1=Dinheiro, 2=Cheque, 3=Não identificado."), map[string]string{"1": "Dinheiro", "2": "Cheque", "3": "Não Identificado"}),
			fFiller("reservado_futuro", "Reservado para o Futuro", 142, 150, "G13"),
		},
	}

	cnab150RegH = &RecordSpec{
		ID: "cnab150_reg_h", Name: "Registro H — Ocorrência de Alteração de Cadastro", Badge: "H OC-ALT  ",
		Description: "Retorno do banco sobre a solicitação de alteração de cadastro (Registro D).",
		Layout:      LayoutCNAB150, RecordType: "H", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "H", FieldAlpha, SemKeyword, "H01", "H = Ocorrência de Alteração."),
			withSem(fAlpha("id_cliente_anterior", "Identificação do Cliente — Anterior", "IdAnt", 2, 26, true, true, "H02", "Identificação anterior."), SemVariable),
			withSem(fAlpha("agencia_debito", "Agência para Débito", "Ag", 27, 30, false, false, "H03", "Agência."), SemNamespace),
			withSem(fAlpha("id_cliente_banco", "Identificação do Cliente no Banco", "Conta", 31, 44, false, false, "H04", "Conta."), SemNamespace),
			withSem(fAlpha("id_cliente_atual", "Identificação do Cliente — Atual", "IdAtual", 45, 69, false, true, "H05", "Nova identificação."), SemVariable),
			fAlpha("ocorrencia", "Ocorrência / Motivo da Recusa", "Ocorr", 70, 127, false, true, "H06", "Motivo da ocorrência."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 128, 149, "H07"),
			fEnumNum("codigo_movimento", "Código de Movimento", "Mov", 150, 150, "movimento_cnab150", false, false, "H08", "Código de movimento."),
		},
	}

	cnab150RegI = &RecordSpec{
		ID: "cnab150_reg_i", Name: "Registro I — Incentivo de Débito Automático", Badge: "I INCENT  ",
		Description: "Registro de incentivo/adesão ao débito automático.",
		Layout:      LayoutCNAB150, RecordType: "I", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "I", FieldAlpha, SemKeyword, "I01", "I = Incentivo."),
			withSem(fAlpha("id_cliente_empresa", "Identificação do Cliente na Empresa", "IdCli", 2, 26, true, true, "I02", "Identificador do cliente."), SemVariable),
			fEnumNum("tipo_inscricao", "Tipo de Inscrição (FEBRABAN 150: 1=CNPJ, 2=CPF)", "TpInsc", 27, 27, "tipo_inscricao_150", false, false, "I03", "1 = CNPJ, 2 = CPF."),
			fDoc("numero_inscricao", "CPF / CNPJ do Consumidor", "CPF/CNPJ", 28, 41, "tipo_inscricao", false, true, "I04", "CNPJ ou CPF."),
			fAlpha("nome_consumidor", "Nome do Consumidor", "Nome", 42, 81, false, true, "I05", "Nome do consumidor."),
			fAlpha("cidade_consumidor", "Cidade do Consumidor", "Cidade", 82, 111, false, false, "I06", "Cidade."),
			fAlpha("uf_consumidor", "UF do Consumidor", "UF", 112, 113, false, false, "I07", "UF."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 114, 150, "I08"),
		},
	}

	cnab150RegJ = &RecordSpec{
		ID: "cnab150_reg_j", Name: "Registro J — Confirmação de Processamento de Arquivos", Badge: "J CONF    ",
		Description: "Confirmação de processamento do NSA recebido pelo banco.",
		Layout:      LayoutCNAB150, RecordType: "J", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "J", FieldAlpha, SemKeyword, "J01", "J = Confirmação de Processamento."),
			fIDNum("nsa_processado", "NSA Processado", "NSA", 2, 7, true, true, "J02", "Número sequencial do arquivo processado."),
			fDate("data_geracao", "Data de Geração do Arquivo Processado", "Data", 8, 15, FieldDateYYYYMMDD, true, true, "J03", "AAAAMMDD."),
			fNum("total_registros", "Total de Registros Processados", "QtdReg", 16, 21, true, true, "J04", "Total de registros."),
			fDec("valor_total", "Valor Total Processado", "Total", 22, 38, 2, true, true, "J05", "Somatório de valores processados."),
			fDate("data_processamento", "Data do Processamento", "DtProc", 39, 46, FieldDateYYYYMMDD, false, false, "J06", "AAAAMMDD."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 47, 150, "J07"),
		},
	}

	cnab150RegK = &RecordSpec{
		ID: "cnab150_reg_k", Name: "Registro K — Recebimento de Arrecadação (Legado)", Badge: "K ARREC   ",
		Description: "Detalhe de recebimento de arrecadação/tributos no padrão 150 bytes.",
		Layout:      LayoutCNAB150, RecordType: "K", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "K", FieldAlpha, SemKeyword, "K01", "K = Arrecadação."),
			fAlpha("dados_arrecadacao", "Dados da Arrecadação / Código de Barras / Valor", "DadosK", 2, 150, false, true, "K02", "Conteúdo do registro K."),
		},
	}

	cnab150RegL = &RecordSpec{
		ID: "cnab150_reg_l", Name: "Registro L — Cronograma de Faturamento", Badge: "L CRONOG  ",
		Description: "Cronograma de faturamento de contas enviadas pela empresa conveniada.",
		Layout:      LayoutCNAB150, RecordType: "L", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "L", FieldAlpha, SemKeyword, "L01", "L = Cronograma de Faturamento."),
			fDate("data_faturamento", "Data do Faturamento de Contas", "DtFat", 2, 9, FieldDateYYYYMMDD, true, true, "L02", "AAAAMMDD."),
			fDate("data_vencimento", "Data de Vencimento da Fatura", "Venc", 10, 17, FieldDateYYYYMMDD, true, true, "L03", "AAAAMMDD."),
			fDate("data_remessa", "Data de Remessa do Arquivo ao Banco", "DtRem", 18, 25, FieldDateYYYYMMDD, false, false, "L04", "AAAAMMDD."),
			fDate("data_remessa_contas", "Data de Remessa das Contas Físicas", "DtContas", 26, 33, FieldDateYYYYMMDD, false, false, "L05", "AAAAMMDD."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 34, 150, "L06"),
		},
	}

	cnab150RegT = &RecordSpec{
		ID: "cnab150_reg_t", Name: "Registro T — Total de Clientes Débito Automático", Badge: "T TOTAL   ",
		Description: "Totalizador de clientes cadastrados no convênio de débito automático.",
		Layout:      LayoutCNAB150, RecordType: "T", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "T", FieldAlpha, SemKeyword, "T01", "T = Total de Clientes."),
			fNum("total_clientes", "Total de Clientes Cadastrados", "QtdCli", 2, 7, true, true, "T02", "Quantidade total de clientes."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 8, 150, "T03"),
		},
	}

	cnab150RegX = &RecordSpec{
		ID: "cnab150_reg_x", Name: "Registro X — Relação de Agências", Badge: "X AGÊNCIAS",
		Description: "Cadastro de agências bancárias conveniadas no padrão CNAB 150.",
		Layout:      LayoutCNAB150, RecordType: "X", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "X", FieldAlpha, SemKeyword, "X01", "X = Relação de Agências."),
			withSem(fAlpha("codigo_agencia", "Código da Agência", "Ag", 2, 5, true, true, "X02", "Código da agência."), SemNamespace),
			fAlpha("nome_agencia", "Nome da Agência", "NomeAg", 6, 35, false, true, "X03", "Nome da agência."),
			fAlpha("endereco_agencia", "Endereço da Agência", "End", 36, 65, false, false, "X04", "Endereço."),
			fAlpha("numero_agencia", "Número", "Nº", 66, 70, false, false, "X05", "Número."),
			fCEP("cep_agencia", "CEP", "CEP", 71, 78, false, false, "X06", "CEP."),
			fAlpha("cidade_agencia", "Cidade", "Cidade", 79, 98, false, false, "X07", "Cidade."),
			fAlpha("uf_agencia", "UF", "UF", 99, 100, false, false, "X08", "UF."),
			fAlpha("situacao_agencia", "Situação da Agência", "Sit", 101, 101, false, false, "X09", "A = Ativa, B = Em encerramento."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 102, 150, "X10"),
		},
	}

	cnab150RegZ = &RecordSpec{
		ID: "cnab150_reg_z", Name: "Registro Z — Trailer de Arquivo (CNAB 150)", Badge: "Z TRL-150 ",
		Description: "Rodapé obrigatório do arquivo CNAB 150 com quantidade total de registros e valor total.",
		Layout:      LayoutCNAB150, RecordType: "Z", Width: 150,
		Fields: []FieldSpec{
			fConst("codigo_registro", "Código do Registro", "Reg", 1, 1, "Z", FieldAlpha, SemKeyword, "Z01", "Z = Trailer de Arquivo."),
			fNum("total_registros", "Total de Registros do Arquivo", "QtdReg", 2, 7, true, true, "Z02", "Quantidade total de registros (incluindo Header A e Trailer Z)."),
			fDec("valor_total", "Valor Total dos Registros do Arquivo", "Total", 8, 24, 2, true, true, "Z03", "Somatório dos valores dos registros de movimento (E/F/G)."),
			fFiller("reservado_futuro", "Reservado para o Futuro", 25, 150, "Z04"),
		},
	}
)

// MatchCNAB150Record returns the RecordSpec for a CNAB 150 line.
func MatchCNAB150Record(line string) *RecordSpec {
	if len(line) < 1 {
		return nil
	}
	switch strings.ToUpper(sliceRunes(line, isPureASCII(line), 0, 1)) {
	case "A":
		return cnab150RegA
	case "B":
		return cnab150RegB
	case "C":
		return cnab150RegC
	case "D":
		return cnab150RegD
	case "E":
		return cnab150RegE
	case "F":
		return cnab150RegF
	case "G":
		return cnab150RegG
	case "H":
		return cnab150RegH
	case "I":
		return cnab150RegI
	case "J":
		return cnab150RegJ
	case "K":
		return cnab150RegK
	case "L":
		return cnab150RegL
	case "T":
		return cnab150RegT
	case "X":
		return cnab150RegX
	case "Z":
		return cnab150RegZ
	default:
		return nil
	}
}

// AllCNAB150Specs returns all static CNAB 150 specs (used for invariant verification tests).
func AllCNAB150Specs() []*RecordSpec {
	return []*RecordSpec{
		cnab150RegA, cnab150RegB, cnab150RegC, cnab150RegD,
		cnab150RegE, cnab150RegF, cnab150RegG, cnab150RegH,
		cnab150RegI, cnab150RegJ, cnab150RegK, cnab150RegL,
		cnab150RegT, cnab150RegX, cnab150RegZ,
	}
}
