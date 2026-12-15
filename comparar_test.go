package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestCompararIdenticas(t *testing.T) {
	antes, _ := CenaDemo()
	r, err := Comparar(antes, antes, 8, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if r.PixelsAlterados != 0 || r.Veredito != "idênticas" || r.Caixa != nil || r.DeltaMaximo != 0 {
		t.Fatalf("idênticas mal reportadas: %+v", r)
	}
}

func TestCompararDemoValoresExatos(t *testing.T) {
	r := resultadoDemo()
	if r.TotalPixels != 3072 || r.PixelsAlterados != 312 {
		t.Fatalf("demo: %d/%d pixels", r.PixelsAlterados, r.TotalPixels)
	}
	if math.Abs(r.Percentual-10.15625) > 1e-9 {
		t.Fatalf("percentual %v", r.Percentual)
	}
	if r.DeltaMaximo != 200 {
		t.Fatalf("delta máximo %d", r.DeltaMaximo)
	}
	if math.Abs(r.DeltaMedio-57960.0/3072.0) > 1e-9 {
		t.Fatalf("delta médio %v", r.DeltaMedio)
	}
	if r.Caixa == nil || *r.Caixa != (Caixa{10, 18, 35, 29}) {
		t.Fatalf("caixa %+v", r.Caixa)
	}
	if r.Veredito != "regressão" {
		t.Fatalf("veredito %q", r.Veredito)
	}
}

func TestGradeDeCalorDemo(t *testing.T) {
	r := resultadoDemo()
	esperado := [][]int{
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 36, 48, 48, 24, 0, 0, 0},
		{0, 36, 48, 48, 24, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
	}
	soma := 0
	for i := range esperado {
		for j := range esperado[i] {
			if r.GradeCalor[i][j] != esperado[i][j] {
				t.Fatalf("grade[%d][%d]=%d, esperado %d", i, j, r.GradeCalor[i][j], esperado[i][j])
			}
			soma += r.GradeCalor[i][j]
		}
	}
	if soma != r.PixelsAlterados {
		t.Fatalf("grade soma %d != alterados %d", soma, r.PixelsAlterados)
	}
}

func TestLimiarPorCanal(t *testing.T) {
	antes := NovaImagem(2, 1, Cor{100, 100, 100})
	depois := NovaImagem(2, 1, Cor{100, 100, 100})
	depois.Pixels[0] = Cor{108, 100, 100} // delta 8: no limiar, não passa
	depois.Pixels[1] = Cor{100, 100, 120} // delta 20: passa
	r, err := Comparar(antes, depois, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r.PixelsAlterados != 1 || r.DeltaMaximo != 20 || r.Veredito != "dentro do limiar" {
		t.Fatalf("limiar mal aplicado: %+v", r)
	}
	if r.Caixa == nil || *r.Caixa != (Caixa{1, 0, 1, 0}) {
		t.Fatalf("caixa %+v", r.Caixa)
	}
}

func TestTamanhosDiferentesErroClaro(t *testing.T) {
	_, err := Comparar(NovaImagem(64, 48, Cor{}), NovaImagem(32, 48, Cor{}), 8, 0.1)
	if err == nil || !strings.Contains(err.Error(), "tamanhos diferentes") {
		t.Fatalf("erro esperado de tamanhos, veio %v", err)
	}
}

func TestImagemDiffVermelhoSobreCinza(t *testing.T) {
	antes, depois := CenaDemo()
	diff, err := ImagemDiff(antes, depois, demoLimiar)
	if err != nil {
		t.Fatal(err)
	}
	vermelhos := 0
	for _, c := range diff.Pixels {
		if c == (Cor{255, 30, 30}) {
			vermelhos++
		} else if c.R != c.G || c.G != c.B {
			t.Fatalf("pixel igual deveria ser cinza: %+v", c)
		}
	}
	if vermelhos != 312 {
		t.Fatalf("diff com %d vermelhos, esperado 312", vermelhos)
	}
	// o diff gravado (P6) relê igual
	relido, err := ParsePPM(diff.EscreverP6())
	if err != nil {
		t.Fatal(err)
	}
	if relido.Pixels[18*64+20] != (Cor{255, 30, 30}) {
		t.Fatal("diff P6 não relê o vermelho")
	}
}

func TestExemploConfereComDemo(t *testing.T) {
	antes, err := CarregarArquivo("exemplo/antes.ppm")
	if err != nil {
		t.Fatal(err)
	}
	depois, err := CarregarArquivo("exemplo/depois.ppm")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Comparar(antes, depois, demoLimiar, demoTolerancia)
	if err != nil {
		t.Fatal(err)
	}
	if r.PixelsAlterados != 312 || r.Veredito != "regressão" {
		t.Fatalf("exemplo diverge da demo: %+v", r)
	}
}

func TestCLICompararCodigosDeSaida(t *testing.T) {
	var saida, erros bytes.Buffer
	codigo := comandoComparar([]string{"exemplo/antes.ppm", "exemplo/depois.ppm"}, &saida, &erros)
	if codigo != 1 {
		t.Fatalf("regressão deveria sair 1, saiu %d (%s)", codigo, erros.String())
	}
	if !strings.Contains(saida.String(), "312") || !strings.Contains(saida.String(), "regressão") {
		t.Fatalf("relatório inesperado:\n%s", saida.String())
	}
	saida.Reset()
	codigo = comandoComparar([]string{"exemplo/antes.ppm", "exemplo/antes.ppm"}, &saida, &erros)
	if codigo != 0 || !strings.Contains(saida.String(), "idênticas") {
		t.Fatalf("idênticas: código %d\n%s", codigo, saida.String())
	}
	codigo = comandoComparar([]string{"exemplo/antes.ppm"}, &saida, &erros)
	if codigo != 2 {
		t.Fatalf("uso errado deveria sair 2, saiu %d", codigo)
	}
}

func TestDemoDeterministica(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"312", "10,16%", "delta máximo: 200", "x 10–35, y 18–29", "regressão"} {
		if !strings.Contains(rodarDemo(), trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, rodarDemo())
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Fatal("grafico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "312 pixels", "10,16%", "REGRESSÃO", ">48<", ">36<", ">24<"} {
		if !strings.Contains(svg, trecho) {
			t.Fatalf("grafico sem %q", trecho)
		}
	}
}
