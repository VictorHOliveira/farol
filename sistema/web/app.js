import fazCasa from './casa.js?v=0.4.0';
import fazAgora from './socorro.js?v=0.4.0';
const $ = (s, r = document) => r.querySelector(s);
const tela = $('#tela');
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const gb = n => !n ? '' : n < 1e6 ? '< 1 MB' : n < 1e9 ? Math.round(n / 1e6) + ' MB' : (n / 1e9).toFixed(1).replace('.', ',') + ' GB';
const guarda = { ler(k) { try { return localStorage[k] } catch { return null } }, por(k, v) { try { localStorage[k] = v } catch {} } };

async function api(u, corpo) {
  let r;
  try {
    r = await fetch(u, corpo === undefined ? {} : { method: 'POST', headers: { 'X-Farol': '1', 'Content-Type': 'application/json' }, body: JSON.stringify(corpo) });
  } catch { throw Error('O Farol foi fechado. Abra o programa de novo no pendrive.') }
  const j = await r.json().catch(() => null);
  if (r.status == 401) throw Object.assign(Error(j?.erro || 'Senha'), { senha: true });
  if (!r.ok) throw Error(j?.erro || 'Erro ' + r.status);
  return j;
}

// Markdown: HTML cru vira texto e só passam endereços comuns.
marked.use({ gfm: true, renderer: {
  html(t) { return esc(t.raw ?? t.text) },
  link(t) { const m = this.parser.parseInline(t.tokens); return /^(https?:|#|\/arquivo\/)/.test(t.href) ? `<a href="${esc(t.href)}"${t.href[0] == '#' ? '' : ' target="_blank" rel="noopener"'}>${m}</a>` : m },
  image(t) { return /^\/arquivo\//.test(t.href) ? `<img src="${esc(t.href)}" alt="${esc(t.text)}">` : esc(t.text) },
}});
const md = s => marked.parse(s).replace(/<table>/g, '<div class="rol"><table>').replace(/<\/table>/g, '</table></div>');

// ---------- tema ----------
const temas = { claro: 'Claro', escuro: 'Escuro', noite: 'Noite' };
const pintarTema = () => $('#tema').textContent = temas[document.documentElement.dataset.tema] || 'Claro';
$('#tema').onclick = () => {
  const k = Object.keys(temas), n = k[(k.indexOf(document.documentElement.dataset.tema) + 1) % 3];
  document.documentElement.dataset.tema = n; guarda.por('tema', n); pintarTema();
  if (mapa) desenharMapa();
};
pintarTema();

// ---------- rotas ----------
let limpeza = [], vez = 0, mapa = null;
const ctx = { $, tela, esc, api, gb, ir, limpeza: { push: f => limpeza.push(f) } };
const mae = { guia: 'guias', familia: 'casa', kit: 'casa', mural: 'casa', ferramentas: 'mais', baixar: 'mais', pendrive: 'mais', senha: 'mais' };
const rotas = { ...fazCasa(ctx), agora: fazAgora(ctx), '': inicio, guias, guia, busca, biblioteca, mapas, ia, ferramentas, baixar };
async function ir() {
  const minha = ++vez;
  limpeza.forEach(f => f()); limpeza = []; mapa = null;
  const [cam, q] = location.hash.replace(/^#\/?/, '').split('?');
  const [rota, ...resto] = cam.split('/');
  document.querySelectorAll('nav a').forEach(a => {
    const alvo = a.hash.slice(2), aqui = alvo == (mae[rota] || rota);
    aqui ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current');
  });
  tela.className = rota == 'mapas' ? 'cheia' : '';
  tela.innerHTML = '';
  scrollTo(0, 0);
  try { await (rotas[rota] || inicio)(() => minha == vez, decodeURIComponent(resto.join('/')), new URLSearchParams(q)) }
  catch (e) { if (minha == vez && e.senha) return pedirSenha(); if (minha == vez) tela.innerHTML = `<div class="aviso erro">${esc(e.message)}</div>` }
}
function pedirSenha() {
  tela.innerHTML = `<h1>Este Farol tem senha</h1><form id="ent" class="recform"><input class="campo" name="s" type="password" autocomplete="current-password" required placeholder="Senha" aria-label="Senha"><button class="bt">Entrar</button><p id="enterro" role="alert"></p></form><div class="sos" style="margin-top:24px"><h2>Emergência? Não precisa de senha</h2><div class="agop" style="margin-top:14px"><a href="#/agora">Ajuda passo a passo</a><a href="#/guias">Guias</a></div></div>`;
  $('#ent').onsubmit = async x => { x.preventDefault(); try { await api('/api/entrar', { senha: x.target.s.value }); ir() } catch (e) { $('#enterro').textContent = e.message } };
}
addEventListener('hashchange', ir);
const repetir = (f, ms) => { const t = setInterval(f, ms); limpeza.push(() => clearInterval(t)) };
const formBusca = (v = '') => `<form class="busca" role="search"><input type="search" name="q" value="${esc(v)}" placeholder="Buscar nos guias e obras" aria-label="Buscar"><button class="bt">Buscar</button></form>`;
const ligarBusca = () => $('.busca').onsubmit = e => { e.preventDefault(); const q = e.target.q.value.trim(); if (q) location.hash = '#/busca?q=' + encodeURIComponent(q) };

// ---------- encerrar ----------
async function reiniciar() {
  try { await api('/api/encerrar', { reiniciar: true }) } catch (e) { return alert(e.message) }
  tela.innerHTML = '<h1>Reiniciando…</h1><p class="sub">Leva alguns segundos.</p>';
  for (let i = 0; i < 40; i++) { await new Promise(r => setTimeout(r, i ? 700 : 2500)); try { await api('/api/vivo'); return location.reload() } catch {} }
  tela.innerHTML = '<h1>O Farol não voltou</h1><p class="sub">Abra o programa de novo no pendrive.</p>';
}

// ---------- início ----------
async function inicio(viva) {
  const [e, gs] = await Promise.all([api('/api/estado'), api('/api/guias')]);
  if (!viva()) return;
  const sos = [['01-parada-cardiaca', 'Não respira'], ['02-engasgo', 'Engasgo'], ['03-sangramento', 'Sangramento'], ['06-infarto-avc-convulsao', 'Infarto ou AVC'], ['04-queimaduras', 'Queimadura'], ['05-fraturas-e-pancadas', 'Queda ou fratura'], ['08-picadas-e-venenos', 'Picada ou veneno'], ['07-frio-e-calor', 'Frio ou calor extremo']].filter(([i]) => gs.some(g => g.id == i));
  const sit = (ok, s, n) => `<span class="sit ${ok ? 'ok' : ''}">${ok ? s : n}</span>`;
  const temIA = e.modelos.length && e.motores['llama:' + e.plataforma];
  const outros = gs.filter(g => !sos.some(([i]) => i == g.id));
  const temas = [...new Set(outros.map(g => g.tema))];
  tela.innerHTML = `
  <section class="sos"><div class="topo"><h2>Emergência</h2></div><a class="ajuda" href="#/agora">Ajuda passo a passo<small>Responda perguntas curtas e siga as instruções</small></a><div class="tels"><a href="tel:112"><b>112</b><span>Emergência</span></a><a href="tel:808242424"><b>808 24 24 24</b><span>SNS 24, saúde</span></a><a href="tel:800250250"><b>800 250 250</b><span>Antivenenos</span></a></div>
  <ul>${sos.map(([i, n]) => `<li><a href="#/guia/${i}">${n}</a></li>`).join('')}</ul></section>
  ${formBusca()}
  <div class="partes">
    <a href="#/biblioteca"><b>Biblioteca</b>${sit(e.zims.length, `${e.zims.length} ${e.zims.length == 1 ? 'obra' : 'obras'}`, 'nada baixado')}</a>
    <a href="#/mapas"><b>Mapas</b>${sit(e.mapas.length, `${e.mapas.length} detalhado${e.mapas.length == 1 ? '' : 's'}`, 'só o mundo, sem ruas')}</a>
    <a href="#/ia"><b>IA local</b>${sit(temIA, 'pronta', 'nada baixado')}</a>
    <a href="#/mais"><b>Pendrive</b><span class="sit">${gb(e.disco.livre)} livres</span></a>
  </div>
  <div class="cols">${temas.map(t => `<section><h2>${esc(t)}</h2>${listaGuias(outros.filter(g => g.tema == t))}</section>`).join('')}</div>`;
  ligarBusca();
}
const listaGuias = gs => `<ul class="lista">${gs.map(g => `<li><a class="linha" href="#/guia/${encodeURIComponent(g.id)}"><b>${esc(g.titulo)}</b><small>${esc(g.resumo)}</small></a></li>`).join('')}</ul>`;

// ---------- guias ----------
async function guias(viva) {
  const gs = await api('/api/guias'); if (!viva()) return;
  tela.innerHTML = `<h1>Guias</h1><p class="sub">Já vêm no pendrive e abrem na hora. Para acrescentar os seus, ponha arquivos .md na pasta <code>guias</code>.</p>${formBusca()}` +
    [...new Set(gs.map(g => g.tema))].map(t => `<h2>${esc(t)}</h2>${listaGuias(gs.filter(g => g.tema == t))}`).join('');
  ligarBusca();
}
async function guia(viva, id, q) {
  const [g, todos] = await Promise.all([api('/api/guia?id=' + encodeURIComponent(id)), api('/api/guias')]); if (!viva()) return;
  tela.innerHTML = `<article class="guia"><p class="volta"><a href="#/guias">${esc(g.tema)}</a></p><h1>${esc(g.titulo)}</h1><p class="sub">${esc(g.resumo)}</p>
  <div class="acoes"><button class="bt leve" id="imp">Imprimir</button><a class="bt leve" href="#/ia?q=${encodeURIComponent('Sobre "' + g.titulo + '": ')}">Perguntar à IA</a></div><div id="txt">${md(g.texto)}</div></article>`;
  $('#imp').onclick = () => print();
  tela.querySelectorAll('#txt strong').forEach(s => { // nomes de outros guias viram atalhos
    const o = todos.find(x => x.id != g.id && x.titulo == s.textContent), p = s.textContent == 'Ferramentas' ? '#/ferramentas' : o && '#/guia/' + encodeURIComponent(o.id);
    if (p) s.innerHTML = `<a href="${p}">${s.innerHTML}</a>`;
  });
  const sec = q.get('s');
  if (sec) [...tela.querySelectorAll('h2')].find(h => h.textContent == limparMd(sec))?.scrollIntoView();
}
const limparMd = s => s.replace(/[*`]/g, '').trim();

// ---------- busca ----------
let kiwixPorta = 0;
const urlKiwix = c => `${location.protocol}//${location.hostname}:${kiwixPorta}${c}`;
async function busca(viva, _, p) {
  const q = p.get('q') || '';
  tela.innerHTML = `<h1>Busca</h1>${formBusca(q)}<p class="sub" role="status">Procurando…</p>`; ligarBusca();
  const [r, e] = await Promise.all([api('/api/busca?q=' + encodeURIComponent(q)), api('/api/estado')]); if (!viva()) return;
  kiwixPorta = e.kiwix.porta;
  $('[role=status]').remove();
  let h = '';
  if (r.guias.length) h += `<h2>Nos guias</h2><ul class="lista">${r.guias.map(t => `<li><a class="linha" href="#/guia/${encodeURIComponent(t.guia)}?s=${encodeURIComponent(t.secao)}"><b>${esc(t.titulo)}${t.secao ? ': ' + esc(limparMd(t.secao)) : ''}</b><small>${esc(t.texto)}</small></a></li>`).join('')}</ul>`;
  if (r.biblioteca.length) h += `<h2>Na biblioteca</h2><ul class="lista">${r.biblioteca.map(t => `<li><a class="linha" target="_blank" rel="noopener" href="${esc(urlKiwix(t.caminho))}"><b>${esc(t.titulo)}</b><small>${esc(t.livro)}. ${esc(t.trecho)}</small></a></li>`).join('')}</ul>`;
  else if (!e.zims.length) h += `<p class="sub" style="margin-top:28px">A busca só cobre os guias por enquanto. <a href="#/baixar">Baixe a Wikipédia e os manuais</a> para procurar neles também.</p>`;
  tela.insertAdjacentHTML('beforeend', h || `<p>Nada encontrado para “${esc(q)}”. Tente menos palavras.</p>`);
}

// ---------- biblioteca ----------
async function biblioteca(viva) {
  const [e, ls] = await Promise.all([api('/api/estado'), api('/api/livros')]); if (!viva()) return;
  kiwixPorta = e.kiwix.porta;
  const motor = e.motores['kiwix:' + e.plataforma];
  let h = `<h1>Biblioteca</h1>`;
  if (!e.zims.length) h += `<div class="vazio"><p>Aqui ficam a Wikipédia, manuais de medicina, consertos e outras obras para ler sem internet. Ainda não há nenhuma no pendrive.</p><a class="bt" href="#/baixar">Escolher obras</a></div>`;
  else {
    h += formBusca();
    if (!motor) h += `<div class="aviso">As obras estão aqui, mas falta o leitor para este sistema (${esc(e.plataforma)}). Com internet, abra <a href="#/baixar">Baixar</a> e prepare este sistema.</div>`;
    else if (e.kiwix.estado == 'ligando') { h += `<div class="aviso">Abrindo as obras…</div>`; setTimeout(() => viva() && ir(), 2000) }
    else if (e.kiwix.estado == 'erro') h += `<div class="aviso erro">O leitor não abriu: ${esc(e.kiwix.erro)}.<br><button class="bt" id="denovo" style="margin-top:10px">Tentar de novo</button></div>`;
    else if (!e.kiwix.estado) h += `<div class="aviso">As obras abrem quando os downloads terminarem.<br><button class="bt" id="denovo" style="margin-top:10px">Abrir agora</button></div>`;
    h += `<ul class="lista">${ls.map(l => `<li><a class="linha" target="_blank" rel="noopener" href="${esc(urlKiwix('/viewer#' + l.nome))}"><b>${esc(l.titulo)}</b><small>${esc(l.resumo)}</small></a></li>`).join('')}</ul>`;
  }
  h += `<h2>Seus documentos</h2>` + (e.documentos.length ? `<ul class="lista">${e.documentos.map(d => `<li><a class="linha" target="_blank" rel="noopener" href="${esc(d.url)}"><b>${esc(d.nome)}</b><small>${gb(d.tamanho)}</small></a></li>`).join('')}</ul>` : `<p class="sub">Ponha PDFs, manuais e fotos na pasta <code>documentos</code> do pendrive e eles aparecem aqui.</p>`);
  tela.innerHTML = h;
  if (e.zims.length) ligarBusca();
  if ($('#denovo')) $('#denovo').onclick = async x => { x.target.disabled = true; await api('/api/recarregar', {}); setTimeout(() => viva() && ir(), 1200) };
}

// ---------- mapas ----------
let ML;
async function mapas(viva) {
  const [e, pts] = await Promise.all([api('/api/estado'), api('/api/pontos')]);
  ML ??= await import('./lib/maplibre-gl.mjs');
  if (!viva()) return;
  ML.setWorkerUrl(new URL('lib/maplibre-gl-worker.mjs', location.href).href);
  if (!mapas.pronto) { const p = new pmtiles.Protocol(); ML.addProtocol('pmtiles', p.tile); mapas.pronto = true }
  const est = mapa = { e, pts, usar: e.mapas.find(m => m.nome == guarda.ler('mapa')) || e.mapas[0] || null };
  tela.innerHTML = `<div class="mapa"><aside><h1 style="font-size:26px">Mapas</h1>
    ${e.mapas.length ? `<select class="campo" id="qual" aria-label="Mapa detalhado">${e.mapas.map(m => `<option value="${esc(m.nome)}" ${m == est.usar ? 'selected' : ''}>${esc(m.nome.replace(/\.pmtiles$/, ''))}</option>`).join('')}</select>` : `<p class="sub">Este é o mapa-múndi básico. Para ter ruas e trilhas, aproxime da sua região e baixe a área.</p>`}
    <h2>Essenciais</h2><label class="ess"><input type="checkbox" id="ess"> Hospitais, farmácias, bombeiros, água</label><ul class="pts" id="esslista"></ul>
    <h2>Pontos salvos</h2><ul class="pts" id="pts"></ul><p class="meta">Clique no mapa para ver as coordenadas e salvar um ponto. Eles ficam no pendrive.</p>
    <h2>Ir para coordenadas</h2><form id="coord" style="display:flex;gap:6px"><input class="campo" name="c" placeholder="38.68, -9.16" aria-label="Latitude, longitude"><button class="bt leve">Ir</button></form>
    ${e.local ? `<h2>Baixar a área da tela</h2><form id="area"><input class="campo" name="n" placeholder="Nome, ex.: Sintra" aria-label="Nome do mapa" required maxlength="60">
    <select class="campo" name="z" aria-label="Detalhe" style="margin:6px 0"><option value="12">Estradas e cidades</option><option value="14" selected>Ruas e trilhas</option><option value="15">Tudo, com farmácias e bombeiros</option></select><button class="bt">Baixar esta área</button><p class="meta" id="msgarea" style="margin-top:8px"></p></form>` : ''}
  </aside><div id="mapa"></div></div>`;
  est.m = new ML.Map({ container: 'mapa', style: await estiloMapa(est.usar), center: [-8.2, 39.6], zoom: 5.4, attributionControl: { compact: true }, maxZoom: 19 });
  limpeza.push(() => est.m.remove());
  est.m.addControl(new ML.NavigationControl(), 'top-right');
  est.m.addControl(new ML.ScaleControl({ unit: 'metric' }));
  est.m.addControl(new ML.GeolocateControl({ trackUserLocation: true, positionOptions: { enableHighAccuracy: true } }), 'top-right');
  if (est.usar) enquadrar(est);
  const medir = () => { const c = est.m.getBounds(), o = $('#msgarea'), k = x => Math.round(x).toLocaleString('pt-BR'); if (o) o.textContent = `Na tela agora: ${k(Math.min(40000, (c.getEast() - c.getWest()) * 111.3 * Math.cos(est.m.getCenter().lat * Math.PI / 180)))} × ${k((c.getNorth() - c.getSouth()) * 110.6)} km. Precisa de internet só nesta hora.` };
  est.m.on('moveend', medir); medir();
  est.marc = []; pontosNoMapa();
  est.ess = guarda.ler('ess') == '1'; $('#ess').checked = est.ess;
  $('#ess').onchange = x => { est.ess = x.target.checked; guarda.por('ess', est.ess ? '1' : '0'); aplicarEss() };
  est.m.on('idle', listarEss); if (est.ess) aplicarEss();
  est.m.on('click', ev => {
    const { lat, lng } = ev.lngLat.wrap(), d = document.createElement('form');
    d.innerHTML = `<b>${lat.toFixed(5)}, ${lng.toFixed(5)}</b>${est.pts.length ? `<div>${esc(maisPerto(lat, lng))}</div>` : ''}<div style="display:flex;gap:6px;margin-top:8px"><input name="n" placeholder="Nome do ponto" required maxlength="60" style="width:130px;padding:6px"><button>Salvar</button></div>`;
    const pop = new ML.Popup().setLngLat(ev.lngLat).setDOMContent(d).addTo(est.m);
    d.onsubmit = async x => { x.preventDefault(); est.pts.push({ id: Date.now().toString(36), nome: d.n.value.trim(), lat, lon: lng }); pop.remove(); await gravarPontos() };
  });
  if ($('#qual')) $('#qual').onchange = async x => { est.usar = e.mapas.find(m => m.nome == x.target.value); guarda.por('mapa', est.usar.nome); est.m.setStyle(await estiloMapa(est.usar)); enquadrar(est); est.m.once('idle', aplicarEss) };
  $('#coord').onsubmit = x => { x.preventDefault(); const n = x.target.c.value.match(/-?\d+(?:\.\d+)?/g)?.map(Number); if (n?.length == 2 && Math.abs(n[0]) <= 90 && Math.abs(n[1]) <= 180) est.m.flyTo({ center: [n[1], n[0]], zoom: 13 }); else { x.target.c.value = ''; x.target.c.placeholder = 'Use: 38.72, -9.14' } };
  if ($('#area')) $('#area').onsubmit = async x => {
    x.preventDefault(); const b = est.m.getBounds(), msg = $('#msgarea'), z = +x.target.z.value;
    const area = (b.getEast() - b.getWest()) * (b.getNorth() - b.getSouth());
    if (area > (z > 12 ? 150 : 2500)) { msg.textContent = 'Área grande demais para esse detalhe. Aproxime mais o mapa ou escolha menos detalhe.'; return }
    try { await api('/api/baixar', { itens: [], mapas: [{ nome: x.target.n.value.trim(), zoom: z, bbox: [b.getWest(), b.getSouth(), b.getEast(), b.getNorth()] }] }); location.hash = '#/baixar' }
    catch (er) { msg.textContent = er.message }
  };
}
async function enquadrar(est) {
  try { const h = await new pmtiles.PMTiles(new URL(est.usar.url, location.href).href).getHeader(); est.m.fitBounds([[h.minLon, h.minLat], [h.maxLon, h.maxLat]], { animate: false, padding: 10 }) } catch {}
}
async function desenharMapa() { const est = mapa; if (est?.m) { est.m.setStyle(await estiloMapa(est.usar)); est.m.once('idle', aplicarEss) } }
async function estiloMapa(det) {
  const esc_ = document.documentElement.dataset.tema == 'escuro', raiz = new URL('mapa/', location.href).href;
  const c = esc_ ? { agua: '#0b2a3a', terra: '#1b2f33', borda: '#5b7a80', texto: '#cfe0e0', halo: '#0a1e24', rio: '#174459' } : { agua: '#b9d9e3', terra: '#f3f1e7', borda: '#8a9a94', texto: '#24383d', halo: '#ffffff', rio: '#9cc6d4' };
  const g = n => ({ type: 'geojson', data: `${raiz}${n}.geojson` }), F = ['Noto Sans Regular'];
  const s = { version: 8, glyphs: raiz + 'glifos/{fontstack}/{range}.pbf', sprite: raiz + 'icones/' + (esc_ ? 'dark' : 'light'),
    sources: { paises: { ...g('paises'), attribution: 'Natural Earth' }, estados: g('estados'), lagos: g('lagos'), rios: g('rios'), cidades: g('cidades'), nomes: g('nomes') },
    layers: [
      { id: 'f', type: 'background', paint: { 'background-color': c.agua } },
      { id: 'terra', type: 'fill', source: 'paises', paint: { 'fill-color': c.terra } },
      { id: 'rio', type: 'line', source: 'rios', minzoom: 3, paint: { 'line-color': c.rio } },
      { id: 'lago', type: 'fill', source: 'lagos', paint: { 'fill-color': c.agua } },
      { id: 'est', type: 'line', source: 'estados', minzoom: 3, paint: { 'line-color': c.borda, 'line-width': .5, 'line-dasharray': [3, 3] } },
      { id: 'bord', type: 'line', source: 'paises', paint: { 'line-color': c.borda, 'line-width': .8 } } ] };
  const rot = [
    { id: 'cidp', type: 'circle', source: 'cidades', minzoom: 3, filter: ['<=', ['get', 'r'], ['step', ['zoom'], 2, 4, 5, 5, 10]], paint: { 'circle-radius': 2.5, 'circle-color': c.texto } },
    { id: 'cid', type: 'symbol', source: 'cidades', minzoom: 3, filter: ['<=', ['get', 'r'], ['step', ['zoom'], 2, 4, 5, 5, 10]], layout: { 'text-field': ['get', 'n'], 'text-font': F, 'text-size': 13, 'text-anchor': 'left', 'text-offset': [.5, 0], 'symbol-sort-key': ['get', 'r'] }, paint: { 'text-color': c.texto, 'text-halo-color': c.halo, 'text-halo-width': 1.3 } },
    { id: 'pais', type: 'symbol', source: 'nomes', maxzoom: 6, layout: { 'text-field': ['get', 'n'], 'text-font': ['Noto Sans Medium'], 'text-size': 13, 'symbol-sort-key': ['get', 'r'] }, paint: { 'text-color': c.texto, 'text-halo-color': c.halo, 'text-halo-width': 1.5 } } ];
  if (!det) { s.layers.push(...rot); return s }
  const u = new URL(det.url, location.href).href, cab = await new pmtiles.PMTiles(u).getHeader().catch(() => null);
  if (!cab) { s.layers.push(...rot); return s }
  const mz = { maxzoom: Math.max(5, Math.min(cab.maxZoom, 7)) };
  s.layers.push(...rot.map(l => cab.maxZoom > 7 ? { ...l, maxzoom: Math.min(l.maxzoom || 24, mz.maxzoom) } : l));
  s.sources.det = cab.tileType == 1 ? { type: 'vector', url: 'pmtiles://' + u, attribution: '© OpenStreetMap' } : { type: 'raster', url: 'pmtiles://' + u, tileSize: 256, attribution: '© OpenStreetMap' };
  if (cab.tileType == 1) s.layers.push(...basemaps.layers('det', basemaps.namedFlavor(esc_ ? 'dark' : 'light'), { lang: 'pt' }).filter(l => l.type != 'background').map(l => ({ ...l, id: 'd_' + l.id, minzoom: Math.max(l.minzoom || 0, mz.maxzoom) })));
  else s.layers.push({ id: 'det', type: 'raster', source: 'det' });
  return s;
}
const essTipos = { hospital: 'Hospital', clinic: 'Clínica', doctors: 'Consultório', pharmacy: 'Farmácia', fire_station: 'Bombeiros', police: 'Polícia', drinking_water: 'Água potável', shelter: 'Abrigo', fuel: 'Combustível', supermarket: 'Supermercado', telephone: 'Telefone público' };
const essOrdem = { hospital: 1, fire_station: 1, police: 1, pharmacy: 1, drinking_water: 1, shelter: 1, clinic: 1, doctors: 1, supermarket: 1, fuel: 1, telephone: 1 };
const essCor = ['match', ['get', 'kind'], 'hospital', '#c62a1c', ['clinic', 'doctors'], '#8b9698', 'pharmacy', '#1f7a4d', 'fire_station', '#d9601a', 'police', '#2b4a9b', 'drinking_water', '#0f7fa8', '#6b5a2e'];
const essFiltro = ['in', ['get', 'kind'], ['literal', Object.keys(essTipos)]];
function aplicarEss() {
  const m = mapa?.m; if (!m) return;
  const f = () => {
    if (mapa?.m != m) return;
    for (const l of ['ess_t', 'ess_p']) if (m.getLayer(l)) m.removeLayer(l);
    if (mapa.ess && m.getSource('det')?.type == 'vector') {
      m.addLayer({ id: 'ess_p', type: 'circle', source: 'det', 'source-layer': 'pois', filter: essFiltro, layout: { 'circle-sort-key': ['match', ['get', 'kind'], ['clinic', 'doctors', 'supermarket', 'fuel', 'telephone'], 0, 1] }, paint: { 'circle-radius': ['match', ['get', 'kind'], 'hospital', 10, ['clinic', 'doctors'], 4, ['supermarket', 'fuel', 'telephone'], 6, 8], 'circle-color': essCor, 'circle-stroke-color': '#fff', 'circle-stroke-width': 2 } });
      m.addLayer({ id: 'ess_t', type: 'symbol', source: 'det', 'source-layer': 'pois', filter: essFiltro, layout: { 'text-field': ['coalesce', ['get', 'name'], ''], 'text-font': ['Noto Sans Medium'], 'text-size': 13, 'text-anchor': 'top', 'text-offset': [0, .8], 'text-optional': true, 'symbol-sort-key': ['match', ['get', 'kind'], 'hospital', 0, ['fire_station', 'police'], 1, 'pharmacy', 2, 'drinking_water', 3, ['clinic', 'doctors'], 9, 5] }, paint: { 'text-color': '#24383d', 'text-halo-color': '#fff', 'text-halo-width': 2 } });
    }
    listarEss();
  };
  m.isStyleLoaded() ? f() : m.once('idle', f);
}
async function listarEss() {
  const est = mapa, ul = $('#esslista'); if (!est?.m || !ul) return;
  if (!est.ess) { ul.innerHTML = ''; return }
  if (est.m.getSource('det')?.type != 'vector') { ul.innerHTML = '<li class="meta">Precisa de um mapa detalhado da região.</li>'; return }
  const cab = await new pmtiles.PMTiles(new URL(est.usar.url, location.href).href).getHeader().catch(() => null); if (est != mapa) return;
  const c = est.m.getCenter(), vistos = new Set(), itens = [];
  for (const f of est.m.querySourceFeatures('det', { sourceLayer: 'pois', filter: essFiltro })) {
    if (f.geometry.type != 'Point') continue;
    const [lon, lat] = f.geometry.coordinates, n = f.properties.name || '', k = f.properties.kind + n + lat.toFixed(3) + lon.toFixed(3);
    if (!vistos.has(k)) { vistos.add(k); itens.push({ n, k: f.properties.kind, lat, lon, d: dist(c.lat, c.lng, lat, lon) }) }
  }
  // os dois mais próximos de cada tipo, do mais ao menos urgente
  itens.sort((a, b) => a.d - b.d);
  const ordem = Object.keys(essOrdem), lista = ordem.flatMap(k => itens.filter(i => i.k == k).slice(0, 2));
  const nota = cab && cab.maxZoom < 15 ? 'Este mapa só traz hospitais grandes. Para farmácias, bombeiros e água, baixe a área com o detalhe “Tudo”.' : est.m.getZoom() < 14 ? 'Aproxime o mapa para ver todos.' : 'Os dois mais próximos de cada tipo, na área que está na tela.';
  const h = `<li class="meta">${nota}</li>` + lista.map(i => `<li><button data-e="${i.lat},${i.lon}"><b>${esc(i.n || essTipos[i.k])}</b><br><small>${i.n ? essTipos[i.k] + ', ' : ''}${i.d < 1 ? Math.round(i.d * 1000) + ' m' : i.d.toFixed(1).replace('.', ',') + ' km'}</small></button></li>`).join('');
  if (est.essH != h) { ul.innerHTML = est.essH = h }
  ul.onclick = e => { const b = e.target.closest('[data-e]'); if (b) { const [a, o] = b.dataset.e.split(',').map(Number); est.m.flyTo({ center: [o, a], zoom: 16 }) } };
}
const dist = (a, b, c, d) => { const r = Math.PI / 180, x = Math.sin((c - a) * r / 2) ** 2 + Math.cos(a * r) * Math.cos(c * r) * Math.sin((d - b) * r / 2) ** 2; return 12742 * Math.asin(Math.sqrt(x)) };
function maisPerto(lat, lon) {
  const p = mapa.pts.map(p => [dist(lat, lon, p.lat, p.lon), p]).sort((a, b) => a[0] - b[0])[0], r = Math.PI / 180;
  const y = Math.sin((lon - p[1].lon) * r) * Math.cos(lat * r), x = Math.cos(p[1].lat * r) * Math.sin(lat * r) - Math.sin(p[1].lat * r) * Math.cos(lat * r) * Math.cos((lon - p[1].lon) * r);
  const az = (Math.atan2(y, x) / r + 360) % 360, k = p[0];
  return `${k < 1 ? Math.round(k * 1000) + ' m' : k.toFixed(1).replace('.', ',') + ' km'} a ${['norte','nordeste','leste','sudeste','sul','sudoeste','oeste','noroeste'][Math.round(az / 45) % 8]} de ${p[1].nome}`;
}
async function gravarPontos() { try { await api('/api/pontos/salvar', mapa.pts) } catch (e) { alert('Não consegui salvar: ' + e.message) } pontosNoMapa() }
function pontosNoMapa() {
  const est = mapa, ul = $('#pts');
  est.marc.forEach(m => m.remove());
  est.marc = est.pts.map(p => new ML.Marker({ color: '#c62a1c' }).setLngLat([p.lon, p.lat]).setPopup(new ML.Popup().setText(`${p.nome}: ${p.lat.toFixed(5)}, ${p.lon.toFixed(5)}`)).addTo(est.m));
  ul.innerHTML = est.pts.map((p, i) => `<li><button data-ir="${i}">${esc(p.nome)}</button><button data-fora="${i}" aria-label="Apagar ${esc(p.nome)}">Apagar</button></li>`).join('');
  ul.onclick = async e => {
    const { ir, fora } = e.target.dataset;
    if (ir) est.m.flyTo({ center: [est.pts[ir].lon, est.pts[ir].lat], zoom: Math.max(est.m.getZoom(), 12) });
    if (fora && confirm(`Apagar o ponto “${est.pts[fora].nome}”?`)) { est.pts.splice(fora, 1); await gravarPontos() }
  };
}

// ---------- IA ----------
const conversa = [];
async function ia(viva, _, p) {
  const e = await api('/api/estado'); if (!viva()) return;
  kiwixPorta = e.kiwix.porta;
  const motor = e.motores['llama:' + e.plataforma];
  if (!e.modelos.length || !motor) {
    tela.innerHTML = `<h1>IA local</h1><div class="vazio"><p>${e.modelos.length ? `Há um modelo no pendrive, mas falta o motor para este sistema (${esc(e.plataforma)}).` : 'Um assistente que roda neste computador, sem internet, e consulta os guias e a biblioteca antes de responder. Ainda não há modelo no pendrive.'}</p><p class="meta">Este computador tem ${gb(e.ram)} de memória.</p><a class="bt" href="#/baixar">Escolher o que baixar</a></div>`;
    return;
  }
  tela.innerHTML = `<div class="chat"><h1>IA local</h1><p class="sub">Pode errar, inclusive com segurança na voz. Numa emergência, vá direto aos <a href="#/">guias</a>.</p>
   ${e.modelos.length > 1 && e.local ? `<p><select class="campo" id="mod" aria-label="Modelo"><option value="">Escolher o modelo pela memória deste computador</option>${e.modelos.map(m => `<option value="${esc(m.nome)}" ${m.nome == e.config.modelo ? 'selected' : ''}>${esc(m.nome)}, ${gb(m.tamanho)}</option>`).join('')}</select></p>` : ''}
   <div class="falas" aria-live="polite"></div>
   <div class="compor"><form><textarea class="campo" name="t" rows="1" placeholder="Pergunte algo" aria-label="Pergunta"></textarea><button class="bt">Enviar</button></form>
   <label><input type="checkbox" id="acervo" checked> Consultar os guias e a biblioteca antes de responder</label></div></div>`;
  const falas = $('.falas'), f = $('.compor form'), bt = $('button', f);
  if ($('#mod')) $('#mod').onchange = x => api('/api/config', { modelo: x.target.value }).catch(er => alert(er.message));
  const pintar = (m, el) => { el.innerHTML = m.role == 'user' ? esc(m.content) : md(m.content || '') + (m.aviso ? `<p class="meta">${esc(m.aviso)}</p>` : '') + (m.erro ? `<div class="aviso erro">${esc(m.erro)}</div>` : '') + (m.fontes?.length ? `<div class="fontes">Consultado:${m.fontes.map(x => `<a ${x.guia ? `href="#/guia/${encodeURIComponent(x.guia)}"` : `target="_blank" rel="noopener" href="${esc(urlKiwix(x.caminho))}"`}>[${x.n}] ${esc(x.titulo)}, ${esc(x.origem)}</a>`).join('')}</div>` : '') };
  const nova = m => { const d = document.createElement('div'); d.className = 'fala' + (m.role == 'user' ? ' eu' : ''); falas.append(d); pintar(m, d); return d };
  conversa.forEach(nova);
  if (p.get('q')) f.t.value = p.get('q');
  f.t.focus();
  f.t.oninput = () => { f.t.style.height = 'auto'; f.t.style.height = f.t.scrollHeight + 'px' };
  f.t.onkeydown = x => { if (x.key == 'Enter' && !x.shiftKey && !x.isComposing) { x.preventDefault(); f.requestSubmit() } };
  let corte = null;
  limpeza.push(() => corte?.abort());
  f.onsubmit = async x => {
    x.preventDefault();
    if (corte) { corte.abort(); return }
    const t = f.t.value.trim(); if (!t) return;
    f.t.value = ''; f.t.style.height = 'auto';
    const u = { role: 'user', content: t }, r = { role: 'assistant', content: '', aviso: 'Um momento…' };
    const env = [...conversa.filter(m => m.content), u].map(({ role, content }) => ({ role, content }));
    conversa.push(u, r); nova(u); const el = nova(r); el.scrollIntoView({ block: 'end' });
    corte = new AbortController(); bt.textContent = 'Parar';
    try {
      const res = await fetch('/api/chat', { method: 'POST', signal: corte.signal, headers: { 'X-Farol': '1', 'Content-Type': 'application/json' }, body: JSON.stringify({ mensagens: env, acervo: $('#acervo').checked }) });
      if (!res.ok) throw Error((await res.json()).erro);
      const l = res.body.pipeThrough(new TextDecoderStream()).getReader(); let b = '';
      for (;;) {
        const { value, done } = await l.read(); if (done) break;
        b += value; const ps = b.split('\n\n'); b = ps.pop();
        for (const s of ps) {
          const d = JSON.parse(s.slice(6));
          if (d.tipo == 'texto') { r.content += d.valor; r.aviso = '' }
          else if (d.tipo == 'fim') r.aviso = '';
          else r[d.tipo] = d.valor;
        }
        if (r.erro) r.aviso = '';
        const perto = innerHeight + scrollY > document.body.scrollHeight - 160;
        pintar(r, el); if (perto) scrollTo(0, document.body.scrollHeight);
      }
    } catch (er) { if (er.name != 'AbortError') r.erro = er.message; }
    r.aviso = ''; pintar(r, el); corte = null; if (viva()) bt.textContent = 'Enviar';
  };
}

// ---------- baixar ----------
const regioes = [
  ['Mundo, visão geral', 6, [-180, -85, 180, 85]],
  ['Lisboa e arredores', 15, [-9.55, 38.4, -8.75, 39.1]], ['Almada e Península de Setúbal', 15, [-9.3, 38.38, -8.7, 38.75]], ['Porto e arredores', 15, [-8.8, 40.95, -8.3, 41.4]],
  ['Norte', 14, [-8.95, 40.9, -6.15, 42.2]], ['Centro', 14, [-9.6, 39.2, -6.75, 41]], ['Alentejo', 14, [-8.95, 37.3, -6.9, 39.7]], ['Algarve', 15, [-9.05, 36.9, -7.35, 37.55]],
  ['Portugal continental', 14, [-9.6, 36.9, -6.1, 42.2]], ['Madeira', 15, [-17.35, 32.35, -16.25, 33.15]], ['Açores', 15, [-31.4, 36.85, -24.9, 39.8]],
  ['Península Ibérica, estradas', 10, [-9.7, 35.9, 3.4, 43.9]] ];
async function baixar(viva) {
  const e = await api('/api/estado'); if (!viva()) return;
  if (!e.local) { tela.innerHTML = '<h1>Baixar</h1><p>Abra esta página no computador onde o pendrive está.</p>'; return }
  const aqui = e.plataforma, nomeP = e.plataformas.find(p => p.id == aqui)?.nome || aqui;
  tela.innerHTML = `<p class="volta"><a href="#/mais">Mais</a></p><h1>Baixar para o pendrive</h1><p class="sub">Só esta página usa internet. Se cair a conexão ou você fechar o programa, peça o item de novo e ele continua de onde parou.</p>
   <div class="disco"><b>${gb(e.disco.livre)} livres</b> de ${gb(e.disco.total)}<div class="barra"><i style="width:${e.disco.total ? 100 - 100 * e.disco.livre / e.disco.total : 0}%"></i></div></div>
   ${e.disco.fat32 ? `<div class="aviso erro"><b>Este pendrive está em FAT32</b>, que não aceita arquivos acima de 4 GB. Copie a pasta para o computador, reformate em exFAT e copie de volta. Formatar apaga tudo.</div>` : ''}
   <div id="fila"></div><div id="cat"><p class="sub" role="status">Buscando o catálogo…</p></div>
   <h2>Mapas com ruas</h2><p class="sub">Outra região? Aproxime em <a href="#/mapas">Mapas</a> e baixe a área da tela. O tamanho é calculado antes de começar.</p>
   <ul class="lista">${regioes.map(([n, z], i) => linha('mapa:' + i, n, z <= 6 ? 'Países e cidades grandes' : z <= 10 ? 'Só estradas principais' : 'Ruas, trilhas e serviços', 0, e.mapas.some(m => m.nome == n + '.pmtiles'))).join('')}</ul>
   <h2>Funcionar em outros computadores</h2><p class="sub">Cada sistema precisa do próprio leitor e motor de IA. Os seus dados servem para todos. O deste computador (${esc(nomeP)}) vem junto com o que você escolher.</p>
   <ul class="lista">${e.plataformas.map(p => linha('sis:' + p.id, p.nome, 'Leitor da biblioteca e motor da IA', 0, e.motores['kiwix:' + p.id] && e.motores['llama:' + p.id])).join('')}</ul>
   <h2>Usar no celular</h2><p class="sub">Com isto ligado, celulares no mesmo Wi-Fi abrem o Farol que está rodando aqui. Ligue só em rede de confiança e crie uma <a href="#/senha">senha</a>.</p>
   <label class="item" style="display:flex;padding-left:0"><input type="checkbox" id="rede" ${e.config.rede ? 'checked' : ''}> Permitir acesso pelo Wi-Fi</label><p id="redemsg" class="meta">${e.enderecos.length ? 'No celular, abra ' + e.enderecos.map(x => `<b>${esc(x)}</b>`).join(' ou ') : ''}</p>
   <div class="rodape"><span id="soma">Nada selecionado</span><button class="bt" id="vai" disabled>Baixar</button></div>`;
  $('#rede').onchange = async x => { try { await api('/api/config', { rede: x.target.checked }); $('#redemsg').innerHTML = 'Salvo. Vale depois de reiniciar. <button class="tira" id="reinicia">Reiniciar agora</button>'; $('#reinicia').onclick = y => { y.target.disabled = true; reiniciar() } } catch (er) { $('#redemsg').textContent = er.message } };
  let itens = [];
  const marcados = () => [...tela.querySelectorAll('input[data-id]:checked')].map(i => i.dataset.id);
  const contar = () => {
    const m = marcados(), t = itens.filter(i => m.includes(i.id)).reduce((s, i) => s + i.tamanho, 0);
    const semTam = m.some(x => /^(mapa|sis):/.test(x)), falta = t > e.disco.livre;
    $('#soma').innerHTML = !m.length ? 'Nada selecionado' : `<b>${m.length} ${m.length == 1 ? 'item' : 'itens'}</b>${t ? ', ' + gb(t) : ''}${semTam && t ? ' mais mapas e motores' : ''}${falta ? '. <b>Não cabe no pendrive.</b>' : ''}`;
    $('#vai').disabled = !m.length || falta;
  };
  tela.onchange = contar; limpeza.push(() => tela.onchange = null);
  $('#vai').onclick = async () => {
    const m = marcados(), ids = m.filter(x => /^(zim|ia):/.test(x));
    m.filter(x => x.startsWith('sis:')).forEach(x => ids.unshift('motor:kiwix:' + x.slice(4), 'motor:llama:' + x.slice(4)));
    const ms = m.filter(x => x.startsWith('mapa:')).map(x => regioes[x.slice(5)]).map(([nome, zoom, bbox]) => ({ nome, zoom, bbox }));
    try { await api('/api/baixar', { itens: ids, mapas: ms }); tela.querySelectorAll('input[data-id]').forEach(i => i.checked = false); contar(); await fila(); scrollTo(0, 0) }
    catch (er) { $('#soma').textContent = er.message }
  };
  let antes = '';
  const fila = async () => {
    const ts = await api('/api/downloads').catch(() => null); if (!ts || !viva()) return;
    const nomes = { fila: 'na fila', baixando: 'baixando', conferindo: 'conferindo e instalando', pronto: 'pronto', erro: 'erro', cancelado: 'cancelado' };
    const h = ts.length ? `<ul class="lista" style="margin-bottom:28px">${[...ts].reverse().map(t => { const anda = ['fila', 'baixando', 'conferindo'].includes(t.estado), pc = t.total ? Math.min(100, 100 * t.baixado / t.total) : 0, rest = t.velocidade > 0 && t.total ? (t.total - t.baixado) / t.velocidade / 60 : 0;
      return `<li class="tarefa"><div><b>${esc(t.nome)}</b><small>${t.erro ? esc(t.erro) : t.nota || nomes[t.estado]}${t.estado == 'baixando' && t.baixado ? `, ${gb(t.baixado)}${t.total ? ' de ' + gb(t.total) : ''}${t.velocidade > 0 ? `, ${(t.velocidade / 1e6).toFixed(1).replace('.', ',')} MB/s` : ''}${rest ? `, faltam ${rest < 1 ? 'menos de 1 min' : rest < 90 ? Math.round(rest) + ' min' : Math.round(rest / 60) + ' h'}` : ''}` : ''}</small></div>${anda ? `<button data-c="${t.id}">Cancelar</button>` : '<span></span>'}${t.estado == 'baixando' ? `<div class="barra"><i style="width:${pc}%"></i></div>` : ''}</li>` }).join('')}</ul>` : '';
    if (h != antes) $('#fila').innerHTML = antes = h;
  };
  $('#fila').onclick = async x => { if (x.target.dataset.c) { await api('/api/cancelar', { ID: +x.target.dataset.c }); fila() } };
  await fila(); repetir(fila, 1500);
  const catalogo = async at => {
    const c = await api('/api/catalogo' + (at ? '?atualizar=1' : '')); if (!viva()) return;
    itens = c.itens;
    const tem = i => (i.tipo == 'ia' ? e.modelos : e.zims).some(z => z.nome == i.arquivo);
    const L = i => linha(i.id, i.nome, [i.descricao && !i.grupo ? i.descricao : '', i.nota].filter(Boolean).join(' · '), i.tamanho, tem(i));
    const grupos = [...new Set(itens.filter(i => i.grupo).map(i => i.grupo))], resto = itens.filter(i => i.tipo == 'zim' && !i.grupo);
    $('#cat').innerHTML = (c.erro ? `<div class="aviso erro">Não consegui buscar o catálogo: ${esc(c.erro)}</div>` : '') +
      grupos.map(g => `<h2>${esc(g)}</h2><ul class="lista">${itens.filter(i => i.grupo == g).map(L).join('')}</ul>`).join('') +
      (resto.length ? `<details style="margin-top:16px"><summary>Mais ${resto.length} obras em português</summary><ul class="lista">${resto.map(L).join('')}</ul></details>` : '') +
      `<h2>IA local</h2><p class="sub">Este computador tem ${gb(e.ram)} de memória. Um modelo basta.</p><ul class="lista">${itens.filter(i => i.tipo == 'ia').map(L).join('')}</ul>` +
      `<p style="margin-top:14px"><button class="bt leve" id="atu">Atualizar o catálogo</button></p>`;
    $('#atu').onclick = x => { x.target.disabled = true; x.target.textContent = 'Atualizando…'; catalogo(true) };
    contar();
  };
  await catalogo();
}
const linha = (id, nome, desc, tam, tem) => `<li><label class="item">${tem ? '<span class="tenho" aria-hidden="true">✓</span>' : `<input type="checkbox" data-id="${esc(id)}">`}<span><b>${esc(nome)}</b><small>${esc(desc)}</small></span><span class="tam">${tem ? '<span class="tenho">no pendrive</span>' : gb(tam)}</span></label></li>`;

// ---------- ferramentas ----------
async function ferramentas() {
  const n = (r, d = 1) => isFinite(r) ? r.toLocaleString('pt-BR', { maximumFractionDigits: d }) : '?';
  const cs = [
    ['Resistor para LED', [['Tensão da fonte (V)', 12], ['Tensão do LED (V)', 3], ['LEDs em série', 1], ['Corrente (mA)', 15]], ([v, l, q, i]) => {
      const r = (v - l * q) / (i / 1000); if (!(r > 0)) return 'A fonte não tem tensão para tantos LEDs.';
      const e12 = [10, 12, 15, 18, 22, 27, 33, 39, 47, 56, 68, 82]; let c = 0; for (let d = -1; d < 6 && !c; d++) c = e12.map(x => x * 10 ** d).find(x => x >= r * .999) || 0;
      return `Use ${n(c)} Ω (conta exata: ${n(r)} Ω)\nPotência no resistor: ${n(i / 1000 * i / 1000 * c * 1000, 0)} mW` }],
    ['Sistema solar de 12 V', [['Consumo por dia (Wh)', 100], ['Dias sem sol', 2], ['Horas de sol forte', 3], ['Uso da bateria (%): chumbo 50, LiFePO4 80', 50]], ([c, d, h, u]) => { const w = c / h / .7; return `Painel: ${n(Math.ceil(w), 0)} W ou mais\nBateria: ${n(Math.ceil(c * d / (u / 100) / 12), 0)} Ah\nControlador: ${n(Math.ceil(w / 12 * 1.25), 0)} A ou mais` }],
    ['Quanto dura a bateria', [['Tensão (V)', 12], ['Capacidade (Ah)', 40], ['Uso permitido (%)', 50], ['Aparelhos ligados (W)', 20]], ([v, a, u, w]) => `Cerca de ${n(v * a * u / 100 / w)} horas\nEnergia utilizável: ${n(v * a * u / 100, 0)} Wh`],
    ['Fio para 12 V', [['Potência (W)', 60], ['Distância, só ida (m)', 5], ['Seção do fio (mm²)', 2.5]], ([w, m, s]) => { const i = w / 12, q = .036 * m * i / s; return `Corrente: ${n(i)} A\nQueda: ${n(q, 2)} V (${n(q / 12 * 100)}%)\n${q > .4 ? `Muita perda. Use ${n([.75, 1.5, 2.5, 4, 6, 10, 16, 25, 35].find(x => .036 * m * i / x <= .4) || 50)} mm² ou mais.` : 'Bom.'}` }] ];
  const morse = { A: '.-', B: '-...', C: '-.-.', D: '-..', E: '.', F: '..-.', G: '--.', H: '....', I: '..', J: '.---', K: '-.-', L: '.-..', M: '--', N: '-.', O: '---', P: '.--.', Q: '--.-', R: '.-.', S: '...', T: '-', U: '..-', V: '...-', W: '.--', X: '-..-', Y: '-.--', Z: '--..', 1: '.----', 2: '..---', 3: '...--', 4: '....-', 5: '.....', 6: '-....', 7: '--...', 8: '---..', 9: '----.', 0: '-----' };
  const fon = 'Alfa Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliett Kilo Lima Mike November Oscar Papa Quebec Romeo Sierra Tango Uniform Victor Whiskey X-ray Yankee Zulu'.split(' ');
  const pt = s => s.replace(/\./g, '•').replace(/-/g, '–');
  tela.innerHTML = `<p class="volta"><a href="#/mais">Mais</a></p><h1>Ferramentas</h1><div class="calc" style="margin-top:20px">${cs.map(([t, cs], i) => `<section data-i="${i}"><h2>${t}</h2>${cs.map(([l, v]) => `<label>${l}<input type="number" step="any" min="0" value="${v}"></label>`).join('')}<output></output></section>`).join('')}
  <section><h2>Código Morse</h2><input id="mor" value="SOS" aria-label="Texto para Morse" maxlength="80"><output id="mors" style="font-size:24px;letter-spacing:2px;overflow-wrap:anywhere"></output><div class="acoes"><button class="bt leve" id="som">Tocar</button><button class="bt leve" id="luz">Piscar a tela</button></div></section>
  <section><h2>Alfabeto fonético e Morse</h2><div class="letras">${fon.map((f, i) => { const l = String.fromCharCode(65 + i); return `<div><b>${l}</b>${f}<code>${pt(morse[l])}</code></div>` }).join('')}</div></section></div>`;
  tela.querySelectorAll('section[data-i]').forEach(s => { const f = () => $('output', s).textContent = cs[s.dataset.i][2]([...s.querySelectorAll('input')].map(i => i.valueAsNumber)); s.oninput = f; f() });
  const cod = () => $('#mor').value.normalize('NFD').toUpperCase().replace(/[^A-Z0-9 ]/g, '');
  const ver = () => $('#mors').textContent = pt([...cod()].map(c => morse[c] || '/').join(' ')); $('#mor').oninput = ver; ver();
  const passos = () => { const o = []; let t = 0; for (const c of cod()) { if (c == ' ') { t += 4; continue } for (const s of morse[c]) { const d = s == '.' ? 1 : 3; o.push([t, d]); t += d + 1 } t += 2 } return [o, t] };
  $('#som').onclick = () => { const a = new AudioContext(), g = a.createGain(), o = a.createOscillator(), [p, fim] = passos(), u = .1; o.frequency.value = 650; g.gain.value = 0; o.connect(g).connect(a.destination); o.start(); p.forEach(([t, d]) => { g.gain.setValueAtTime(.4, a.currentTime + .05 + t * u); g.gain.setValueAtTime(0, a.currentTime + .05 + (t + d) * u) }); setTimeout(() => a.close(), fim * u * 1000 + 300) };
  $('#luz').onclick = () => { const d = document.createElement('div'), [p, fim] = passos(), u = 250, ts = []; d.style.cssText = 'position:fixed;inset:0;background:#000;z-index:99;cursor:pointer'; document.body.append(d); const sair = () => { ts.forEach(clearTimeout); d.remove() }; d.onclick = sair; limpeza.push(sair); p.forEach(([t, n]) => { ts.push(setTimeout(() => d.style.background = '#fff', 300 + t * u), setTimeout(() => d.style.background = '#000', 300 + (t + n) * u)) }); ts.push(setTimeout(sair, fim * u + 600)) };
}
ir();
