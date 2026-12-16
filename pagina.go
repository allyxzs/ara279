package main

const pagina = `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>ARA 279 · Pesquisadores Conectados</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% 0,#0369a155,transparent),radial-gradient(800px 500px at 95% 100%,#155e7544,transparent),#051026;color:#f0f9ff}
main{max-width:1180px;margin:auto;padding:28px 20px 48px}header{display:flex;gap:18px;align-items:center;flex-wrap:wrap}
.logo{width:76px;height:76px;border-radius:22px;background:linear-gradient(135deg,#38bdf8,#e0f2fe);display:grid;place-items:center;font-size:30px;font-weight:800;color:#082f49}
h1{margin:0;font-size:clamp(28px,4vw,44px)}.sub{color:#7dd3fc;margin:6px 0 0}
nav{display:flex;gap:10px;flex-wrap:wrap;margin:24px 0}nav button{border:1px solid #38bdf866;background:#ffffff12;color:#f0f9ff;padding:10px 18px;border-radius:999px;cursor:pointer;font-weight:700}
nav button.ativo{background:#38bdf8;color:#082f49}
.grade{display:grid;grid-template-columns:1.6fr 1fr;gap:18px}@media(max-width:860px){.grade{grid-template-columns:1fr}}
.folha{background:#f8fafc;color:#0f2a44;border-radius:18px;padding:28px;min-height:420px}
.folha .linha{height:13px;border-radius:7px;background:#c3d5e8;margin:16px 0}
.card{background:#ffffff10;border:1px solid #38bdf844;border-radius:22px;padding:20px;margin-bottom:14px;backdrop-filter:blur(10px)}
.grande{font-size:46px;font-weight:800;color:#38bdf8}.mut{color:#bae6fd}
.barra{height:12px;border-radius:8px;background:#0c2a4d;overflow:hidden}.barra i{display:block;height:100%;background:linear-gradient(90deg,#38bdf8,#a5f3fc)}
textarea{width:100%;min-height:150px;border-radius:18px;border:1px solid #38bdf866;background:#081a36;color:#f0f9ff;padding:16px}
.acao{background:#38bdf8;border:0;border-radius:999px;padding:12px 22px;font-weight:800;cursor:pointer;margin-top:12px;color:#082f49}
pre{white-space:pre-wrap;background:#081a36;border-radius:18px;padding:18px;overflow:auto}
</style></head><body><main>
<header><div class="logo">279</div><div><h1>Pesquisadores Conectados</h1>
<p class="sub">Colaboração científica e revisão aberta, organizada no seu computador.</p></div></header>
<nav><button class="ativo">Manuscritos</button><button>Revisão aberta</button><button>Revisores</button><button>Dados</button></nav>
<p class="mut" id="aviso"></p>
<section class="grade"><div class="folha"><b>MANUSCRITO EM REVISÃO ABERTA</b>
<div class="linha" style="width:88%"></div><div class="linha" style="width:72%"></div><div class="linha" style="width:94%"></div>
<div class="linha" style="width:64%"></div><div class="linha" style="width:82%"></div><div class="linha" style="width:76%"></div>
<p><b>dados · método · ética · conflitos</b></p><div id="destaque"></div></div>
<div id="stats"></div></section>
<h2>Manuscritos e revisores sugeridos</h2><section id="lista"></section>
<h2>Analisar a sua rede</h2><p class="mut">JSON com <code>manuscritos</code> e <code>revisores</code>. Segredos são mascarados; revisor da mesma instituição do manuscrito é excluído.</p>
<textarea id="entrada" aria-label="JSON dos manuscritos"></textarea>
<button class="acao" id="analisar">Analisar revisão</button><pre id="saida"></pre></main><script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function render(r){
 document.getElementById('aviso').textContent=r.aviso;
 document.getElementById('stats').innerHTML=[[r.resumo.manuscritos,'manuscritos na mesa'],[r.resumo.maior_prontidao,'maior prontidão'],[r.resumo.revisores,'revisores na rede'],[r.resumo.comentarios_abertos,'comentários abertos']].map(x=>'<div class="card"><div class="grande">'+x[0]+'</div>'+x[1]+'</div>').join('');
 const top=r.manuscritos[0];
 document.getElementById('destaque').innerHTML=top?'<p><b>'+esc(top.titulo)+'</b><br>prontidão '+top.prontidao+'/100 · '+esc(top.status)+'</p>':'';
 document.getElementById('lista').innerHTML=r.manuscritos.map(m=>'<article class="card"><b>'+esc(m.titulo)+'</b> <span class="mut">'+esc(m.area)+' · '+esc(m.status)+'</span>'
 +'<div class="barra" style="margin:12px 0"><i style="width:'+m.prontidao+'%"></i></div>'
 +'<span class="mut">Prontidão '+m.prontidao+'/100'+(m.pendencias.length?' · pendências: '+m.pendencias.map(esc).join('; '):' · sem pendências')+'</span><br>'
 +m.revisores_sugeridos.map(s=>'Revisor: <b>'+esc(s.revisor)+'</b> ('+s.nota+'/100)').join(' · ')+'<br>'
 +'<span class="mut">'+m.comentarios.map(c=>'['+esc(c.tipo)+(c.resolvido?'/resolvido':'/aberto')+'] '+esc(c.autor)+': '+esc(c.texto)).join('<br>')+'</span></article>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(render);
document.querySelectorAll('nav button').forEach(b=>b.onclick=()=>{document.querySelectorAll('nav button').forEach(x=>x.classList.remove('ativo'));b.classList.add('ativo');});
document.getElementById('analisar').onclick=async()=>{
 const resp=await fetch('/api/revisao',{method:'POST',headers:{'Content-Type':'application/json'},body:document.getElementById('entrada').value});
 const r=await resp.json();document.getElementById('saida').textContent=JSON.stringify(r,null,2);if(resp.ok)render(r);};
</script></body></html>`
