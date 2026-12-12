# zed-cnab — Extensão CNAB para o Editor Zed

Extensão completa em português para o editor **[Zed](https://zed.dev)** dedicada à leitura, inspeção visual de colunas/posições (**1-based FEBRABAN**) e validação bancária de arquivos **CNAB** brasileiros em todos os seus padrões (**CNAB 240, CNAB 400, CNAB 150 e CNAB 750 Pix**).

![Hover de coluna, posições 1-based, breadcrumbs e destaque semântico no Zed](docs/images/zed-hover-colunas.png)

---

## Principais Recursos

### 1. Nome da Coluna e Posição Exata em Tempo Real
- **Cartão de Hover (`K` ou mouse):** exibe o **Nome da Coluna**, a **Posição FEBRABAN 1-based (`086–100`)**, a **posição exata do cursor (`char 6/15`)**, visualização explícita de espaços (`·`), o **valor decodificado** (`R$ 1.250,50`, `2,00%`, `01310-100`, `25/12/2026`, datas sentinela `À Vista` / `Contra Apresentação`, CPF/CNPJ formatado, nome do banco/PSP), **Linha Digitável de 47 dígitos + Fator de Vencimento** (com desambiguação pré/pós-22/02/2025), **decodificação par-a-par de ocorrências `C047-A/B/C` conforme o movimento, `G059` (inclusive `00`) e rejeições CNAB 400 de Itaú e Bradesco**, tabela de reconciliação em Headers/Trailers e navegador de colunas vizinhas (`◀ anterior · atual · próxima ▶`).
- **Breadcrumbs ao vivo (`DocumentSymbol`):** mover o cursor atualiza a barra superior do Zed com `Lote 0001 — Cobrança › L3 [3 SEG-P] › Valor Nominal do Título [086–100]`.
- **Inlay Hints:** badge de largura fixa no início de cada linha (`[3 SEG-P   ]`, preservando o alinhamento vertical da coluna 1) + resumo legível ao final da linha no modo padrão `"summary"`. Para inspeção inline de colunas, alterne para `"key_fields"` ou `"all_fields"` (`Nome[ini–fim]:`).
- **Contraste Semântico & Navegação:** `Semantic Tokens` (`full` até 5.000 linhas + `range` sob demanda para arquivos de 100.000+ linhas) alternando contraste mesmo entre colunas adjacentes do mesmo tipo, `Document Highlight` na coluna sob o cursor, **Go to Definition (`gd`)** (`Q/R/S/Y → P`, `U → T`, `B/C → A`, `J-52 → J`, `Trailer → Header`, `Reg 2/3/4/5 → Reg 1` por `TxId`), **Find References (`gr`)** por `Nosso Número`, `TxId` ou `Lote`, `Expand Selection` (`coluna → linha → lote → arquivo`) e `Folding` de lotes e grupos de segmentos.

### 2. Validação Bancária Profunda & Quick Fixes Seguros (`Cmd+.` / `Ctrl+.`)

![Validação em tempo real e ações de Quick Fix / Fix All no Zed](docs/images/zed-validacao-quickfix.png)

- **Integridade de arquivo e encoding:** detecção de **UTF-8 BOM (`U+FEFF`)** com remoção em 1 clique (`CNAB007`), detecção de arquivos **ISO-8859-1 / Windows-1252 (`U+FFFD`)** (`CNAB008`), comprimento exato por linha, mistura `CRLF`/`LF` e acentuação.
- **Dígitos verificadores reais:**
  - **CPF** (Módulo 11), **CNPJ numérico** e **CNPJ alfanumérico 2026** (Módulo 11 Receita Federal).
  - **DV do Nosso Número Bradesco (`237`, Módulo 11)** e **DAC da Conta Itaú (`341`, Módulo 10)**.
  - **Código de Barras Boleto** (DAC Módulo 11 + cruzamento de valor e vencimento pré/pós-2025 contra o Segmento `J`) e **Concessionária/Tributo** (DAC Módulo 10/11).
  - **CRC-16 CCITT** de payload EMV Pix Copia-e-Cola, validação de **Chave Pix** (CPF, CNPJ alfanumérico, e-mail até 77 chars, telefone E.164, EVP UUID), **TxId** (estático `1..25`/`***` e dinâmico `26..35`) e **`EndToEndId`**.
- **Reconciliação estrutural e financeira:** contagem de lotes, sequenciais, pareamento (`P→Q`, `T→U`, `A→B`, `J→J-52`), duplicidade de `Nosso Número` (240 e 400) e `TxId` (750), totais de Cobrança por carteira (`1..4` em Remessa), Pagamentos, Extrato (`Débitos`/`Créditos`), CNAB 150 (`E`/`F` efetivados/`G`) e CNAB 750 (`1`/`5`).
- **`Fix All` atômico e guarda de largura fixa:** nenhum Quick Fix ou `Fix All` pode encolher ou deslocar colunas (inclusive com texto acentuado NFD como `JOSÉ`), combinando remoção de BOM + campos adjacentes + normalização ASCII + pad/trim em um único passo por linha.
- **Formatador seguro (`Format Document`):** restaura espaços à direita removidos acidentalmente por outros editores e remove BOM UTF-8, sem alterar dados financeiros.

### 3. CLI Integrada (`cnab-lsp`)

![Inspeção de posições 1-based e decodificação de rejeições C047 no terminal](docs/images/cli-inspect-check.png)

```bash
cnab-lsp summary examples/cnab240_cobranca_itau_remessa.rem
cnab-lsp check examples/cnab240_com_erros_validacao.rem
cnab-lsp check --no-strict-ascii examples/cnab240_com_erros_validacao.rem
cnab-lsp inspect examples/cnab240_cobranca_retorno_rejeicao.ret 3
```

---

## Layouts e Bancos Suportados

- **CNAB 240** — Cobrança (`P`, `Q`, `R`, `S` tipos 1/2/3, `T`, `U`, `Y` inclusive `Y-03` Boleto Híbrido Pix), Pagamentos / SISPAG / Pix (`A`, `B`, `B Pix`, `C`, `J`, `J-52` boleto e Pix, `N`, `O`, `W`, `Z`), Extrato / Conciliação (`E`), Alegação (`G`, `H`) e controles (`0`, `1`, `2`, `4`, `5`, `9`), incluindo o dialeto de 14 dígitos do Itaú no Header de Lote Cobrança.
- **CNAB 400** — Layouts dedicados (Remessa e Retorno) para **Itaú (`341`)**, **Bradesco (`237`)** e **Banco do Brasil (`001` — Tipo `1` convênio 6 dígitos e Tipo `7` convênio 7 dígitos)**, Remessa e Trailer dedicados para **Santander (`033`)**, Headers dedicados para **Sicredi (`748` — data `AAAAMMDD`)** e **Sicoob (`756`)**, além de **FEBRABAN Genérico** honestamente identificado (`1 DET-GEN` / `1 DET-RET`) para detalhes de bancos sem layout próprio (ex.: Caixa `104`, Banrisul, retorno Santander, detalhes Sicredi/Sicoob), tabelas próprias de rejeição Itaú/Bradesco e registros complementares (`2` Mensagens/Multa, `3` Rateio, `4` QR Code Pix com CRC-16 EMV, `5` Complemento).
- **CNAB 150** — Débito Automático e Arrecadação SIACC FEBRABAN (todos os registros: `A`, `B`, `C`, `D`, `E`, `F`, `G` Arrecadação com Código de Barras, `H`, `I`, `J`, `K`, `L`, `T`, `X`, `Z`, na convenção oficial `1=CNPJ, 2=CPF`).
- **CNAB 750 (Pix em Lote)** — Base FEBRABAN Pix (`0`, `1`, `2`, `3`, `4`, `5` Liquidação com `EndToEndId`, `9` Trailer), com ISPB `00000000` (Banco do Brasil), TxId estático e dinâmico, conta alfanumérica `X(20)` e validação de Chave Pix. *(Nota: PSPs individuais podem variar campos opcionais após a posição 250 — consulte o manual do seu PSP para campos proprietários.)*

---

## Exemplos Incluídos

O diretório [`examples/`](examples/) traz **11 arquivos prontos** para abrir no Zed ou testar na CLI:

| Arquivo | Layout | Banco / PSP | Cenário demonstrado |
|---|---|---|---|
| [`cnab240_cobranca_itau_remessa.rem`](examples/cnab240_cobranca_itau_remessa.rem) | CNAB 240 | Itaú (`341`) | Remessa de Cobrança (`P`/`Q`/`R`) válida com 2 títulos e reconciliação de lote |
| [`cnab240_cobranca_bb_retorno.ret`](examples/cnab240_cobranca_bb_retorno.ret) | CNAB 240 | Banco do Brasil (`001`) | Retorno de Cobrança (`T`/`U`) com liquidação |
| [`cnab240_cobranca_retorno_rejeicao.ret`](examples/cnab240_cobranca_retorno_rejeicao.ret) | CNAB 240 | Itaú (`341`) | Retorno de Cobrança rejeitado (`03`) com decodificação de motivos `C047` (`16`, `20`, `46`) |
| [`cnab240_pagamentos_bradesco_remessa.rem`](examples/cnab240_pagamentos_bradesco_remessa.rem) | CNAB 240 | Bradesco (`237`) | Remessa de Pagamentos com 2 lotes: TED (`A`/`B`) + Boleto (`J`/`J-52`) com Linha Digitável e fator pós-2025 |
| [`cnab240_com_erros_validacao.rem`](examples/cnab240_com_erros_validacao.rem) | CNAB 240 | Itaú (`341`) | Arquivo de demonstração com 6 erros e 3 avisos (data inválida, CPF, sequencial, acentos, trailer) para testar Quick Fixes e `Fix All` |
| [`cnab400_cobranca_bradesco_remessa.rem`](examples/cnab400_cobranca_bradesco_remessa.rem) | CNAB 400 | Bradesco (`237`) | Remessa de Cobrança Bradesco com DV do Nosso Número válido (`Módulo 11`) |
| [`cnab400_cobranca_itau_retorno.ret`](examples/cnab400_cobranca_itau_retorno.ret) | CNAB 400 | Itaú (`341`) | Retorno de Cobrança Itaú com DAC da conta (`Módulo 10`) e espécie `01 = DM` |
| [`cnab400_cobranca_santander_remessa.rem`](examples/cnab400_cobranca_santander_remessa.rem) | CNAB 400 | Santander (`033`) | Remessa de Cobrança Santander com Detalhe e Trailer dedicados |
| [`cnab150_debito_automatico.rem`](examples/cnab150_debito_automatico.rem) | CNAB 150 | Banco do Brasil (`001`) | Remessa de Débito Automático (`A`/`E`/`Z`) com CPF (`2`) e CNPJ (`1`) |
| [`cnab150_arrecadacao_retorno.ret`](examples/cnab150_arrecadacao_retorno.ret) | CNAB 150 | Banco do Brasil (`001`) | Retorno de Arrecadação com Registro `G` e código de barras de concessionária (`Módulo 10`) |
| [`cnab750_pix_remessa.rem`](examples/cnab750_pix_remessa.rem) | CNAB 750 | Itaú (`ISPB 60701190`) | Remessa Pix em Lote (`0`/`1`/`2`/`9`) com TxId dinâmico e chave Pix |

Além disso, [`server/internal/cnab/testdata/`](server/internal/cnab/testdata/README.md) inclui 3 arquivos reais anonimizados de retorno bancário (Bradesco 400, BB 400 Tipo 7 e Caixa 240 SIGCB) usados como testes golden externos independentes.

---

> ### ⚠️ CONFIGURAÇÃO OBRIGATÓRIA NO ZED (LEIA ANTES DE SALVAR UM CNAB!)
>
> Por padrão, o Zed **remove espaços à direita ao salvar** (`remove_trailing_whitespace_on_save: true`) e mantém `semantic_tokens` e `inlay_hints` desligados. Como arquivos CNAB dependem de espaços à direita para manter a largura fixa (`150` / `240` / `400` / `750`), **adicione obrigatoriamente o bloco abaixo ao seu `settings.json` do Zed** (também disponível em [`zed-settings-example.json`](zed-settings-example.json)).
>
> Se algum editor já tiver removido espaços à direita de um arquivo CNAB, use **`Format Document`** no Zed para recompor a largura oficial sem tocar nos dados financeiros.

```json
{
  "languages": {
    "CNAB": {
      "remove_trailing_whitespace_on_save": false,
      "ensure_final_newline_on_save": false,
      "format_on_save": "off",
      "soft_wrap": "none",
      "semantic_tokens": "full",
      "inlay_hints": {
        "enabled": true,
        "show_type_hints": true,
        "show_parameter_hints": true,
        "show_other_hints": true
      },
      "show_edit_predictions": false
    }
  },
  "diagnostics": {
    "inline": {
      "enabled": true
    }
  },
  "lsp": {
    "cnab-lsp": {
      "settings": {
        "inlayHintsMode": "summary",
        "showLineBadge": true,
        "showEndSummary": true,
        "strictAscii": true,
        "maxDiagnostics": 500
      }
    }
  }
}
```

---

## Instalação no Zed

### 1. Compilar e instalar o servidor `cnab-lsp`

Requer **Go 1.24+** (zero dependências externas):

```bash
git clone https://github.com/publi0/zed-cnab.git
cd zed-cnab
make install
```

Instala o binário em `~/.local/bin/cnab-lsp` (ou `sudo make install PREFIX=/usr/local`).

> **Nota para macOS / Linux GUI:** quando o Zed é aberto pelo Dock ou lançador gráfico, `~/.local/bin` pode não estar no `PATH`. Nesse caso, informe o caminho absoluto no `settings.json`:
> ```json
> "lsp": { "cnab-lsp": { "binary": { "path": "/Users/seu-usuario/.local/bin/cnab-lsp" } } }
> ```

### 2. Instalar a extensão no Zed (Dev Extension)

1. Abra o **Zed** e execute **`zed: extensions`** (`Cmd+Shift+P` / `Ctrl+Shift+P`).
2. Clique em **Install Dev Extension** e selecione a pasta `zed-cnab/`.
   *(Requer `rustup` com o target `wasm32-wasip2` instalado: `rustup target add wasm32-wasip2`.)*

### 3. Arquivos `.txt` e extensões customizadas

As extensões `.rem`, `.ret`, `.cnab`, `.cnab240`, `.cnab400`, `.cnab150`, `.cnab750`, `.c240`, `.c400`, `.cb240`, `.cb400`, `.feb`, `.pag` (além de arquivos sem extensão com cabeçalho CNAB) são reconhecidas automaticamente. Para arquivos **`.txt`**, selecione `CNAB` no rodapé do Zed ou adicione ao `settings.json`:

```json
"file_types": {
  "CNAB": ["*.rem", "*.REM", "*.ret", "*.RET", "CB*.txt", "CNAB*.txt"]
}
```

---

## Configurações (`lsp.cnab-lsp.settings`)

| Opção | Valores | Padrão | Descrição |
|---|---|---|---|
| `inlayHintsMode` | `"summary"`, `"key_fields"`, `"all_fields"`, `"off"` | `"summary"` | `"summary"` mantém alinhamento vertical perfeito; `"key_fields"` e `"all_fields"` exibem `Nome[ini–fim]:` inline para inspeção. |
| `showLineBadge` | `true` / `false` | `true` | Badge de largura fixa no início de cada linha (`[3 SEG-P   ]`). |
| `showEndSummary` | `true` / `false` | `true` | Resumo decodificado no final de cada linha. |
| `strictAscii` | `true` / `false` | `true` | Alerta acentos/não-ASCII (`CNAB004`/`CNAB011`) com Quick Fix que preserva caixa e largura fixa. |
| `forceLayout` | `""`, `"CNAB240"`, `"CNAB400"`, `"CNAB150"`, `"CNAB750"` | `""` | Sobrepõe a detecção automática de layout (aceita também `"240"`, `"400"`, `"150"`, `"750"`). |
| `forceBank` | `""`, `"001"`, `"033"`, `"237"`, `"341"`, `"748"`, `"756"` | `""` | Sobrepõe o código COMPE de 3 dígitos (útil em layouts CNAB 400). |
| `maxDiagnostics` | inteiro (`0` = ilimitado) | `500` | Limite de diagnósticos enviados ao editor em arquivos muito grandes. |

---

## Testes e Desenvolvimento

```bash
make test           # go vet + go test -v -race ./... (incluindo invariantes de tiling e goldens externos)
make check-examples # valida todos os 11 exemplos com a CLI
make bench          # benchmarks de 10.000 linhas e edição incremental em 100.000 linhas
make wasm           # compila o wrapper Rust para wasm32-wasip2
```

## Licença

[MIT](LICENSE)
