package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha, de forma determinística byte a byte, a grade de calor
// 8x6 da demo sobre a mesa de luz, com as estatísticas da comparação.
func graficoSVG() string {
	r := resultadoDemo()
	maximo := 1
	for _, linha := range r.GradeCalor {
		for _, v := range linha {
			if v > maximo {
				maximo = v
			}
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#171310"/>` + "\n")
	// superfície luminosa da mesa de luz
	b.WriteString(`<rect x="60" y="52" width="520" height="356" rx="10" fill="#f4ecd8"/>` + "\n")
	b.WriteString(`<rect x="60" y="52" width="520" height="356" rx="10" fill="none" stroke="#8a7a5c" stroke-width="3"/>` + "\n")
	b.WriteString(`<text x="60" y="36" font-family="Georgia,serif" font-size="24" fill="#f4ecd8">ARA 719 — grade de calor da regressão (demo 64x48)</text>` + "\n")
	// grade 8x6 dentro da superfície
	const gx, gy, cw, ch = 92, 84, 56, 48
	for linha := 0; linha < GradeLinhas; linha++ {
		for coluna := 0; coluna < GradeColunas; coluna++ {
			v := r.GradeCalor[linha][coluna]
			x := gx + coluna*cw
			y := gy + linha*ch
			if v == 0 {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#e9dfc6" stroke="#c9b992"/>`+"\n", x, y, cw, ch)
			} else {
				// vermelho mais forte conforme a contagem
				intensidade := 120 + 135*v/maximo
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="rgb(%d,52,44)" stroke="#7c2d26"/>`+"\n", x, y, cw, ch, intensidade)
				fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="17" fill="#fff7e8">%d</text>`+"\n", x+cw/2, y+ch/2+6, v)
			}
		}
	}
	// caixa envolvente projetada na grade (x 10–35, y 18–29 de 64x48)
	bx := gx + r.Caixa.XMin*cw*GradeColunas/r.Largura
	bw := (r.Caixa.XMax - r.Caixa.XMin + 1) * cw * GradeColunas / r.Largura
	by := gy + r.Caixa.YMin*ch*GradeLinhas/r.Altura
	bh := (r.Caixa.YMax - r.Caixa.YMin + 1) * ch * GradeLinhas / r.Altura
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="none" stroke="#1d1a16" stroke-width="3" stroke-dasharray="7 5"/>`+"\n", bx, by, bw, bh)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#1d1a16">caixa x %d–%d, y %d–%d</text>`+"\n",
		bx, by+bh+18, r.Caixa.XMin, r.Caixa.XMax, r.Caixa.YMin, r.Caixa.YMax)
	// etiqueta de papel com as estatísticas
	b.WriteString(`<g transform="rotate(-2 690 230)"><rect x="606" y="96" width="168" height="268" fill="#efe3c2" stroke="#b8a678"/>` + "\n")
	linhas := []string{
		"antes × depois",
		fmt.Sprintf("%d pixels", r.PixelsAlterados),
		fmt.Sprintf("%s%% da tela", fmtNum(r.Percentual, 2)),
		fmt.Sprintf("delta máx %d", r.DeltaMaximo),
		fmt.Sprintf("delta médio %s", fmtNum(r.DeltaMedio, 2)),
		fmt.Sprintf("limiar %d/canal", r.Limiar),
	}
	for i, linha := range linhas {
		peso := ""
		if i == 0 {
			peso = ` font-weight="bold"`
		}
		fmt.Fprintf(&b, `<text x="622" y="%d" font-family="Georgia,serif" font-size="16" fill="#33302a"%s>%s</text>`+"\n", 132+i*32, peso, linha)
	}
	b.WriteString(`<text x="622" y="340" font-family="Georgia,serif" font-size="19" font-weight="bold" fill="#b3271e">REGRESSÃO</text></g>` + "\n")
	b.WriteString(`<text x="60" y="436" font-family="Georgia,serif" font-size="14" fill="#cbbfa3">célula = pixels alterados na região · botão deslocado +6 px e repintado de vermelho</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
