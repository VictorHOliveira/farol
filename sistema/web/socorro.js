// Assistente de emergência: perguntas curtas, uma por tela.
// Funciona só com o que já foi carregado, mesmo que o computador desligue.
const ligar = '<a class="liga" href="tel:112"><b>112</b> Ligar agora</a>';
const P = (t, ...o) => ({ t, o });
const N = {
  inicio: P('O lugar é seguro para você?|Fogo, trânsito, fio caído, gás, água.', ['Sim', 'acorda'], ['Não', 'perigo']),
  perigo: { t: 'Afaste-se e ligue 112', s: ['**Não se torne outra vítima.**', 'Se puder sem risco, leve outras pessoas com você.', 'Diga ao 112: onde está, o que houve, quantas pessoas.', 'Fio caído: fique a mais de 10 metros. Gás: não ligue nem desligue nada.'], sos: 1, o: [['Agora está seguro', 'acorda']] },
  acorda: P('A pessoa responde?|Chame alto e toque nos ombros.', ['Sim, responde', 'oque'], ['Não responde', 'respira']),
  respira: P('Respira normalmente?|Olhe o peito por até 10 segundos. Suspiros soltos **não** contam como respirar.', ['Sim, respira normal', 'lateral'], ['Não, ou não tenho certeza', 'idade']),
  lateral: { t: 'Vire de lado e ligue 112', sos: 1, g: '01-parada-cardiaca', s: ['Vire a pessoa de lado, com a cabeça levemente para trás e a boca para baixo.', 'Suspeita de queda grave: mantenha cabeça e corpo alinhados ao virar.', 'Mantenha-a aquecida. Não dê nada pela boca.', '**Olhe a respiração a cada minuto.**'], o: [['Parou de respirar', 'idade'], ['Está sangrando muito', 'sangue']] },
  idade: P('Quem é a pessoa?', ['Adulto', 'rcpA'], ['Criança, 1 ano até a puberdade', 'rcpC'], ['Bebê, menos de 1 ano', 'rcpB']),
  rcpA: { t: 'Comece a massagem agora', sos: 1, ritmo: [30, 2], g: '01-parada-cardiaca', s: ['Alguém liga 112 em alta-voz e busca um desfibrilador (DAE).', 'De costas, no chão. Mãos no **centro do peito**, braços esticados.', '**Afunde 5 a 6 cm**, no ritmo do som. Deixe o peito voltar.', 'Não sabe soprar? Só comprima, sem parar.'] },
  rcpC: { t: 'Criança: comece agora', sos: 1, ritmo: [30, 2], g: '01-parada-cardiaca', s: ['**Sozinho:** 112 em alta-voz enquanto faz.', 'Se souber, comece com **5 sopros**, só até o peito subir.', 'Uma ou duas mãos no centro do peito. **Afunde cerca de 5 cm.**', 'Continue 30 para 2.'] },
  rcpB: { t: 'Bebê: comece agora', sos: 1, ritmo: [30, 2], g: '01-parada-cardiaca', s: ['112 em alta-voz enquanto faz.', '**5 sopros suaves**, cobrindo boca e nariz, só com o ar das bochechas.', 'Dois polegares no centro do peito, mãos abraçando o tórax. **Afunde cerca de 4 cm.**', 'Continue 30 para 2.'] },
  oque: P('O que está acontecendo?', ['Engasgo', 'eng'], ['Sangue que não para', 'sangue'], ['Dor no peito ou falta de ar', 'peito'], ['Boca torta, fraqueza ou fala enrolada', 'avc'], ['Convulsão', 'conv'], ['Alergia forte, inchaço', 'alergia'], ['Queimadura', 'queima'], ['Queda ou pancada', 'queda'], ['Picada, veneno ou remédio', 'veneno'], ['Bebê nascendo', 'parto'], ['Confusão, muito calor ou frio', 'clima'], ['Outra coisa', 'outra']),
  eng: P('Consegue tossir, falar ou chorar?', ['Sim', 'engTosse'], ['Não', 'engQuem']),
  engTosse: { t: 'Deixe tossir', g: '02-engasgo', s: ['Incentive a tossir. **Não bata nas costas** e não dê água.', 'Fique ao lado, olhando.'], o: [['Piorou, não tem mais som', 'engQuem'], ['Passou', 'fim']] },
  engQuem: P('Quem é?', ['Adulto ou criança acima de 1 ano', 'engA'], ['Grávida ou pessoa muito grande', 'engG'], ['Bebê, menos de 1 ano', 'engB']),
  engA: { t: '5 nas costas, 5 na barriga', sos: 1, g: '02-engasgo', s: ['Incline para a frente. **5 pancadas firmes** entre as escápulas.', 'Por trás, punho entre o umbigo e o peito: **5 puxões** para dentro e para cima.', 'Alterne 5 e 5 até sair.'], o: [['Desmaiou', 'idade'], ['Saiu', 'fim']] },
  engG: { t: '5 nas costas, 5 no peito', sos: 1, g: '02-engasgo', s: ['Incline para a frente. **5 pancadas firmes** entre as escápulas.', 'Por trás, mãos no **centro do peito**, nunca na barriga: **5 puxões** para trás.', 'Alterne até sair.'], o: [['Desmaiou', 'idade'], ['Saiu', 'fim']] },
  engB: { t: 'Bebê: 5 nas costas, 5 no peito', sos: 1, g: '02-engasgo', s: ['De bruços no seu antebraço, **cabeça mais baixa**. 5 pancadas entre as escápulas.', 'Vire. **5 compressões no centro do peito** com a base de uma mão.', '**Nunca na barriga.** Alterne até sair.'], o: [['Ficou mole', 'rcpB'], ['Saiu', 'fim']] },
  sangue: { t: 'Aperte com força', sos: 1, g: '03-sangramento', s: ['Pano limpo e **as duas mãos, com o peso do corpo**.', '**10 minutos sem espiar.**', 'Objeto cravado: não tire, aperte dos lados.', 'Deite a pessoa e mantenha-a aquecida. Nada para beber.'], crono: 'Tempo de pressão', o: [['Não para, é braço ou perna', 'torniquete'], ['Não para, é virilha, axila ou ombro', 'encher'], ['Parou', 'faixa']] },
  torniquete: { t: 'Torniquete', sos: 1, g: '03-sangramento', s: ['**5 a 7 cm acima da ferida**, nunca em cima da articulação.', 'Aperte até o sangue **parar**. Vai doer muito.', '**Não afrouxe nem tire.**', 'Improviso: faixa de 4 cm ou mais e um bastão para torcer.'], hora: 'Hora em que apertei' },
  encher: { t: 'Encha a ferida e aperte', sos: 1, g: '03-sangramento', s: ['Enfie gaze ou pano limpo **até o fundo**, até encher.', 'Aperte por cima com as duas mãos.', 'Não solte até o socorro chegar.'], crono: 'Tempo de pressão' },
  faixa: { t: 'Prenda com uma faixa firme', g: '03-sangramento', s: ['Faixa por cima do pano, sem tirar o pano.', 'Dedos devem continuar quentes e rosados.', 'Pele pálida, fria, confusão ou sono: é choque. **Ligue 112.**'], o: [['Ficou confusa ou desmaiou', 'acorda']] },
  peito: { t: 'Pode ser infarto', sos: 1, g: '06-infarto-avc-convulsao', s: ['Sente a pessoa, costas apoiadas. **Nenhum esforço.**', 'Afrouxe a roupa. Abra a janela.', 'Pergunte ao 112 sobre aspirina. Diga se há alergia.', 'Asma: ajude a usar a bombinha dela.'], o: [['Desmaiou', 'respira']] },
  avc: { t: 'Diga "suspeita de AVC" ao 112', sos: 1, g: '06-infarto-avc-convulsao', s: ['**Face, força, fala:** basta um sinal.', 'Deite com a cabeça um pouco elevada.', '**Nada pela boca**, nem água, nem aspirina.'], hora: 'Hora em que estava bem pela última vez', o: [['Desmaiou', 'respira']] },
  conv: { t: 'Proteja e marque o tempo', g: '06-infarto-avc-convulsao', s: ['Afaste objetos. Algo macio sob a cabeça.', '**Não segure. Nada na boca.**', 'Ligue 112 se passar de **5 minutos**, se repetir, se for a primeira vez, na gravidez ou na água.'], sos: 1, crono: 'Duração', o: [['Parou', 'respira']] },
  alergia: { t: 'Alergia grave', sos: 1, g: '06-infarto-avc-convulsao', s: ['**Caneta de adrenalina na lateral da coxa**, por cima da roupa.', 'Deite com as pernas altas. Se faltar o ar, sente.', 'Sem melhora em 5 minutos: segunda caneta.', 'Hospital sempre.'], crono: 'Desde a caneta', o: [['Desmaiou', 'respira']] },
  queima: { t: 'Água corrente por 20 minutos', g: '04-queimaduras', s: ['Fresca, não gelada. **Sem gelo, sem pomada.**', 'Tire anéis e roupa que não esteja grudada.', 'Cubra com filme plástico ou pano limpo.', '**112** se for grande, no rosto, elétrica, química, em bebê ou com fumo respirado.'], sos: 1, crono: 'Tempo de água' },
  queda: { t: 'Não mexa na pessoa', sos: 1, g: '05-fraturas-e-pancadas', s: ['Peça que fique parada. Segure a cabeça na posição em que está.', 'Osso quebrado: imobilize **como está**.', '**112** se há dor no pescoço, formigamento, vômito, confusão, sono ou osso exposto.'], o: [['Sangra muito', 'sangue'], ['Desmaiou', 'respira']] },
  veneno: { t: 'Ligue para os Antivenenos', tel: ['800250250', '800 250 250', 'Antivenenos'], g: '08-picadas-e-venenos', s: ['Tenha a **embalagem** ou a foto do animal na mão.', '**Não provoque vômito.** Não dê leite.', 'Picada: tire anéis, mantenha o membro parado. Não corte, não aperte.', 'Desmaio, convulsão ou falta de ar: **112**.'], o: [['Desmaiou', 'respira'], ['Inchaço no rosto, falta de ar', 'alergia']] },
  parto: { t: 'O bebê está vindo', sos: 1, g: '24-parto', s: ['Lugar quente. Toalhas limpas. Mãos lavadas.', '**Não puxe o bebê nem o cordão.** Apoie.', 'Seque, ponha no peito da mãe, cubra os dois.', '**Não corte o cordão.**'], hora: 'Hora do nascimento', o: [['O bebê não respira', 'rcpB']] },
  clima: P('Como está o corpo?', ['Muito quente', 'calor'], ['Muito frio', 'frio'], ['Normal, mas confusa', 'avc']),
  calor: { t: 'Esfrie agora', sos: 1, g: '07-frio-e-calor', s: ['Sombra. Tire a roupa.', '**Água fria no corpo todo**, sem parar de abanar. Banheira, se houver.', 'Gelo em pano no pescoço, axilas e virilha.', 'Confusa: não dê nada para beber.'], o: [['Desmaiou', 'respira']] },
  frio: { t: 'Aqueça devagar', sos: 1, g: '07-frio-e-calor', s: ['Tire do vento e **isole do chão**.', 'Troque roupa molhada. Cubra a cabeça.', 'Aqueça o **tronco**, não braços e pernas. Sem álcool, sem banho quente.', 'Mova com muito cuidado.'], o: [['Desmaiou', 'respira']] },
  outra: { t: 'Peça orientação', sos: 1, tel: ['808242424', '808 24 24 24', 'SNS 24'], s: ['**Risco de vida:** 112.', '**Dúvida de saúde:** SNS 24.', '**Sofrimento emocional ou ideia de suicídio:** 1411, a qualquer hora.'] },
  fim: { t: 'Ainda não acabou', s: ['Fique com a pessoa.', 'Ela deve ser vista por um médico, sobretudo se apertaram a barriga ou o peito, ou se ainda tosse.', 'Dúvida: SNS 24, **808 24 24 24**.'], o: [['Piorou', 'acorda']] },
};
const neg = s => s.replace(/\*\*(.+?)\*\*/g, '<b>$1</b>');

