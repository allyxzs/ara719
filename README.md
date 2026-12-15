# ARA 719 — Regressão Visual

![Demonstração: o negativo "depois" desliza sobre o "antes" e pisca na mesa de luz](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 719: dois negativos sobre a mesa de luz" width="96">

**Dois negativos sobre a mesa de luz: o que mudou na tela, pixel a pixel, sem sair da máquina.**

O ARA 719 compara duas capturas de tela (antes × depois) e responde, com
números, se a interface regrediu: quantos pixels mudaram, onde mudaram
(caixa envolvente e grade de calor 8×6), quanto mudaram (delta máximo e
médio) e qual é o veredito — **idênticas**, **dentro do limiar** ou
**regressão**. Tudo local, determinístico e só com a biblioteca padrão do
Go: sem nuvem, sem IA, sem dependências.

## O que ele faz

- **Parser PPM próprio** — lê PPM **P3** (texto) e **P6** (binário), com
  comentários `#` e `maxval` qualquer (valores reescalados para 0–255).
- **PNG** via `image/png` da biblioteca padrão (transparência composta
  sobre branco).
- **Comparação pixel a pixel** com **limiar por canal**: um pixel conta
  como alterado quando a maior diferença entre os canais R, G e B passa do
  limiar — assim, ruído de antialiasing não vira falso alarme.
- **Relatório completo**: pixels alterados, percentual da tela, delta
  máximo, delta médio, **caixa envolvente** (bounding box) das diferenças
  e **grade de calor 8×6** (pixels alterados por célula da tela).
- **Veredito** conforme a **tolerância** (percentual máximo alterado
  aceito). Tamanhos diferentes são erro claro — regressão visual exige o
  mesmo tamanho de tela.
- **Imagem-diff PPM**: diferenças em vermelho vivo sobre o restante em
  cinza esmaecido, para o olho ir direto ao que mudou.
- **Mesa de luz web**: os dois negativos lado a lado, **sobrepostos** ou
  **piscando** (blink), com slider de limiar recalculando na hora.

## Demo (valores reais, conferidos)

A demo é uma cena sintética de 64×48 gerada em código, offline e
determinística: um botão verde em x 10–29 vira um botão vermelho deslocado
para x 16–35 (+6 px, cor trocada). A mesma cena está em
[`exemplo/antes.ppm`](exemplo/antes.ppm) e
[`exemplo/depois.ppm`](exemplo/depois.ppm).

```console
$ ./bin/ara719 demo
ARA 719 — Regressão Visual · demo (cena sintética 64x48, offline)
antes: botão verde em x 10–29 · depois: botão vermelho em x 16–35 (deslocado +6 px, cor trocada)
tela: 64x48 (3072 pixels) · limiar por canal: 8 · tolerância: 0,10%
pixels alterados: 312 (10,16% da tela)
delta máximo: 200 · delta médio: 18,87 (maior canal, sobre todos os pixels)
caixa envolvente das diferenças: x 10–35, y 18–29
grade de calor 8x6 (pixels alterados por célula):
     0   0   0   0   0   0   0   0
     0   0   0   0   0   0   0   0
     0  36  48  48  24   0   0   0
     0  36  48  48  24   0   0   0
     0   0   0   0   0   0   0   0
     0   0   0   0   0   0   0   0
veredito: regressão
```

Ou seja: dos 3072 pixels, **312 mudaram (10,16%)**, concentrados nas
células centrais da grade — exatamente onde o botão andou.

![Mesa de luz com os dois negativos e a grade de calor sobre o depois](assets/print.png)

![Grade de calor 8×6 da demo, gerada pelo próprio ARA 719](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```console
./bin/ara719 demo
./bin/ara719 comparar exemplo/antes.ppm exemplo/depois.ppm --saida /tmp/diff.ppm
./bin/ara719 comparar antes.png depois.png --limiar 16 --tolerancia 0,5
./bin/ara719 grafico assets/grafico.svg
./bin/ara719 serve            # mesa de luz em http://127.0.0.1:7190
./bin/ara719 --help
./bin/ara719 --version
```

### `comparar <antes> <depois>`

| Opção | Padrão | Significado |
| --- | --- | --- |
| `--limiar N` | `8` | diferença mínima por canal (0–255) para o pixel contar como alterado |
| `--tolerancia PCT` | `0,1` | percentual máximo da tela que pode mudar sem virar regressão |
| `--saida diff.ppm` | — | grava a imagem-diff (PPM P6, vermelho sobre cinza) |

**Código de saída:** `0` se idênticas ou dentro do limiar, **`1` se
regressão** (pronto para travar o CI), `2` em erro de uso ou de leitura —
incluindo tamanhos diferentes.

## Interface web — a mesa de luz

```console
./bin/ara719 serve            # ou: ./bin/ara719 serve --porta 7190
```

Abra <http://127.0.0.1:7190> (só localhost). Na sala escura, a superfície
luminosa da mesa recebe os dois negativos com furos de filme:

- **lado a lado**, **sobrepor** (o depois translúcido sobre o antes) e
  **piscar** (blink a cada 600 ms — o truque clássico para enxergar o que
  se mexeu);
- **slider de limiar por canal** e campo de **tolerância %**, recalculando
  pela API local a cada ajuste;
- **grade de calor 8×6** sobreposta ao negativo "depois", com a contagem
  de cada célula;
- etiquetas de papel com pixels alterados, percentual, deltas, caixa
  envolvente e o carimbo do veredito;
- dá para carregar seus próprios arquivos `.ppm` (P3) nos seletores
  "antes"/"depois" — a leitura é no navegador e a comparação, no servidor
  local.

## API JSON

```console
$ curl http://127.0.0.1:7190/api/health
{"agente":"ARA 719","nome":"Regressão Visual","status":"ok","versao":"1.0.0"}

$ curl http://127.0.0.1:7190/api/demo        # antes/depois em P3 + resultado
$ curl -X POST http://127.0.0.1:7190/api/comparar \
    -H 'Content-Type: application/json' \
    -d '{"antes":"P3\n1 1\n255\n0 0 0\n","depois":"P3\n1 1\n255\n255 0 0\n","limiar":8}'
{
  "largura": 1, "altura": 1, "total_pixels": 1,
  "pixels_alterados": 1, "percentual_alterado": 100,
  "delta_maximo": 255, "delta_medio": 255,
  "limiar": 8, "tolerancia_percentual": 0.1,
  "caixa_envolvente": {"x_min": 0, "y_min": 0, "x_max": 0, "y_max": 0},
  "grade_calor_8x6": [[1,0,0,0,0,0,0,0], …],
  "veredito": "regressão"
}
```

`POST /api/comparar` aceita `{"antes": "P3 …", "depois": "P3 …",
"limiar": N, "tolerancia": PCT}` (`limiar` e `tolerancia` opcionais) e
devolve o relatório completo; erros de formato ou de tamanho vêm como
`400 {"erro": "…"}`.

## Testes

```console
make test     # go vet + go test
make check    # testes + grafico byte a byte + demo + comparar do exemplo
make assets   # regenera print.png e demo.gif (Python + PIL)
```

São 19 testes cobrindo o parser P3/P6 (comentários, maxval reescalado,
truncado), PNG, comparação (idênticas, limiar por canal, caixa envolvente,
grade de calor, valores exatos da demo), imagem-diff, códigos de saída da
CLI, `grafico` determinístico e o servidor (`/api/health`, `/api/demo`,
`POST /api/comparar`).

## Privacidade

100% local: as imagens são lidas do seu disco, comparadas na sua máquina e
nunca enviadas para lugar nenhum. O servidor escuta só em `127.0.0.1:7190`,
a página não carrega CDN nem fonte externa, e não há telemetria, conta ou
nuvem envolvidos.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
