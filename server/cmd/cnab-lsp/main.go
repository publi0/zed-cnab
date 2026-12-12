package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/publi0/zed-cnab/server/internal/cnab"
	"github.com/publi0/zed-cnab/server/internal/lsp"
)

const version = lsp.ServerVersion

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--stdio" || args[0] == "lsp" {
		srv := lsp.NewServer(os.Stdin, os.Stdout)
		if err := srv.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "cnab-lsp error: %v\n", err)
			os.Exit(1)
		}
		if code := srv.ExitCode(); code != 0 {
			os.Exit(code)
		}
		return
	}

	switch args[0] {
	case "version", "--version", "-v":
		fmt.Printf("cnab-lsp %s\n", version)
	case "check":
		os.Exit(runCheck(args[1:]))
	case "inspect":
		os.Exit(runInspect(args[1:]))
	case "summary":
		os.Exit(runSummary(args[1:]))
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Comando desconhecido: %s\n\n", args[0])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Print(`cnab-lsp — Servidor LSP e validador CLI para arquivos CNAB (240, 400, 150 e 750)

Uso:
  cnab-lsp [--stdio]                              Inicia o servidor LSP sobre stdio (usado pela extensão Zed)
  cnab-lsp check [--no-strict-ascii] <arquivo>    Valida o arquivo CNAB e lista todos os erros/avisos
  cnab-lsp summary [--no-strict-ascii] <arquivo>  Exibe resumo executivo (layout, banco, lotes, totais)
  cnab-lsp inspect [--no-strict-ascii] <arquivo> [linha]  Mostra colunas, posições (1-based) e valores decodificados
  cnab-lsp version                                Exibe a versão
`)
}

func parseCLIArgs(args []string) (pos []string, opts cnab.ParseOptions) {
	opts = cnab.ParseOptions{StrictASCII: true}
	for _, a := range args {
		if a == "--no-strict-ascii" {
			opts.StrictASCII = false
		} else {
			pos = append(pos, a)
		}
	}
	return pos, opts
}

func readAndParse(path string, opts cnab.ParseOptions) (*cnab.ParsedFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return cnab.Parse(string(data), opts), nil
}

func runSummary(args []string) int {
	pos, opts := parseCLIArgs(args)
	if len(pos) < 1 {
		fmt.Fprintln(os.Stderr, "Uso: cnab-lsp summary [--no-strict-ascii] <arquivo>")
		return 2
	}
	pf, err := readAndParse(pos[0], opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		return 1
	}
	errs, warns := pf.CountDiagnostics()
	fmt.Printf("Arquivo:    %s\n", pos[0])
	fmt.Printf("Layout:     %s (%d chars/linha)\n", pf.Layout.Label(), pf.Layout.ExpectedWidth())
	fmt.Printf("Direção:    %s\n", pf.Direction)
	if pf.BankCode != "" {
		fmt.Printf("Banco:      %s — %s\n", pf.BankCode, pf.BankName)
	} else if pf.ISPB != "" {
		fmt.Printf("ISPB:       %s — %s\n", pf.ISPB, pf.BankName)
	}
	if pf.CompanyName != "" {
		fmt.Printf("Empresa:    %s\n", pf.CompanyName)
	}
	fmt.Printf("Registros:  %d linha(s) não-vazias (%s)\n", pf.NonEmptyLines, pf.LineEnding)
	if len(pf.Lots) > 0 {
		fmt.Printf("Lotes:      %d\n", len(pf.Lots))
		for _, lot := range pf.Lots {
			fmt.Printf("  - Lote %s (%s): linhas %d–%d, %d reg(s), total %s\n",
				lot.LotNumber, lot.ServiceName, lot.StartLine+1, lot.EndLine+1, lot.RecordCount, cnab.FormatCentsBRL(lot.TotalCents))
		}
	}
	if pf.CobranCents > 0 && pf.PagamCents > 0 {
		fmt.Printf("Total Cob.: %s\n", cnab.FormatCentsBRL(pf.CobranCents))
		fmt.Printf("Total Pag.: %s\n", cnab.FormatCentsBRL(pf.PagamCents))
	} else if pf.TotalCents > 0 {
		fmt.Printf("Valor Total: %s\n", cnab.FormatCentsBRL(pf.TotalCents))
	}
	fmt.Printf("Validação:  %d erro(s), %d aviso(s)\n", errs, warns)
	if errs > 0 {
		return 1
	}
	return 0
}

func runCheck(args []string) int {
	pos, opts := parseCLIArgs(args)
	if len(pos) < 1 {
		fmt.Fprintln(os.Stderr, "Uso: cnab-lsp check [--no-strict-ascii] <arquivo>")
		return 2
	}
	pf, err := readAndParse(pos[0], opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		return 1
	}
	errs, warns := pf.CountDiagnostics()
	fmt.Printf("%s • %s • %d registro(s) • %d erro(s), %d aviso(s)\n",
		pf.Layout.Label(), pf.Direction, pf.NonEmptyLines, errs, warns)
	for _, d := range pf.Diagnostics {
		sev := "AVISO"
		switch d.Severity {
		case cnab.SeverityError:
			sev = "ERRO "
		case cnab.SeverityInfo:
			sev = "INFO "
		}
		fmt.Printf("  L%-4d pos %03d–%03d [%s %s] %s\n",
			d.Line+1, d.StartCol+1, max(d.StartCol+1, d.EndCol), sev, d.Code, d.Message)
	}
	if errs > 0 {
		return 1
	}
	return 0
}

func runInspect(args []string) int {
	pos, opts := parseCLIArgs(args)
	if len(pos) < 1 {
		fmt.Fprintln(os.Stderr, "Uso: cnab-lsp inspect [--no-strict-ascii] <arquivo> [linha-1-based]")
		return 2
	}
	pf, err := readAndParse(pos[0], opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		return 1
	}
	targetLine := -1
	if len(pos) >= 2 {
		n, err := strconv.Atoi(pos[1])
		if err != nil || n < 1 || n > len(pf.Lines) {
			fmt.Fprintf(os.Stderr, "Linha inválida: %s (arquivo tem %d linhas)\n", pos[1], len(pf.Lines))
			return 2
		}
		targetLine = n - 1
	}

	for i := range pf.Lines {
		if targetLine != -1 && i != targetLine {
			continue
		}
		pl := &pf.Lines[i]
		if pl.Raw == "" || pl.Spec == nil {
			continue
		}
		fmt.Printf("\n=== Linha %d: [%s] %s (%d/%d chars) ===\n", i+1, pl.Spec.Badge, pl.Spec.Name, pl.RuneLen, pl.Spec.Width)
		for _, f := range pl.Fields {
			if f.Spec.Type == cnab.FieldFiller && cnab.IsAllSpaces(f.Raw) {
				continue
			}
			status := "✓"
			if f.HasErrors() {
				status = "✗"
			} else if f.HasWarnings() {
				status = "!"
			}
			fmt.Printf("  %s %7s (%2d) %-44s | %-28s | %s\n",
				status, f.Spec.PosRange(), f.Spec.Length(),
				truncateLabel(f.Spec.Name, 44),
				truncateLabel(strings.TrimSpace(f.Raw), 28),
				f.Formatted)
		}
	}
	return 0
}

func truncateLabel(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-1]) + "…"
}
