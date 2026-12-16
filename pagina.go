package main

import (
	"fmt"
	"html"
	"strings"
)

// PaginaHTML: fábrica de manequins — placa de metal parafusada, esteira com
// roletes carregando bonecos de molde, moldes pendurados na parede, etiquetas
// de papel kraft amarradas com barbante e painel de controle com botoeiras.
// Cada manequim que sai da esteira é uma pessoa 100% fictícia.
func PaginaHTML() string {
	lote := LoteDemo()
	var bonecos, etiquetas strings.Builder
	cores := []string{"#c8b28a", "#a8bfb2", "#d9a05b", "#9db4c0", "#c99a9a"}
	for i, p := range lote.Pessoas {
		fmt.Fprintf(&bonecos, `<div class="boneco" style="--cor:%s;animation-delay:%ds">
<div class="cabeca"></div><div class="pescoco"></div><div class="tronco"></div>
<div class="haste"></div><div class="base"></div>
<span class="carimbo">FICTÍCIO</span></div>`, cores[i%len(cores)], i)
		fmt.Fprintf(&etiquetas, `<article class="etiqueta"><span class="furo"></span>
<h3>%s</h3><p>CPF fictício <b>%s</b></p><p>nasc. %s · %s/%s</p>
<p class="mono">%s</p><p class="mono">%s</p></article>`,
			html.EscapeString(p.Nome), html.EscapeString(p.CPF), html.EscapeString(p.Nascimento),
			html.EscapeString(p.Cidade), html.EscapeString(p.UF),
			html.EscapeString(p.Email), html.EscapeString(p.Telefone))
	}
	var pedidos strings.Builder
	for _, p := range lote.Pedidos {
		fmt.Fprintf(&pedidos, `<li><b>%s</b> %s — %dx %s = <b>%s</b> <span class="status">%s</span></li>`,
			html.EscapeString(p.Codigo), html.EscapeString(p.Cliente), p.Quantidade,
			html.EscapeString(p.Produto), html.EscapeString(p.Valor), html.EscapeString(p.Status))
	}
	roletes := strings.Repeat(`<span class="rolete"></span>`, 36)
	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 752 — Fábrica de Manequins (dados de teste)</title><style>
*{box-sizing:border-box}
body{margin:0;background:#8fa39b;background-image:repeating-linear-gradient(0deg,#00000010 0 2px,transparent 2px 46px),repeating-linear-gradient(90deg,#00000010 0 2px,transparent 2px 92px);font-family:'Trebuchet MS',Verdana,sans-serif;color:#263238}
.fabrica{max-width:1040px;margin:0 auto;padding:20px 16px 44px}
.placa{position:relative;background:#37474f;color:#ece5d3;border:4px solid #263238;border-radius:8px;padding:20px 28px;text-align:center;box-shadow:0 8px 22px #0007}
.placa:before,.placa:after{content:"";position:absolute;top:10px;width:14px;height:14px;border-radius:50%%;background:radial-gradient(circle at 35%% 35%%,#cfd8dc,#546e7a);box-shadow:inset 0 0 0 2px #263238}
.placa:before{left:12px}.placa:after{right:12px}
.placa h1{margin:0;font-size:36px;letter-spacing:3px;text-transform:uppercase}
.placa h1 span{color:#f2c230}
.placa p{margin:6px 0 0;color:#b0bec5}
.aviso{margin:14px auto 0;max-width:760px;background:#f2c230;color:#263238;border:3px dashed #263238;padding:9px 14px;font-weight:bold;text-align:center;transform:rotate(-.5deg)}
.estacoes{display:flex;gap:0;margin-top:22px;text-align:center;font-size:12px;letter-spacing:2px;text-transform:uppercase}
.estacoes span{flex:1;background:#546e7a;color:#ece5d3;padding:7px 2px;border:2px solid #263238;border-left:0}
.estacoes span:first-child{border-left:2px solid #263238}
.estacoes b{color:#f2c230}
.linha{background:#6d857c;border:3px solid #263238;border-top:0;padding:8px 10px 0;overflow:hidden}
.esteira-bonecos{display:flex;justify-content:space-around;align-items:flex-end;min-height:215px;padding-top:16px}
.boneco{position:relative;width:110px;text-align:center;animation:sobe 1.6s ease-in-out infinite alternate}
@keyframes sobe{from{transform:translateY(0)}to{transform:translateY(-5px)}}
.cabeca{width:44px;height:54px;margin:0 auto;background:var(--cor);border:3px solid #263238;border-radius:48%% 48%% 44%% 44%%}
.pescoco{width:16px;height:14px;margin:-2px auto 0;background:var(--cor);border:3px solid #263238;border-top:0}
.tronco{width:84px;height:78px;margin:0 auto;background:var(--cor);border:3px solid #263238;clip-path:polygon(18%% 0,82%% 0,100%% 100%%,0 100%%)}
.haste{width:8px;height:34px;margin:0 auto;background:#263238}
.base{width:78px;height:10px;margin:0 auto;background:#263238;border-radius:50%%}
.carimbo{position:absolute;right:-6px;top:74px;transform:rotate(-14deg);border:3px solid #b3261e;color:#b3261e;font-weight:bold;font-size:12px;padding:2px 7px;letter-spacing:1px;background:#ffffff55}
.esteira{margin-top:6px;background:#263238;border-top:6px solid #f2c230;padding:7px 8px;display:flex;justify-content:space-between}
.rolete{width:15px;height:15px;border-radius:50%%;background:radial-gradient(circle at 38%% 38%%,#ece5d3,#78909c 70%%)}
.moldes{display:flex;gap:14px;justify-content:center;margin:20px 0 4px}
.molde{width:74px;height:96px;border:3px dashed #37474f;border-radius:46%% 46%% 10px 10px;color:#37474f;display:flex;align-items:center;justify-content:center;font-size:11px;letter-spacing:1px;text-transform:uppercase;background:#ffffff33;transform:rotate(-2deg)}
.molde:nth-child(2){transform:rotate(1.5deg)}.molde:nth-child(3){transform:rotate(-1deg)}
h2{letter-spacing:2px;text-transform:uppercase;font-size:17px;border-bottom:3px solid #37474f;padding-bottom:5px}
.etiquetas{display:flex;flex-wrap:wrap;gap:16px}
.etiqueta{position:relative;flex:1 1 250px;background:#e6d3a7;background-image:repeating-linear-gradient(0deg,transparent 0 23px,#d8c08c 24px);border:2px solid #a98f57;padding:26px 16px 14px;box-shadow:3px 5px 0 #0004;transform:rotate(-.7deg)}
.etiqueta:nth-child(even){transform:rotate(.8deg)}
.etiqueta:before{content:"";position:absolute;left:50%%;top:-16px;width:2px;height:22px;background:#6d4c2f;transform:rotate(9deg)}
.furo{position:absolute;left:calc(50%% - 7px);top:7px;width:14px;height:14px;border-radius:50%%;background:#8fa39b;border:3px solid #a98f57}
.etiqueta h3{margin:0 0 6px;font-size:18px}.etiqueta p{margin:3px 0;font-size:14px}
.mono{font-family:monospace;font-size:13px}
.prancheta{background:#ece5d3;border:3px solid #6d4c2f;border-top:16px solid #6d4c2f;padding:14px 20px;margin-top:22px;box-shadow:0 8px 18px #0005}
.prancheta ul{margin:6px 0;padding-left:20px}.prancheta li{margin:5px 0}
.status{background:#37474f;color:#f2c230;padding:1px 8px;border-radius:9px;font-size:12px}
.painel{margin-top:24px;background:#455a64;border:4px solid #263238;border-radius:10px;padding:18px 22px;color:#ece5d3;box-shadow:inset 0 0 0 3px #607d8b}
.painel h2{border-color:#f2c230;color:#f2c230;margin-top:0}
.controles{display:flex;flex-wrap:wrap;gap:16px;align-items:end}
.controles label{font-size:12px;letter-spacing:1px;text-transform:uppercase;display:block}
.controles input[type=number]{width:92px;margin-top:5px;padding:9px;font-size:17px;font-family:monospace;background:#263238;color:#f2c230;border:2px inset #78909c;border-radius:4px}
.chave{display:flex;align-items:center;gap:8px;font-size:13px;padding-bottom:10px}
button{background:#b3261e;color:#fff;border:4px solid #7d1a14;border-radius:50%%;width:104px;height:104px;font-weight:bold;font-size:15px;cursor:pointer;box-shadow:0 6px 0 #7d1a14;text-transform:uppercase}
button:active{transform:translateY(4px);box-shadow:0 2px 0 #7d1a14}
#saida{white-space:pre-wrap;font-family:monospace;font-size:13px;background:#263238;color:#c8e6c9;padding:14px;border-radius:6px;max-height:340px;overflow:auto}
footer{text-align:center;margin-top:22px;color:#37474f;font-size:13px}
@media(max-width:640px){.placa h1{font-size:25px}.boneco{width:82px}.tronco{width:64px}}
</style></head><body><div class="fabrica">
<header class="placa"><h1>Fábrica de <span>Manequins</span></h1>
<p>ARA 752 · Gerador de Dados de Teste — pessoas, empresas e pedidos brasileiros para testar sem expor ninguém</p></header>
<p class="aviso">⚠ Dados 100%% fictícios. CPF/CNPJ têm dígito verificador válido para passar na validação do seu sistema, mas NÃO são documentos reais — não use como documento.</p>
<div class="estacoes"><span><b>1</b> Molde</span><span><b>2</b> Montagem</span><span><b>3</b> Etiqueta</span><span><b>4</b> Inspeção</span></div>
<section class="linha"><div class="esteira-bonecos" id="bonecos">%s</div>
<div class="esteira">%s</div></section>
<div class="moldes"><div class="molde">Molde P</div><div class="molde">Molde M</div><div class="molde">Molde G</div></div>
<h2>Etiquetas da demo (seed 752)</h2>
<section class="etiquetas" id="etiquetas">%s</section>
<section class="prancheta"><h2>Pedidos na prancheta</h2><ul id="pedidos">%s</ul></section>
<section class="painel"><h2>Painel de controle da linha</h2>
<div class="controles">
<div><label for="seed">Seed</label><input type="number" id="seed" value="752"></div>
<div><label for="pessoas">Manequins</label><input type="number" id="pessoas" value="3" min="0" max="500"></div>
<div><label for="empresas">Empresas</label><input type="number" id="empresas" value="2" min="0" max="500"></div>
<div><label for="pedidos-n">Pedidos</label><input type="number" id="pedidos-n" value="3" min="0" max="500"></div>
<label class="chave"><input type="checkbox" id="anon"> Anonimizar etiquetas</label>
<button id="ligar" type="button">Ligar a esteira</button>
</div>
<p>Mesma seed, mesmo lote — sempre. A produção roda aqui, em 127.0.0.1.</p>
<pre id="saida">Aperte o botão vermelho para produzir um lote…</pre></section>
<footer>ARA 752 · porta 7520 · nenhum manequim sai desta fábrica</footer></div>
<script>
const cores=['#c8b28a','#a8bfb2','#d9a05b','#9db4c0','#c99a9a'];
document.getElementById('ligar').onclick=async()=>{
 const cfg={seed:+document.getElementById('seed').value,
  pessoas:+document.getElementById('pessoas').value,
  empresas:+document.getElementById('empresas').value,
  pedidos:+document.getElementById('pedidos-n').value,
  anonimizar:document.getElementById('anon').checked};
 const r=await fetch('/api/gerar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(cfg)});
 const d=await r.json();
 document.getElementById('saida').textContent=JSON.stringify(d,null,2);
 const bon=document.getElementById('bonecos');bon.innerHTML='';
 d.pessoas.slice(0,6).forEach((p,i)=>{
  const div=document.createElement('div');div.className='boneco';
  div.style.setProperty('--cor',cores[i%%cores.length]);
  div.innerHTML='<div class="cabeca"></div><div class="pescoco"></div><div class="tronco"></div><div class="haste"></div><div class="base"></div><span class="carimbo">FICTÍCIO</span>';
  bon.appendChild(div);});
 const et=document.getElementById('etiquetas');et.innerHTML='';
 d.pessoas.forEach(p=>{
  const a=document.createElement('article');a.className='etiqueta';
  const f=document.createElement('span');f.className='furo';a.appendChild(f);
  const h=document.createElement('h3');h.textContent=p.nome;a.appendChild(h);
  [ 'CPF fictício '+p.cpf_ficticio, 'nasc. '+p.nascimento+' · '+p.cidade+'/'+p.uf, p.email, p.telefone
  ].forEach(t=>{const par=document.createElement('p');par.textContent=t;a.appendChild(par);});
  et.appendChild(a);});
};
</script></body></html>`, bonecos.String(), roletes, etiquetas.String(), pedidos.String())
}
