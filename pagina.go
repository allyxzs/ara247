package main

// Página do ARA 247: grafite com lima neon — blogroll em nós ligados,
// calendário de posts em grade e cartões por blog.

const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 247 · Blogs em Rede</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#ecfccb;
background:radial-gradient(900px 480px at 12% -10%,#365314,transparent 60%),
radial-gradient(760px 440px at 100% 0,#1a2e05,transparent 55%),#171a12;
min-height:100vh;padding:28px}
.wrap{max-width:1180px;margin:auto}
header.top{display:flex;gap:16px;align-items:center;flex-wrap:wrap}
h1{margin:0;font-size:34px}h1 em{color:#a3e635;font-style:normal}
.sub{color:#bef264}.pill{border:1px solid #a3e63566;border-radius:999px;
padding:6px 14px;color:#d9f99d;background:#a3e63514;font-size:14px}
.grade{display:grid;grid-template-columns:1.35fr 1fr;gap:18px;margin-top:20px}
@media(max-width:880px){.grade{grid-template-columns:1fr}}
.cartao{background:rgba(217,249,157,.06);border:1px solid #a3e63533;
border-radius:24px;padding:22px;backdrop-filter:blur(8px)}
.grande{font-size:72px;font-weight:800;color:#a3e635;line-height:1}
svg.rede{width:100%;height:auto}
.no{cursor:pointer}.no circle{fill:#1a2e05;stroke:#a3e635;stroke-width:2.5}
.no.parado circle{stroke:#f87171;stroke-dasharray:5 4}
.no text{fill:#ecfccb;font-size:13px;font-weight:700;text-anchor:middle}
.linha{stroke:#a3e63588;stroke-width:2}.linha.solto{stroke:#fbbf2488;stroke-dasharray:6 5}
.legenda{color:#d9f99d;font-size:14px}
.cal{display:grid;grid-template-columns:repeat(12,1fr);gap:5px}
.cal i{aspect-ratio:1;border-radius:5px;background:#ffffff12;display:block}
.cal i.p1{background:#4d7c0f}.cal i.p2{background:#84cc16}.cal i.p3{background:#d9f99d}
.blog{padding:13px 0;border-bottom:1px solid #ffffff14}
.blog b{font-size:17px}.blog small{color:#bef264;display:block;margin-top:2px}
.tag{display:inline-block;padding:2px 10px;border-radius:999px;background:#a3e6351c;
border:1px solid #a3e63555;color:#d9f99d;font-size:12px;margin:4px 4px 0 0}
.parado-selo{color:#fca5a5;font-weight:700}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid #a3e63544;
background:#00000055;color:#ecfccb;padding:12px;font-family:monospace}
.acao{margin-top:10px;background:#a3e635;color:#1a2e05;border:0;border-radius:999px;
padding:10px 22px;font:inherit;font-weight:800;cursor:pointer}
li{margin:7px 0;color:#d9f99d}pre{white-space:pre-wrap;color:#bef264;font-size:13px}
</style></head><body><div class="wrap">
<header class="top"><div><h1>ARA 247 · Blogs <em>em Rede</em></h1>
<div class="sub">Publicação e descoberta entre blogs — quem linka quem, quem parou, quem falta convidar.</div></div>
<span class="pill">local · 127.0.0.1:2470</span><span class="pill" id="resumo">…</span></header>
<div class="grade"><main>
<section class="cartao"><h3>Blogroll em nós</h3>
<svg class="rede" id="rede" viewBox="0 0 640 430"></svg>
<p class="legenda">Linha cheia = link recíproco · tracejada âmbar = sem retorno ·
nó vermelho tracejado = blog parado há 30+ dias. Clique num nó para destacar.</p></section>
<section class="cartao" style="margin-top:18px"><h3>Calendário de posts — últimas 12 semanas</h3>
<div class="cal" id="cal"></div>
<p class="legenda" id="cal-legenda"></p></section>
<section class="cartao" style="margin-top:18px"><h3>Analisar sua rede</h3>
<p>Cole um JSON com <code>blogs</code> e seus <code>posts</code>. Nada sai desta máquina.</p>
<textarea id="entrada"></textarea>
<button class="acao" id="enviar">Analisar</button><pre id="saida"></pre></section>
</main><aside>
<section class="cartao"><div>SAÚDE DA REDE</div><div class="grande" id="saude">–</div>
<p id="reciprocidade"></p></section>
<section class="cartao" style="margin-top:18px"><h3>Blogs</h3><div id="blogs"></div></section>
<section class="cartao" style="margin-top:18px"><h3>Tags da rede</h3><div id="tags"></div>
<h3 style="margin-top:20px">Descobertos</h3><div id="descobertos"></div>
<h3 style="margin-top:20px">Próximos passos</h3><ul id="recs"></ul></section>
</aside></div></div>
<script>
const $=id=>document.getElementById(id);
async function carregar(){
 const r=await (await fetch('/api/demo')).json();
 $('resumo').textContent=r.total_blogs+' blogs · '+r.total_posts+' posts';
 $('saude').textContent=r.saude;
 $('reciprocidade').textContent='Reciprocidade do blogroll: '+r.reciprocidade_pct+'% das ligações têm retorno.';
 const cx=320,cy=215,raio=150,pos={};
 r.blogs.forEach((b,i)=>{const a=2*Math.PI*i/r.blogs.length-Math.PI/2;
  pos[b.nome]=[cx+raio*Math.cos(a),cy+raio*Math.sin(a)];});
 const linhas=r.arestas.map(a=>{const [x1,y1]=pos[a.de],[x2,y2]=pos[a.para];
  return '<line class="linha'+(a.reciproca?'':' solto')+'" data-de="'+a.de+'" data-para="'+a.para+
   '" x1="'+x1+'" y1="'+y1+'" x2="'+x2+'" y2="'+y2+'"/>';}).join('');
 const nos=r.blogs.map(b=>{const [x,y]=pos[b.nome];
  const palavras=b.nome.split(' ');
  const rotulo=palavras.length>2?palavras.slice(0,2).join(' '):b.nome;
  return '<g class="no'+(b.parado?' parado':'')+'" data-nome="'+b.nome+'"><circle cx="'+x+'" cy="'+y+
   '" r="'+(30+b.posts*5)+'"/><text x="'+x+'" y="'+(y-2)+'">'+rotulo+'</text>'+
   '<text x="'+x+'" y="'+(y+15)+'" style="font-size:11px;fill:#bef264">'+b.posts+' posts</text></g>';}).join('');
 $('rede').innerHTML=linhas+nos;
 document.querySelectorAll('.no').forEach(no=>no.onclick=()=>{
  const nome=no.dataset.nome;
  document.querySelectorAll('.linha').forEach(l=>{
   l.style.opacity=(l.dataset.de===nome||l.dataset.para===nome)?'1':'0.15';});});
 $('cal').innerHTML=r.calendario.map(d=>'<i class="'+(d.posts?'p'+Math.min(3,d.posts):'')+
  '" title="'+d.data+': '+d.posts+' post(s)"></i>').join('');
 $('cal-legenda').textContent='Cada quadrado é um dia; verde vivo = dia com posts da rede. Meses: '+
  Object.entries(r.posts_por_mes).map(([m,n])=>m+' · '+n).join(' · ');
 $('blogs').innerHTML=r.blogs.map(b=>'<div class="blog"><b>'+b.nome+'</b>'+
  (b.parado?' <span class="parado-selo">parado há '+b.dias_parado+'d</span>':'')+
  '<small>'+b.descricao+' · último post '+b.ultimo_post+'</small>'+
  '<small>linka: '+(b.linka_para.join(', ')||'—')+' · recebe de: '+(b.recebe_de.join(', ')||'—')+'</small>'+
  b.tags.map(t=>'<span class="tag">'+t+'</span>').join('')+'</div>').join('');
 $('tags').innerHTML=r.tags.map(t=>'<span class="tag">'+t.nome+' · '+t.posts+'</span>').join('');
 $('descobertos').innerHTML=r.descobertos.length
  ?r.descobertos.map(n=>'<span class="tag">'+n+'</span>').join('')
  :'<p class="legenda">Nenhum blog citado fora da rede.</p>';
 $('recs').innerHTML=r.recomendacoes.map(x=>'<li>'+x+'</li>').join('')||'<li>Rede saudável.</li>';
}
carregar();
$('enviar').onclick=async()=>{
 const r=await fetch('/api/analisar',{method:'POST',
  headers:{'Content-Type':'application/json'},body:$('entrada').value});
 $('saida').textContent=JSON.stringify(await r.json(),null,1);};
</script></body></html>`
