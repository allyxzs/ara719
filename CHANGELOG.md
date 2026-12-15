# Changelog — ARA 719 Regressão Visual

## 1.0.0 — 2026-12-15

- Comparação pixel a pixel local de PPM P3/P6 (parser próprio) e PNG
  (`image/png` da biblioteca padrão), com limiar por canal.
- Relatório completo: pixels alterados, percentual, delta máximo/médio,
  caixa envolvente das diferenças, grade de calor 8×6 e veredito
  (idênticas / dentro do limiar / regressão) conforme a tolerância.
- Imagem-diff PPM (vermelho sobre cinza) via `comparar --saida`.
- CLI: `demo` determinística offline (cena sintética 64×48), `comparar`
  (código de saída 1 em regressão), `grafico`, `serve`, `--version`, `--help`.
- Mesa de luz web em `127.0.0.1:7190`: negativos lado a lado, sobrepor e
  piscar (blink), slider de limiar recalculando pela API, grade de calor.
- API JSON: `GET /api/health`, `GET /api/demo`, `POST /api/comparar`.
