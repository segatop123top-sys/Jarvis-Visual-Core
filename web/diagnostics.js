(() => {
  'use strict';
  const $ = id => document.getElementById(id);
  const num = (v, digits=1) => v.toLocaleString('ru-RU', {maximumFractionDigits:digits});
  const secs = ms => Number.isFinite(ms) ? num(ms/1000, 2) + ' с' : '—';
  const rate = (count, ns) => ns > 0 && count > 0 ? num(count * 1e9 / ns, 2) + ' ток/с' : '—';
  const meters = [
    ['cpu', 'Процессор'], ['gpu', 'Видеокарта'], ['ram','Оперативная память'],
    ['vram','Видеопамять'], ['disk', 'Активность дисков']
  ].map(([key, label], i) => {
    const el = document.createElement('div');
    el.innerHTML = label + '<strong>—</strong><svg aria-hidden="true" viewBox="0 0 300 60" preserveAspectRatio="none"><polyline fill="none" stroke="' +
      ['#42e6ff','#a892ff','#4df0c1','#65adff','#ffbd70'][i] + '" stroke-width="2" vector-effect="non-scaling-stroke"/></svg><small>Ожидание данных</small>';
    $('resourceGrid').appendChild(el);
    return {key, el, trail: []};
  });
  let stats, timer, tick, generation = 0;
  function render() {
    if (!stats) return;
    const {model, state, start, end, first, timings:t={}, local} = stats;
    $('inferenceState').textContent = model + ' · ' + state;
    $('replyTime').textContent = secs((end ?? performance.now()) - start);
    $('firstToken').textContent = secs(first - start);
    $('loadTime').textContent = secs(t.load_duration / 1e6);
    $('evalDuration').textContent = secs(t.eval_duration / 1e6);
    $('promptDuration').textContent = secs(t.prompt_eval_duration / 1e6);
    $('tokenRate').textContent = rate(t.eval_count, t.eval_duration);
    $('promptRate').textContent = rate(t.prompt_eval_count, t.prompt_eval_duration);
    $('promptTokens').textContent = t.prompt_eval_count ?? '—';
    $('replyTokens').textContent = t.eval_count ?? '—';
    $('timingNote').textContent = !local ? 'Для внешней модели показано время ожидания и ответа.' :
      stats.timings ? 'Скорость генерации рассчитана по счётчикам Ollama без времени загрузки и обработки запроса.' :
      end ? 'Модель не передала итоговые счётчики.' : 'Точная скорость будет доступна после завершения ответа.';
  }
  function plot({key,el,trail}, data) {
    const total=data[key+'Total'], used=data[key+'Used'];
    const percent = total > 0 ? 100*used/total : data[key];
    const valid = Number.isFinite(percent);
    const headline=valid ? num(percent)+' %' : '—';
    el.querySelector('strong').textContent = total > 0 ? headline + ' · '+num(used/1024)+' из '+num(total/1024)+' ГБ' : headline;
    if(valid)trail.push(Math.min(100,Math.max(0,percent)));
    if(trail.length>30)trail.shift();
    el.querySelector('polyline').setAttribute('points',trail.map((v,i)=>((30-trail.length+i)*300/29)+','+(59-.58*v)).join(' '));
    el.querySelector('small').textContent = valid ?
      'Средняя ' + num(trail.reduce((a,b)=>a+b,0)/trail.length)+' % · пик '+num(Math.max(...trail))+' %' +
      (key==='disk' && Number.isFinite(data.diskBytes) ? ' · '+num(data.diskBytes/1048576)+' МБ/с' : '') :
      (key==='cpu'||key==='disk') && !trail.length ? 'Ожидание замера' : 'Нет показаний';
  }
  async function poll(id) {
    if (id!==generation || $('diagnostics').hidden) return;
    try {
      const res=await fetch('/api/diagnostics', {cache:'no-store'});
      if(!res.ok)throw new Error();
      const data=await res.json();
      if(id!==generation)return;
      meters.forEach(m=>plot(m,data));
      for(const sensor of ['gpuTemp','cpuTemp']){
        $(sensor).textContent=Number.isFinite(data[sensor]) ? data[sensor]+' °C' : 'Недоступна';
      }
      $('sensorState').textContent='Обновлено '+new Date().toLocaleTimeString('ru-RU');
      $('sensorNote').textContent=(data.gpuName ? data.gpuName+' · ' : '')+'Последние 30 замеров по всей системе. Датчики опрашиваются только в этой вкладке.';
    }catch(_){if(id===generation)$('sensorState').textContent='Нет связи с локальным ядром';}
    if(id===generation)timer=setTimeout(()=>poll(id),2000);
  }
  $('backToChat').onclick=()=>document.querySelector('[data-action="chat"]').click();
  window.JarvisDiagnostics={
    start(model,local){stats={model,local,start:performance.now(),state:'Обработка'};render();return stats;},
    finish(state){stats.end=performance.now();stats.state=state;render();},
    show(open){
      generation++;
      clearTimeout(timer);clearInterval(tick);
      $('dashboard').hidden=open;
      $('diagnostics').hidden=!open;
      if(open){
        meters.forEach(m=>m.trail.length=0);
        window.scrollTo(0,0);render();poll(generation);
        tick=setInterval(()=>{if(stats&&!stats.end)render();},250);
      }
    }
  };
})();
