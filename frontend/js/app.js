const API = '/api';

function progressKey(slug) {
  return `gbf-progress-${slug}`;
}

function loadProgress(slug) {
  try {
    return JSON.parse(localStorage.getItem(progressKey(slug)) || '{}');
  } catch {
    return {};
  }
}

function saveProgress(slug, data) {
  localStorage.setItem(progressKey(slug), JSON.stringify(data));
}

async function fetchJSON(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

function difficultyClass(diff) {
  if (diff === '극한') return 'diff-extreme';
  return 'diff-easy';
}

async function loadGuideList(category) {
  const el = document.getElementById('guide-list');
  try {
    const guides = await fetchJSON(`${API}/guides?category=${category}`);
    if (!guides.length) {
      el.innerHTML = '<p class="loading">등록된 공략이 없습니다.</p>';
      return;
    }
    el.innerHTML = guides.map(g => `
      <a href="/guide.html?slug=${g.slug}" class="guide-card">
        <h2>${esc(g.title)}</h2>
        ${g.title_ja ? `<div class="title-ja">${esc(g.title_ja)}</div>` : ''}
        <p>${esc(g.description)}</p>
        <div class="badges">
          <span class="badge ${difficultyClass(g.difficulty)}">${esc(g.difficulty)}</span>
          ${g.hp_total && g.hp_total !== '-' ? `<span class="badge">HP ${esc(g.hp_total)}</span>` : ''}
          ${g.time_limit && g.time_limit !== '-' ? `<span class="badge">⏱ ${esc(g.time_limit)}</span>` : ''}
        </div>
      </a>
    `).join('');
  } catch (e) {
    el.innerHTML = `<p class="loading">불러오기 실패: ${esc(e.message)}</p>`;
  }
}

async function loadGuideDetail(slug) {
  const el = document.getElementById('guide-page');
  try {
    const data = await fetchJSON(`${API}/guides/${slug}`);
    document.title = `${data.guide.title} — GBF 공략`;
    renderGuideDetail(el, slug, data);
  } catch (e) {
    el.innerHTML = `<p class="loading">불러오기 실패: ${esc(e.message)}</p>`;
  }
}

function renderGuideDetail(el, slug, data) {
  const { guide, phases, steps, prep_items } = data;
  const progress = loadProgress(slug);
  if (!progress.completedSteps) progress.completedSteps = {};
  if (!progress.completedPrep) progress.completedPrep = {};
  if (progress.activePhase == null) progress.activePhase = phases[0]?.id;

  const stepsByPhase = {};
  steps.forEach(s => {
    if (!stepsByPhase[s.phase_id]) stepsByPhase[s.phase_id] = [];
    stepsByPhase[s.phase_id].push(s);
  });

  const totalSteps = steps.length;
  const doneCount = Object.values(progress.completedSteps).filter(Boolean).length;

  el.innerHTML = `
    <div class="guide-header">
      <a href="/" class="nav-link">← 목록으로</a>
      <h1>${esc(guide.title)}</h1>
      ${guide.title_ja ? `<div class="title-ja" style="color:var(--muted);font-size:.9rem">${esc(guide.title_ja)}</div>` : ''}
      <div class="meta">
        <span>난이도: <strong>${esc(guide.difficulty)}</strong></span>
        ${guide.hp_total !== '-' ? `<span>HP: ${esc(guide.hp_total)}</span>` : ''}
        ${guide.time_limit !== '-' ? `<span>제한: ${esc(guide.time_limit)}</span>` : ''}
      </div>
      <p style="color:var(--muted);font-size:.9rem">${esc(guide.description)}</p>
      ${guide.unlock_req ? `<p style="font-size:.85rem;margin-top:.5rem">해금: ${esc(guide.unlock_req)}</p>` : ''}
      ${guide.notes ? `<div class="notes">${esc(guide.notes)}</div>` : ''}
    </div>

    ${prep_items.length ? `
    <section class="prep-section">
      <h2>📋 사전 준비</h2>
      <ul class="prep-list" id="prep-list">
        ${prep_items.map(p => {
          const done = progress.completedPrep[p.id];
          return `<li>
            <input type="checkbox" data-prep-id="${p.id}" ${done ? 'checked' : ''}>
            <div class="${done ? 'done' : ''}">
              <strong>${esc(p.title)}</strong>
              ${p.description ? `<div style="font-size:.8rem;color:var(--muted)">${esc(p.description)}</div>` : ''}
            </div>
          </li>`;
        }).join('')}
      </ul>
    </section>` : ''}

    <section class="runner-section">
      <h2>⚔ 행동표 실행</h2>
      <div class="progress-label">
        <span>진행률</span>
        <span id="progress-text">${doneCount} / ${totalSteps}</span>
      </div>
      <div class="progress-bar-wrap">
        <div class="progress-bar" id="progress-bar" style="width:${totalSteps ? (doneCount/totalSteps*100) : 0}%"></div>
      </div>

      <div class="runner-controls">
        <button class="btn btn-primary" id="btn-next">다음 단계로</button>
        <button class="btn" id="btn-reset-phase">현재 구간 초기화</button>
        <button class="btn btn-danger" id="btn-reset-all">전체 초기화</button>
      </div>

      <div class="phase-tabs" id="phase-tabs">
        ${phases.map(ph => {
          const phSteps = stepsByPhase[ph.id] || [];
          const phDone = phSteps.every(s => progress.completedSteps[s.id]);
          return `<button class="phase-tab ${ph.id === progress.activePhase ? 'active' : ''} ${phDone ? 'done' : ''}"
            data-phase-id="${ph.id}">${esc(ph.hp_range)}</button>`;
        }).join('')}
      </div>

      <div id="phase-content"></div>
    </section>
  `;

  function renderPhase(phaseId) {
    const phase = phases.find(p => p.id === phaseId);
    const phSteps = stepsByPhase[phaseId] || [];
    const container = document.getElementById('phase-content');
    if (!phase) { container.innerHTML = ''; return; }

    const firstIncomplete = phSteps.find(s => !progress.completedSteps[s.id]);

    container.innerHTML = `
      <h3 style="margin-bottom:.5rem">${esc(phase.name)}</h3>
      ${phase.summary ? `<div class="phase-summary">${esc(phase.summary)}</div>` : ''}
      <table class="action-table">
        <thead>
          <tr>
            <th style="width:40px">✓</th>
            <th>트리거</th>
            <th>예조</th>
            <th>해제 조건</th>
            <th>플레이어 행동</th>
            <th>메모</th>
          </tr>
        </thead>
        <tbody>
          ${phSteps.map(s => {
            const done = progress.completedSteps[s.id];
            const current = !done && firstIncomplete && firstIncomplete.id === s.id;
            return `<tr class="${done ? 'done' : ''} ${current ? 'current' : ''} ${s.is_critical ? 'critical' : ''}" data-step-id="${s.id}">
              <td data-label="완료">
                <input type="checkbox" class="step-check" data-step-id="${s.id}" ${done ? 'checked' : ''}>
              </td>
              <td data-label="트리거">${esc(s.trigger_label)}</td>
              <td data-label="예조">${s.omen_name ? `<span class="omen">${esc(s.omen_name)}</span>` : '—'}</td>
              <td data-label="해제 조건"><span class="clear-cond">${esc(s.clear_condition)}</span></td>
              <td data-label="행동">${esc(s.player_action)}</td>
              <td data-label="메모" class="notes-cell">${s.notes ? esc(s.notes) : '—'}</td>
            </tr>`;
          }).join('')}
        </tbody>
      </table>
    `;

    container.querySelectorAll('.step-check').forEach(cb => {
      cb.addEventListener('change', e => {
        const id = e.target.dataset.stepId;
        progress.completedSteps[id] = e.target.checked;
        saveProgress(slug, progress);
        updateUI();
      });
    });
  }

  function updateUI() {
    const done = Object.values(progress.completedSteps).filter(Boolean).length;
    document.getElementById('progress-text').textContent = `${done} / ${totalSteps}`;
    document.getElementById('progress-bar').style.width = `${totalSteps ? (done/totalSteps*100) : 0}%`;

    document.querySelectorAll('.phase-tab').forEach(tab => {
      const pid = Number(tab.dataset.phaseId);
      const phSteps = stepsByPhase[pid] || [];
      const phDone = phSteps.every(s => progress.completedSteps[s.id]);
      tab.classList.toggle('done', phDone);
      tab.classList.toggle('active', pid === progress.activePhase);
    });

    renderPhase(progress.activePhase);
  }

  document.getElementById('phase-tabs').addEventListener('click', e => {
    const tab = e.target.closest('.phase-tab');
    if (!tab) return;
    progress.activePhase = Number(tab.dataset.phaseId);
    saveProgress(slug, progress);
    updateUI();
  });

  document.getElementById('btn-next')?.addEventListener('click', () => {
    const allOrdered = phases.flatMap(ph => stepsByPhase[ph.id] || []);
    const next = allOrdered.find(s => !progress.completedSteps[s.id]);
    if (next) {
      progress.completedSteps[next.id] = true;
      progress.activePhase = next.phase_id;
      saveProgress(slug, progress);
      updateUI();
      const row = document.querySelector(`tr[data-step-id="${next.id}"]`);
      row?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
  });

  document.getElementById('btn-reset-phase')?.addEventListener('click', () => {
    const phSteps = stepsByPhase[progress.activePhase] || [];
    phSteps.forEach(s => delete progress.completedSteps[s.id]);
    saveProgress(slug, progress);
    updateUI();
  });

  document.getElementById('btn-reset-all')?.addEventListener('click', () => {
    if (!confirm('전체 진행을 초기화할까요?')) return;
    progress.completedSteps = {};
    progress.completedPrep = {};
    saveProgress(slug, progress);
    location.reload();
  });

  document.getElementById('prep-list')?.addEventListener('change', e => {
    if (!e.target.dataset.prepId) return;
    progress.completedPrep[e.target.dataset.prepId] = e.target.checked;
    saveProgress(slug, progress);
    const li = e.target.closest('li');
    li.querySelector('div').classList.toggle('done', e.target.checked);
  });

  updateUI();
}

function esc(s) {
  const d = document.createElement('div');
  d.textContent = s || '';
  return d.innerHTML;
}
