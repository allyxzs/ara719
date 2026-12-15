package main

// paginaHTML é a mesa de luz do fotógrafo: sala escura, superfície luminosa
// translúcida, dois negativos com furos de filme, modos lado a lado /
// sobrepor / piscar, grade de calor e etiquetas de papel com as estatísticas.
// Sem CDN, sem fonte externa — tudo inline.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 719 — Regressão Visual · mesa de luz</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; color: #e8dcc0;
    font-family: Georgia, "Times New Roman", serif;
    background:
      radial-gradient(ellipse 90% 70% at 50% 42%, #3a2f22 0%, #241c14 55%, #14100b 100%);
    padding: 18px 14px 30px;
  }
  .sala { max-width: 1020px; margin: 0 auto; }
  h1 { font-size: 26px; margin: 2px 0 0; letter-spacing: .04em; font-weight: normal; }
  h1 b { color: #ffd98a; font-weight: normal; }
  .slogan { margin: 2px 0 14px; font-style: italic; color: #bfae8d; font-size: 15px; }
  /* a mesa: caixa de madeira com vidro fosco aceso por dentro */
  .mesa {
    position: relative; border-radius: 14px; padding: 26px 26px 20px;
    background: linear-gradient(160deg, #5a4630, #3d2f1f 60%, #2e2317);
    box-shadow: 0 24px 50px rgba(0,0,0,.65), inset 0 2px 0 rgba(255,220,160,.25);
  }
  .vidro {
    position: relative; border-radius: 8px; min-height: 430px; overflow: hidden;
    background:
      radial-gradient(ellipse 80% 90% at 50% 45%, #fff6dd 0%, #f3e7c8 55%, #e2d2ab 100%);
    box-shadow: inset 0 0 60px rgba(180,140,60,.45), 0 0 46px rgba(255,214,140,.35);
  }
  /* negativo de filme */
  .negativo {
    position: absolute; top: 34px; width: 45%; padding: 20px 10px;
    background: #191713; border-radius: 4px;
    box-shadow: 0 8px 22px rgba(60,40,10,.45);
    transition: left .55s ease, width .55s ease, opacity .18s linear;
  }
  .negativo::before, .negativo::after {
    content: ""; position: absolute; left: 8px; right: 8px; height: 11px;
    background-image: radial-gradient(circle at 7px 5.5px, #f3e7c8 3.6px, transparent 4.2px);
    background-size: 22px 11px; background-repeat: repeat-x;
  }
  .negativo::before { top: 5px; }
  .negativo::after { bottom: 5px; }
  .negativo .rotulo {
    position: absolute; top: 19px; left: 12px; z-index: 3;
    font-family: "Courier New", monospace; font-size: 12px; letter-spacing: .28em;
    color: #ffb45e;
  }
  .negativo canvas.tela {
    display: block; width: 100%; height: auto; image-rendering: pixelated;
    background: #f0f0eb; border: 1px solid #000;
  }
  #neg-antes { left: 3%; transform: rotate(-.6deg); }
  #neg-depois { left: 52%; transform: rotate(.5deg); z-index: 2; }
  .vidro.sobrepor #neg-antes, .vidro.piscar #neg-antes { left: 22%; width: 56%; transform: none; }
  .vidro.sobrepor #neg-depois, .vidro.piscar #neg-depois { left: 22%; width: 56%; transform: none; }
  .vidro.sobrepor #neg-depois { opacity: .55; }
  /* grade de calor sobre o negativo "depois" */
  .calor {
    position: absolute; inset: 20px 10px; z-index: 4; display: none;
    grid-template-columns: repeat(8, 1fr); grid-template-rows: repeat(6, 1fr);
    pointer-events: none;
  }
  .calor.mostrar { display: grid; }
  .calor div {
    border: 1px dashed rgba(60,30,10,.35);
    font-family: "Courier New", monospace; font-size: 12px; font-weight: bold;
    color: #fff7e8; display: flex; align-items: center; justify-content: center;
    text-shadow: 0 1px 2px rgba(0,0,0,.6);
  }
  /* carimbo do veredito */
  .carimbo {
    position: absolute; right: 22px; bottom: 18px; z-index: 5;
    transform: rotate(-8deg); padding: 5px 16px; border: 3px solid #b3271e;
    border-radius: 6px; color: #b3271e; font-size: 22px; letter-spacing: .18em;
    font-family: "Courier New", monospace; font-weight: bold; opacity: .88;
    background: rgba(255,246,221,.35);
  }
  .carimbo.ok { border-color: #2e7d46; color: #2e7d46; }
  /* controles na borda de madeira */
  .controles {
    display: flex; flex-wrap: wrap; gap: 14px 26px; align-items: center;
    margin-top: 16px; color: #e8dcc0; font-size: 15px;
  }
  .modos button {
    font-family: Georgia, serif; font-size: 15px; cursor: pointer;
    background: #241c14; color: #d9c9a3; border: 1px solid #8a7a5c;
    border-radius: 20px; padding: 6px 16px; margin-right: 6px;
  }
  .modos button.ativo { background: #ffd98a; color: #2e2317; border-color: #ffd98a; }
  .controles label { display: flex; align-items: center; gap: 8px; }
  .controles output { font-family: "Courier New", monospace; color: #ffd98a; min-width: 2ch; }
  input[type=range] { accent-color: #ffb45e; width: 170px; }
  input[type=number] {
    width: 64px; font-family: "Courier New", monospace; font-size: 14px;
    background: #241c14; color: #ffd98a; border: 1px solid #8a7a5c; border-radius: 4px; padding: 3px 6px;
  }
  /* etiquetas de papel adesivo com as estatísticas */
  .etiquetas { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 18px; }
  .etiqueta {
    background: #efe3c2; color: #33302a; padding: 10px 16px 8px; min-width: 150px;
    box-shadow: 0 4px 10px rgba(0,0,0,.4); position: relative;
  }
  .etiqueta::before {
    content: ""; position: absolute; top: -8px; left: 50%; width: 54px; height: 14px;
    transform: translateX(-50%) rotate(-2deg); background: rgba(240,225,180,.65);
  }
  .etiqueta:nth-child(odd) { transform: rotate(-1.2deg); }
  .etiqueta:nth-child(even) { transform: rotate(1deg); }
  .etiqueta small { display: block; font-style: italic; color: #6b5f45; font-size: 13px; }
  .etiqueta strong { font-family: "Courier New", monospace; font-size: 21px; font-weight: bold; }
  .arquivos { margin-top: 16px; font-size: 14px; color: #bfae8d; display: flex; flex-wrap: wrap; gap: 8px 26px; }
  .arquivos input { color: #d9c9a3; font-size: 13px; }
  footer { margin-top: 18px; font-size: 13px; color: #8f7f63; font-style: italic; }
  .erro { color: #ff9a8a; font-style: normal; }
</style>
</head>
<body>
<div class="sala">
  <h1><b>ARA 719</b> — Regressão Visual</h1>
  <p class="slogan">dois negativos sobre a mesa de luz: o que mudou na tela, pixel a pixel, sem sair da máquina</p>

  <div class="mesa">
    <div class="vidro" id="vidro">
      <div class="negativo" id="neg-antes">
        <span class="rotulo">ANTES ▸</span>
        <canvas class="tela" id="tela-antes" width="64" height="48"></canvas>
      </div>
      <div class="negativo" id="neg-depois">
        <span class="rotulo">DEPOIS ▸</span>
        <canvas class="tela" id="tela-depois" width="64" height="48"></canvas>
        <div class="calor" id="calor"></div>
      </div>
      <div class="carimbo" id="carimbo">…</div>
    </div>

    <div class="controles">
      <span class="modos">
        <button data-modo="lado" class="ativo">lado a lado</button>
        <button data-modo="sobrepor">sobrepor</button>
        <button data-modo="piscar">piscar</button>
      </span>
      <label>limiar por canal
        <input type="range" id="limiar" min="0" max="255" value="8">
        <output id="limiar-valor">8</output>
      </label>
      <label>tolerância %
        <input type="number" id="tolerancia" min="0" max="100" step="0.1" value="0.1">
      </label>
      <label><input type="checkbox" id="mostrar-calor" checked> grade de calor 8×6</label>
    </div>
  </div>

  <div class="etiquetas">
    <div class="etiqueta"><small>pixels alterados</small><strong id="st-pixels">—</strong></div>
    <div class="etiqueta"><small>da tela</small><strong id="st-percentual">—</strong></div>
    <div class="etiqueta"><small>delta máximo / médio</small><strong id="st-delta">—</strong></div>
    <div class="etiqueta"><small>caixa envolvente</small><strong id="st-caixa">—</strong></div>
    <div class="etiqueta"><small>veredito</small><strong id="st-veredito">—</strong></div>
  </div>

  <div class="arquivos">
    <label>seu negativo "antes" (.ppm P3): <input type="file" id="arq-antes" accept=".ppm"></label>
    <label>seu negativo "depois" (.ppm P3): <input type="file" id="arq-depois" accept=".ppm"></label>
    <span class="erro" id="erro"></span>
  </div>

  <footer>mesa de luz local em 127.0.0.1 — nenhuma imagem sai desta máquina. Cena inicial: demo sintética 64×48 (botão deslocado +6 px e repintado).</footer>
</div>

<script>
"use strict";
var ppmAntes = "", ppmDepois = "", temporizadorPisca = null, debounce = null;

function analisarP3(texto) {
  var limpo = texto.replace(/#[^\n]*/g, " ");
  var tok = limpo.trim().split(/\s+/);
  if (tok[0] !== "P3") throw new Error("esperado PPM P3");
  var largura = +tok[1], altura = +tok[2], maximo = +tok[3];
  var valores = tok.slice(4).map(Number);
  return { largura: largura, altura: altura, maximo: maximo, valores: valores };
}

function desenhar(canvas, ppm) {
  var img = analisarP3(ppm);
  canvas.width = img.largura; canvas.height = img.altura;
  var ctx = canvas.getContext("2d");
  var dados = ctx.createImageData(img.largura, img.altura);
  for (var i = 0; i < img.largura * img.altura; i++) {
    for (var c = 0; c < 3; c++) {
      dados.data[i * 4 + c] = Math.round(img.valores[i * 3 + c] * 255 / img.maximo);
    }
    dados.data[i * 4 + 3] = 255;
  }
  ctx.putImageData(dados, 0, 0);
}

function fmt(v, casas) { return v.toFixed(casas).replace(".", ","); }

function mostrar(r) {
  document.getElementById("st-pixels").textContent = r.pixels_alterados + " / " + r.total_pixels;
  document.getElementById("st-percentual").textContent = fmt(r.percentual_alterado, 2) + "%";
  document.getElementById("st-delta").textContent = r.delta_maximo + " / " + fmt(r.delta_medio, 2);
  document.getElementById("st-caixa").textContent = r.caixa_envolvente
    ? "x " + r.caixa_envolvente.x_min + "–" + r.caixa_envolvente.x_max +
      ", y " + r.caixa_envolvente.y_min + "–" + r.caixa_envolvente.y_max
    : "—";
  document.getElementById("st-veredito").textContent = r.veredito;
  var carimbo = document.getElementById("carimbo");
  carimbo.textContent = r.veredito.toUpperCase();
  carimbo.classList.toggle("ok", r.veredito !== "regressão");
  var maximo = 1;
  r.grade_calor_8x6.forEach(function (linha) {
    linha.forEach(function (v) { if (v > maximo) maximo = v; });
  });
  var calor = document.getElementById("calor");
  calor.innerHTML = "";
  r.grade_calor_8x6.forEach(function (linha) {
    linha.forEach(function (v) {
      var celula = document.createElement("div");
      if (v > 0) {
        celula.style.background = "rgba(220,40,30," + (0.25 + 0.65 * v / maximo).toFixed(2) + ")";
        celula.textContent = v;
      }
      calor.appendChild(celula);
    });
  });
  calor.classList.toggle("mostrar", document.getElementById("mostrar-calor").checked);
}

function comparar() {
  if (!ppmAntes || !ppmDepois) return;
  fetch("/api/comparar", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      antes: ppmAntes, depois: ppmDepois,
      limiar: +document.getElementById("limiar").value,
      tolerancia: +document.getElementById("tolerancia").value
    })
  }).then(function (resp) { return resp.json(); }).then(function (r) {
    var erro = document.getElementById("erro");
    if (r.erro) { erro.textContent = r.erro; return; }
    erro.textContent = "";
    mostrar(r);
  }).catch(function (e) {
    document.getElementById("erro").textContent = "falha ao comparar: " + e.message;
  });
}

function agendarComparacao() {
  clearTimeout(debounce);
  debounce = setTimeout(comparar, 120);
}

document.querySelectorAll(".modos button").forEach(function (botao) {
  botao.addEventListener("click", function () {
    document.querySelectorAll(".modos button").forEach(function (b) { b.classList.remove("ativo"); });
    botao.classList.add("ativo");
    var modo = botao.getAttribute("data-modo");
    var vidro = document.getElementById("vidro");
    vidro.className = "vidro" + (modo === "lado" ? "" : " " + modo);
    var depois = document.getElementById("neg-depois");
    clearInterval(temporizadorPisca);
    depois.style.opacity = "";
    if (modo === "piscar") {
      var visivel = true;
      temporizadorPisca = setInterval(function () {
        visivel = !visivel;
        depois.style.opacity = visivel ? "1" : "0";
      }, 600);
    }
  });
});

document.getElementById("limiar").addEventListener("input", function (e) {
  document.getElementById("limiar-valor").textContent = e.target.value;
  agendarComparacao();
});
document.getElementById("tolerancia").addEventListener("input", agendarComparacao);
document.getElementById("mostrar-calor").addEventListener("change", function (e) {
  document.getElementById("calor").classList.toggle("mostrar", e.target.checked);
});

function lerArquivo(id, destino) {
  document.getElementById(id).addEventListener("change", function (e) {
    var arquivo = e.target.files[0];
    if (!arquivo) return;
    arquivo.text().then(function (texto) {
      try {
        desenhar(document.getElementById(destino === "antes" ? "tela-antes" : "tela-depois"), texto);
        if (destino === "antes") ppmAntes = texto; else ppmDepois = texto;
        comparar();
      } catch (err) {
        document.getElementById("erro").textContent = arquivo.name + ": " + err.message;
      }
    });
  });
}
lerArquivo("arq-antes", "antes");
lerArquivo("arq-depois", "depois");

fetch("/api/demo").then(function (resp) { return resp.json(); }).then(function (d) {
  ppmAntes = d.antes; ppmDepois = d.depois;
  desenhar(document.getElementById("tela-antes"), ppmAntes);
  desenhar(document.getElementById("tela-depois"), ppmDepois);
  mostrar(d.resultado);
});
</script>
</body>
</html>
`
