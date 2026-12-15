package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestParseP3ComComentarios(t *testing.T) {
	img, err := ParsePPM([]byte("P3\n# negativo de teste\n2 2\n255\n255 0 0  0 255 0\n0 0 255  10 20 30\n"))
	if err != nil {
		t.Fatal(err)
	}
	if img.Largura != 2 || img.Altura != 2 {
		t.Fatalf("dimensões %dx%d", img.Largura, img.Altura)
	}
	if img.Pixels[0] != (Cor{255, 0, 0}) || img.Pixels[3] != (Cor{10, 20, 30}) {
		t.Fatalf("pixels inesperados: %+v", img.Pixels)
	}
}

func TestParseP3MaxvalReescalado(t *testing.T) {
	img, err := ParsePPM([]byte("P3 1 1 100 100 50 0"))
	if err != nil {
		t.Fatal(err)
	}
	if img.Pixels[0] != (Cor{255, 128, 0}) {
		t.Fatalf("reescala errada: %+v", img.Pixels[0])
	}
}

func TestParseP6Binario(t *testing.T) {
	dados := append([]byte("P6\n2 1\n255\n"), 255, 0, 0, 0, 128, 255)
	img, err := ParsePPM(dados)
	if err != nil {
		t.Fatal(err)
	}
	if img.Pixels[1] != (Cor{0, 128, 255}) {
		t.Fatalf("pixel P6 errado: %+v", img.Pixels[1])
	}
}

func TestParseP6Truncado(t *testing.T) {
	if _, err := ParsePPM([]byte("P6\n4 4\n255\n\x01\x02")); err == nil {
		t.Fatal("P6 truncado deveria falhar")
	}
}

func TestParseFormatoDesconhecido(t *testing.T) {
	if _, err := ParsePPM([]byte("P2 1 1 255 0")); err == nil {
		t.Fatal("P2 deveria falhar")
	}
}

func TestParsePNG(t *testing.T) {
	original := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	original.SetNRGBA(0, 0, color.NRGBA{200, 30, 40, 255})
	original.SetNRGBA(1, 0, color.NRGBA{0, 0, 0, 0}) // transparente -> branco
	var buf bytes.Buffer
	if err := png.Encode(&buf, original); err != nil {
		t.Fatal(err)
	}
	img, err := ParseImagem(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if img.Pixels[0] != (Cor{200, 30, 40}) || img.Pixels[1] != (Cor{255, 255, 255}) {
		t.Fatalf("PNG inesperado: %+v", img.Pixels)
	}
}

func TestIdaEVoltaP3P6(t *testing.T) {
	antes, _ := CenaDemo()
	viaP3, err := ParsePPM([]byte(antes.EscreverP3()))
	if err != nil {
		t.Fatal(err)
	}
	viaP6, err := ParsePPM(antes.EscreverP6())
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range antes.Pixels {
		if viaP3.Pixels[i] != c || viaP6.Pixels[i] != c {
			t.Fatalf("pixel %d divergiu na ida e volta", i)
		}
	}
	if !strings.HasPrefix(antes.EscreverP3(), "P3\n64 48\n255\n") {
		t.Fatal("cabeçalho P3 inesperado")
	}
}
