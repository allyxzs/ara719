package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"strings"
)

// Cor é um pixel RGB de 8 bits por canal.
type Cor struct {
	R, G, B uint8
}

// Imagem é uma grade de pixels em ordem de leitura (linha a linha).
type Imagem struct {
	Largura int
	Altura  int
	Pixels  []Cor
}

func NovaImagem(largura, altura int, fundo Cor) *Imagem {
	img := &Imagem{Largura: largura, Altura: altura, Pixels: make([]Cor, largura*altura)}
	for i := range img.Pixels {
		img.Pixels[i] = fundo
	}
	return img
}

func (img *Imagem) Definir(x, y int, c Cor) {
	if x >= 0 && x < img.Largura && y >= 0 && y < img.Altura {
		img.Pixels[y*img.Largura+x] = c
	}
}

func (img *Imagem) Retangulo(x0, y0, x1, y1 int, c Cor) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			img.Definir(x, y, c)
		}
	}
}

// --- Parser PPM próprio (P3 texto e P6 binário) ---

type leitorPPM struct {
	dados []byte
	pos   int
}

// token lê o próximo token separado por espaço, pulando comentários "#...".
func (l *leitorPPM) token() (string, error) {
	for l.pos < len(l.dados) {
		c := l.dados[l.pos]
		if c == '#' {
			for l.pos < len(l.dados) && l.dados[l.pos] != '\n' {
				l.pos++
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			l.pos++
			continue
		}
		break
	}
	if l.pos >= len(l.dados) {
		return "", fmt.Errorf("fim inesperado do arquivo PPM")
	}
	inicio := l.pos
	for l.pos < len(l.dados) {
		c := l.dados[l.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '#' {
			break
		}
		l.pos++
	}
	return string(l.dados[inicio:l.pos]), nil
}

func (l *leitorPPM) inteiro(campo string) (int, error) {
	tok, err := l.token()
	if err != nil {
		return 0, fmt.Errorf("PPM sem %s: %w", campo, err)
	}
	n, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("PPM: %s inválido %q", campo, tok)
	}
	return n, nil
}

// ParsePPM interpreta PPM P3 (texto) ou P6 (binário), com comentários e
// maxval qualquer (valores reescalados para 0–255).
func ParsePPM(dados []byte) (*Imagem, error) {
	l := &leitorPPM{dados: dados}
	magic, err := l.token()
	if err != nil {
		return nil, fmt.Errorf("arquivo vazio, esperado PPM P3 ou P6")
	}
	if magic != "P3" && magic != "P6" {
		return nil, fmt.Errorf("formato não reconhecido %q: esperado PPM P3/P6 ou PNG", magic)
	}
	largura, err := l.inteiro("largura")
	if err != nil {
		return nil, err
	}
	altura, err := l.inteiro("altura")
	if err != nil {
		return nil, err
	}
	maxval, err := l.inteiro("maxval")
	if err != nil {
		return nil, err
	}
	if largura <= 0 || altura <= 0 || largura > 20000 || altura > 20000 {
		return nil, fmt.Errorf("PPM: dimensões inválidas %dx%d", largura, altura)
	}
	if maxval <= 0 || maxval > 65535 {
		return nil, fmt.Errorf("PPM: maxval inválido %d", maxval)
	}
	img := &Imagem{Largura: largura, Altura: altura, Pixels: make([]Cor, largura*altura)}
	escala := func(v int) uint8 {
		if v < 0 {
			v = 0
		}
		if v > maxval {
			v = maxval
		}
		return uint8((v*255 + maxval/2) / maxval)
	}
	if magic == "P3" {
		for i := range img.Pixels {
			var canais [3]int
			for c := 0; c < 3; c++ {
				v, err := l.inteiro(fmt.Sprintf("canal do pixel %d", i))
				if err != nil {
					return nil, err
				}
				canais[c] = v
			}
			img.Pixels[i] = Cor{escala(canais[0]), escala(canais[1]), escala(canais[2])}
		}
		return img, nil
	}
	// P6: um único byte de espaço separa o cabeçalho dos dados binários.
	if l.pos < len(l.dados) {
		l.pos++ // consome o separador
	}
	bytesPorCanal := 1
	if maxval > 255 {
		bytesPorCanal = 2
	}
	necessario := largura * altura * 3 * bytesPorCanal
	restante := len(l.dados) - l.pos
	if restante < necessario {
		return nil, fmt.Errorf("PPM P6 truncado: esperados %d bytes de pixels, vieram %d", necessario, restante)
	}
	p := l.pos
	lerCanal := func() int {
		if bytesPorCanal == 1 {
			v := int(l.dados[p])
			p++
			return v
		}
		v := int(l.dados[p])<<8 | int(l.dados[p+1])
		p += 2
		return v
	}
	for i := range img.Pixels {
		img.Pixels[i] = Cor{escala(lerCanal()), escala(lerCanal()), escala(lerCanal())}
	}
	return img, nil
}

// ParsePNG usa o image/png da biblioteca padrão.
func ParsePNG(dados []byte) (*Imagem, error) {
	decodificada, err := png.Decode(bytes.NewReader(dados))
	if err != nil {
		return nil, fmt.Errorf("PNG inválido: %w", err)
	}
	limites := decodificada.Bounds()
	largura, altura := limites.Dx(), limites.Dy()
	img := &Imagem{Largura: largura, Altura: altura, Pixels: make([]Cor, largura*altura)}
	for y := 0; y < altura; y++ {
		for x := 0; x < largura; x++ {
			c := color.NRGBAModel.Convert(decodificada.At(limites.Min.X+x, limites.Min.Y+y)).(color.NRGBA)
			// Compõe sobre branco para pixels semitransparentes.
			a := uint32(c.A)
			comp := func(v uint8) uint8 {
				return uint8((uint32(v)*a + 255*(255-a)) / 255)
			}
			img.Pixels[y*largura+x] = Cor{comp(c.R), comp(c.G), comp(c.B)}
		}
	}
	return img, nil
}

// ParseImagem detecta PPM (P3/P6) ou PNG pela assinatura.
func ParseImagem(dados []byte) (*Imagem, error) {
	if len(dados) >= 8 && bytes.Equal(dados[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return ParsePNG(dados)
	}
	return ParsePPM(dados)
}

func CarregarArquivo(caminho string) (*Imagem, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	img, err := ParseImagem(dados)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", caminho, err)
	}
	return img, nil
}

// EscreverP3 devolve a imagem como PPM texto (P3), legível e colável na API.
func (img *Imagem) EscreverP3() string {
	var b strings.Builder
	fmt.Fprintf(&b, "P3\n%d %d\n255\n", img.Largura, img.Altura)
	for y := 0; y < img.Altura; y++ {
		for x := 0; x < img.Largura; x++ {
			c := img.Pixels[y*img.Largura+x]
			fmt.Fprintf(&b, "%d %d %d", c.R, c.G, c.B)
			if x < img.Largura-1 {
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// EscreverP6 devolve a imagem como PPM binário (P6).
func (img *Imagem) EscreverP6() []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "P6\n%d %d\n255\n", img.Largura, img.Altura)
	for _, c := range img.Pixels {
		buf.WriteByte(c.R)
		buf.WriteByte(c.G)
		buf.WriteByte(c.B)
	}
	return buf.Bytes()
}
