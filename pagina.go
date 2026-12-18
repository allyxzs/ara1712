package main

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1712 — Strength Training Log</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 500px at 80% -10%,#4a3203,transparent),#100b02;color:#fff7e0}
.wrap{max-width:1080px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:clamp(26px,4vw,42px)}h1 b{color:#fbbf24}
.sub{color:#d6c9a8;margin-top:4px}
.lang{display:flex;gap:6px}.lang button{background:#241a05;color:#ffe9b0;border:1px solid #6b5518;border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.lang button.on{background:#fbbf24;color:#241a05}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px;margin-top:18px}
.card{background:rgba(255,214,110,.06);border:1px solid rgba(251,191,36,.25);border-radius:20px;padding:18px;backdrop-filter:blur(8px)}
.big{font-size:40px;font-weight:800;color:#fbbf24}
label{display:block;font-size:13px;color:#d6c9a8;margin:10px 0 4px}
input,select{width:100%;background:#1c1404;color:#fff7e0;border:1px solid #6b5518;border-radius:10px;padding:9px}
button.act{background:#fbbf24;color:#241a05;border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;margin-top:14px}
button.ghost{background:transparent;color:#fbbf24;border:1px solid #fbbf24;border-radius:999px;padding:10px 18px;font-weight:700;cursor:pointer;margin-top:14px}
.barbell{display:flex;align-items:center;justify-content:center;gap:3px;min-height:190px;padding:10px 4px;overflow-x:auto}
.bar{height:12px;flex:1;min-width:26px;background:linear-gradient(#e7e7e7,#8a8a8a);border-radius:6px}
.plate{border-radius:8px;display:flex;align-items:center;justify-content:center;writing-mode:vertical-rl;font-weight:800;color:#241a05;background:linear-gradient(90deg,#f59e0b,#fbbf24,#fde68a);border:2px solid #92400e;flex:none}
.collar{width:14px;height:52px;background:#d4d4d4;border-radius:4px;flex:none}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{padding:8px 6px;text-align:left;border-bottom:1px solid rgba(251,191,36,.18)}
.pill{display:inline-block;background:rgba(251,191,36,.16);color:#fde68a;border-radius:999px;padding:2px 10px;font-size:12px;font-weight:700}
.note{color:#b8a97f;font-size:13px;margin-top:16px}
.row{display:flex;flex-wrap:wrap;gap:10px}.row>*{flex:1 1 120px}
</style></head><body><div class="wrap">
<header><div><h1>ARA 1712 · <b data-i="title"></b></h1><div class="sub" data-i="subtitle"></div></div>
<div class="lang"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></header>

<div class="card" style="margin-top:18px">
<div class="row"><div><label data-i="target"></label><input id="target" type="number" step="2.5" min="20" max="400" value="112.5"></div>
<div><label data-i="bar"></label><select id="bar"><option value="20">20 kg</option><option value="15">15 kg</option><option value="10">10 kg</option></select></div></div>
<div class="barbell" id="barbell" aria-label="barbell plate stack"></div>
<div id="plateText" style="text-align:center;font-weight:700"></div>
</div>

<div class="grid">
<div class="card"><div data-i="volume"></div><div class="big" id="kVolume">–</div><div class="sub" id="kSets"></div></div>
<div class="card"><div data-i="heaviest"></div><div class="big" id="kHeavy">–</div><div class="sub" id="kHeavyName"></div></div>
<div class="card"><h3 style="margin-top:0" data-i="addTitle"></h3>
<label data-i="exercise"></label><input id="ex" value="Squat">
<div class="row"><div><label data-i="weight"></label><input id="w" type="number" step="2.5" value="112.5"></div>
<div><label data-i="reps"></label><input id="reps" type="number" value="5"></div>
<div><label data-i="sets"></label><input id="sets" type="number" value="3"></div>
<div><label>RPE</label><input id="rpe" type="number" step="0.5" min="1" max="10" value="8"></div></div>
<button class="act" id="add" data-i="addBtn"></button> <button class="ghost" id="reset" data-i="resetBtn"></button>
<div class="sub" id="msg"></div></div>
</div>

<div class="card" style="margin-top:16px;overflow-x:auto"><h3 style="margin-top:0" data-i="report"></h3>
<table><thead><tr><th data-i="exercise"></th><th>e1RM</th><th data-i="progress"></th><th data-i="volume"></th><th data-i="next"></th><th data-i="advice"></th><th data-i="plates"></th></tr></thead>
<tbody id="rows"></tbody></table></div>
<p class="note" data-i="disclaimer"></p>
</div>
<script>
const I18N={
en:{title:"Strength Training Log",subtitle:"Sets, reps and progressive overload — plate by plate, locally.",target:"Target weight (kg)",bar:"Bar weight",volume:"Total volume",heaviest:"Heaviest lift",addTitle:"Log a session",exercise:"Exercise",weight:"Weight (kg)",reps:"Reps per set",sets:"Sets",addBtn:"Add & analyze",resetBtn:"Reset demo",report:"Exercise report",progress:"Progress",next:"Next session",advice:"Advice",plates:"Plates / side",perSide:"per side",barOnly:"Just the bar — no plates.",cannot:"Cannot load that weight exactly with standard plates.",setsReps:"sets · reps",added:"Session added and analyzed.",disclaimer:"Local and private: everything runs on 127.0.0.1. Estimates (Epley e1RM, next-load advice) are training aids, not medical or coaching advice — listen to your body and consult a qualified professional for pain or programming.",addLoad:"Add load",repeat:"Repeat",deload:"Deload"},
pt:{title:"Registro de Treino de Força",subtitle:"Séries, repetições e sobrecarga progressiva — anilha por anilha, localmente.",target:"Peso alvo (kg)",bar:"Peso da barra",volume:"Volume total",heaviest:"Levantamento mais pesado",addTitle:"Registrar uma sessão",exercise:"Exercício",weight:"Peso (kg)",reps:"Repetições por série",sets:"Séries",addBtn:"Adicionar e analisar",resetBtn:"Restaurar demo",report:"Relatório por exercício",progress:"Progresso",next:"Próxima sessão",advice:"Recomendação",plates:"Anilhas / lado",perSide:"por lado",barOnly:"Só a barra — sem anilhas.",cannot:"Não dá para montar esse peso exatamente com anilhas padrão.",setsReps:"séries · repetições",added:"Sessão adicionada e analisada.",disclaimer:"Local e privado: tudo roda em 127.0.0.1. Estimativas (e1RM de Epley, próxima carga) são ajuda de treino, não orientação médica ou de treinador — ouça seu corpo e consulte um profissional qualificado em caso de dor ou para programar o treino.",addLoad:"Aumentar carga",repeat:"Repetir",deload:"Reduzir"},
es:{title:"Registro de Entrenamiento de Fuerza",subtitle:"Series, repeticiones y sobrecarga progresiva — disco a disco, localmente.",target:"Peso objetivo (kg)",bar:"Peso de la barra",volume:"Volumen total",heaviest:"Levantamiento más pesado",addTitle:"Registrar una sesión",exercise:"Ejercicio",weight:"Peso (kg)",reps:"Repeticiones por serie",sets:"Series",addBtn:"Añadir y analizar",resetBtn:"Restablecer demo",report:"Informe por ejercicio",progress:"Progreso",next:"Próxima sesión",advice:"Recomendación",plates:"Discos / lado",perSide:"por lado",barOnly:"Solo la barra — sin discos.",cannot:"No se puede cargar ese peso exactamente con discos estándar.",setsReps:"series · repeticiones",added:"Sesión añadida y analizada.",disclaimer:"Local y privado: todo funciona en 127.0.0.1. Las estimaciones (e1RM de Epley, próxima carga) son ayuda de entrenamiento, no consejo médico ni de entrenador — escucha tu cuerpo y consulta a un profesional cualificado ante dolor o para programar el entrenamiento.",addLoad:"Subir carga",repeat:"Repetir",deload:"Descargar"}
};
let lang=localStorage.getItem("ara1712-lang")||"en"; if(!I18N[lang])lang="en";
let sessions=null,lastSummary=null;
const $=id=>document.getElementById(id);
function t(k){return I18N[lang][k]||k}
function applyLang(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
document.querySelectorAll("[data-i]").forEach(e=>e.textContent=t(e.dataset.i));
document.querySelectorAll(".lang button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
if(lastSummary)render(lastSummary); drawPlates();}
document.querySelectorAll(".lang button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1712-lang",lang);applyLang()});
const sizes={25:170,20:158,15:144,10:126,5:104,"2.5":84,"1.25":64};
async function drawPlates(){
 const target=parseFloat($("target").value),bar=parseFloat($("bar").value);
 const r=await fetch("/api/plates",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({targetKg:target,barKg:bar})});
 const box=$("barbell");box.innerHTML="";
 if(!r.ok){$("plateText").textContent=t("cannot");return}
 const d=await r.json(),plates=d.platesPerSide;
 const mk=p=>{const el=document.createElement("div");el.className="plate";el.style.height=sizes[p]+"px";el.style.width=(p>=10?30:22)+"px";el.textContent=p;return el};
 const barEl=()=>{const e=document.createElement("div");e.className="bar";return e};
 const collar=()=>{const e=document.createElement("div");e.className="collar";return e};
 box.append(barEl());
 [...plates].reverse().forEach(p=>box.append(mk(p)));
 box.append(collar(),barEl(),collar());
 plates.forEach(p=>box.append(mk(p)));
 box.append(barEl());
 $("plateText").textContent=plates.length?plates.join(" + ")+" kg "+t("perSide"):t("barOnly");
}
$("target").oninput=drawPlates;$("bar").onchange=drawPlates;
function advice(a){return a==="add-load"?t("addLoad"):a==="deload"?t("deload"):t("repeat")}
function render(s){lastSummary=s;
 $("kVolume").textContent=Math.round(s.totalVolumeKg).toLocaleString()+" kg";
 $("kSets").textContent=s.totalSets+" "+t("setsReps").split("·")[0]+" · "+s.totalReps+" "+t("setsReps").split("·")[1];
 $("kHeavy").textContent=s.heaviestKg+" kg";$("kHeavyName").textContent=s.heaviestLift;
 $("rows").innerHTML=s.exercises.map(r=>"<tr><td><b>"+r.exercise+"</b></td><td>"+r.bestE1rmKg.toFixed(1)+" kg</td><td>"+(r.progressPct>=0?"+":"")+r.progressPct.toFixed(1)+"%</td><td>"+Math.round(r.volumeKg).toLocaleString()+" kg</td><td><b>"+r.nextWeightKg+" kg</b></td><td><span class='pill'>"+advice(r.advice)+"</span></td><td>"+(r.platesPerSide.join(" + ")||"—")+"</td></tr>").join("");
}
async function analyze(){const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({sessions})});if(r.ok)render(await r.json())}
async function loadDemo(){const r=await fetch("/api/demo");render(await r.json());
 sessions=[["2026-11-27","Squat",100,[5,5,5],8],["2026-12-04","Squat",105,[5,5,5],8.5],["2026-12-11","Squat",110,[5,5,4],9],["2026-11-28","Bench Press",70,[6,6,6],8],["2026-12-05","Bench Press",72.5,[6,6,5],8.5],["2026-12-12","Bench Press",75,[5,5,5],8],["2026-11-29","Deadlift",140,[4,4],8.5],["2026-12-06","Deadlift",150,[4,3],9],["2026-12-13","Deadlift",160,[3,2],9.5],["2026-12-02","Overhead Press",45,[6,6,6],8],["2026-12-09","Overhead Press",47.5,[6,6,6],8],["2026-12-16","Overhead Press",50,[5,5,5],8.5]].map(a=>({date:a[0],exercise:a[1],sets:a[3].map(reps=>({weightKg:a[2],reps,rpe:a[4]}))}));
}
$("add").onclick=async()=>{const n=parseInt($("sets").value)||1;
 sessions.push({date:"2026-12-18",exercise:$("ex").value,sets:Array.from({length:n},()=>({weightKg:parseFloat($("w").value),reps:parseInt($("reps").value),rpe:parseFloat($("rpe").value)}))});
 $("target").value=$("w").value;await analyze();drawPlates();$("msg").textContent=t("added")};
$("reset").onclick=()=>{loadDemo();$("msg").textContent=""};
applyLang();loadDemo();
</script></body></html>`
