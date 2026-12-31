(() => {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const els = {
    prompt: $('prompt'), sendBtn: $('sendBtn'), micBtn: $('micBtn'), messages: $('messages'), empty: $('empty'),
    orbWrap: $('orbWrap'), orbCanvas: $('orbCanvas'), orbLabel: $('orbLabel'), apiDot: $('apiDot'), apiStatus: $('apiStatus'),
    sideDot: $('sideDot'), sideCore: $('sideCore'), sideModel: $('sideModel'), clock: $('clock'), greeting: $('greeting'),
    modal: $('settingsModal'), provider: $('provider'), baseUrl: $('baseUrl'), apiKey: $('apiKey'), model: $('model'), modelPresets: $('modelPresets'),
    temperature: $('temperature'), tempVal: $('tempVal'), displayName: $('displayName'), systemPrompt: $('systemPrompt'),
    autoSpeak: $('autoSpeak'), testResult: $('testResult'), toast: $('toast'), speakBtn: $('speakBtn'),
    clearBtn: $('clearBtn'), openSettings: $('openSettings'), closeSettings: $('closeSettings'), cancelSettings: $('cancelSettings'),
    saveSettings: $('saveSettings'), testBtn: $('testBtn'), toggleKey: $('toggleKey'), footerPath: $('footerPath'),
    agentChatToggle: $('agentChatToggle')
  };

  const PROVIDERS = {
    deepseek: { baseUrl: 'https://api.deepseek.com/v1', model: 'deepseek-chat' },
    'qwen-local': { baseUrl: 'http://127.0.0.1:11434/v1', model: 'qwen3.5:9b' },
    qwen: { baseUrl: 'https://dashscope-intl.aliyuncs.com/compatible-mode/v1', model: 'qwen3-max' },
    openai: { baseUrl: 'https://api.openai.com/v1', model: 'gpt-4o-mini' },
    openrouter: { baseUrl: 'https://openrouter.ai/api/v1', model: 'openai/gpt-4o-mini' },
    ollama: { baseUrl: 'http://127.0.0.1:11434/v1', model: 'qwen3.5:4b' },
    custom: { baseUrl: '', model: '' }
  };
  const STORE_KEY = 'jarvis.visualcore.messages.v1';
  const AGENT_CHAT_KEY = 'jarvis.agent.chat.v1';
  const localSelect = $('localModel');
  const presetButtons = [...els.modelPresets.querySelectorAll('[data-model]')];
  const localMode = () => ['qwen-local', 'ollama'].includes(els.provider.value);
  const localServer = url => /^http:\/\/(127\.0\.0\.1|localhost):11434\/v1\/*$/i.test(url || '');
  const agentChatEnabled = () => { try { return localStorage.getItem(AGENT_CHAT_KEY) !== 'off'; } catch (_) { return true; } };
  const updateAgentChatToggle = () => { if (els.agentChatToggle) els.agentChatToggle.textContent = 'Агент: ' + (agentChatEnabled() ? 'вкл.' : 'выкл.'); };
  let checkId = 0;
  let settings = null;
  let messages = [];
  let busy = false;
  let abortCtrl = null;
  let orb = null;
  let orbParams = null;
  let orbState = 'idle';
  let orbStateSince = 0;
  let lastOrbT = 0;
  let mode = 'idle';
  let recognition = null;
  let recording = false;
  let toastTimer = null;
  let modeBeforeSpeak = 'idle';
  let historySaveTimer = null;

  function toast(text) {
    els.toast.textContent = text;
    els.toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { els.toast.hidden = true; }, 4200);
  }

  function escapeHtml(s) {
    return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  }

  function formatText(text) {
    const parts = String(text || '').split(/```/);
    return parts.map((part, i) => {
      if (i % 2 === 1) {
        const cleaned = part.replace(/^[A-Za-z0-9_+-]*\n/, '');
        return '<pre><code>' + escapeHtml(cleaned) + '</code></pre>';
      }
      return escapeHtml(part)
        .replace(/`([^`\n]+)`/g, '<code>$1</code>')
        .replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>')
        .replace(/\n/g, '<br>');
    }).join('');
  }

  function scrollMessages() {
    els.messages.scrollTop = els.messages.scrollHeight;
  }

  function renderMessages() {
    els.messages.innerHTML = '';
    if (!messages.length) {
      els.messages.appendChild(els.empty);
      els.empty.hidden = false;
      return;
    }
    els.empty.hidden = true;
    for (const m of messages) {
      const row = document.createElement('div');
      row.className = 'msg ' + (m.role === 'user' ? 'user' : 'assistant');
      const avatar = document.createElement('div');
      avatar.className = 'msg-avatar';
      avatar.textContent = m.role === 'user' ? 'ВЫ' : 'J';
      const bubble = document.createElement('div');
      bubble.className = 'bubble' + (m.error ? ' error' : '');
      bubble.innerHTML = formatText(m.content || '');
      row.appendChild(avatar);
      row.appendChild(bubble);
      els.messages.appendChild(row);
    }
    scrollMessages();
  }

  function saveMessages() {
    try {
      localStorage.setItem(STORE_KEY, JSON.stringify(messages.slice(-80)));
    } catch (_) {}
    clearTimeout(historySaveTimer);
    historySaveTimer = setTimeout(() => {
      const payload = messages.slice(-500).map((m) => ({ role: m.role, content: m.content }));
      fetch('/api/history', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ messages: payload }) }).catch(() => {});
    }, 350);
  }

  function loadMessages() {
    try {
      const raw = localStorage.getItem(STORE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed)) messages = parsed.filter((m) => m && typeof m.content === 'string');
      }
    } catch (_) {}
  }

  async function loadServerHistory() {
    try {
      const res = await fetch('/api/history');
      if (!res.ok) return;
      const data = await res.json();
      const server = Array.isArray(data.messages) ? data.messages.filter((m) => m && typeof m.content === 'string' && (m.role === 'user' || m.role === 'assistant')) : [];
      if (server.length) {
        messages = server;
        try { localStorage.setItem(STORE_KEY, JSON.stringify(messages.slice(-80))); } catch (_) {}
      } else if (messages.length) {
        saveMessages();
      }
    } catch (_) {}
  }

  function addMessage(role, content, extra = {}) {
    messages.push(Object.assign({ role, content }, extra));
    saveMessages();
    renderMessages();
  }

  function setMode(next) {
    mode = next;
    els.orbWrap.dataset.mode = next;
    els.orbLabel.textContent = next === 'speaking' ? 'Говорю' : next === 'listening' ? 'Слушаю' : next === 'thinking' ? 'Думаю' : 'Ядро активно';
  }

  function updateClock() {
    const now = new Date();
    els.clock.textContent = now.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
    const hour = now.getHours();
    const part = hour >= 5 && hour < 12 ? 'Доброе утро' : hour >= 12 && hour < 18 ? 'Добрый день' : hour >= 18 && hour < 23 ? 'Добрый вечер' : 'Доброй ночи';
    const name = settings && settings.displayName ? settings.displayName : 'сэр';
    els.greeting.textContent = part + ', ' + name + '.';
  }

  function updateApiStatus() {
    if (!settings) {
      els.apiStatus.textContent = 'Локальное ядро недоступно';
      els.apiDot.className = 'dot err';
      els.sideDot.className = 'dot err';
      return;
    }
    const local = localServer(settings.baseUrl);
    els.sideCore.textContent = local ? 'Локальная модель' : 'Внешняя модель';
    els.footerPath.textContent = local ? 'Обработка текста на этом компьютере' : 'Модель подключена через выбранный сервер';
    const ready = !!(settings.apiKey && settings.apiKey.trim()) || local;
    els.apiStatus.textContent = local ? 'На этом ПК · ' + settings.model :
      ready ? 'Выбрана модель ' + settings.model : 'Открой «Настройки модели» для подключения';
    els.apiDot.className = 'dot' + (ready ? '' : ' warn');
    els.sideDot.className = 'dot' + (ready ? '' : ' warn');
    els.sideModel.textContent = settings.model || 'модель не задана';
  }

  function updateSpeakButton() {
    const on = !!(settings && settings.autoSpeak);
    els.speakBtn.textContent = 'Озвучка: ' + (on ? 'вкл.' : 'выкл.');
    els.speakBtn.classList.toggle('is-on', on);
  }

  // Earlier builds proposed llama3.1 even on machines with only Qwen installed.
  // Leave real Llama installations and manually configured providers alone.
  async function recoverOldPreset() {
    if (!localServer(settings.baseUrl) || settings.model !== 'llama3.1') return;
    const previous = settings;
    try {
      const probe = await fetch('/api/test', {method: 'POST', headers: {'Content-Type':'application/json'},
        body: JSON.stringify({local: true, model: previous.model})});
      const data = await probe.json();
      if (data.ok || !Array.isArray(data.models) || previous !== settings || !els.modal.hidden) return;
      const model = presetButtons.map(btn => btn.dataset.model).find(name => data.models.includes(name));
      if (!model) return;
      const {temperature, systemPrompt, displayName, autoSpeak} = previous;
      const saved = await fetch('/api/settings', {method: 'POST', headers: {'Content-Type':'application/json'},
        body: JSON.stringify({local: true, model, temperature, systemPrompt, displayName, autoSpeak})});
      if (!saved.ok || previous !== settings) return;
      settings = await saved.json();
      updateApiStatus();
      toast('Вместо отсутствующей llama3.1 выбрана ' + model);
    } catch (_) {
      // Leave the current selection intact when Ollama is unavailable.
    }
  }

  function initOrb() {
    try { window.__JarvisUltronOrb = window.UltronOrb; } catch (_) {}
    const api = window.__JarvisUltronOrb;
    const reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!api || !api.NeuralOrb || !api.OrbParams || !api.resolveOrbState || !els.orbCanvas || reduced) {
      els.orbWrap.classList.add('fallback');
      return;
    }
    try {
      orb = api.NeuralOrb.create(els.orbCanvas, 80000);
      orbParams = new api.OrbParams();
    } catch (_) {
      orb = null;
      els.orbWrap.classList.add('fallback');
      return;
    }
    const frame = (t) => {
      if (!orb) return;
      requestAnimationFrame(frame);
      if (orb.contextLost) { orb = null; els.orbWrap.classList.add('fallback'); return; }
      const phase = mode === 'listening' ? 'listening' : mode === 'thinking' ? 'thinking' : mode === 'speaking' ? 'speaking' : 'idle';
      const nextState = api.resolveOrbState({ phase, effort: 'easy', tools: phase === 'thinking' ? 1 : 0, wakeAt: -Infinity, doneAt: -Infinity, errorAt: -Infinity, now: t });
      if (nextState !== orbState) { orbState = nextState; orbStateSince = t; }
      const dt = lastOrbT ? Math.min(0.1, (t - lastOrbT) / 1000) : 0;
      lastOrbT = t;
      const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
      const edge = Math.max(180, Math.min(300, els.orbCanvas.clientWidth || 300));
      const px = Math.round(edge * dpr);
      if (els.orbCanvas.width !== px || els.orbCanvas.height !== px) { els.orbCanvas.width = px; els.orbCanvas.height = px; }
      const amp = mode === 'speaking' ? 0.5 + 0.25 * Math.abs(Math.sin(t / 130)) : 0;
      const listen = mode === 'listening' ? 0.35 + 0.3 * Math.abs(Math.sin(t / 170)) : 0;
      orb.render({ t: t / 1000, dt, params: orbParams.step(orbState, dt), stateAge: (t - orbStateSince) / 1000, amp, listen, sinceWake: Infinity, sinceDone: Infinity, accent: '#3ee6ff' });
    };
    requestAnimationFrame(frame);
  }

  function fillSettingsForm() {
    if (!settings) return;
    const known = Object.entries(PROVIDERS).find(([k, v]) => k !== 'custom' && settings.baseUrl.replace(/\/$/, '') === v.baseUrl);
    els.provider.value = localServer(settings.baseUrl)
      ? (settings.model.startsWith('qwen') ? 'qwen-local' : 'ollama') : known ? known[0] : 'custom';
    els.baseUrl.value = settings.baseUrl || '';
    els.model.value = settings.model || '';
    els.apiKey.value = settings.apiKey || '';
    els.temperature.value = String(settings.temperature != null ? settings.temperature : 0.7);
    els.tempVal.textContent = Number(els.temperature.value).toFixed(1);
    els.displayName.value = settings.displayName || '';
    els.systemPrompt.value = settings.systemPrompt || '';
    els.autoSpeak.checked = !!settings.autoSpeak;
    updateProvider();
  }

  function resetCheck() {
    checkId++;
    els.testResult.textContent = '';
    els.testResult.className = 'test-result';
    els.testBtn.disabled = false;
  }

  function updateProvider() {
    resetCheck();
    const local = localMode();
    $('settingsTitle').textContent = local ? 'Локальная модель' : 'Настройки модели';
    $('urlField').hidden = $('keyField').hidden = local;
    els.baseUrl.disabled = els.apiKey.disabled = els.toggleKey.disabled = local;
    els.apiKey.type = 'password';
    els.toggleKey.textContent = 'Показать';
    els.model.hidden = els.model.disabled = local;
    $('modelLabel').htmlFor = local ? 'localModel' : 'model';
    localSelect.hidden = !local;
    els.modelPresets.hidden = !local;
    els.testBtn.textContent = local ? 'Обновить список' : 'Проверить соединение';
    els.saveSettings.disabled = false;
    if (local) {
      els.baseUrl.value = els.apiKey.value = '';
      refreshLocalModels(els.model.value);
    }
  }

  function selectLocalModel() {
    els.model.value = localSelect.value;
    for (const btn of presetButtons) {
      btn.setAttribute('aria-pressed', String(btn.dataset.model === localSelect.value));
    }
    els.saveSettings.disabled = !localSelect.value;
  }

  async function refreshLocalModels(preferred) {
    const id = ++checkId;
    localSelect.replaceChildren(new Option('Ищу установленные модели…', ''));
    localSelect.disabled = els.saveSettings.disabled = els.testBtn.disabled = true;
    for (const btn of presetButtons) btn.disabled = true;
    els.testResult.textContent = '';
    try {
      const res = await fetch('/api/test', {method: 'POST', headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({local: true, model: preferred || PROVIDERS[els.provider.value].model})});
      const data = await res.json();
      if (id !== checkId) return;
      if (!res.ok || !Array.isArray(data.models)) throw new Error();
      const models = data.models.filter(name => !/[-:]cloud$/i.test(name));
      if (!models.length) {
        localSelect.replaceChildren(new Option('Нет установленных моделей', ''));
        els.testResult.className = 'test-result';
        els.testResult.textContent = 'Установи модель в Ollama и обнови список.';
        return;
      }
      localSelect.replaceChildren(...models.map(name => new Option(name, name)));
      localSelect.disabled = false;
      localSelect.value = [preferred, preferred + ':latest', PROVIDERS[els.provider.value].model,
        ...presetButtons.map(b => b.dataset.model)].find(name => models.includes(name)) || models[0];
      for (const btn of presetButtons) {
        btn.disabled = !models.includes(btn.dataset.model);
        btn.title = btn.disabled ? 'Модель не установлена' : btn.dataset.model;
      }
      selectLocalModel();
      if (preferred && ![preferred, preferred + ':latest'].includes(localSelect.value)) {
        els.testResult.className = 'test-result';
        els.testResult.textContent = 'Модель ' + preferred + ' не установлена. Выбери доступную модель и нажми «Сохранить».';
      }
    } catch (_) {
      if (id !== checkId) return;
      localSelect.replaceChildren(new Option('Список недоступен', ''));
      els.testResult.className = 'test-result err';
      els.testResult.textContent = 'Не удалось запустить Ollama. Проверь установку и обнови список.';
    } finally {
      if (id === checkId) els.testBtn.disabled = false;
    }
  }

  function formSettings() {
    const agentOptions = window.JarvisAgent?.getOptions?.() || { fullAccess: true, direct: true };
    return {
      ...(localMode() ? {local: true, model: localSelect.value} :
        {baseUrl: els.baseUrl.value.trim(), apiKey: els.apiKey.value.trim(), model: els.model.value.trim()}),
      temperature: Number(els.temperature.value),
      systemPrompt: els.systemPrompt.value.trim(),
      displayName: els.displayName.value.trim(),
      autoSpeak: els.autoSpeak.checked,
      agentFullAccess: !!agentOptions.fullAccess,
      agentDirect: !!agentOptions.direct,
      agentEnabled: agentChatEnabled()
    };
  }

  async function openSettings() {
    fillSettingsForm();
    els.modal.hidden = false;
    els.provider.focus();
  }

  function closeSettings() { resetCheck(); els.modal.hidden = true; els.apiKey.value = ''; }

  async function saveSettings() {
    const payload = formSettings();
    els.saveSettings.disabled = true;
    try {
      const res = await fetch('/api/settings', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload) });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || ('HTTP ' + res.status));
      settings = data;
      if (!$('pc').hidden) window.JarvisPC.show(true, settings.local && ['qwen3.5:4b','qwen3.5:9b'].includes(settings.model));
      updateApiStatus();
      updateSpeakButton();
      updateClock();
      closeSettings();
      toast('Настройки сохранены');
    } catch (e) {
      els.testResult.className = 'test-result err';
      els.testResult.textContent = 'Ошибка сохранения: ' + e.message;
    } finally {
      els.saveSettings.disabled = false;
    }
  }

  async function testConnection() {
    if (localMode()) return refreshLocalModels(localSelect.value || els.model.value);
    const id = ++checkId;
    els.testBtn.disabled = true;
    els.testResult.className = 'test-result';
    els.testResult.textContent = 'Проверяю соединение…';
    try {
      const res = await fetch('/api/test', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(formSettings()) });
      const data = await res.json();
      if (id !== checkId) return;
      if (data.ok) {
        els.testResult.className = 'test-result ok';
        let msg = '✓ ' + (data.message || 'Соединение установлено');
        if (Array.isArray(data.models) && data.models.length) msg += ' · моделей: ' + data.models.length + ' (' + data.models.slice(0, 5).join(', ') + ')';
        els.testResult.textContent = msg;
      } else {
        els.testResult.className = 'test-result err';
        els.testResult.textContent = '✕ ' + (data.message || 'Нет связи');
      }
    } catch (e) {
      if (id !== checkId) return;
      els.testResult.className = 'test-result err';
      els.testResult.textContent = '✕ ' + e.message;
    } finally {
      if (id === checkId) els.testBtn.disabled = false;
    }
  }

  function speak(text) {
    if (!('speechSynthesis' in window)) return;
    try {
      window.speechSynthesis.cancel();
      const clean = String(text || '').replace(/```[\s\S]*?```/g, ' Код в ответе. ').replace(/[#*_`>]/g, '').slice(0, 2500);
      if (!clean.trim()) return;
      const u = new SpeechSynthesisUtterance(clean);
      u.lang = 'ru-RU';
      const voice = window.speechSynthesis.getVoices().find((v) => /^ru/i.test(v.lang));
      if (voice) u.voice = voice;
      modeBeforeSpeak = mode;
      setMode('speaking');
      u.onend = () => { setMode('idle'); };
      u.onerror = () => { setMode('idle'); };
      window.speechSynthesis.speak(u);
    } catch (_) {}
  }

  function setBusy(value) {
    busy = value;
    els.sendBtn.textContent = value ? 'Остановить' : 'Отправить';
    els.sendBtn.classList.toggle('is-stop', value);
    els.prompt.disabled = value;
    els.micBtn.disabled = value || !recognition;
  }

  async function consumeAgentStream(res, assistant, stats, paint) {
    if (!res.body) throw new Error('Нет потока ответа агента');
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
        let ev;
        try { ev = JSON.parse(line.slice(5).trim()); } catch (_) { continue; }
        if (ev.type === 'error') throw new Error(ev.error || 'Ошибка агента');
        if (ev.type === 'step') {
          const args = ev.args && Object.keys(ev.args).length ? ' ' + JSON.stringify(ev.args) : '';
          assistant.content += (assistant.content ? '\n\n' : '') + 'Шаг ' + ev.step + ': ' + ev.tool + args;
          stats.first ??= performance.now();
          paint(false);
        } else if (ev.type === 'tool') {
          const result = String(ev.result || '').replace(/\s+/g, ' ').slice(0, 280);
          if (result) assistant.content += '\n↳ ' + result;
          if (ev.image) assistant.content += '\n↳ [снимок экрана отправлен модели]';
          paint(false);
        } else if (ev.type === 'final') {
          assistant.content += (assistant.content ? '\n\n' : '') + (ev.answer || '');
          paint(true);
        }
      }
    }
    paint(true);
  }

  async function send(text) {
    const content = String(text || '').trim();
    if (!content || busy || els.sendBtn.disabled) return;
    if (!settings) { toast('Сначала настрой API'); openSettings(); return; }
    const local = /^https?:\/\/(localhost|127\.0\.0\.1)(?::\d+)?(?:\/|$)/i.test(settings.baseUrl || '');
    if (!settings.apiKey && !local) { toast('Добавь ключ в настройках модели'); openSettings(); return; }
    addMessage('user', content);
    els.prompt.value = '';
    autoGrow();
    const assistant = { role: 'assistant', content: '' };
    messages.push(assistant);
    saveMessages();
    renderMessages();
    setBusy(true);
    const stats = window.JarvisDiagnostics.start(settings.model, localServer(settings.baseUrl));
    setMode('thinking');
    abortCtrl = new AbortController();
    const history = messages.slice(0, -1).filter((m) => !m.error).map((m) => ({ role: m.role, content: m.content }));
    const localQwen = localServer(settings.baseUrl) && ['qwen3.5:4b', 'qwen3.5:9b'].includes(settings.model);
    const useAgent = localQwen && agentChatEnabled();
    const agentOpts = window.JarvisAgent?.getOptions?.() || { fullAccess: true, direct: true };
    let lastUpdate = 0;
    const paint = (force) => {
      const now = performance.now();
      if (!force && now - lastUpdate < 40) return;
      lastUpdate = now;
      const bubbles = els.messages.querySelectorAll('.msg.assistant .bubble');
      const b = bubbles[bubbles.length - 1];
      if (b) { b.classList.add('typing'); b.innerHTML = formatText(assistant.content); scrollMessages(); }
    };
    try {
      const res = useAgent
        ? await fetch('/api/agent/run', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', 'X-Jarvis-Agent': 'interactive' },
            body: JSON.stringify({ task: content, fullAccess: !!agentOpts.fullAccess, direct: !!agentOpts.direct, history: history.slice(-6) }),
            signal: abortCtrl.signal,
          })
        : await fetch('/api/chat', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ messages: history, stream: true, metrics: true }), signal: abortCtrl.signal });
      if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        throw new Error(data.error || data.message || ('HTTP ' + res.status));
      }
      const ctype = (res.headers.get('content-type') || '').toLowerCase();
      if (useAgent) {
        await consumeAgentStream(res, assistant, stats, paint);
        if (!assistant.content) assistant.content = '(пустой ответ)';
      } else if (ctype.includes('text/event-stream') && res.body) {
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
            const payload = line.slice(5).trim();
            if (!payload || payload === '[DONE]') continue;
            try {
              const obj = JSON.parse(payload);
              if (obj.timings) stats.timings = obj.timings;
              if (obj.error) throw new Error(obj.error.message || String(obj.error));
              const delta = obj.choices && obj.choices[0] && obj.choices[0].delta ? obj.choices[0].delta.content : '';
              const message = obj.choices && obj.choices[0] && obj.choices[0].message ? obj.choices[0].message.content : '';
              const chunk = delta || message || '';
              if (chunk) { stats.first ??= performance.now(); assistant.content += chunk; paint(false); }
            } catch (parseErr) {
              if (parseErr && /^Error/.test(String(parseErr))) throw parseErr;
            }
          }
        }
        paint(true);
      } else {
        const data = await res.json();
        if (data.error) throw new Error(data.error.message || data.error);
        const choice = data.choices && data.choices[0];
        assistant.content = (choice && ((choice.message && choice.message.content) || choice.text)) || data.content || '';
        if (assistant.content) stats.first = performance.now();
        paint(true);
      }
      if (!assistant.content) assistant.content = '(пустой ответ)';
    } catch (e) {
      if (e && e.name === 'AbortError') {
        if (!assistant.content) assistant.content = 'Остановлено.';
      } else {
        assistant.content = localServer(settings.baseUrl) && /not found|не установлена/i.test(e.message)
          ? 'Модель не установлена. Открой «Настройки модели» и выбери доступную модель.'
          : localServer(settings.baseUrl) && /Нет связи с API/.test(e.message)
            ? 'Ollama недоступна. Проверь установку и обнови список моделей.'
            : 'Ошибка: ' + (e && e.message ? e.message : 'неизвестная ошибка');
        assistant.error = true;
      }
    } finally {
      window.JarvisDiagnostics.finish(assistant.error ? 'Ошибка' : abortCtrl.signal.aborted ? 'Остановлено' : 'Готово');
      setBusy(false);
      abortCtrl = null;
      setMode('idle');
      saveMessages();
      renderMessages();
      const last = messages[messages.length - 1];
      if (last && !last.error && last.role === 'assistant' && settings.autoSpeak) speak(last.content);
    }
  }

  function clearChat() {
    if (!messages.length) return;
    if (!confirm('Очистить историю диалога?')) return;
    messages = [];
    saveMessages();
    fetch('/api/history', { method: 'DELETE' }).catch(() => {});
    renderMessages();
    toast('Диалог очищен');
  }

  function autoGrow() {
    els.prompt.style.height = 'auto';
    els.prompt.style.height = Math.min(140, Math.max(46, els.prompt.scrollHeight)) + 'px';
  }

  function setupRecognition() {
    const SR = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SR) { els.micBtn.disabled = true; els.micBtn.title = 'Голосовой ввод не поддерживается этим браузером'; return; }
    recognition = new SR();
    recognition.lang = 'ru-RU';
    recognition.interimResults = false;
    recognition.maxAlternatives = 1;
    recognition.onstart = () => { recording = true; els.micBtn.classList.add('recording'); setMode('listening'); };
    recognition.onend = () => { recording = false; els.micBtn.classList.remove('recording'); setMode('idle'); };
    recognition.onerror = (e) => { recording = false; els.micBtn.classList.remove('recording'); setMode('idle'); toast('Голосовой ввод: ' + (e.error || 'ошибка')); };
    recognition.onresult = (e) => {
      const text = Array.from(e.results).map((r) => r[0].transcript).join(' ').trim();
      if (text) { els.prompt.value = (els.prompt.value ? els.prompt.value + ' ' : '') + text; autoGrow(); els.prompt.focus(); }
    };
  }

  function toggleMic() {
    if (!recognition) { toast('Голосовой ввод недоступен'); return; }
    if (recording) { try { recognition.stop(); } catch (_) {} return; }
    try { recognition.start(); } catch (e) { toast('Не удалось включить микрофон: ' + e.message); }
  }

  function bindEvents() {
    els.sendBtn.addEventListener('click', () => {
      if (busy) { if (abortCtrl) abortCtrl.abort(); return; }
      send(els.prompt.value);
    });
    els.prompt.addEventListener('input', autoGrow);
    els.prompt.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); if (!busy) send(els.prompt.value); }
    });
    els.micBtn.addEventListener('click', toggleMic);
    els.clearBtn.addEventListener('click', clearChat);
    els.speakBtn.addEventListener('click', async () => {
      if (!settings) return;
      settings.autoSpeak = !settings.autoSpeak;
      updateSpeakButton();
      try { await fetch('/api/settings', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(settings) }); } catch (_) {}
    });
    els.agentChatToggle?.addEventListener('click', () => {
      const next = agentChatEnabled() ? 'off' : 'on';
      try { localStorage.setItem(AGENT_CHAT_KEY, next); } catch (_) {}
      updateAgentChatToggle();
      toast(next === 'on' ? 'Агентный режим в чате включён' : 'Агентный режим в чате выключен');
    });
    els.openSettings.addEventListener('click', openSettings);
    els.closeSettings.addEventListener('click', closeSettings);
    els.cancelSettings.addEventListener('click', closeSettings);
    els.saveSettings.addEventListener('click', saveSettings);
    els.testBtn.addEventListener('click', testConnection);
    els.toggleKey.addEventListener('click', () => {
      const hidden = els.apiKey.type === 'password';
      els.apiKey.type = hidden ? 'text' : 'password';
      els.toggleKey.textContent = hidden ? 'Скрыть' : 'Показать';
    });
    els.provider.addEventListener('change', () => {
      const p = PROVIDERS[els.provider.value];
      const same = settings && settings.baseUrl === p.baseUrl;
      els.baseUrl.value = p.baseUrl;
      els.model.value = same ? settings.model : p.model;
      els.apiKey.value = same ? settings.apiKey || '' : '';
      updateProvider();
    });
    els.baseUrl.addEventListener('input', () => { els.apiKey.value = ''; resetCheck(); });
    localSelect.addEventListener('change', selectLocalModel);
    for (const btn of presetButtons) {
      btn.addEventListener('click', () => {
        localSelect.value = btn.dataset.model;
        selectLocalModel();
      });
    }
    els.temperature.addEventListener('input', () => { els.tempVal.textContent = Number(els.temperature.value).toFixed(1); });
    els.modal.addEventListener('click', (e) => { if (e.target === els.modal) closeSettings(); });
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !els.modal.hidden) closeSettings(); });
    document.querySelectorAll('.side-chip,.chip').forEach((btn) => {
      btn.addEventListener('click', () => {
        const text = btn.dataset.prompt || '';
        if (btn.classList.contains('chip')) { send(text); }
        else { els.prompt.value = text; autoGrow(); els.prompt.focus(); }
      });
    });
    document.querySelectorAll('.nav-item').forEach((btn) => {
      btn.addEventListener('click', () => {
        const action = btn.dataset.action;
        if (['top','chat','diagnostics','pc','agent'].includes(action)) {
          window.JarvisDiagnostics.show(action === 'diagnostics');
          window.JarvisPC.show(action === 'pc', settings?.local && ['qwen3.5:4b','qwen3.5:9b'].includes(settings?.model));
          window.JarvisAgent?.show(action === 'agent', settings?.local && ['qwen3.5:4b','qwen3.5:9b'].includes(settings?.model));
          $('dashboard').hidden = action === 'diagnostics' || action === 'pc' || action === 'agent';
        }
        if (action === 'top') window.scrollTo({ top: 0, behavior: 'smooth' });
        if (action === 'chat') $('chatPanel').scrollIntoView({ behavior: 'smooth', block: 'start' });
        if (action === 'settings') { window.JarvisPC.cancel(); window.JarvisAgent?.cancel(); openSettings(); }
        if (action === 'clear') clearChat();
        if (action === 'settings' || action === 'clear') return;
        document.querySelectorAll('.nav-item').forEach((b) => b.classList.toggle('active', b === btn));
      });
    });
  }

  async function boot() {
    loadMessages();
    await loadServerHistory();
    bindEvents();
    updateAgentChatToggle();
    setupRecognition();
    updateClock();
    setInterval(updateClock, 1000);
    try {
      const res = await fetch('/api/settings');
      if (!res.ok) throw new Error('HTTP ' + res.status);
      settings = await res.json();
      window.JarvisAgent?.applySettings?.(settings);
      updateAgentChatToggle();
      updateApiStatus();
      updateSpeakButton();
      updateClock();
      if (settings.model === 'llama3.1' && localServer(settings.baseUrl)) {
        els.sendBtn.disabled = true;
        try { await recoverOldPreset(); } finally { els.sendBtn.disabled = false; }
      }
    } catch (e) {
      settings = null;
      updateApiStatus();
      toast('Локальное ядро недоступно: ' + e.message);
    }
    renderMessages();
    setMode('idle');
    setTimeout(initOrb, 80);
  }

  boot();
})();
