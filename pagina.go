package main

const paginaHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1360 Regional Culinary Curator</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#1c0a0a;color:#fff7ed}
.awning{height:54px;background:repeating-linear-gradient(90deg,#ef4444 0 64px,#fff7ed 64px 128px);border-bottom:6px solid #f59e0b}
.wrap{max-width:1080px;margin:auto;padding:26px 18px 60px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-end;justify-content:space-between}
h1{font-size:clamp(32px,6vw,54px);margin:0;line-height:1.03}h1 span{color:#f87171}
.slogan{color:#fdba74;font-size:18px;max-width:580px}
.lang{display:flex;gap:6px;flex-wrap:wrap}.lang button{border:1px solid #b91c1c;background:rgba(255,255,255,.06);color:#fee2e2;padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700}
.lang button.on{background:#ef4444;color:#fff}
.stall{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px;margin-top:22px}
.card{background:rgba(255,255,255,.06);backdrop-filter:blur(12px);border:1px solid rgba(248,113,113,.4);border-radius:22px;padding:20px;overflow-wrap:anywhere}
.big{font-size:60px;font-weight:800;color:#f59e0b;line-height:1}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid #991b1b;background:#2a0f0f;color:#fff7ed;padding:14px;font-family:ui-monospace,monospace}
.btn{background:linear-gradient(90deg,#ef4444,#f59e0b);border:0;color:#fff;font-weight:800;padding:13px 22px;border-radius:999px;cursor:pointer;margin:12px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.08)}
.pill{display:inline-block;background:rgba(245,158,11,.18);color:#fcd34d;border-radius:999px;padding:4px 12px;margin:3px;font-weight:700}
.note{color:#d6a58c}.wide{grid-column:1/-1}
</style></head><body><div class="awning"></div><div class="wrap">
<header><div><h1>ARA 1360 <span data-i18n="title"></span></h1><p class="slogan" data-i18n="slogan"></p></div>
<nav class="lang" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="stall">
<section class="card wide"><label for="inp" data-i18n="input"></label>
<textarea id="inp">[{"name":"Tacacá","region":"North","decade":1970,"source":"market notebooks","ingredients":["tucupi","jambu"],"preservation":"oral recipe","rarity":5}]</textarea>
<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demo" data-i18n="demo"></button></section>
<section class="card"><div class="big" id="div">–</div><p data-i18n="diversity"></p><p class="note" id="gaps"></p></section>
<section class="card"><h3 data-i18n="regions"></h3><div id="regs"></div></section>
<section class="card"><h3 data-i18n="ingredients"></h3><div id="ings"></div></section>
<section class="card wide"><h2 data-i18n="exhibition"></h2><div id="out"></div>
<p class="note" data-i18n="note"></p><p class="note" id="health"></p></section>
</div></div>
<script>
const I18N={
en:{
"title":"Regional Culinary Curator",
"slogan":"A market stall of regional dishes, selected and contextualized with care.",
"input":"Your culinary collection (JSON)",
"run":"Curate the stall",
"demo":"Load demo",
"exhibition":"Exhibition selection",
"diversity":"regional diversity index",
"regions":"Dishes per region",
"ingredients":"Most used ingredients",
"gaps":"Regional gaps",
"none":"none",
"rarity":"rarity",
"note":"Local and private: everything runs on 127.0.0.1, nothing leaves this machine.",
"error":"Could not curate: check the JSON and try again.",
"ready":"Local server ready"
},
pt:{
"title":"Curador de Culinária Regional",
"slogan":"Uma vitrine de mercado de pratos regionais, selecionados e contextualizados com cuidado.",
"input":"Seu acervo culinário (JSON)",
"run":"Curar a vitrine",
"demo":"Carregar demo",
"exhibition":"Seleção de exposição",
"diversity":"índice de diversidade regional",
"regions":"Pratos por região",
"ingredients":"Ingredientes mais usados",
"gaps":"Lacunas regionais",
"none":"nenhuma",
"rarity":"raridade",
"note":"Local e privado: tudo roda em 127.0.0.1, nada sai desta máquina.",
"error":"Não deu para curar: confira o JSON e tente de novo.",
"ready":"Servidor local pronto"
},
es:{
"title":"Curador de Cocina Regional",
"slogan":"Un puesto de mercado de platos regionales, seleccionados y contextualizados con cuidado.",
"input":"Tu colección culinaria (JSON)",
"run":"Curar el puesto",
"demo":"Cargar demo",
"exhibition":"Selección de exposición",
"diversity":"índice de diversidad regional",
"regions":"Platos por región",
"ingredients":"Ingredientes más usados",
"gaps":"Vacíos regionales",
"none":"ninguno",
"rarity":"rareza",
"note":"Local y privado: todo funciona en 127.0.0.1, nada sale de esta máquina.",
"error":"No se pudo curar: revisa el JSON e inténtalo de nuevo.",
"ready":"Servidor local listo"
}};
let lang=localStorage.getItem("ara1360-lang")||"en"; if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1360-lang",lang);apply();});
function render(d){document.getElementById("div").textContent=d.diversity;
 document.getElementById("gaps").textContent=t("gaps")+": "+(d.gaps.length?d.gaps.join(", "):t("none"));
 document.getElementById("regs").innerHTML=d.regions.map(r=>'<span class="pill">'+r.region+" · "+r.count+"</span>").join("");
 document.getElementById("ings").innerHTML=d.ingredients.map(i=>'<span class="pill">'+i.ingredient+" ×"+i.uses+"</span>").join("");
 document.getElementById("out").innerHTML=d.exhibition.map(x=>"<p><strong>"+x.name+"</strong> ("+x.region+", "+x.decade+"s) — "+x.source+"; "+x.preservation+"; "+t("rarity")+" "+x.rarity+"/5</p>").join("");}
async function load(url,opts){try{const r=await fetch(url,opts);if(!r.ok)throw 0;render(await r.json());}
 catch(e){document.getElementById("out").textContent=t("error");}}
document.getElementById("demo").onclick=()=>load("/api/demo");
document.getElementById("run").onclick=()=>load("/api/curate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("inp").value});
apply();load("/api/demo");
fetch("/api/health").then(r=>r.json()).then(h=>document.getElementById("health").textContent=t("ready")+" · "+h.agente+":"+h.porta);
</script></body></html>
`
