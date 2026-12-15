package main

import (
	"fmt"
	"strings"
)

// CenaDemo gera em código, de forma determinística e offline, uma tela
// sintética de 64x48: antes com um botão verde, depois com o mesmo botão
// deslocado 6 px para a direita e pintado de vermelho — a regressão
// clássica de "mexeram no layout e na cor".
func CenaDemo() (antes, depois *Imagem) {
	fundo := Cor{240, 240, 235}
	cabecalho := Cor{30, 60, 120}
	linhaTexto := Cor{170, 175, 180}
	antes = NovaImagem(64, 48, fundo)
	depois = NovaImagem(64, 48, fundo)
	for _, img := range []*Imagem{antes, depois} {
		img.Retangulo(0, 0, 63, 7, cabecalho)    // barra superior
		img.Retangulo(8, 12, 47, 13, linhaTexto) // linha de título
		img.Retangulo(8, 38, 55, 39, linhaTexto) // linha de rodapé
		img.Retangulo(8, 42, 39, 43, linhaTexto)
	}
	antes.Retangulo(10, 18, 29, 29, Cor{40, 160, 80})  // botão verde
	depois.Retangulo(16, 18, 35, 29, Cor{220, 60, 50}) // botão vermelho, +6 px
	return antes, depois
}

const (
	demoLimiar     = 8
	demoTolerancia = 0.1
)

func resultadoDemo() *Resultado {
	antes, depois := CenaDemo()
	r, err := Comparar(antes, depois, demoLimiar, demoTolerancia)
	if err != nil {
		panic(err) // cena fixa: nunca acontece
	}
	return r
}

// fmtNum formata com vírgula decimal, como se lê em pt-BR.
func fmtNum(v float64, casas int) string {
	return strings.Replace(fmt.Sprintf("%.*f", casas, v), ".", ",", 1)
}

func relatorioTexto(r *Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "tela: %dx%d (%d pixels) · limiar por canal: %d · tolerância: %s%%\n",
		r.Largura, r.Altura, r.TotalPixels, r.Limiar, fmtNum(r.Tolerancia, 2))
	fmt.Fprintf(&b, "pixels alterados: %d (%s%% da tela)\n", r.PixelsAlterados, fmtNum(r.Percentual, 2))
	fmt.Fprintf(&b, "delta máximo: %d · delta médio: %s (maior canal, sobre todos os pixels)\n",
		r.DeltaMaximo, fmtNum(r.DeltaMedio, 2))
	if r.Caixa != nil {
		fmt.Fprintf(&b, "caixa envolvente das diferenças: x %d–%d, y %d–%d\n",
			r.Caixa.XMin, r.Caixa.XMax, r.Caixa.YMin, r.Caixa.YMax)
	} else {
		b.WriteString("caixa envolvente das diferenças: — (nenhum pixel alterado)\n")
	}
	b.WriteString("grade de calor 8x6 (pixels alterados por célula):\n")
	for _, linha := range r.GradeCalor {
		b.WriteString("  ")
		for _, v := range linha {
			fmt.Fprintf(&b, "%4d", v)
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "veredito: %s\n", r.Veredito)
	return b.String()
}

func rodarDemo() string {
	var b strings.Builder
	b.WriteString("ARA 719 — Regressão Visual · demo (cena sintética 64x48, offline)\n")
	b.WriteString("antes: botão verde em x 10–29 · depois: botão vermelho em x 16–35 (deslocado +6 px, cor trocada)\n")
	b.WriteString(relatorioTexto(resultadoDemo()))
	b.WriteString("a mesma cena está em exemplo/antes.ppm e exemplo/depois.ppm:\n")
	b.WriteString("  ./bin/ara719 comparar exemplo/antes.ppm exemplo/depois.ppm --saida /tmp/diff.ppm\n")
	return b.String()
}
