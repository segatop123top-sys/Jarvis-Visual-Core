(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  const logEl = $('agentLog');
  const statusEl = $('agentStatus');
  const answerEl = $('agentAnswer');
  const runBtn = $('agentRun');
  const stopBtn = $('agentStop');
  const taskEl = $('agentTask');
  const fullEl = $('agentFullAccess');
  const directEl = $('agentDirect');
  const OPTS_KEY = 'jarvis.agent.options.v1';
  const TASK_KEY = 'jarvis.agent.task.v1';
  let enabled = false;
  let ctrl = null;

  function tell(text) { statusEl.textContent = text; }

  function loadOptions() {
    try {
      const o = JSON.parse(localStorage.getItem(OPTS_KEY) || '{}');
      if (typeof o.fullAccess === 'boolean') fullEl.checked = o.fullAccess;
      if (typeof o.direct === 'boolean') directEl.checked = o.direct;
    } catch (_) {}
    try { taskEl.value = localStorage.getItem(TASK_KEY) || ''; } catch (_) {}
  }

  function saveOptions() {
    try { localStorage.setItem(OPTS_KEY, JSON.stringify({ fullAccess: fullEl.checked, direct: directEl.checked })); } catch (_) {}
  }

  loadOptions();

  function setRunning(on) {
    runBtn.disabled = on || !enabled;
    stopBtn.disabled = !on;
    taskEl.disabled = on;
    fullEl.disabled = on;
    directEl.disabled = on;
  }

  function addBlock(kind, title, body) {
    const box = document.createElement('div');
    box.className = 'agent-step ' + kind;
    const head = document.createElement('div');
    head.className = 'agent-step-title';
    head.textContent = title;
    box.appendChild(head);
    if (body) {
      const pre = document.createElement('pre');
      pre.textContent = body;
      box.appendChild(pre);
    }
    logEl.appendChild(box);
    logEl.scrollTop = logEl.scrollHeight;
  }

  function reset() {
    logEl.replaceChildren();
    answerEl.hidden = true;
    answerEl.textContent = '';
  }

  function renderEvent(ev) {
    if (ev.type === 'step') {
      addBlock('step', 'Шаг ' + ev.step + ': ' + (ev.tool || '?'), JSON.stringify(ev.args || {}, null, 2));
      tell('Шаг ' + ev.step + ': ' + ev.tool);
    } else if (ev.type === 'tool') {
      addBlock('tool', 'Результат: ' + ev.tool, ev.result || '');
      if (ev.image) addBlock('image', 'Снимок экрана', 'Изображение отправлено локальной модели и не сохраняется в интерфейсе.');
      tell('Шаг ' + ev.step + ' выполнен.');
    } else if (ev.type === 'final') {
      answerEl.textContent = ev.answer || '';
      answerEl.hidden = false;
      addBlock('final', 'Ответ', ev.answer || '');
      tell('Готово.');
    } else if (ev.type === 'error') {
      addBlock('error', 'Ошибка', ev.error || 'Неизвестная ошибка');
      tell(ev.error || 'Ошибка агента');
    } else if (ev.type === 'info') {
      addBlock('step', 'Повтор', ev.text || '');
      tell(ev.text || 'Повтор шага');
    }
  }

  async function run() {
    if (!enabled || ctrl) return;
    const task = taskEl.value.trim();
    if (!task) { tell('Опиши задачу.'); return; }
    reset();
    ctrl = new AbortController();
    setRunning(true);
    tell('Агент работает…');
    try {
      const res = await fetch('/api/agent/run', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Jarvis-Agent': 'interactive' },
        body: JSON.stringify({ task, fullAccess: fullEl.checked, direct: directEl.checked }),
        signal: ctrl.signal,
      });
      if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        throw new Error(data.error || ('HTTP ' + res.status));
      }
      const reader = res.body.getReader();
      const dec = new TextDecoder();
      let buf = '';
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buf += dec.decode(value, { stream: true });
        let idx;
        while ((idx = buf.indexOf('\n')) >= 0) {
          const line = buf.slice(0, idx).trim();
          buf = buf.slice(idx + 1);
          if (!line.startsWith('data:')) continue;
          try { renderEvent(JSON.parse(line.slice(5).trim())); } catch (_) {}
        }
      }
    } catch (e) {
      if (e && e.name === 'AbortError') {
        tell('Остановлено.');
        addBlock('error', 'Остановлено', 'Задача прервана пользователем.');
      } else {
        tell('Ошибка: ' + (e && e.message ? e.message : 'неизвестная ошибка'));
        addBlock('error', 'Ошибка', e && e.message ? e.message : 'неизвестная ошибка');
      }
    } finally {
      ctrl = null;
      setRunning(false);
    }
  }

  runBtn.addEventListener('click', run);
  stopBtn.addEventListener('click', () => { if (ctrl) ctrl.abort(); });
  fullEl.addEventListener('change', () => {
    saveOptions();
    if (enabled && !ctrl) tell(fullEl.checked ? 'Готов. Полный доступ включён: агент может управлять ПК.' : 'Готов. Без полного доступа агент может только смотреть и читать.');
  });
  directEl.addEventListener('change', saveOptions);
  taskEl.addEventListener('input', () => { try { localStorage.setItem(TASK_KEY, taskEl.value); } catch (_) {} });
  $('backAgentToChat').addEventListener('click', () => {
    if (ctrl) ctrl.abort();
    const btn = document.querySelector('.nav-item[data-action="chat"]');
    if (btn) btn.click();
  });

  window.JarvisAgent = {
    cancel() { if (ctrl) ctrl.abort(); },
    getOptions() { return { fullAccess: fullEl.checked, direct: directEl.checked }; },
    applySettings(s) {
      let stored = null;
      try { stored = localStorage.getItem(OPTS_KEY); } catch (_) {}
      if (stored === null) {
        if (typeof s?.agentFullAccess === 'boolean') fullEl.checked = s.agentFullAccess;
        if (typeof s?.agentDirect === 'boolean') directEl.checked = s.agentDirect;
        saveOptions();
      }
      try {
        if (localStorage.getItem('jarvis.agent.chat.v1') === null && typeof s?.agentEnabled === 'boolean') {
          localStorage.setItem('jarvis.agent.chat.v1', s.agentEnabled ? 'on' : 'off');
        }
      } catch (_) {}
    },
    show(open, allowed) {
      enabled = Boolean(open && allowed);
      $('agent').hidden = !open;
      runBtn.disabled = !enabled;
      if (!open) { if (ctrl) ctrl.abort(); return; }
      window.scrollTo(0, 0);
      tell(enabled ? (fullEl.checked ? 'Готов. Полный доступ включён: агент может управлять ПК.' : 'Готов. Без полного доступа агент может только смотреть и читать.') : 'Сначала выбери локальную Qwen 3.5 4B или 9B в настройках модели.');
    },
  };
})();
