#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 719.

Desenha a mesa de luz do fotógrafo com os dados reais da demo: a cena
sintética 64x48 é reconstruída aqui e comparada pixel a pixel, então os
números impressos (312 pixels, 10,16%, caixa, grade) são os mesmos que o
binário Go reporta. O GIF mostra o negativo "depois" deslizando sobre o
"antes" e depois piscando (blink), como na interface web.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
LARGURA, ALTURA = 820, 460


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        try:
            return ImageFont.truetype(nome, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


def cena(botao):
    """Mesma cena da demo Go: 64x48, botão verde -> vermelho deslocado."""
    px = [(240, 240, 235)] * (64 * 48)

    def ret(x0, y0, x1, y1, cor):
        for y in range(y0, y1 + 1):
            for x in range(x0, x1 + 1):
                px[y * 64 + x] = cor

    ret(0, 0, 63, 7, (30, 60, 120))
    ret(8, 12, 47, 13, (170, 175, 180))
    ret(8, 38, 55, 39, (170, 175, 180))
    ret(8, 42, 39, 43, (170, 175, 180))
    ret(*botao)
    return px


ANTES = cena((10, 18, 29, 29, (40, 160, 80)))
DEPOIS = cena((16, 18, 35, 29, (220, 60, 50)))


def comparar(limiar=8):
    alterados = 0
    grade = [[0] * 8 for _ in range(6)]
    caixa = [64, 48, -1, -1]
    delta_max = 0
    for i, (a, b) in enumerate(zip(ANTES, DEPOIS)):
        d = max(abs(a[c] - b[c]) for c in range(3))
        delta_max = max(delta_max, d)
        if d > limiar:
            alterados += 1
            x, y = i % 64, i // 64
            grade[y * 6 // 48][x * 8 // 64] += 1
            caixa = [min(caixa[0], x), min(caixa[1], y),
                     max(caixa[2], x), max(caixa[3], y)]
    return alterados, grade, caixa, delta_max


ALTERADOS, GRADE, CAIXA, DELTA_MAX = comparar()
PERCENTUAL = ALTERADOS * 100 / (64 * 48)


def negativo(pixels, rotulo, calor=False):
    """Um negativo de filme: moldura preta, furos, cena ampliada 4x."""
    escala = 4
    largura, altura = 64 * escala + 24, 48 * escala + 52
    img = Image.new("RGBA", (largura, altura), (25, 23, 19, 255))
    d = ImageDraw.Draw(img)
    for x in range(16, largura - 8, 24):  # furos do filme
        d.ellipse([x, 6, x + 11, 17], fill=(244, 236, 216, 255))
        d.ellipse([x, altura - 17, x + 11, altura - 6], fill=(244, 236, 216, 255))
    cena_img = Image.new("RGB", (64, 48))
    cena_img.putdata(pixels)
    cena_img = cena_img.resize((64 * escala, 48 * escala), Image.NEAREST)
    img.paste(cena_img, (12, 26))
    d.text((16, 29), rotulo, font=fonte(13, True), fill=(255, 180, 94, 255))
    if calor:
        maximo = max(max(linha) for linha in GRADE)
        camada = Image.new("RGBA", (64 * escala, 48 * escala), (0, 0, 0, 0))
        dc = ImageDraw.Draw(camada)
        for linha in range(6):
            for coluna in range(8):
                v = GRADE[linha][coluna]
                if v:
                    alfa = int(70 + 150 * v / maximo)
                    dc.rectangle(
                        [coluna * 32, linha * 32, coluna * 32 + 31, linha * 32 + 31],
                        fill=(220, 40, 30, alfa), outline=(90, 20, 10, 200))
                    dc.text((coluna * 32 + 8, linha * 32 + 8), str(v),
                            font=fonte(14, True), fill=(255, 247, 232, 255))
        img.alpha_composite(camada, (12, 26))
    return img


def fundo():
    img = Image.new("RGB", (LARGURA, ALTURA), (20, 16, 11))
    d = ImageDraw.Draw(img)
    for y in range(ALTURA):  # sala escura, luz no centro
        t = abs(y - 215) / 215
        d.line([(0, y), (LARGURA, y)],
               fill=(int(58 - 38 * t), int(47 - 31 * t), int(34 - 23 * t)))
    d.text((36, 18), "ARA 719 — Regressão Visual", font=fonte(26, True),
           fill=(255, 217, 138))
    d.text((36, 50), "dois negativos sobre a mesa de luz, pixel a pixel",
           font=fonte(15), fill=(191, 174, 141))
    # caixa de madeira + vidro fosco aceso
    d.rounded_rectangle([30, 84, 790, 392], 14, fill=(61, 47, 31),
                        outline=(138, 122, 92), width=2)
    d.rounded_rectangle([46, 98, 774, 378], 8, fill=(244, 236, 216))
    d.ellipse([180, 110, 640, 366], fill=(255, 246, 221))
    return img


def etiquetas(img):
    d = ImageDraw.Draw(img)
    textos = [
        f"{ALTERADOS} pixels alterados · {PERCENTUAL:.2f}%".replace(".", ","),
        f"caixa x {CAIXA[0]}–{CAIXA[2]}, y {CAIXA[1]}–{CAIXA[3]} · delta máx {DELTA_MAX}",
    ]
    x = 46
    for texto in textos:
        largura = d.textlength(texto, font=fonte(15)) + 26
        d.rectangle([x, 404, x + largura, 440], fill=(239, 227, 194))
        d.rectangle([x + largura / 2 - 27, 396, x + largura / 2 + 27, 410],
                    fill=(240, 225, 180))
        d.text((x + 13, 414), texto, font=fonte(15), fill=(51, 48, 42))
        x += largura + 18
    # carimbo
    d.rounded_rectangle([636, 402, 788, 442], 6, outline=(179, 39, 30), width=3)
    d.text((652, 410), "REGRESSÃO", font=fonte(20, True), fill=(179, 39, 30))


def quadro(pos_depois, alfa_depois, calor, legenda):
    img = fundo().convert("RGBA")
    img.alpha_composite(negativo(ANTES, "ANTES >"), (70, 108))
    depois = negativo(DEPOIS, "DEPOIS >", calor=calor)
    if alfa_depois < 255:
        depois.putalpha(alfa_depois)
    img.alpha_composite(depois, pos_depois)
    d = ImageDraw.Draw(img)
    d.text((46, 358), legenda, font=fonte(14), fill=(107, 95, 69))
    etiquetas(img)
    return img.convert("RGB")


def main():
    # print: lado a lado, com a grade de calor sobre o "depois"
    print_img = quadro((452, 108), 255, True, "grade de calor 8x6 sobre o depois")
    print_img.save(RAIZ / "assets" / "print.png")

    # gif: 12 quadros — desliza para sobrepor, depois pisca
    quadros = []
    inicio, fim = (452, 108), (70, 108)
    for i in range(6):
        t = i / 5
        x = int(inicio[0] + (fim[0] - inicio[0]) * t)
        legenda = "lado a lado" if i == 0 else "sobrepondo os negativos…"
        quadros.append(quadro((x, 108), 255, False, legenda))
    for i in range(6):
        alfa = 255 if i % 2 == 0 else 30
        quadros.append(quadro(fim, alfa, i % 2 == 0,
                              "piscando (blink): antes × depois"))
    quadros[0].save(
        RAIZ / "assets" / "demo.gif", save_all=True,
        append_images=quadros[1:], duration=420, loop=0)
    print(f"print.png e demo.gif gerados ({len(quadros)} quadros); "
          f"demo: {ALTERADOS} pixels, {PERCENTUAL:.2f}%, caixa {CAIXA}")


if __name__ == "__main__":
    main()
