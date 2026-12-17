package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1336 — Poetry Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:radial-gradient(1000px 560px at 50% -12%,#1e2a63,transparent),radial-gradient(760px 480px at 108% 112%,#0b2a4a,transparent),#050a1e;color:#e9edff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(160,175,255,.10);border:1px solid rgba(165,180,252,.30);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c7d2fe;font-weight:700;cursor:pointer;font-family:inherit}
.pill button.on{background:linear-gradient(90deg,#facc15,#f59e0b);color:#231a02}
h1{font-size:clamp(32px,5.4vw,56px);margin:20px 0 4px;font-weight:600;letter-spacing:.01em}
.sub{color:#aab8e8;max-width:760px;line-height:1.6;font-size:17px}
.grid{display:grid;grid-template-columns:minmax(300px,1.05fr) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(148,163,255,.08);border:1px solid rgba(165,180,252,.24);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45)}
.stage{position:relative;overflow:hidden;min-height:430px;background:linear-gradient(180deg,#0a1338,#050a1e 78%)}
.cone{position:absolute;top:-10px;left:50%;transform:translateX(-50%);width:0;height:0;border-left:190px solid transparent;border-right:190px solid transparent;border-top:390px solid rgba(250,204,21,.14);filter:blur(2px);transition:transform .6s}
.floor{position:absolute;left:8%;right:8%;bottom:34px;height:56px;border-radius:50%;background:radial-gradient(ellipse,rgba(250,204,21,.42),transparent 68%)}
.spot{position:relative;text-align:center;padding-top:118px}
.spot .actno{color:#facc15;letter-spacing:.34em;text-transform:uppercase;font-size:13px}
.spot h2{font-size:clamp(26px,4vw,40px);margin:10px 0 2px;font-weight:600}
.spot .poet{color:#a5b4fc;font-style:italic;font-size:19px}
.spot p{color:#dbe4ff;line-height:1.65;max-width:520px;margin:16px auto 0}
.spot .reading{color:#fde68a;margin-top:14px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px;margin-top:16px}
.kpi{background:rgba(148,163,255,.09);border:1px solid rgba(165,180,252,.22);border-radius:20px;padding:14px}
.kpi b{font-size:29px;display:block;font-weight:600}.kpi span{color:#aab8e8;font-size:12px;text-transform:uppercase;letter-spacing:.09em}
.timeline{position:relative;margin:8px 0 0 14px;padding-left:34px;border-left:2px dashed rgba(165,180,252,.45)}
.act{position:relative;width:100%;text-align:left;background:rgba(148,163,255,.07);border:1px solid rgba(165,180,252,.20);color:#e9edff;border-radius:18px;padding:14px 16px;margin:0 0 12px;cursor:pointer;font-family:inherit}
.act:before{content:"";position:absolute;left:-45px;top:20px;width:20px;height:20px;border-radius:50%;background:#38bdf8;border:3px solid #0a1338}
.act.relevant:before{background:#facc15;box-shadow:0 0 16px rgba(250,204,21,.8)}
.act.sel{border-color:#facc15;background:rgba(250,204,21,.10)}
.act strong{font-size:18px}.act .meta{display:block;color:#aab8e8;margin-top:4px;line-height:1.5}
.controls{display:flex;flex-wrap:wrap;gap:16px;align-items:end;margin-top:18px}
label{display:block;color:#aab8e8;font-size:13px;text-transform:uppercase;letter-spacing:.09em;margin-bottom:8px}
input[type=range]{accent-color:#facc15;width:170px;max-width:60vw}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:700;font-family:inherit;font-size:16px;background:linear-gradient(90deg,#facc15,#f59e0b);color:#231a02;cursor:pointer}
.note{color:#93a5d8;font-size:14px;line-height:1.6;margin-top:18px}
.val{color:#fde68a;font-weight:700}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px;letter-spacing:.14em">ARA 1336 · SARAU</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card" style="margin-top:18px">
<div class="controls" style="margin-top:0">
<div><label data-i18n="city"></label><div class="pill" id="cities">
<button data-city="lisbon" data-i18n="city_lisbon"></button><button data-city="recife" data-i18n="city_recife"></button><button data-city="buenos-aires" data-i18n="city_ba"></button></div></div>
<div><label data-i18n="theme"></label><div class="pill" id="themes">
<button data-theme="night" data-i18n="theme_night"></button><button data-theme="sea" data-i18n="theme_sea"></button><button data-theme="love" data-i18n="theme_love"></button><button data-theme="city" data-i18n="theme_city"></button><button data-theme="memory" data-i18n="theme_memory"></button><button data-theme="freedom" data-i18n="theme_freedom"></button></div></div>
<div><label><span data-i18n="stops"></span>: <span class="val" id="stops-val">5</span></label>
<input type="range" id="stops" min="1" max="6" step="1" value="5"></div>
<div><label><span data-i18n="budget"></span>: <span class="val" id="budget-val">0</span></label>
<input type="range" id="budget" min="0" max="300" step="15" value="0"></div>
<button class="btn" id="build" data-i18n="build"></button>
</div><p class="note" data-i18n="hint"></p><p class="note" id="msg"></p>
</section>
<div class="grid">
<section class="card stage"><div class="cone" id="cone"></div><div class="floor"></div>
<div class="spot"><div class="actno"><span data-i18n="act"></span> <span id="spot-order">–</span></div>
<h2 id="spot-place">–</h2><div class="poet" id="spot-poet">–</div>
<p id="spot-story"></p><p class="reading"><span data-i18n="read"></span>: <em id="spot-reading"></em></p></div>
<div class="kpis">
<div class="kpi"><span data-i18n="totalkm"></span><b id="k-km">–</b></div>
<div class="kpi"><span data-i18n="walktime"></span><b id="k-walk">–</b></div>
<div class="kpi"><span data-i18n="dwell"></span><b id="k-dwell">–</b></div>
<div class="kpi"><span data-i18n="totaltime"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="ontheme"></span><b id="k-rel">–</b></div>
</div></section>
<section class="card"><h2 data-i18n="programme" style="margin-top:0"></h2>
<div class="timeline" id="timeline"></div></section>
</div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Poetry Guide",subtitle:"A night-blue sarau that tells the stories of poetic places and builds your route: pick a city and a theme, and the programme orders the stops as a walk, each with its story and a suggested reading.",city:"City",city_lisbon:"Lisbon",city_recife:"Recife",city_ba:"Buenos Aires",theme:"Theme",theme_night:"Night",theme_sea:"Sea",theme_love:"Love",theme_city:"City",theme_memory:"Memory",theme_freedom:"Freedom",stops:"Stops",budget:"Time budget (min, 0 = none)",build:"Raise the curtain",hint:"Gold acts match your theme. Click an act in the programme to move the spotlight. With a time budget, the least relevant stops are dropped until the route fits.",programme:"Tonight's programme",act:"Act",read:"Suggested reading",totalkm:"Distance km",walktime:"Walk min",dwell:"At stops min",totaltime:"Total min",ontheme:"On theme",leg:"walk",dwellmin:"min at the stop",ok:"Programme updated.",err:"Could not build that route.",fits:"Fits your time budget.",over:"Even one stop exceeds that budget; showing the shortest programme.",limits:"Honest limits: an illustrative literary route over a fixed local catalogue of 18 stops, with relative coordinates and estimated walking times. It is not an official tourist guide — check real opening hours, access and safety before you go."},
pt:{title:"Guia de Poesia",subtitle:"Um sarau azul-noturno que conta as histórias dos lugares poéticos e monta o seu roteiro: escolha cidade e tema, e o programa ordena as paradas como caminhada, cada uma com sua história e uma leitura sugerida.",city:"Cidade",city_lisbon:"Lisboa",city_recife:"Recife",city_ba:"Buenos Aires",theme:"Tema",theme_night:"Noite",theme_sea:"Mar",theme_love:"Amor",theme_city:"Cidade",theme_memory:"Memória",theme_freedom:"Liberdade",stops:"Paradas",budget:"Tempo disponível (min, 0 = sem limite)",build:"Abrir a cortina",hint:"Os atos dourados combinam com o seu tema. Clique num ato do programa para mover o foco de luz. Com tempo limite, as paradas menos relevantes saem até o roteiro caber.",programme:"Programa da noite",act:"Ato",read:"Leitura sugerida",totalkm:"Distância km",walktime:"Caminhada min",dwell:"Nas paradas min",totaltime:"Total min",ontheme:"No tema",leg:"caminhada",dwellmin:"min na parada",ok:"Programa atualizado.",err:"Não foi possível montar esse roteiro.",fits:"Cabe no seu tempo disponível.",over:"Até uma parada passa desse tempo; mostrando o programa mais curto.",limits:"Limites honestos: roteiro literário ilustrativo sobre um catálogo local fixo de 18 paradas, com coordenadas relativas e tempos de caminhada estimados. Não é um guia turístico oficial — confira horários, acesso e segurança reais antes de ir."},
es:{title:"Guía de Poesía",subtitle:"Una velada azul nocturna que cuenta las historias de los lugares poéticos y arma tu ruta: elige ciudad y tema, y el programa ordena las paradas como caminata, cada una con su historia y una lectura sugerida.",city:"Ciudad",city_lisbon:"Lisboa",city_recife:"Recife",city_ba:"Buenos Aires",theme:"Tema",theme_night:"Noche",theme_sea:"Mar",theme_love:"Amor",theme_city:"Ciudad",theme_memory:"Memoria",theme_freedom:"Libertad",stops:"Paradas",budget:"Tiempo disponible (min, 0 = sin límite)",build:"Levantar el telón",hint:"Los actos dorados coinciden con tu tema. Haz clic en un acto del programa para mover el foco de luz. Con límite de tiempo, las paradas menos relevantes salen hasta que la ruta quepa.",programme:"Programa de la noche",act:"Acto",read:"Lectura sugerida",totalkm:"Distancia km",walktime:"Caminata min",dwell:"En paradas min",totaltime:"Total min",ontheme:"En el tema",leg:"caminata",dwellmin:"min en la parada",ok:"Programa actualizado.",err:"No se pudo armar esa ruta.",fits:"Cabe en tu tiempo disponible.",over:"Hasta una parada supera ese tiempo; se muestra el programa más corto.",limits:"Límites honestos: ruta literaria ilustrativa sobre un catálogo local fijo de 18 paradas, con coordenadas relativas y tiempos de caminata estimados. No es una guía turística oficial: verifica horarios, acceso y seguridad reales antes de ir."}};
let lang=localStorage.getItem("ara1336-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, sel=0, city="lisbon", theme="night";
function story(s){return lang==="pt"?s.story_pt:lang==="es"?s.story_es:s.story_en;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.querySelectorAll("[data-city]").forEach(b=>b.classList.toggle("on",b.dataset.city===city));
 document.querySelectorAll("[data-theme]").forEach(b=>b.classList.toggle("on",b.dataset.theme===theme));
 if(data)render();}
function render(){const d=data,t=I18N[lang]; if(sel>=d.stops.length)sel=0;
 const s=d.stops[sel];
 document.getElementById("spot-order").textContent=s.order+" / "+d.stops.length;
 document.getElementById("spot-place").textContent=s.place;
 document.getElementById("spot-poet").textContent=s.poet;
 document.getElementById("spot-story").textContent=story(s);
 document.getElementById("spot-reading").textContent=s.reading;
 document.getElementById("cone").style.transform="translateX(calc(-50% + "+((sel-(d.stops.length-1)/2)*36)+"px))";
 document.getElementById("k-km").textContent=d.total_km.toFixed(2);
 document.getElementById("k-walk").textContent=d.walk_min;
 document.getElementById("k-dwell").textContent=d.dwell_min;
 document.getElementById("k-total").textContent=d.total_min;
 document.getElementById("k-rel").textContent=d.relevant_count+" / "+d.stops.length;
 document.getElementById("timeline").innerHTML=d.stops.map((x,i)=>
  '<button class="act'+(x.relevant?" relevant":"")+(i===sel?" sel":"")+'" data-act="'+i+'"><strong>'+x.order+". "+x.place+'</strong>'+
  '<span class="meta">'+x.poet+" · "+t.leg+" "+x.leg_km.toFixed(2)+" km · "+x.dwell_min+" "+t.dwellmin+'</span>'+
  '<span class="meta">'+t.read+": "+x.reading+'</span></button>').join("");
 document.querySelectorAll("[data-act]").forEach(b=>b.onclick=()=>{sel=+b.dataset.act;render();});}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1336-lang",lang);apply();});
document.querySelectorAll("[data-city]").forEach(b=>b.onclick=()=>{city=b.dataset.city;apply();});
document.querySelectorAll("[data-theme]").forEach(b=>b.onclick=()=>{theme=b.dataset.theme;apply();});
const stopsEl=document.getElementById("stops"),budgetEl=document.getElementById("budget");
stopsEl.oninput=()=>document.getElementById("stops-val").textContent=stopsEl.value;
budgetEl.oninput=()=>document.getElementById("budget-val").textContent=budgetEl.value;
document.getElementById("build").onclick=async()=>{try{
 const r=await fetch("/api/route",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify({city:city,theme:theme,stops:+stopsEl.value,minutes:+budgetEl.value})});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render();
 document.getElementById("msg").textContent=I18N[lang].ok+" "+(data.budget_min?(data.fits_budget?I18N[lang].fits:I18N[lang].over):"");}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>`
