package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 719 — Regressão Visual
Dois negativos sobre a mesa de luz: o que mudou na tela, pixel a pixel, sem sair da máquina.

Uso:
  ara719 demo                       cena sintética 64x48 (determinística, offline)
  ara719 comparar <antes> <depois>  compara PPM P3/P6 ou PNG, pixel a pixel
      --limiar N                    diferença mínima por canal p/ contar (padrão 8)
      --tolerancia PCT              % máxima alterada aceita (padrão 0,1)
      --saida diff.ppm              grava a imagem-diff (vermelho sobre cinza)
                                    código de saída 1 se o veredito for regressão
  ara719 grafico [arquivo]          gera o SVG da grade de calor da demo
                                    (padrão: assets/grafico.svg)
  ara719 serve [--porta N]          mesa de luz web em http://127.0.0.1:7190 (só local)
  ara719 --version                  mostra a versão
  ara719 --help                     esta ajuda

Exemplo:
  ./bin/ara719 comparar exemplo/antes.ppm exemplo/depois.ppm --saida /tmp/diff.ppm
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 719 Regressão Visual %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "comparar":
		os.Exit(comandoComparar(args[1:], os.Stdout, os.Stderr))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve":
		porta := 7190
		resto := args[1:]
		for i := 0; i < len(resto); i++ {
			switch {
			case resto[i] == "--porta" && i+1 < len(resto):
				n, err := strconv.Atoi(resto[i+1])
				if err != nil {
					fmt.Fprintln(os.Stderr, "erro: porta inválida", resto[i+1])
					os.Exit(2)
				}
				porta = n
				i++
			case strings.HasPrefix(resto[i], "--porta="):
				n, err := strconv.Atoi(strings.TrimPrefix(resto[i], "--porta="))
				if err != nil {
					fmt.Fprintln(os.Stderr, "erro: porta inválida", resto[i])
					os.Exit(2)
				}
				porta = n
			default:
				n, err := strconv.Atoi(resto[i])
				if err != nil {
					fmt.Fprintln(os.Stderr, "erro: argumento desconhecido", resto[i])
					os.Exit(2)
				}
				porta = n
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

// comandoComparar devolve o código de saída: 0 ok/dentro do limiar,
// 1 regressão, 2 erro de uso ou de leitura.
func comandoComparar(args []string, saida, erros io.Writer) int {
	limiar := demoLimiar
	tolerancia := demoTolerancia
	saidaDiff := ""
	var arquivos []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		valor := func(nome string) (string, bool) {
			if strings.HasPrefix(arg, nome+"=") {
				return strings.TrimPrefix(arg, nome+"="), true
			}
			if arg == nome && i+1 < len(args) {
				i++
				return args[i], true
			}
			return "", false
		}
		switch {
		case arg == "--limiar" || strings.HasPrefix(arg, "--limiar="):
			v, ok := valor("--limiar")
			n, err := strconv.Atoi(v)
			if !ok || err != nil {
				fmt.Fprintln(erros, "erro: --limiar espera um inteiro 0–255")
				return 2
			}
			limiar = n
		case arg == "--tolerancia" || strings.HasPrefix(arg, "--tolerancia="):
			v, ok := valor("--tolerancia")
			f, err := strconv.ParseFloat(strings.Replace(v, ",", ".", 1), 64)
			if !ok || err != nil {
				fmt.Fprintln(erros, "erro: --tolerancia espera um percentual, ex.: 0,5")
				return 2
			}
			tolerancia = f
		case arg == "--saida" || strings.HasPrefix(arg, "--saida="):
			v, ok := valor("--saida")
			if !ok {
				fmt.Fprintln(erros, "erro: --saida espera o caminho do diff.ppm")
				return 2
			}
			saidaDiff = v
		case strings.HasPrefix(arg, "--"):
			fmt.Fprintln(erros, "erro: opção desconhecida", arg)
			return 2
		default:
			arquivos = append(arquivos, arg)
		}
	}
	if len(arquivos) != 2 {
		fmt.Fprintln(erros, "uso: ara719 comparar <antes> <depois> [--limiar N] [--tolerancia PCT] [--saida diff.ppm]")
		return 2
	}
	antes, err := CarregarArquivo(arquivos[0])
	if err != nil {
		fmt.Fprintln(erros, "erro:", err)
		return 2
	}
	depois, err := CarregarArquivo(arquivos[1])
	if err != nil {
		fmt.Fprintln(erros, "erro:", err)
		return 2
	}
	r, err := Comparar(antes, depois, limiar, tolerancia)
	if err != nil {
		fmt.Fprintln(erros, "erro:", err)
		return 2
	}
	fmt.Fprintf(saida, "antes: %s · depois: %s\n", arquivos[0], arquivos[1])
	fmt.Fprint(saida, relatorioTexto(r))
	if saidaDiff != "" {
		diff, err := ImagemDiff(antes, depois, limiar)
		if err != nil {
			fmt.Fprintln(erros, "erro:", err)
			return 2
		}
		if err := os.WriteFile(saidaDiff, diff.EscreverP6(), 0o644); err != nil {
			fmt.Fprintln(erros, "erro:", err)
			return 2
		}
		fmt.Fprintf(saida, "imagem-diff gravada em %s (vermelho = alterado, cinza = igual)\n", saidaDiff)
	}
	if r.Veredito == "regressão" {
		return 1
	}
	return 0
}
