/* Windows 95 Minesweeper (winmine.exe) - pure logic + DOM renderer.
   Zero dependencies, zero inline style attributes (CSP style-src safe). */

(root => {
  const DIFFICULTIES = {
    beginner: { rows: 9, cols: 9, mines: 10, label: 'Beginner' },
    intermediate: { rows: 16, cols: 16, mines: 40, label: 'Intermediate' },
    expert: { rows: 16, cols: 30, mines: 99, label: 'Expert' },
  };

  const neighborsOf = (index, rows, cols) => {
    const r = Math.floor(index / cols);
    const c = index % cols;
    const out = [];
    for (let dr = -1; dr <= 1; dr += 1) {
      for (let dc = -1; dc <= 1; dc += 1) {
        if (dr === 0 && dc === 0) continue;
        const nr = r + dr;
        const nc = c + dc;
        if (nr >= 0 && nr < rows && nc >= 0 && nc < cols) {
          out.push(nr * cols + nc);
        }
      }
    }
    return out;
  };

  const recomputeAdjacency = state => {
    const { rows, cols, cells } = state;
    for (let i = 0; i < cells.length; i += 1) {
      if (cells[i].mine) {
        cells[i].adjacent = -1;
        continue;
      }
      let count = 0;
      for (const n of neighborsOf(i, rows, cols)) {
        if (cells[n].mine) count += 1;
      }
      cells[i].adjacent = count;
    }
  };

  const createEmptyCells = count =>
    Array.from({ length: count }, () => ({
      mine: false,
      adjacent: 0,
      state: 'hidden',
    }));

  const createGame = (difficulty = 'beginner') => {
    const spec = DIFFICULTIES[difficulty] || DIFFICULTIES.beginner;
    return {
      difficulty: DIFFICULTIES[difficulty] ? difficulty : 'beginner',
      rows: spec.rows,
      cols: spec.cols,
      mines: spec.mines,
      cells: createEmptyCells(spec.rows * spec.cols),
      status: 'ready',
      flags: 0,
      revealed: 0,
      firstClickDone: false,
      explodedIndex: -1,
    };
  };

  const createCustomGame = (rows, cols, mineIndices) => {
    const cells = createEmptyCells(rows * cols);
    let placed = 0;
    for (const idx of mineIndices) {
      if (idx >= 0 && idx < cells.length && !cells[idx].mine) {
        cells[idx].mine = true;
        placed += 1;
      }
    }
    const state = {
      difficulty: 'custom',
      rows,
      cols,
      mines: placed,
      cells,
      status: 'playing',
      flags: 0,
      revealed: 0,
      firstClickDone: true,
      explodedIndex: -1,
    };
    recomputeAdjacency(state);
    return state;
  };

  const placeMines = (state, safeIndex, rng = Math.random) => {
    const pool = [];
    for (let i = 0; i < state.cells.length; i += 1) {
      if (i !== safeIndex) pool.push(i);
    }
    const count = Math.min(state.mines, pool.length);
    for (let i = 0; i < count; i += 1) {
      const pick = i + Math.floor(rng() * (pool.length - i));
      const chosen = pool[pick];
      pool[pick] = pool[i];
      state.cells[chosen].mine = true;
    }
    recomputeAdjacency(state);
    state.firstClickDone = true;
    state.status = 'playing';
  };

  const checkWin = state => {
    const safeTotal = state.rows * state.cols - state.mines;
    if (state.revealed < safeTotal) return false;
    state.status = 'won';
    let flags = 0;
    for (const cell of state.cells) {
      if (cell.mine) {
        cell.state = 'flagged';
        flags += 1;
      }
    }
    state.flags = flags;
    return true;
  };

  const revealCell = (state, index, rng = Math.random) => {
    if (state.status === 'won' || state.status === 'lost') {
      return { changed: false, status: state.status };
    }
    const cell = state.cells[index];
    if (!cell || cell.state === 'flagged' || cell.state === 'revealed') {
      return { changed: false, status: state.status };
    }

    if (!state.firstClickDone) {
      placeMines(state, index, rng);
    }

    if (cell.mine) {
      state.status = 'lost';
      state.explodedIndex = index;
      cell.state = 'revealed';
      return { changed: true, status: state.status };
    }

    const queue = [index];
    let head = 0;
    while (head < queue.length) {
      const curIdx = queue[head];
      head += 1;
      const cur = state.cells[curIdx];
      if (!cur || cur.state === 'revealed' || cur.state === 'flagged' || cur.mine) {
        continue;
      }
      cur.state = 'revealed';
      state.revealed += 1;
      if (cur.adjacent === 0) {
        for (const n of neighborsOf(curIdx, state.rows, state.cols)) {
          const nc = state.cells[n];
          if (nc.state === 'hidden' || nc.state === 'question') {
            queue.push(n);
          }
        }
      }
    }

    checkWin(state);
    return { changed: true, status: state.status };
  };

  const toggleFlag = (state, index) => {
    if (state.status === 'won' || state.status === 'lost') {
      return { changed: false, status: state.status };
    }
    const cell = state.cells[index];
    if (!cell || cell.state === 'revealed') {
      return { changed: false, status: state.status };
    }
    if (cell.state === 'hidden') {
      cell.state = 'flagged';
      state.flags += 1;
    } else if (cell.state === 'flagged') {
      cell.state = 'question';
      state.flags -= 1;
    } else {
      cell.state = 'hidden';
    }
    return { changed: true, status: state.status };
  };

  const chordCell = (state, index) => {
    if (state.status !== 'playing') {
      return { changed: false, status: state.status };
    }
    const cell = state.cells[index];
    if (!cell || cell.state !== 'revealed' || cell.adjacent <= 0) {
      return { changed: false, status: state.status };
    }
    const neighbors = neighborsOf(index, state.rows, state.cols);
    let flaggedCount = 0;
    for (const n of neighbors) {
      if (state.cells[n].state === 'flagged') flaggedCount += 1;
    }
    if (flaggedCount !== cell.adjacent) {
      return { changed: false, status: state.status };
    }

    let changed = false;
    for (const n of neighbors) {
      const nc = state.cells[n];
      if (nc.state === 'hidden' || nc.state === 'question') {
        const res = revealCell(state, n);
        if (res.changed) changed = true;
        if (state.status === 'lost' || state.status === 'won') break;
      }
    }
    return { changed, status: state.status };
  };

  const formatCounter = n => {
    const clamped = Math.max(-99, Math.min(999, Math.trunc(n)));
    if (clamped < 0) {
      return `-${String(Math.abs(clamped)).padStart(2, '0')}`;
    }
    return String(clamped).padStart(3, '0');
  };

  /* --- SVG helpers for crisp pixel icons (no innerHTML) --- */
  const SVG_NS = 'http://www.w3.org/2000/svg';
  const makeSvg = (w, h, shapes) => {
    const svg = document.createElementNS(SVG_NS, 'svg');
    svg.setAttribute('viewBox', `0 0 ${w} ${h}`);
    svg.setAttribute('width', String(w));
    svg.setAttribute('height', String(h));
    svg.setAttribute('aria-hidden', 'true');
    for (const [tag, attrs] of shapes) {
      const el = document.createElementNS(SVG_NS, tag);
      for (const [k, v] of Object.entries(attrs)) {
        el.setAttribute(k, String(v));
      }
      svg.appendChild(el);
    }
    return svg;
  };

  const makeFaceIcon = mood => {
    const base = [
      ['circle', { cx: 10, cy: 10, r: 8.5, fill: '#FFE600', stroke: '#000000', 'stroke-width': 1.4 }],
    ];
    if (mood === 'gasp') {
      return makeSvg(20, 20, [
        ...base,
        ['circle', { cx: 7, cy: 7.5, r: 1.4, fill: '#000000' }],
        ['circle', { cx: 13, cy: 7.5, r: 1.4, fill: '#000000' }],
        ['circle', { cx: 10, cy: 13.5, r: 2.2, fill: 'none', stroke: '#000000', 'stroke-width': 1.4 }],
      ]);
    }
    if (mood === 'won') {
      return makeSvg(20, 20, [
        ...base,
        ['rect', { x: 4, y: 6, width: 5, height: 3.5, fill: '#000000' }],
        ['rect', { x: 11, y: 6, width: 5, height: 3.5, fill: '#000000' }],
        ['line', { x1: 9, y1: 7.5, x2: 11, y2: 7.5, stroke: '#000000', 'stroke-width': 1.4 }],
        ['path', { d: 'M6.5 12.5Q10 16 13.5 12.5', fill: 'none', stroke: '#000000', 'stroke-width': 1.4 }],
      ]);
    }
    if (mood === 'lost') {
      return makeSvg(20, 20, [
        ...base,
        ['path', { d: 'M5.5 6L8.5 9M8.5 6L5.5 9', stroke: '#000000', 'stroke-width': 1.4 }],
        ['path', { d: 'M11.5 6L14.5 9M14.5 6L11.5 9', stroke: '#000000', 'stroke-width': 1.4 }],
        ['path', { d: 'M6.5 15Q10 11.5 13.5 15', fill: 'none', stroke: '#000000', 'stroke-width': 1.4 }],
      ]);
    }
    return makeSvg(20, 20, [
      ...base,
      ['circle', { cx: 7, cy: 7.5, r: 1.2, fill: '#000000' }],
      ['circle', { cx: 13, cy: 7.5, r: 1.2, fill: '#000000' }],
      ['path', { d: 'M6.5 12.5Q10 15.8 13.5 12.5', fill: 'none', stroke: '#000000', 'stroke-width': 1.4 }],
    ]);
  };

  const makeFlagIcon = () =>
    makeSvg(14, 14, [
      ['rect', { x: 6, y: 2, width: 1.6, height: 8, fill: '#000000' }],
      ['path', { d: 'M7.5 2L12 4.5L7.5 7Z', fill: '#E00000' }],
      ['rect', { x: 4, y: 10, width: 6, height: 1.6, fill: '#000000' }],
      ['rect', { x: 3, y: 11.4, width: 8, height: 1.4, fill: '#000000' }],
    ]);

  const makeMineIcon = crossed => {
    const shapes = [
      ['line', { x1: 7, y1: 1, x2: 7, y2: 13, stroke: '#000000', 'stroke-width': 1.5 }],
      ['line', { x1: 1, y1: 7, x2: 13, y2: 7, stroke: '#000000', 'stroke-width': 1.5 }],
      ['line', { x1: 2.5, y1: 2.5, x2: 11.5, y2: 11.5, stroke: '#000000', 'stroke-width': 1.3 }],
      ['line', { x1: 11.5, y1: 2.5, x2: 2.5, y2: 11.5, stroke: '#000000', 'stroke-width': 1.3 }],
      ['circle', { cx: 7, cy: 7, r: 4, fill: '#000000' }],
      ['rect', { x: 5, y: 5, width: 1.8, height: 1.8, fill: '#FFFFFF' }],
    ];
    if (crossed) {
      shapes.push(
        ['line', { x1: 1.5, y1: 1.5, x2: 12.5, y2: 12.5, stroke: '#E00000', 'stroke-width': 1.8 }],
        ['line', { x1: 12.5, y1: 1.5, x2: 1.5, y2: 12.5, stroke: '#E00000', 'stroke-width': 1.8 }]
      );
    }
    return makeSvg(14, 14, shapes);
  };

  /* --- Browser Mount --- */
  const BEST_PREFIX = 'rustatian-winmine-best-';

  const readBest = diff => {
    try {
      const v = Number(localStorage.getItem(BEST_PREFIX + diff));
      return Number.isFinite(v) && v > 0 ? v : null;
    } catch {
      return null;
    }
  };

  const writeBest = (diff, seconds) => {
    try {
      localStorage.setItem(BEST_PREFIX + diff, String(seconds));
    } catch {
      /* Ignore storage restrictions. */
    }
  };

  const mount = (container, api) => {
    let state = createGame('beginner');
    let elapsed = 0;
    let timerId = 0;
    let flagMode = false;
    let pressingBoard = false;
    let cellButtons = [];

    const menubar = document.createElement('div');
    menubar.className = 'w95-menubar';
    menubar.setAttribute('role', 'toolbar');
    menubar.setAttribute('aria-label', 'Minesweeper controls');

    const newBtn = document.createElement('button');
    newBtn.type = 'button';
    newBtn.className = 'w95-menu-btn';
    newBtn.textContent = 'New';

    const diffButtons = new Map();
    for (const [key, spec] of Object.entries(DIFFICULTIES)) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'w95-menu-btn';
      btn.textContent = spec.label;
      btn.setAttribute('aria-pressed', key === state.difficulty ? 'true' : 'false');
      diffButtons.set(key, btn);
    }

    const flagBtn = document.createElement('button');
    flagBtn.type = 'button';
    flagBtn.className = 'w95-menu-btn';
    flagBtn.textContent = 'Flag';
    flagBtn.title = 'Toggle flag mode for click/tap';
    flagBtn.setAttribute('aria-pressed', 'false');

    menubar.append(newBtn, ...diffButtons.values(), flagBtn);

    const scrollWrap = document.createElement('div');
    scrollWrap.className = 'mine-scroll';

    const shell = document.createElement('div');
    shell.className = 'mine-shell';

    const header = document.createElement('div');
    header.className = 'mine-header';

    const mineCounter = document.createElement('div');
    mineCounter.className = 'mine-led tabular';
    mineCounter.setAttribute('aria-label', 'Remaining mines');

    const faceBtn = document.createElement('button');
    faceBtn.type = 'button';
    faceBtn.className = 'w95-btn mine-face-btn';
    faceBtn.setAttribute('aria-label', 'Restart Minesweeper');
    faceBtn.title = 'New game';

    const timeCounter = document.createElement('div');
    timeCounter.className = 'mine-led tabular';
    timeCounter.setAttribute('aria-label', 'Elapsed seconds');

    header.append(mineCounter, faceBtn, timeCounter);

    const boardEl = document.createElement('div');
    boardEl.className = 'mine-board';
    boardEl.setAttribute('role', 'grid');
    boardEl.setAttribute('aria-label', 'Minesweeper board');

    shell.append(header, boardEl);
    scrollWrap.appendChild(shell);
    container.append(menubar, scrollWrap);

    const stopTimer = () => {
      if (timerId) {
        window.clearInterval(timerId);
        timerId = 0;
      }
    };

    const ensureTimerRunning = () => {
      if (timerId || state.status !== 'playing' || !api.isVisible()) return;
      timerId = window.setInterval(() => {
        if (state.status !== 'playing' || !api.isVisible()) {
          stopTimer();
          return;
        }
        elapsed = Math.min(999, elapsed + 1);
        timeCounter.textContent = formatCounter(elapsed);
      }, 1000);
    };

    const setFace = mood => {
      faceBtn.textContent = '';
      faceBtn.appendChild(makeFaceIcon(mood));
    };

    const updateStatusBar = () => {
      const spec = DIFFICULTIES[state.difficulty];
      const best = readBest(state.difficulty);
      const bestText = best ? ` · Best: ${best}s` : '';
      if (state.status === 'won') {
        api.setStatus(`Cleared ${spec.label} in ${elapsed}s!${bestText}`);
      } else if (state.status === 'lost') {
        api.setStatus(`Mine hit. Click the face to try again.${bestText}`);
      } else {
        api.setStatus(`${spec.label} (${spec.cols}x${spec.rows}, ${spec.mines} mines)${bestText}`);
      }
    };

    const renderBoard = () => {
      mineCounter.textContent = formatCounter(state.mines - state.flags);
      timeCounter.textContent = formatCounter(elapsed);

      if (state.status === 'won') setFace('won');
      else if (state.status === 'lost') setFace('lost');
      else if (pressingBoard) setFace('gasp');
      else setFace('smile');

      for (let i = 0; i < state.cells.length; i += 1) {
        const cell = state.cells[i];
        const btn = cellButtons[i];
        if (!btn) continue;

        btn.textContent = '';
        btn.removeAttribute('data-adj');

        if (state.status === 'lost' && cell.mine && cell.state !== 'flagged') {
          btn.dataset.state = i === state.explodedIndex ? 'exploded' : 'mine';
          btn.appendChild(makeMineIcon(false));
        } else if (state.status === 'lost' && !cell.mine && cell.state === 'flagged') {
          btn.dataset.state = 'wrong-flag';
          btn.appendChild(makeMineIcon(true));
        } else if (cell.state === 'revealed') {
          btn.dataset.state = 'revealed';
          if (cell.adjacent > 0) {
            btn.dataset.adj = String(cell.adjacent);
            btn.textContent = String(cell.adjacent);
          }
        } else if (cell.state === 'flagged') {
          btn.dataset.state = 'flagged';
          btn.appendChild(makeFlagIcon());
        } else if (cell.state === 'question') {
          btn.dataset.state = 'question';
          btn.textContent = '?';
        } else {
          btn.dataset.state = 'hidden';
        }
      }

      updateStatusBar();
    };

    const rebuildGrid = () => {
      boardEl.textContent = '';
      boardEl.dataset.difficulty = state.difficulty;
      cellButtons = [];

      const frag = document.createDocumentFragment();
      for (let i = 0; i < state.cells.length; i += 1) {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'mine-cell';
        btn.dataset.idx = String(i);
        btn.dataset.state = 'hidden';
        const r = Math.floor(i / state.cols) + 1;
        const c = (i % state.cols) + 1;
        btn.setAttribute('aria-label', `Row ${r} column ${c}`);
        cellButtons.push(btn);
        frag.appendChild(btn);
      }
      boardEl.appendChild(frag);
      renderBoard();
      api.fitWindow();
    };

    const startNew = difficulty => {
      stopTimer();
      elapsed = 0;
      pressingBoard = false;
      state = createGame(difficulty || state.difficulty);
      for (const [key, btn] of diffButtons.entries()) {
        btn.setAttribute('aria-pressed', key === state.difficulty ? 'true' : 'false');
      }
      rebuildGrid();
    };

    const afterMove = prevStatus => {
      if (prevStatus === 'ready' && state.status === 'playing') {
        elapsed = 1;
        ensureTimerRunning();
      }
      if (state.status === 'won') {
        stopTimer();
        const prevBest = readBest(state.difficulty);
        if (prevBest === null || elapsed < prevBest) {
          writeBest(state.difficulty, elapsed);
        }
        api.announce(`Minesweeper won in ${elapsed} seconds`);
      } else if (state.status === 'lost') {
        stopTimer();
        api.announce('Minesweeper game over');
      }
      renderBoard();
    };

    boardEl.addEventListener('contextmenu', event => {
      event.preventDefault();
      const btn = event.target.closest('.mine-cell');
      if (!btn) return;
      const idx = Number(btn.dataset.idx);
      const prev = state.status;
      if (toggleFlag(state, idx).changed) {
        afterMove(prev);
      }
    });

    boardEl.addEventListener('pointerdown', event => {
      const btn = event.target.closest('.mine-cell');
      if (!btn || event.button !== 0 || state.status === 'won' || state.status === 'lost') return;
      pressingBoard = true;
      setFace('gasp');
    });

    const clearPress = () => {
      if (!pressingBoard) return;
      pressingBoard = false;
      if (state.status === 'ready' || state.status === 'playing') {
        setFace('smile');
      }
    };
    window.addEventListener('pointerup', clearPress);
    boardEl.addEventListener('pointerleave', clearPress);

    boardEl.addEventListener('auxclick', event => {
      if (event.button !== 1) return;
      const btn = event.target.closest('.mine-cell');
      if (!btn) return;
      event.preventDefault();
      const idx = Number(btn.dataset.idx);
      const prev = state.status;
      if (chordCell(state, idx).changed) {
        afterMove(prev);
      }
    });

    boardEl.addEventListener('click', event => {
      const btn = event.target.closest('.mine-cell');
      if (!btn) return;
      const idx = Number(btn.dataset.idx);
      const prev = state.status;
      const cell = state.cells[idx];
      let res;
      if (cell.state === 'revealed') {
        res = chordCell(state, idx);
      } else if (flagMode || event.shiftKey) {
        res = toggleFlag(state, idx);
      } else {
        res = revealCell(state, idx);
      }
      if (res.changed) {
        afterMove(prev);
      }
    });

    faceBtn.addEventListener('click', () => startNew(state.difficulty));
    newBtn.addEventListener('click', () => startNew(state.difficulty));
    for (const [key, btn] of diffButtons.entries()) {
      btn.addEventListener('click', () => startNew(key));
    }
    flagBtn.addEventListener('click', () => {
      flagMode = !flagMode;
      flagBtn.setAttribute('aria-pressed', flagMode ? 'true' : 'false');
    });

    api.onVisibilityChange(visible => {
      if (!visible) stopTimer();
      else if (state.status === 'playing') ensureTimerRunning();
    });

    rebuildGrid();
  };

  const exportsObj = {
    DIFFICULTIES,
    createGame,
    createCustomGame,
    placeMines,
    revealCell,
    toggleFlag,
    chordCell,
    formatCounter,
    mount,
  };

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = exportsObj;
  } else {
    root.RustatianGames = root.RustatianGames || {};
    root.RustatianGames.minesweeper = exportsObj;
  }
})(typeof window !== 'undefined' ? window : globalThis);
