package main

import "fmt"

const (
	GradeColunas = 8
	GradeLinhas  = 6
)

// Caixa é a caixa envolvente (bounding box) dos pixels alterados, inclusiva.
type Caixa struct {
	XMin int `json:"x_min"`
	YMin int `json:"y_min"`
	XMax int `json:"x_max"`
	YMax int `json:"y_max"`
}

// Resultado é o relatório completo de uma comparação pixel a pixel.
type Resultado struct {
	Largura         int     `json:"largura"`
	Altura          int     `json:"altura"`
	TotalPixels     int     `json:"total_pixels"`
	PixelsAlterados int     `json:"pixels_alterados"`
	Percentual      float64 `json:"percentual_alterado"`
	DeltaMaximo     int     `json:"delta_maximo"`
	DeltaMedio      float64 `json:"delta_medio"`
	Limiar          int     `json:"limiar"`
	Tolerancia      float64 `json:"tolerancia_percentual"`
	Caixa           *Caixa  `json:"caixa_envolvente"`
	GradeCalor      [][]int `json:"grade_calor_8x6"`
	Veredito        string  `json:"veredito"` // "idênticas" | "dentro do limiar" | "regressão"
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// deltaPixel é a maior diferença absoluta entre os canais R, G e B.
func deltaPixel(a, b Cor) int {
	d := absInt(int(a.R) - int(b.R))
	if v := absInt(int(a.G) - int(b.G)); v > d {
		d = v
	}
	if v := absInt(int(a.B) - int(b.B)); v > d {
		d = v
	}
	return d
}

// Comparar compara pixel a pixel. Um pixel conta como alterado quando a
// maior diferença de canal passa do limiar. O veredito compara o percentual
// alterado com a tolerância (percentual máximo aceito).
func Comparar(antes, depois *Imagem, limiar int, tolerancia float64) (*Resultado, error) {
	if antes.Largura != depois.Largura || antes.Altura != depois.Altura {
		return nil, fmt.Errorf("tamanhos diferentes: antes %dx%d, depois %dx%d — regressão visual exige o mesmo tamanho de tela",
			antes.Largura, antes.Altura, depois.Largura, depois.Altura)
	}
	if limiar < 0 || limiar > 255 {
		return nil, fmt.Errorf("limiar fora da faixa 0–255: %d", limiar)
	}
	if tolerancia < 0 || tolerancia > 100 {
		return nil, fmt.Errorf("tolerância fora da faixa 0–100%%: %v", tolerancia)
	}
	grade := make([][]int, GradeLinhas)
	for i := range grade {
		grade[i] = make([]int, GradeColunas)
	}
	r := &Resultado{
		Largura: antes.Largura, Altura: antes.Altura,
		TotalPixels: antes.Largura * antes.Altura,
		Limiar:      limiar, Tolerancia: tolerancia, GradeCalor: grade,
	}
	var somaDelta int64
	var caixa Caixa
	primeiro := true
	for y := 0; y < antes.Altura; y++ {
		for x := 0; x < antes.Largura; x++ {
			i := y*antes.Largura + x
			d := deltaPixel(antes.Pixels[i], depois.Pixels[i])
			somaDelta += int64(d)
			if d > r.DeltaMaximo {
				r.DeltaMaximo = d
			}
			if d > limiar {
				r.PixelsAlterados++
				coluna := x * GradeColunas / antes.Largura
				linha := y * GradeLinhas / antes.Altura
				grade[linha][coluna]++
				if primeiro {
					caixa = Caixa{x, y, x, y}
					primeiro = false
				} else {
					if x < caixa.XMin {
						caixa.XMin = x
					}
					if x > caixa.XMax {
						caixa.XMax = x
					}
					if y < caixa.YMin {
						caixa.YMin = y
					}
					if y > caixa.YMax {
						caixa.YMax = y
					}
				}
			}
		}
	}
	if r.TotalPixels > 0 {
		r.Percentual = float64(r.PixelsAlterados) * 100 / float64(r.TotalPixels)
		r.DeltaMedio = float64(somaDelta) / float64(r.TotalPixels)
	}
	if r.PixelsAlterados > 0 {
		copia := caixa
		r.Caixa = &copia
	}
	switch {
	case r.PixelsAlterados == 0:
		r.Veredito = "idênticas"
	case r.Percentual <= tolerancia:
		r.Veredito = "dentro do limiar"
	default:
		r.Veredito = "regressão"
	}
	return r, nil
}

// ImagemDiff gera a imagem de diferenças: pixel alterado em vermelho vivo,
// pixel igual em cinza (luminância do "antes" esmaecida), para o olho ir
// direto ao que mudou.
func ImagemDiff(antes, depois *Imagem, limiar int) (*Imagem, error) {
	if antes.Largura != depois.Largura || antes.Altura != depois.Altura {
		return nil, fmt.Errorf("tamanhos diferentes: antes %dx%d, depois %dx%d",
			antes.Largura, antes.Altura, depois.Largura, depois.Altura)
	}
	diff := &Imagem{Largura: antes.Largura, Altura: antes.Altura, Pixels: make([]Cor, len(antes.Pixels))}
	for i, a := range antes.Pixels {
		if deltaPixel(a, depois.Pixels[i]) > limiar {
			diff.Pixels[i] = Cor{255, 30, 30}
		} else {
			cinza := uint8((int(a.R)*299+int(a.G)*587+int(a.B)*114)/1000/2 + 110)
			diff.Pixels[i] = Cor{cinza, cinza, cinza}
		}
	}
	return diff, nil
}
