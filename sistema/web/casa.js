// Casa: ficha da família, kit e mural. Mais: ferramentas, pendrive e senha.
export default ({ $, tela, esc, api, gb, limpeza, ir }) => {
  const hoje = () => new Date(new Date().toDateString());
  const dias = d => d ? Math.round((new Date(d + 'T00:00') - hoje()) / 864e5) : null;
  const dataPt = d => new Date(d).toLocaleString('pt-PT', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });
  const volta = (h, t) => `<p class="volta"><a href="${h}">${t}</a></p>`;
  const cartoes = l => `<ul class="lista">${l.map(([h, t, d]) => `<li><a class="linha" href="${h}"><b>${t}</b><small>${d}</small></a></li>`).join('')}</ul>`;

  // guarda uma ficha com aviso de estado e proteção contra edição em dois aparelhos
  const ficha = async nome => {
    const f = await api('/api/ficha?x=' + nome);
    return { dados: f.dados, async salvar(d) { f.rev = await api('/api/ficha/salvar?x=' + nome, { rev: f.rev, dados: d }) } };
  };
  const contaKit = k => {
    const n = Math.max(1, +k.pessoas || 1), soma = t => k.itens.filter(i => i.tipo == t && !(dias(i.validade) < 0)).reduce((s, i) => s + (+i.qtd || 0), 0);
    return { agua: soma('agua') / (n * 4), comida: soma('comida') / (n * 3), vencidos: k.itens.filter(i => dias(i.validade) < 0), breve: k.itens.filter(i => { const d = dias(i.validade); return d !== null && d >= 0 && d <= 60 }) };
  };

  async function casa(viva) {
    const [k, m, p] = await Promise.all([api('/api/ficha?x=kit').catch(() => null), api('/api/mural').catch(() => []), api('/api/pontos').catch(() => [])]); if (!viva()) return;
    const c = k?.dados && contaKit(k.dados), nd = x => (Math.floor(x * 10) / 10).toLocaleString('pt-PT');
    tela.innerHTML = `<h1>Casa</h1><p class="sub">O que é só seu: pessoas, mantimentos e recados. Fica gravado no pendrive.</p><div style="margin-top:20px">${cartoes([
      ['#/familia', 'Ficha da família', 'Remédios, alergias, contatos e pontos de encontro, para preencher e imprimir'],
      ['#/kit', 'Kit de emergência', c ? `Água para ${nd(c.agua)} dias, comida para ${nd(c.comida)}${c.vencidos.length ? `. <b class="ruim">${c.vencidos.length} vencido${c.vencidos.length > 1 ? 's' : ''}</b>` : c.breve.length ? `. ${c.breve.length} vence${c.breve.length > 1 ? 'm' : ''} em 60 dias` : ''}` : 'O que você tem, o que falta e quando vence'],
      ['#/mural', 'Mural', m.length ? `Último: ${esc(m.at(-1).nome)}, ${dataPt(m.at(-1).quando)}` : 'Recados entre os aparelhos da casa, sem internet'],
      ['#/mapas', 'Pontos no mapa', p.length ? `${p.length} salvo${p.length > 1 ? 's' : ''}` : 'Marque casa, ponto de encontro e hospital'] ])}</div>`;
  }

  // ---------- família ----------
  const campos = [['nome', 'Nome'], ['nasc', 'Nascimento', 'date'], ['sangue', 'Tipo de sangue'], ['utente', 'N.º de utente'], ['alergias', 'Alergias', 'area'], ['doencas', 'Doenças e cirurgias', 'area'], ['remedios', 'Remédios, dose e hora', 'area'], ['tel', 'Telefone']];
  const gerais = [['morada', 'Morada'], ['ponto1', 'Ponto de encontro perto de casa'], ['ponto2', 'Ponto de encontro fora do bairro'], ['fora', 'Contato em outra cidade, nome e telefone'], ['escola', 'Escola ou trabalho, telefone'], ['medico', 'Médico, centro de saúde'], ['protecao', 'Proteção Civil do município'], ['cortes', 'Onde fecham água, gás e luz'], ['animais', 'Animais, chip e veterinário'], ['notas', 'Outras notas', 'area']];
  async function familia(viva) {
    const f = await ficha('familia'); if (!viva()) return;
    const d = Object.assign({ pessoas: [{}] }, f.dados || {});
    const inp = ([k, r, t], v, a) => `<label class="cp ${t == 'area' ? 'larga' : ''}"><span>${r}</span>${t == 'area' ? `<textarea class="campo" rows="2" ${a}="${k}">${esc(v || '')}</textarea>` : `<input class="campo" type="${t || 'text'}" ${a}="${k}" value="${esc(v || '')}">`}</label>`;
    const pintar = () => {
      tela.innerHTML = `<div class="nimp">${volta('#/casa', 'Casa')}<h1>Ficha da família</h1><p class="sub">Imprima uma folha para casa e uma para a carteira de cada pessoa. Num apagão, o papel é o que funciona.</p>
        <div class="acoes"><button class="bt" id="sv">Salvar</button><button class="bt leve" id="im">Imprimir</button></div>
        <div class="aviso">Estes dados ficam no pendrive sem cifra: quem o tiver na mão consegue ler. Escreva só o que ajudaria um socorrista.</div>
        ${d.pessoas.map((p, i) => `<fieldset class="bloco" data-p="${i}"><legend>${esc(p.nome || 'Pessoa ' + (i + 1))}</legend>${campos.map(c => inp(c, p[c[0]], 'data-c')).join('')}<button type="button" class="tira" data-tira="${i}">Tirar esta pessoa</button></fieldset>`).join('')}
        <button class="bt leve" id="mais">Acrescentar pessoa</button>
        <fieldset class="bloco" style="margin-top:22px"><legend>Para todos</legend>${gerais.map(c => inp(c, d[c[0]], 'data-g')).join('')}</fieldset>
        <div class="acoes"><button class="bt" id="sv2">Salvar</button><span class="meta" id="est" role="status" style="align-self:center"></span></div></div><div class="simp" id="papel"></div>`;
      const ler = () => { tela.querySelectorAll('[data-p]').forEach(b => b.querySelectorAll('[data-c]').forEach(x => d.pessoas[b.dataset.p][x.dataset.c] = x.value.trim())); tela.querySelectorAll('[data-g]').forEach(x => d[x.dataset.g] = x.value.trim()) };
      const est = s => $('#est') && ($('#est').textContent = s);
      const salvar = async () => { ler(); est('Salvando…'); try { await f.salvar(d); est('Salvo no pendrive.'); sujo = false; return true } catch (e) { est(e.message); alert(e.message) } };
      let sujo = false; tela.oninput = () => { sujo = true; est('Há mudanças por salvar.') };
      const sair = e => { if (sujo) e.preventDefault() }; addEventListener('beforeunload', sair); limpeza.push(() => { tela.oninput = null; removeEventListener('beforeunload', sair) });
      $('#sv').onclick = $('#sv2').onclick = salvar;
      $('#mais').onclick = () => { ler(); d.pessoas.push({}); pintar(); tela.querySelectorAll('[data-p]')[d.pessoas.length - 1].scrollIntoView() };
      tela.querySelectorAll('[data-tira]').forEach(b => b.onclick = () => { ler(); const p = d.pessoas[b.dataset.tira]; if (Object.values(p).some(Boolean) && !confirm(`Tirar ${p.nome || 'esta pessoa'} da ficha?`)) return; d.pessoas.splice(b.dataset.tira, 1); if (!d.pessoas.length) d.pessoas.push({}); pintar(); $('#est').textContent = 'Há mudanças por salvar.' });
      $('#im').onclick = () => { ler(); const L = (cs, o) => cs.filter(c => o[c[0]]).map(c => `<p><b>${c[1]}:</b> ${esc(c[0] == 'nasc' ? o.nasc.split('-').reverse().join('/') : o[c[0]]).replace(/\n/g, '<br>')}</p>`).join('');
        $('#papel').innerHTML = `<h1>Ficha de emergência</h1><p><b>112</b> Emergência &nbsp; <b>808 24 24 24</b> SNS 24 &nbsp; <b>800 250 250</b> Antivenenos</p>${d.pessoas.filter(p => Object.values(p).some(Boolean)).map(p => `<section>${L(campos, p)}</section>`).join('')}<section>${L(gerais, d)}</section><p>Atualizada em ${new Date().toLocaleDateString('pt-PT')}</p>`; print() };
    };
    pintar();
  }

  // ---------- kit ----------
  const essenciais = [['Água', 'agua', 'litros'], ['Comida pronta', 'comida', 'refeições'], ['Lanterna'], ['Pilhas'], ['Rádio a pilhas'], ['Power bank'], ['Primeiros socorros'], ['Remédios de uso contínuo'], ['Apito'], ['Isqueiro ou fósforos'], ['Abridor de latas'], ['Canivete'], ['Manta térmica'], ['Lixívia simples'], ['Sabão e papel'], ['Sacos de lixo'], ['Fita larga'], ['Dinheiro trocado'], ['Cópia de documentos'], ['Mapa em papel'], ['Muda de roupa']];
  async function kit(viva) {
    const f = await ficha('kit'); if (!viva()) return;
    const d = f.dados || { pessoas: 1, itens: [] };
    const salvar = async () => { try { await f.salvar(d) } catch (e) { alert(e.message); return ir() } pintar() };
    const pintar = () => {
      if (!viva()) return;
      const c = contaKit(d), nd = x => (Math.floor(x * 10) / 10).toLocaleString('pt-PT'), tem = n => d.itens.some(i => i.nome.toLowerCase().includes(n.toLowerCase()));
      const falta = essenciais.filter(([n, t]) => !(t ? d.itens.some(i => i.tipo == t) : tem(n)));
      const ord = [...d.itens.keys()].sort((a, b) => (dias(d.itens[a].validade) ?? 1e9) - (dias(d.itens[b].validade) ?? 1e9));
      const val = i => { const n = dias(i.validade); return n === null ? '' : n < 0 ? `<b class="ruim">venceu há ${-n} dia${n < -1 ? 's' : ''}</b>` : n <= 60 ? `<b class="quase">vence em ${n} dia${n == 1 ? '' : 's'}</b>` : 'vale até ' + i.validade.split('-').reverse().join('/') };
      tela.innerHTML = `${volta('#/casa', 'Casa')}<h1>Kit de emergência</h1>
        <div class="partes tres"><div><b class="grande ${c.agua < 3 ? 'ruim' : 'bom'}">${nd(c.agua)}</b><span class="sit">dias de água</span></div><div><b class="grande ${c.comida < 3 ? 'ruim' : 'bom'}">${nd(c.comida)}</b><span class="sit">dias de comida</span></div><div><label><b>Pessoas</b><input id="pes" type="number" min="1" max="50" class="campo" value="${esc(d.pessoas)}"></label></div></div>
        <p class="meta" style="margin-top:10px">Conta 4 litros e 3 refeições por pessoa por dia. O que venceu não entra. A meta mínima é 3 dias.</p>
        <h2>Acrescentar</h2><form class="addkit" id="add"><input class="campo" name="nome" placeholder="O quê" required maxlength="80" aria-label="Item" list="ess"><datalist id="ess">${essenciais.map(e => `<option>${e[0]}</option>`).join('')}</datalist><input class="campo" name="qtd" type="number" step="any" min="0" value="1" aria-label="Quantidade"><select class="campo" name="tipo" aria-label="Unidade"><option value="">unidades</option><option value="agua">litros de água</option><option value="comida">refeições</option></select><label class="cp"><span>Validade, se houver</span><input class="campo" name="validade" type="date"></label><button class="bt">Acrescentar</button></form>
        <h2>O que você tem</h2>${ord.length ? `<ul class="lista">${ord.map(i => { const x = d.itens[i]; return `<li class="tarefa"><div><b>${esc(x.nome)}</b><small>${esc(x.qtd)} ${x.tipo == 'agua' ? 'litros' : x.tipo == 'comida' ? 'refeições' : 'un.'}${x.validade ? ', ' + val(x) : ''}</small></div><span><button data-m="${i}" aria-label="Mudar quantidade de ${esc(x.nome)}">Mudar</button> <button data-x="${i}" aria-label="Tirar ${esc(x.nome)}">Tirar</button></span></li>` }).join('')}</ul>` : '<p class="sub">Nada ainda. Comece pela água.</p>'}
        ${falta.length ? `<h2>Ainda falta</h2><p>${falta.map(e => `<button class="ficha" data-f="${esc(e[0])}">${esc(e[0])}</button>`).join(' ')}</p>` : '<h2>Lista básica completa</h2><p class="sub">Reveja as validades duas vezes por ano.</p>'}`;
      $('#pes').onchange = x => { d.pessoas = Math.min(50, Math.max(1, Math.round(+x.target.value) || 1)); salvar() };
      $('#add').nome.oninput = x => { const e = essenciais.find(e => e[0] == x.target.value); if (e) $('#add').tipo.value = e[1] || '' };
      $('#add').onsubmit = x => { x.preventDefault(); const q = x.target; d.itens.push({ nome: q.nome.value.trim(), qtd: +q.qtd.value || 0, tipo: q.tipo.value, validade: q.validade.value }); salvar() };
      tela.querySelectorAll('[data-f]').forEach(b => b.onclick = () => { const e = essenciais.find(e => e[0] == b.dataset.f), q = $('#add'); q.nome.value = e[0]; q.tipo.value = e[1] || ''; q.scrollIntoView({ block: 'center' }); q.qtd.focus(); q.qtd.select() });
      tela.querySelectorAll('[data-x]').forEach(b => b.onclick = () => { if (confirm(`Tirar “${d.itens[b.dataset.x].nome}” do kit?`)) { d.itens.splice(b.dataset.x, 1); salvar() } });
      tela.querySelectorAll('[data-m]').forEach(b => b.onclick = () => { const i = d.itens[b.dataset.m], v = prompt(`Quanto há agora de “${i.nome}”?`, i.qtd); if (v !== null && +v.replace(',', '.') >= 0 && v.trim()) { i.qtd = +v.replace(',', '.'); salvar() } });
    };
    pintar();
  }

  // ---------- mural ----------
  async function mural(viva) {
    let nome = ''; try { nome = localStorage.nome || '' } catch {}
    tela.innerHTML = `${volta('#/casa', 'Casa')}<h1>Mural</h1><p class="sub">Todos os aparelhos ligados a este Farol veem os recados. Diga quem saiu, para onde e quando volta.</p>
      <form id="rec" class="recform"><input class="campo" name="n" placeholder="Seu nome" required maxlength="40" value="${esc(nome)}" aria-label="Seu nome"><textarea class="campo" name="t" rows="2" placeholder="Recado" required maxlength="2000" aria-label="Recado"></textarea><button class="bt">Publicar</button></form><div id="recs"></div>`;
    let ant = '';
    const ver = m => { const h = m.length ? `<ul class="lista">${[...m].reverse().map(r => `<li class="tarefa"><div><b>${esc(r.nome)}</b><p style="margin:2px 0;white-space:pre-wrap">${esc(r.texto)}</p><small>${dataPt(r.quando)}</small></div><button data-a="${esc(r.id)}">Apagar</button></li>`).join('')}</ul>` : '<p class="sub">Nenhum recado.</p>'; if (h != ant && $('#recs')) $('#recs').innerHTML = ant = h };
    ver(await api('/api/mural')); if (!viva()) return;
    const h = setInterval(() => api('/api/mural').then(m => viva() && ver(m)).catch(() => {}), 5000); limpeza.push(() => clearInterval(h));
    $('#rec').onsubmit = async x => { x.preventDefault(); const q = x.target; try { localStorage.nome = q.n.value } catch {} try { ver(await api('/api/mural/mudar', { nome: q.n.value, texto: q.t.value })); q.t.value = '' } catch (e) { alert(e.message) } };
    $('#recs').onclick = async x => { const a = x.target.dataset.a; if (a && confirm('Apagar este recado?')) try { ver(await api('/api/mural/mudar', { apagar: a })) } catch (e) { alert(e.message) } };
  }

  // ---------- mais ----------
  async function mais(viva) {
    const e = await api('/api/estado'); if (!viva()) return;
    tela.innerHTML = `<h1>Mais</h1><div style="margin-top:20px">${cartoes([['#/ferramentas', 'Ferramentas', 'Calculadoras de energia, código Morse e alfabeto fonético'], ...(e.local ? [['#/baixar', 'Baixar', 'Obras, mapas e IA, com internet. ' + gb(e.disco.livre) + ' livres'], ['#/pendrive', 'Pendrive', 'Conferir se está tudo íntegro e fazer uma segunda cópia'], ['#/senha', 'Senha do Wi-Fi', e.config.senha ? 'Ligada' : 'Desligada. Necessária para abrir a ficha da família no celular']] : [])])}</div>${e.local ? '<h2>Encerrar</h2><p class="sub">Faça isto antes de retirar o pendrive. Os celulares ligados a este Farol também perdem o acesso.</p><button class="bt leve" id="sair">Encerrar o Farol</button>' : '<p class="meta" style="margin-top:14px">Baixar, conferir e criar senha só funcionam no computador onde o pendrive está.</p>'}<p class="meta" style="margin-top:20px">Farol ${esc(e.versao)}</p>`;
    if ($('#sair')) $('#sair').onclick = async () => { const a = (await api('/api/downloads')).some(t => ['fila', 'baixando', 'conferindo'].includes(t.estado)); if (a && !confirm('Há downloads ou cópias em andamento. Encerrar mesmo assim? Downloads de obras e de IA continuam depois de onde pararam.')) return; try { await api('/api/encerrar', {}); tela.innerHTML = '<h1>Farol encerrado</h1><p class="sub">Ejete o pendrive pelo sistema e retire-o. Para usar de novo, abra o programa no pendrive.</p>' } catch (er) { alert(er.message) } };
  }
  async function senha(viva) {
    const e = await api('/api/estado'); if (!viva()) return;
    if (!e.local) { tela.innerHTML = '<h1>Senha do Wi-Fi</h1><p>Abra esta página no computador onde o pendrive está.</p>'; return }
    tela.innerHTML = `${volta('#/mais', 'Mais')}<h1>Senha do Wi-Fi</h1><p class="sub">Com senha, os outros aparelhos precisam dela para ver documentos, mapas, IA, kit, mural e a ficha da família. Os guias e o assistente de emergência ficam sempre abertos. A biblioteca também, porque é conteúdo público.</p>
      <form id="fs" class="recform"><input class="campo" name="s" type="text" autocomplete="off" autocapitalize="none" minlength="6" maxlength="100" required placeholder="Nova senha, 6 ou mais letras" aria-label="Nova senha"><button class="bt">${e.config.senha ? 'Trocar a senha' : 'Criar a senha'}</button></form>${e.config.senha ? '<button class="bt leve" id="tira">Desligar a senha</button>' : ''}
      <p class="meta" style="margin-top:16px">Não reutilize uma senha importante: a ligação pelo Wi-Fi não é cifrada. Se esquecer, crie outra aqui.</p>`;
    $('#fs').onsubmit = async x => { x.preventDefault(); try { await api('/api/senha', { senha: x.target.s.value }); alert('Senha salva. Os outros aparelhos vão pedi-la.'); location.hash = '#/mais' } catch (er) { alert(er.message) } };
    if ($('#tira')) $('#tira').onclick = async () => { if (confirm('Sem senha, a ficha da família deixa de abrir nos outros aparelhos e o resto fica aberto a quem estiver no Wi-Fi. Desligar?')) { await api('/api/senha', { senha: '' }); ir() } };
  }
  async function pendrive(viva) {
    const [e, p] = await Promise.all([api('/api/estado'), api('/api/pendrive')]); if (!viva()) return;
    if (!e.local) { tela.innerHTML = '<h1>Pendrive</h1><p>Abra esta página no computador onde o pendrive está.</p>'; return }
    const c = p.conferencia;
    tela.innerHTML = `${volta('#/mais', 'Mais')}<h1>Pendrive</h1><div id="fila"></div>
      <h2 style="margin-top:20px">Conferir</h2><p class="sub">Lê cada arquivo inteiro e compara com a última conferência. Com internet, compara também com o servidor de origem. Pode levar vários minutos.</p>
      ${c ? `<div class="aviso ${c.ruins.length ? 'erro' : ''}"><b>${c.ruins.length ? 'Há arquivos com defeito' : 'Nenhum defeito encontrado'}</b> em ${dataPt(c.quando)}.<br>${c.arquivos} arquivos lidos, ${c.confirmados} confirmados com o servidor${c.novos ? `, ${c.novos} vistos pela primeira vez` : ''}.${c.ruins.length ? `<ul>${c.ruins.map(r => `<li>${esc(r)}</li>`).join('')}</ul>Apague esses arquivos e baixe de novo. Se acontecer outra vez, troque o pendrive.` : ''}</div>` : '<p class="meta">Ainda não foi conferido.</p>'}
      <button class="bt" id="conf">Conferir agora</button>
      <h2>Segunda cópia</h2><p class="sub">Ligue outro pendrive ou disco. O Farol inteiro é copiado para uma pasta “Farol”, incluindo a ficha da família. Nada é apagado lá, e na próxima vez só vai o que mudou.</p>
      ${p.destinos.length ? `<ul class="lista">${p.destinos.map((d, i) => `<li class="tarefa"><div><b>${esc(d.caminho)}</b><small>${gb(d.livre)} livres de ${gb(d.total)}${d.tem ? '. Já tem uma cópia' : ''}${d.fat32 ? '. Em FAT32: não aceita arquivos acima de 4 GB' : ''}</small></div><button data-d="${i}">${d.tem ? 'Atualizar cópia' : 'Copiar para cá'}</button></li>`).join('')}</ul>` : '<p class="meta">Nenhum outro disco encontrado.</p>'}
      <p style="margin-top:12px"><button class="bt leve" id="proc">Procurar de novo</button></p>`;
    $('#proc').onclick = ir;
    let ativa = false;
    const fila = async () => { const ts = await api('/api/downloads').catch(() => null); if (!ts || !viva()) return; const m = ts.filter(t => /^(conferir|copiar)/.test(t.chave)), a = m.filter(t => ['fila', 'baixando'].includes(t.estado)); $('#conf').disabled = a.length > 0;
      $('#fila').innerHTML = [...a, ...(a.length ? [] : m.slice(-1))].map(t => { const r = t.velocidade > 0 ? (t.total - t.baixado) / t.velocidade / 60 : 0; return `<div class="aviso ${t.estado == 'erro' ? 'erro' : ''}"><b>${esc(t.nome)}</b><br>${t.erro ? esc(t.erro) : t.estado == 'pronto' ? esc(t.nota || 'Pronto.') : t.estado == 'cancelado' ? 'Cancelado.' : t.estado == 'fila' ? 'Na fila.' : `${gb(t.baixado) || 'Começando'} de ${gb(t.total)}${r ? `, faltam ${r < 1 ? 'menos de 1 min' : Math.round(r) + ' min'}` : ''} <button class="tira" data-c="${t.id}">Cancelar</button><div class="barra"><i style="width:${t.total ? 100 * t.baixado / t.total : 0}%"></i></div>`}</div>` }).join('');
      if (ativa && !a.length) { ativa = false; return ir() } ativa = a.length > 0 };
    $('#fila').onclick = async x => { if (x.target.dataset.c) { await api('/api/cancelar', { ID: +x.target.dataset.c }); fila() } };
    $('#conf').onclick = async () => { await api('/api/conferir', {}); scrollTo(0, 0); fila() };
    tela.querySelectorAll('[data-d]').forEach(b => b.onclick = async () => { const d = p.destinos[b.dataset.d]; if (!confirm(`Copiar o Farol para ${d.caminho}? Ocupa cerca de ${gb(e.disco.total - e.disco.livre)}.`)) return; try { await api('/api/copiar', { destino: d.caminho }); scrollTo(0, 0); fila() } catch (er) { alert(er.message) } });
    await fila(); const h = setInterval(fila, 1500); limpeza.push(() => clearInterval(h));
  }
  return { casa, familia, kit, mural, mais, senha, pendrive };
};