export default ({ $, tela, limpeza }) => async function agora(viva, id) {
  const n = N[id] || N.inicio, [t, sub] = n.t.split('|');
  document.title = 'Farol: emergência';
  limpeza.push(() => document.title = 'Farol');
  tela.innerHTML = `<div class="agora">
    <div class="agtopo"><button class="bt leve" id="volta" ${id && id != 'inicio' ? '' : 'hidden'}>Voltar</button><a class="bt leve" href="#/agora/inicio" ${id && id != 'inicio' ? '' : 'hidden'}>Recomeçar</a></div>
    <h1>${t}</h1>${sub ? `<p class="sub">${neg(sub)}</p>` : ''}
    ${n.sos ? ligar : ''}${n.tel ? `<a class="liga" href="tel:${n.tel[0]}"><b>${n.tel[1]}</b> ${n.tel[2]}</a>` : ''}
    ${n.ritmo ? '<div id="ritmo"></div>' : ''}
    ${n.s ? `<ol class="agpassos">${n.s.map(x => `<li>${neg(x)}</li>`).join('')}</ol>` : ''}
    ${n.crono ? `<div class="crono"><span>${n.crono}</span><b id="cr">0:00</b><button class="bt leve" id="crz">Começar</button></div>` : ''}
    ${n.hora ? `<div class="crono"><span>${n.hora}</span><b id="hr">--:--</b><button class="bt" id="hrb">Marcar agora</button></div>` : ''}
    ${n.o ? `${n.s ? '<h2>E agora?</h2>' : ''}<div class="agop ${n.o.length > 4 ? 'dois' : ''}">${n.o.map(([x, d]) => `<a href="#/agora/${d}">${x}</a>`).join('')}</div>` : ''}
    ${n.g ? `<p style="margin-top:22px"><a href="#/guia/${n.g}">Ler o guia completo</a></p>` : ''}
    ${!id || id == 'inicio' ? `<p style="margin-top:22px">${ligar}</p>` : ''}</div>`;
  $('#volta').onclick = () => history.back();
  if (n.crono) {
    let ini = 0;
    const m = () => { const s = Math.floor((Date.now() - ini) / 1000); $('#cr').textContent = Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0') };
    $('#crz').onclick = x => { ini = Date.now(); m(); x.target.textContent = 'Zerar' };
    const h = setInterval(() => ini && $('#cr') && m(), 500); limpeza.push(() => clearInterval(h));
  }
  if (n.hora) {
    const k = 'hora_' + id, ver = v => $('#hr').textContent = new Date(+v).toLocaleTimeString('pt-PT', { hour: '2-digit', minute: '2-digit' });
    // só vale por 12 horas, para não mostrar a hora de outra emergência
    try { const v = localStorage[k]; if (v && Date.now() - v < 432e5) { ver(v); $('#hrb').textContent = 'Marcar de novo' } } catch {}
    $('#hrb').onclick = () => { const v = Date.now(); try { localStorage[k] = v } catch {} ver(v); $('#hrb').textContent = 'Marcar de novo' };
  }
  if (n.ritmo) ritmo($('#ritmo'), n.ritmo, limpeza);
};

function ritmo(el, [comp, sopros], limpeza) {
  el.innerHTML = `<div class="ritmo"><div class="bola" aria-hidden="true"><b>${comp}</b></div><p id="rtxt" role="status">110 por minuto</p>
    <div class="acoes"><button class="bt" id="rgo">Tocar o ritmo</button><button class="bt leve" id="rmodo">Mudar para só compressões</button></div><p class="meta" id="rtroca"></p></div>`;
  const q = s => el.querySelector(s), bola = q('.bola'), passo = 60 / 110;
  let ctx, tm, com = true, k = 0, prox = 0, ini = 0;
  const som = (t, f, d) => { const o = ctx.createOscillator(), g = ctx.createGain(); o.frequency.value = f; g.gain.setValueAtTime(.5, t); g.gain.exponentialRampToValueAtTime(.001, t + d); o.connect(g).connect(ctx.destination); o.start(t); o.stop(t + d) };
  const mostrar = (t, f) => setTimeout(() => ctx && f(), Math.max(0, (t - ctx.currentTime) * 1000));
  const parar = () => { clearInterval(tm); ctx?.close(); ctx = null; q('#rgo') && (q('#rgo').textContent = 'Tocar o ritmo') };
  // agenda pelo relógio do áudio: o ritmo não atrasa se a tela engasgar
  const agendar = () => {
    while (ctx && prox < ctx.currentTime + .4) {
      const t = prox;
      if (com && k == comp) {
        for (let i = 0; i < sopros; i++) som(t + i * 2, 440, .9);
        mostrar(t, () => { q('.bola b').textContent = sopros; q('#rtxt').textContent = `${sopros} sopros, 1 segundo cada` });
        k = 0; prox += sopros * 2;
      } else {
        const n = ++k; som(t, n % 10 ? 880 : 1320, .07);
        mostrar(t, () => { q('.bola b').textContent = com ? n : (n - 1) % 100 + 1; q('#rtxt').textContent = 'Comprima'; bola.classList.remove('bate'); void bola.offsetWidth; bola.classList.add('bate') });
        prox += passo;
      }
    }
    if (ctx) { const s = Math.floor((Date.now() - ini) / 1000), r = 120 - s % 120; q('#rtroca').innerHTML = `Tempo: ${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}. ${s > 100 && (s % 120 < 8 || r <= 5) ? '<b>Troque de pessoa agora, se houver outra.</b>' : `Troca em ${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`}` }
  };
  q('#rgo').onclick = () => { if (ctx) return parar(); ctx = new AudioContext(); k = 0; prox = ctx.currentTime + .1; ini = Date.now(); tm = setInterval(agendar, 100); agendar(); q('#rgo').textContent = 'Parar' };
  q('#rmodo').onclick = x => { com = !com; k = 0; x.target.textContent = com ? 'Mudar para só compressões' : 'Mudar para 30 e 2' };
  limpeza.push(parar);
}
