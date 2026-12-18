package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1924 — Wine Pairing Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#a78bfa33,transparent),radial-gradient(820px 520px at 112% 112%,#be123c2b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#be123c);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #a78bfa}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#be123c;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#a78bfa,#be123c);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.glasses{display:flex;flex-wrap:wrap;gap:18px;justify-content:center;align-items:flex-end;padding-top:8px}
.glasscard{text-align:center;width:150px;min-width:0}
.bowl{width:92px;height:118px;margin:auto;border:3px solid rgba(255,255,255,.55);border-radius:14px 14px 48px 48px/10px 10px 62px 62px;position:relative;overflow:hidden;background:rgba(255,255,255,.04)}
.fill{position:absolute;left:0;right:0;bottom:0}
.stem{width:5px;height:52px;background:rgba(255,255,255,.55);margin:auto}
.base{width:66px;height:5px;border-radius:99px;background:rgba(255,255,255,.55);margin:auto}
.glasscard.best{transform:translateY(-16px)}
.glasscard b{display:block;margin-top:10px;overflow-wrap:anywhere}
.glasscard span{color:#a9bccd;font-size:13px}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1924</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div class="glasses" id="glasses"></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="dish"></span><b id="k-dish">–</b></div><div class="kpi"><span data-i18n="best"></span><b id="k-best">–</b></div><div class="kpi"><span data-i18n="score"></span><b id="k-score">–</b></div><div class="kpi"><span data-i18n="serve"></span><b id="k-serve">–</b></div></div>
<section class="card"><h2 data-i18n="list"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Wine Pairing Notebook","subtitle":"Dish in, bottles ranked — private and offline.","hero":"Pairing glasses","list":"Bottles ranked","dish":"Dish","best":"Best match","score":"Score","serve":"Serve","decant":"decant","minutes":"min","glass":"glass","try":"Pair your dish","tryhint":"Paste JSON like the example (dish + wines with style, body, acidity, tannin, sweetness, alcohol_pct) and pair locally.","run":"Score pairings","ok":"Notebook updated.","err":"Invalid JSON or wine data.","limits":"Honest limits: scores are classic rules of thumb; your palate is the final judge. Alcohol note: drink responsibly, respect the legal age, never drink and drive, and avoid alcohol in pregnancy or with conflicting medication."},"pt":{"title":"Caderno de Harmonização de Vinhos","subtitle":"Prato entra, garrafas ordenadas — privado e offline.","hero":"Taças da harmonização","list":"Garrafas ordenadas","dish":"Prato","best":"Melhor combinação","score":"Pontuação","serve":"Servir","decant":"decantar","minutes":"min","glass":"taça","try":"Harmonize seu prato","tryhint":"Cole JSON como o exemplo (dish + wines com style, body, acidity, tannin, sweetness, alcohol_pct) e harmonize localmente.","run":"Pontuar harmonizações","ok":"Caderno atualizado.","err":"JSON ou dados de vinho inválidos.","limits":"Limites honestos: pontuações são regras clássicas de bolso; seu paladar é o juiz final. Nota sobre álcool: beba com responsabilidade, respeite a idade legal, nunca dirija após beber e evite álcool na gravidez ou com medicação conflitante."},"es":{"title":"Cuaderno de Maridaje de Vinos","subtitle":"Plato entra, botellas ordenadas — privado y sin conexión.","hero":"Copas del maridaje","list":"Botellas ordenadas","dish":"Plato","best":"Mejor combinación","score":"Puntuación","serve":"Servir","decant":"decantar","minutes":"min","glass":"copa","try":"Marida tu plato","tryhint":"Pega JSON como el ejemplo (dish + wines con style, body, acidity, tannin, sweetness, alcohol_pct) y marida localmente.","run":"Puntuar maridajes","ok":"Cuaderno actualizado.","err":"JSON o datos de vino no válidos.","limits":"Límites honestos: las puntuaciones son reglas clásicas; tu paladar es el juez final. Nota sobre alcohol: bebe con responsabilidad, respeta la edad legal, nunca conduzcas tras beber y evita el alcohol en el embarazo o con medicación en conflicto."}};
let lang=localStorage.getItem("ara1924-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function esc(x){return String(x).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function render(){const d=data,t=I18N[lang];
 el("k-dish").textContent=d.dish; el("k-best").textContent=d.wines[0].name;
 el("k-score").textContent=d.wines[0].score+"/100"; el("k-serve").textContent=d.wines[0].serve_c;
 const fill={sparkling:"#fde68a",white:"#fbbf24",rose:"#f9a8d4",red:"#be123c",dessert:"#b45309",fortified:"#7c2d12"};
 el("glasses").innerHTML=d.wines.map((w,i)=>'<div class="glasscard'+(i===0?" best":"")+'"><div class="bowl"><div class="fill" style="height:'+w.score+'%;background:'+(fill[w.style]||"#a78bfa")+'"></div></div><div class="stem"></div><div class="base"></div><b>'+esc(w.name)+'</b><span>'+w.score+"/100 · "+w.serve_c+'</span></div>').join("");
 el("rows").innerHTML=d.wines.map((w,i)=>'<div class="row'+(i===0?" best":"")+'"><strong>'+esc(w.name)+'</strong><span>'+w.style+" · "+t.serve+" "+w.serve_c+" · "+t.glass+" "+w.glass+(w.decant_min?" · "+t.decant+" "+w.decant_min+" "+t.minutes:"")+" · "+w.reasons.map(esc).join("; ")+'</span><strong>'+w.score+"/100</strong></div>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1924-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/pair",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"dish":{"name":"Grilled ribeye","protein":"beef","fat":5,"acidity":1,"spice":1,"sweetness":1},"wines":[{"name":"Sparkling Brut","style":"sparkling","body":2,"acidity":5,"tannin":0,"sweetness":1,"alcohol_pct":12},{"name":"Sauvignon Blanc","style":"white","body":2,"acidity":5,"tannin":0,"sweetness":1,"alcohol_pct":12.5},{"name":"Dry Rosé","style":"rose","body":2,"acidity":4,"tannin":1,"sweetness":1,"alcohol_pct":12},{"name":"Cabernet Sauvignon","style":"red","body":5,"acidity":3,"tannin":5,"sweetness":1,"alcohol_pct":14},{"name":"Pinot Noir","style":"red","body":3,"acidity":4,"tannin":2,"sweetness":1,"alcohol_pct":13}]},null,2);
apply();
</script></body></html>
`
