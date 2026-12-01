/* Windows 95 Klondike Solitaire (sol.exe) - pure logic + DOM/Canvas renderer.
   Zero dependencies, zero HTML inline style attributes (CSP style-src safe). */

(root => {
  const SUITS = ['spades', 'hearts', 'clubs', 'diamonds'];
  const SUIT_SYMBOLS = {
    spades: '♠',
    hearts: '♥',
    clubs: '♣',
    diamonds: '♦',
  };
  const RANK_LABELS = ['', 'A', '2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K'];

  const suitColor = suit => (suit === 'hearts' || suit === 'diamonds' ? 'red' : 'black');
  const rankLabel = rank => RANK_LABELS[rank] || String(rank);
  const suitSymbol = suit => SUIT_SYMBOLS[suit] || '';

  const createDeck = () => {
    const deck = [];
    for (const suit of SUITS) {
      for (let rank = 1; rank <= 13; rank += 1) {
        deck.push({ suit, rank, faceUp: false, id: `${suit}-${rank}` });
      }
    }
    return deck;
  };

  const shuffleDeck = (deck, rng = Math.random) => {
    const out = deck.map(c => ({ ...c }));
    for (let i = out.length - 1; i > 0; i -= 1) {
      const j = Math.floor(rng() * (i + 1));
      const tmp = out[i];
      out[i] = out[j];
      out[j] = tmp;
    }
    return out;
  };

  const clonePiles = state => ({
    stock: state.stock.map(c => ({ ...c })),
    waste: state.waste.map(c => ({ ...c })),
    foundations: state.foundations.map(p => p.map(c => ({ ...c }))),
    tableau: state.tableau.map(p => p.map(c => ({ ...c }))),
    score: state.score,
    moves: state.moves,
  });

  const pushHistory = state => {
    state.history.push(clonePiles(state));
    if (state.history.length > 200) {
      state.history.shift();
    }
  };

  const dealGame = ({ drawCount = 1, deck = null, rng = Math.random } = {}) => {
    const cards = deck ? deck.map(c => ({ ...c, faceUp: false })) : shuffleDeck(createDeck(), rng);
    const tableau = Array.from({ length: 7 }, () => []);
    let cursor = 0;
    for (let col = 0; col < 7; col += 1) {
      for (let row = 0; row <= col; row += 1) {
        const card = cards[cursor];
        cursor += 1;
        card.faceUp = row === col;
        tableau[col].push(card);
      }
    }
    const stock = cards.slice(cursor).map(c => ({ ...c, faceUp: false }));
    return {
      drawCount: drawCount === 3 ? 3 : 1,
      stock,
      waste: [],
      foundations: [[], [], [], []],
      tableau,
      score: 0,
      moves: 0,
      history: [],
    };
  };

  const canPlaceOnFoundation = (card, pile) => {
    if (!card || !card.faceUp) return false;
    if (pile.length === 0) return card.rank === 1;
    const top = pile[pile.length - 1];
    return top.suit === card.suit && card.rank === top.rank + 1;
  };

  const canPlaceOnTableau = (card, pile) => {
    if (!card || !card.faceUp) return false;
    if (pile.length === 0) return card.rank === 13;
    const top = pile[pile.length - 1];
    return top.faceUp && suitColor(top.suit) !== suitColor(card.suit) && card.rank === top.rank - 1;
  };

  const drawFromStock = state => {
    if (state.stock.length === 0 && state.waste.length === 0) {
      return false;
    }
    pushHistory(state);
    if (state.stock.length > 0) {
      const count = Math.min(state.drawCount, state.stock.length);
      for (let i = 0; i < count; i += 1) {
        const card = state.stock.pop();
        card.faceUp = true;
        state.waste.push(card);
      }
    } else {
      while (state.waste.length > 0) {
        const card = state.waste.pop();
        card.faceUp = false;
        state.stock.push(card);
      }
      if (state.drawCount === 1) {
        state.score = Math.max(0, state.score - 20);
      }
    }
    state.moves += 1;
    return true;
  };

  const peekSourceCards = (state, from) => {
    if (!from) return null;
    if (from.zone === 'waste') {
      if (state.waste.length === 0) return null;
      return [state.waste[state.waste.length - 1]];
    }
    if (from.zone === 'foundation') {
      const pile = state.foundations[from.pile];
      if (!pile || pile.length === 0) return null;
      return [pile[pile.length - 1]];
    }
    if (from.zone === 'tableau') {
      const pile = state.tableau[from.pile];
      if (!pile || pile.length === 0) return null;
      const idx = typeof from.index === 'number' ? from.index : pile.length - 1;
      if (idx < 0 || idx >= pile.length || !pile[idx].faceUp) return null;
      return pile.slice(idx);
    }
    return null;
  };

  const moveCards = (state, from, to) => {
    if (!from || !to) return false;
    if (from.zone === to.zone && from.pile === to.pile) return false;

    const moving = peekSourceCards(state, from);
    if (!moving || moving.length === 0) return false;

    const lead = moving[0];
    if (to.zone === 'foundation') {
      if (moving.length !== 1) return false;
      const target = state.foundations[to.pile];
      if (!target || !canPlaceOnFoundation(lead, target)) return false;
    } else if (to.zone === 'tableau') {
      const target = state.tableau[to.pile];
      if (!target || !canPlaceOnTableau(lead, target)) return false;
    } else {
      return false;
    }

    pushHistory(state);

    let extracted;
    let flippedTableauCard = false;
    if (from.zone === 'waste') {
      extracted = [state.waste.pop()];
    } else if (from.zone === 'foundation') {
      extracted = [state.foundations[from.pile].pop()];
    } else {
      const srcPile = state.tableau[from.pile];
      const idx = typeof from.index === 'number' ? from.index : srcPile.length - 1;
      extracted = srcPile.splice(idx);
      if (srcPile.length > 0 && !srcPile[srcPile.length - 1].faceUp) {
        srcPile[srcPile.length - 1].faceUp = true;
        flippedTableauCard = true;
      }
    }

    if (to.zone === 'foundation') {
      state.foundations[to.pile].push(extracted[0]);
      if (from.zone === 'waste' || from.zone === 'tableau') {
        state.score += 10;
      }
    } else {
      state.tableau[to.pile].push(...extracted);
      if (from.zone === 'waste') {
        state.score += 5;
      } else if (from.zone === 'foundation') {
        state.score = Math.max(0, state.score - 15);
      }
    }

    if (flippedTableauCard) {
      state.score += 5;
    }
    state.moves += 1;
    return true;
  };

  const autoMoveToFoundation = (state, from) => {
    const moving = peekSourceCards(state, from);
    if (!moving || moving.length !== 1) return false;
    const card = moving[0];
    for (let f = 0; f < 4; f += 1) {
      if (canPlaceOnFoundation(card, state.foundations[f])) {
        return moveCards(state, from, { zone: 'foundation', pile: f });
      }
    }
    return false;
  };

  const isWon = state => state.foundations.every(f => f.length === 13);

  const canAutoComplete = state => {
    if (isWon(state)) return false;
    if (state.stock.length > 0 || state.waste.length > 0) return false;
    return state.tableau.every(pile => pile.every(card => card.faceUp));
  };

  const stepAutoComplete = state => {
    let bestPile = -1;
    let bestRank = 99;
    let bestFoundation = -1;

    for (let p = 0; p < 7; p += 1) {
      const pile = state.tableau[p];
      if (pile.length === 0) continue;
      const top = pile[pile.length - 1];
      if (!top.faceUp) continue;
      for (let f = 0; f < 4; f += 1) {
        if (canPlaceOnFoundation(top, state.foundations[f]) && top.rank < bestRank) {
          bestRank = top.rank;
          bestPile = p;
          bestFoundation = f;
        }
      }
    }

    if (bestPile === -1) return false;
    return moveCards(
      state,
      { zone: 'tableau', pile: bestPile, index: state.tableau[bestPile].length - 1 },
      { zone: 'foundation', pile: bestFoundation }
    );
  };

  const undoMove = state => {
    if (state.history.length === 0) return false;
    const prev = state.history.pop();
    state.stock = prev.stock;
    state.waste = prev.waste;
    state.foundations = prev.foundations;
    state.tableau = prev.tableau;
    state.score = prev.score;
    state.moves = prev.moves;
    return true;
  };

  /* --- Browser UI + Classic Bouncing-Cards Victory Cascade --- */
  const formatClock = sec => {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  };

  const createCardElement = (card, isSelected) => {
    const el = document.createElement('div');
    el.className = 'sol-card';
    el.dataset.face = card.faceUp ? 'up' : 'down';
    if (card.faceUp) {
      const color = suitColor(card.suit);
      el.dataset.color = color;
      if (isSelected) el.dataset.selected = 'true';

      const top = document.createElement('div');
      top.className = 'sol-corner sol-corner-top';
      top.textContent = `${rankLabel(card.rank)}${suitSymbol(card.suit)}`;

      const center = document.createElement('div');
      center.className = 'sol-center';
      center.textContent = card.rank >= 11 ? rankLabel(card.rank) : suitSymbol(card.suit);

      const bot = document.createElement('div');
      bot.className = 'sol-corner sol-corner-bot';
      bot.textContent = `${rankLabel(card.rank)}${suitSymbol(card.suit)}`;

      el.append(top, center, bot);
    }
    return el;
  };

  const mount = (container, api) => {
    let drawCount = 1;
    let state = dealGame({ drawCount });
    let selected = null;
    let elapsed = 0;
    let timerId = 0;
    let autoTimer = 0;
    let cascadeRaf = 0;
    let cascadeActive = false;
    let suppressClickUntil = 0;

    const menubar = document.createElement('div');
    menubar.className = 'w95-menubar';
    menubar.setAttribute('role', 'toolbar');
    menubar.setAttribute('aria-label', 'Solitaire controls');

    const dealBtn = document.createElement('button');
    dealBtn.type = 'button';
    dealBtn.className = 'w95-menu-btn';
    dealBtn.textContent = 'New Deal';

    const undoBtn = document.createElement('button');
    undoBtn.type = 'button';
    undoBtn.className = 'w95-menu-btn';
    undoBtn.textContent = 'Undo';

    const draw1Btn = document.createElement('button');
    draw1Btn.type = 'button';
    draw1Btn.className = 'w95-menu-btn';
    draw1Btn.textContent = 'Draw 1';
    draw1Btn.setAttribute('aria-pressed', 'true');

    const draw3Btn = document.createElement('button');
    draw3Btn.type = 'button';
    draw3Btn.className = 'w95-menu-btn';
    draw3Btn.textContent = 'Draw 3';
    draw3Btn.setAttribute('aria-pressed', 'false');

    const autoBtn = document.createElement('button');
    autoBtn.type = 'button';
    autoBtn.className = 'w95-menu-btn';
    autoBtn.textContent = 'Auto-Complete';
    autoBtn.hidden = true;

    menubar.append(dealBtn, undoBtn, draw1Btn, draw3Btn, autoBtn);

    const tableWrap = document.createElement('div');
    tableWrap.className = 'w95-pane sol-table-wrap';
    tableWrap.addEventListener('selectstart', event => event.preventDefault());
    tableWrap.addEventListener('dragstart', event => event.preventDefault());

    const tableEl = document.createElement('div');
    tableEl.className = 'sol-table';

    const topRow = document.createElement('div');
    topRow.className = 'sol-top-row';

    const stockSlot = document.createElement('button');
    stockSlot.type = 'button';
    stockSlot.className = 'sol-slot sol-stock';
    stockSlot.setAttribute('aria-label', 'Draw from stock');

    const wasteSlot = document.createElement('div');
    wasteSlot.className = 'sol-slot sol-waste';

    const spacer = document.createElement('div');
    spacer.className = 'sol-spacer';

    const foundationSlots = Array.from({ length: 4 }, (_, idx) => {
      const slot = document.createElement('div');
      slot.className = 'sol-slot sol-foundation';
      slot.dataset.dropZone = 'foundation';
      slot.dataset.pile = String(idx);
      slot.setAttribute('aria-label', `Foundation pile ${idx + 1}`);
      return slot;
    });

    topRow.append(stockSlot, wasteSlot, spacer, ...foundationSlots);

    const tableauRow = document.createElement('div');
    tableauRow.className = 'sol-tableau-row';
    const tableauSlots = Array.from({ length: 7 }, (_, idx) => {
      const col = document.createElement('div');
      col.className = 'sol-tableau-col';
      col.dataset.dropZone = 'tableau';
      col.dataset.pile = String(idx);
      col.setAttribute('aria-label', `Tableau column ${idx + 1}`);
      return col;
    });
    tableauRow.append(...tableauSlots);

    const winCanvas = document.createElement('canvas');
    winCanvas.className = 'sol-win-canvas';
    winCanvas.hidden = true;

    const winBanner = document.createElement('div');
    winBanner.className = 'sol-win-banner';
    winBanner.hidden = true;
    const winMsg = document.createElement('p');
    winMsg.textContent = 'You cleared all 4 foundations!';
    const winAgainBtn = document.createElement('button');
    winAgainBtn.type = 'button';
    winAgainBtn.className = 'w95-btn w95-btn-primary';
    winAgainBtn.textContent = 'Deal Again';
    winBanner.append(winMsg, winAgainBtn);

    tableEl.append(topRow, tableauRow);
    tableWrap.append(tableEl, winCanvas, winBanner);
    container.append(menubar, tableWrap);

    const stopTimers = () => {
      if (timerId) {
        window.clearInterval(timerId);
        timerId = 0;
      }
      if (autoTimer) {
        window.clearInterval(autoTimer);
        autoTimer = 0;
      }
    };

    const stopCascade = () => {
      cascadeActive = false;
      if (cascadeRaf) {
        window.cancelAnimationFrame(cascadeRaf);
        cascadeRaf = 0;
      }
      winCanvas.hidden = true;
      winBanner.hidden = true;
    };

    const ensureTimer = () => {
      if (timerId || isWon(state) || !api.isVisible() || state.moves === 0) return;
      timerId = window.setInterval(() => {
        if (!api.isVisible() || isWon(state)) {
          if (timerId) {
            window.clearInterval(timerId);
            timerId = 0;
          }
          return;
        }
        elapsed += 1;
        updateStatus();
      }, 1000);
    };

    const updateStatus = () => {
      const modeLabel = drawCount === 3 ? 'Draw 3' : 'Draw 1';
      api.setStatus(`Score: ${state.score} · Moves: ${state.moves} · Time: ${formatClock(elapsed)} · ${modeLabel}`);
    };

    const startVictoryCascade = () => {
      stopTimers();
      winBanner.hidden = false;
      api.announce(`Solitaire won with score ${state.score}`);

      if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
        return;
      }

      const rect = tableWrap.getBoundingClientRect();
      const cw = Math.max(320, Math.floor(rect.width));
      const ch = Math.max(240, Math.floor(rect.height));
      winCanvas.width = cw;
      winCanvas.height = ch;
      winCanvas.hidden = false;
      const ctx = winCanvas.getContext('2d');
      if (!ctx) return;

      const queue = [];
      for (let rank = 13; rank >= 1; rank -= 1) {
        for (let f = 0; f < 4; f += 1) {
          const suit = state.foundations[f][0]?.suit || SUITS[f];
          queue.push({ suit, rank, slot: f });
        }
      }

      const cardW = 66;
      const cardH = 92;
      let activeCard = null;
      cascadeActive = true;

      const spawnNext = () => {
        if (queue.length === 0) return null;
        const item = queue.shift();
        const startX = Math.max(20, cw - (4 - item.slot) * (cardW + 14));
        return {
          ...item,
          x: startX,
          y: 14,
          vx: (Math.random() > 0.5 ? 1 : -1) * (2.6 + Math.random() * 3.2),
          vy: -(1.5 + Math.random() * 3.5),
        };
      };

      const drawStamp = c => {
        ctx.fillStyle = '#ffffff';
        ctx.strokeStyle = '#0a0a0a';
        ctx.lineWidth = 1.5;
        ctx.fillRect(c.x, c.y, cardW, cardH);
        ctx.strokeRect(c.x, c.y, cardW, cardH);
        ctx.fillStyle = suitColor(c.suit) === 'red' ? '#c81414' : '#0a0a0a';
        ctx.font = 'bold 14px monospace';
        ctx.fillText(`${rankLabel(c.rank)}${suitSymbol(c.suit)}`, c.x + 6, c.y + 18);
        ctx.font = '26px serif';
        ctx.fillText(suitSymbol(c.suit), c.x + 22, c.y + 58);
      };

      const tick = () => {
        if (!cascadeActive || !api.isVisible()) return;
        if (!activeCard) {
          activeCard = spawnNext();
          if (!activeCard) return;
        }
        activeCard.x += activeCard.vx;
        activeCard.vy += 0.55;
        activeCard.y += activeCard.vy;
        if (activeCard.y + cardH >= ch) {
          activeCard.y = ch - cardH;
          activeCard.vy = -Math.abs(activeCard.vy) * 0.82;
        }
        drawStamp(activeCard);
        if (activeCard.x + cardW < 0 || activeCard.x > cw) {
          activeCard = null;
        }
        cascadeRaf = window.requestAnimationFrame(tick);
      };

      cascadeRaf = window.requestAnimationFrame(tick);
    };

    const isSameSelection = (a, b) =>
      Boolean(a && b && a.zone === b.zone && a.pile === b.pile && a.index === b.index);

    const syncSelection = () => {
      for (const el of tableEl.querySelectorAll('.sol-card[data-face="up"]')) {
        const z = el.dataset.zone;
        const p = Number(el.dataset.pile);
        const i = Number(el.dataset.index);
        const active =
          selected &&
          selected.zone === z &&
          selected.pile === p &&
          (z === 'tableau' ? i >= selected.index : i === selected.index);
        if (active) el.dataset.selected = 'true';
        else delete el.dataset.selected;
      }
    };

    const afterStateChange = () => {
      ensureTimer();
      render();
      if (isWon(state) && !cascadeActive) {
        startVictoryCascade();
      }
    };

    const attachDragHandlers = (cardEl, from) => {
      cardEl.addEventListener('mousedown', event => {
        if (event.button === 0) event.preventDefault();
      });

      cardEl.addEventListener('pointerdown', event => {
        if (event.button !== 0 || isWon(state)) return;
        const moving = peekSourceCards(state, from);
        if (!moving || moving.length === 0) return;

        const startX = event.clientX;
        const startY = event.clientY;
        const cardRect = cardEl.getBoundingClientRect();
        const offsetX = startX - cardRect.left;
        const offsetY = startY - cardRect.top;
        let ghost = null;
        let dragging = false;
        const preventSelect = e => e.preventDefault();

        const onMove = moveEvent => {
          const dx = moveEvent.clientX - startX;
          const dy = moveEvent.clientY - startY;
          if (!dragging && Math.hypot(dx, dy) < 6) return;

          if (!dragging) {
            dragging = true;
            selected = null;
            document.body.dataset.dragging = 'true';
            window.addEventListener('selectstart', preventSelect);
            window.getSelection?.()?.removeAllRanges();
            cardEl.dataset.dragging = 'true';
            ghost = document.createElement('div');
            ghost.className = 'sol-drag-ghost';
            moving.forEach((c, idx) => {
              const clone = createCardElement(c, false);
              clone.style.top = `${idx * 22}px`;
              ghost.appendChild(clone);
            });
            document.body.appendChild(ghost);
          }

          ghost.style.left = `${Math.round(moveEvent.clientX - offsetX)}px`;
          ghost.style.top = `${Math.round(moveEvent.clientY - offsetY)}px`;
        };

        const cleanup = () => {
          window.removeEventListener('pointermove', onMove);
          window.removeEventListener('pointerup', onUp);
          window.removeEventListener('pointercancel', onCancel);
          window.removeEventListener('selectstart', preventSelect);
          delete document.body.dataset.dragging;
          delete cardEl.dataset.dragging;
          if (ghost) ghost.remove();
        };

        const onCancel = () => {
          cleanup();
        };

        const onUp = upEvent => {
          cleanup();
          if (!dragging) return;
          suppressClickUntil = performance.now() + 80;
          const hits = document.elementsFromPoint(upEvent.clientX, upEvent.clientY);
          const targetEl = hits.find(el => el.dataset?.dropZone);
          if (targetEl) {
            const to = {
              zone: targetEl.dataset.dropZone,
              pile: Number(targetEl.dataset.pile),
            };
            if (moveCards(state, from, to)) {
              afterStateChange();
            }
          }
        };

        window.addEventListener('pointermove', onMove);
        window.addEventListener('pointerup', onUp);
        window.addEventListener('pointercancel', onCancel);
      });
    };

    const render = () => {
      undoBtn.disabled = state.history.length === 0;
      autoBtn.hidden = !canAutoComplete(state);

      /* Stock */
      stockSlot.textContent = '';
      if (state.stock.length > 0) {
        const back = createCardElement({ faceUp: false }, false);
        stockSlot.appendChild(back);
        stockSlot.title = `Stock: ${state.stock.length} cards left`;
      } else {
        const recycle = document.createElement('span');
        recycle.className = 'sol-empty-glyph';
        recycle.textContent = '↻';
        stockSlot.appendChild(recycle);
        stockSlot.title = 'Recycle waste pile';
      }

      /* Waste */
      wasteSlot.textContent = '';
      const visibleWaste = state.waste.slice(-Math.min(drawCount, state.waste.length));
      visibleWaste.forEach((card, idx) => {
        const isTop = idx === visibleWaste.length - 1;
        const from = { zone: 'waste', pile: 0, index: state.waste.length - 1 };
        const cardEl = createCardElement(card, isTop && isSameSelection(selected, from));
        cardEl.classList.add('sol-waste-card');
        cardEl.style.left = `${idx * 16}px`;
        if (isTop) {
          cardEl.dataset.zone = 'waste';
          cardEl.dataset.pile = '0';
          cardEl.dataset.index = String(from.index);
          cardEl.addEventListener('click', event => {
            event.stopPropagation();
            if (performance.now() < suppressClickUntil) return;
            selected = isSameSelection(selected, from) ? null : from;
            syncSelection();
          });
          cardEl.addEventListener('dblclick', event => {
            event.stopPropagation();
            selected = null;
            if (autoMoveToFoundation(state, from)) afterStateChange();
            else syncSelection();
          });
          attachDragHandlers(cardEl, from);
        }
        wasteSlot.appendChild(cardEl);
      });

      /* Foundations */
      foundationSlots.forEach((slot, fIdx) => {
        slot.textContent = '';
        const pile = state.foundations[fIdx];
        if (pile.length === 0) {
          const hint = document.createElement('span');
          hint.className = 'sol-empty-glyph';
          hint.textContent = 'A';
          slot.appendChild(hint);
        } else {
          const top = pile[pile.length - 1];
          const from = { zone: 'foundation', pile: fIdx, index: pile.length - 1 };
          const cardEl = createCardElement(top, isSameSelection(selected, from));
          cardEl.dataset.zone = 'foundation';
          cardEl.dataset.pile = String(fIdx);
          cardEl.dataset.index = String(from.index);
          attachDragHandlers(cardEl, from);
          slot.appendChild(cardEl);
        }
      });

      /* Tableau */
      tableauSlots.forEach((colEl, pIdx) => {
        colEl.textContent = '';
        const pile = state.tableau[pIdx];
        let y = 0;
        if (pile.length === 0) {
          const slotMark = document.createElement('div');
          slotMark.className = 'sol-slot sol-tableau-empty';
          slotMark.textContent = 'K';
          colEl.appendChild(slotMark);
          colEl.style.minHeight = '104px';
          return;
        }
        pile.forEach((card, cIdx) => {
          const from = { zone: 'tableau', pile: pIdx, index: cIdx };
          const selActive =
            selected &&
            selected.zone === 'tableau' &&
            selected.pile === pIdx &&
            cIdx >= selected.index;
          const cardEl = createCardElement(card, Boolean(selActive));
          cardEl.classList.add('sol-tableau-card');
          cardEl.style.top = `${y}px`;

          if (card.faceUp) {
            cardEl.dataset.zone = 'tableau';
            cardEl.dataset.pile = String(pIdx);
            cardEl.dataset.index = String(cIdx);
            cardEl.addEventListener('click', event => {
              event.stopPropagation();
              if (performance.now() < suppressClickUntil) return;
              if (selected) {
                if (isSameSelection(selected, from)) {
                  selected = null;
                  syncSelection();
                  return;
                }
                if (moveCards(state, selected, { zone: 'tableau', pile: pIdx })) {
                  selected = null;
                  afterStateChange();
                  return;
                }
              }
              selected = from;
              syncSelection();
            });
            if (cIdx === pile.length - 1) {
              cardEl.addEventListener('dblclick', event => {
                event.stopPropagation();
                selected = null;
                if (autoMoveToFoundation(state, from)) afterStateChange();
                else syncSelection();
              });
            }
            attachDragHandlers(cardEl, from);
          }

          colEl.appendChild(cardEl);
          y += card.faceUp ? 22 : 11;
        });
        colEl.style.minHeight = `${y + 84}px`;
      });

      updateStatus();
    };

    const startNewDeal = nextDrawCount => {
      stopTimers();
      stopCascade();
      drawCount = nextDrawCount || drawCount;
      draw1Btn.setAttribute('aria-pressed', drawCount === 1 ? 'true' : 'false');
      draw3Btn.setAttribute('aria-pressed', drawCount === 3 ? 'true' : 'false');
      state = dealGame({ drawCount });
      selected = null;
      elapsed = 0;
      render();
    };

    stockSlot.addEventListener('click', () => {
      if (isWon(state)) return;
      selected = null;
      if (drawFromStock(state)) {
        afterStateChange();
      }
    });

    foundationSlots.forEach((slot, fIdx) => {
      slot.addEventListener('click', () => {
        if (selected && moveCards(state, selected, { zone: 'foundation', pile: fIdx })) {
          selected = null;
          afterStateChange();
          return;
        }
        const pile = state.foundations[fIdx];
        if (pile.length > 0) {
          const from = { zone: 'foundation', pile: fIdx, index: pile.length - 1 };
          selected = isSameSelection(selected, from) ? null : from;
          syncSelection();
        }
      });
    });

    tableauSlots.forEach((colEl, pIdx) => {
      colEl.addEventListener('click', () => {
        if (!selected) return;
        if (moveCards(state, selected, { zone: 'tableau', pile: pIdx })) {
          selected = null;
          afterStateChange();
        } else {
          selected = null;
          syncSelection();
        }
      });
    });

    dealBtn.addEventListener('click', () => startNewDeal(drawCount));
    winAgainBtn.addEventListener('click', () => startNewDeal(drawCount));
    winCanvas.addEventListener('click', () => stopCascade());
    draw1Btn.addEventListener('click', () => startNewDeal(1));
    draw3Btn.addEventListener('click', () => startNewDeal(3));

    undoBtn.addEventListener('click', () => {
      if (undoMove(state)) {
        selected = null;
        render();
      }
    });

    autoBtn.addEventListener('click', () => {
      if (autoTimer || !canAutoComplete(state)) return;
      selected = null;
      autoTimer = window.setInterval(() => {
        if (!stepAutoComplete(state)) {
          window.clearInterval(autoTimer);
          autoTimer = 0;
        }
        afterStateChange();
      }, 70);
    });

    api.onVisibilityChange(visible => {
      if (!visible) {
        stopTimers();
        if (cascadeRaf) {
          window.cancelAnimationFrame(cascadeRaf);
          cascadeRaf = 0;
        }
      } else if (state.moves > 0 && !isWon(state)) {
        ensureTimer();
      }
    });

    render();
  };

  const exportsObj = {
    SUITS,
    suitColor,
    rankLabel,
    suitSymbol,
    createDeck,
    shuffleDeck,
    dealGame,
    canPlaceOnFoundation,
    canPlaceOnTableau,
    drawFromStock,
    moveCards,
    autoMoveToFoundation,
    canAutoComplete,
    stepAutoComplete,
    undoMove,
    isWon,
    mount,
  };

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = exportsObj;
  } else {
    root.RustatianGames = root.RustatianGames || {};
    root.RustatianGames.solitaire = exportsObj;
  }
})(typeof window !== 'undefined' ? window : globalThis);
