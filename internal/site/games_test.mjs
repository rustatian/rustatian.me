import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { describe, it } from 'node:test';

const require = createRequire(import.meta.url);

describe('Minesweeper engine', () => {
  const mine = require('./assets/games/minesweeper.js');

  const difficultyCases = [
    { name: 'beginner board is 9x9 with 10 mines', key: 'beginner', rows: 9, cols: 9, mines: 10 },
    { name: 'intermediate board is 16x16 with 40 mines', key: 'intermediate', rows: 16, cols: 16, mines: 40 },
    { name: 'expert board is 16x30 with 99 mines', key: 'expert', rows: 16, cols: 30, mines: 99 },
  ];

  for (const tc of difficultyCases) {
    it(tc.name, () => {
      const state = mine.createGame(tc.key);
      assert.equal(state.rows, tc.rows);
      assert.equal(state.cols, tc.cols);
      assert.equal(state.mines, tc.mines);
      assert.equal(state.cells.length, tc.rows * tc.cols);
      assert.equal(state.status, 'ready');
    });
  }

  const counterCases = [
    { name: 'zero pads to 000', value: 0, want: '000' },
    { name: 'ten pads to 010', value: 10, want: '010' },
    { name: 'max three-digit value stays 999', value: 999, want: '999' },
    { name: 'values above 999 clamp to 999', value: 1450, want: '999' },
    { name: 'negative one formats as -01', value: -1, want: '-01' },
    { name: 'negative twelve formats as -12', value: -12, want: '-12' },
    { name: 'values below -99 clamp to -99', value: -250, want: '-99' },
  ];

  for (const tc of counterCases) {
    it(tc.name, () => {
      assert.equal(mine.formatCounter(tc.value), tc.want);
    });
  }

  const firstClickCases = [
    { name: 'top-left first click is always safe', safeIndex: 0 },
    { name: 'center first click is always safe', safeIndex: 40 },
    { name: 'bottom-right first click is always safe', safeIndex: 80 },
  ];

  for (const tc of firstClickCases) {
    it(tc.name, () => {
      const state = mine.createGame('beginner');
      mine.revealCell(state, tc.safeIndex, () => 0.17);
      const mineCount = state.cells.filter(c => c.mine).length;
      assert.equal(mineCount, 10);
      assert.equal(state.cells[tc.safeIndex].mine, false);
      assert.equal(state.cells[tc.safeIndex].state, 'revealed');
      assert.equal(state.status, 'playing');
    });
  }

  it('flood-fills zero region and wins when only mine remains', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.revealCell(state, 0);
    assert.equal(state.status, 'won');
    assert.equal(state.revealed, 8);
    assert.equal(state.cells[8].state, 'flagged');
    assert.equal(state.flags, 1);
  });

  it('revealing numbered cell stops flood-fill at that cell', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.revealCell(state, 4);
    assert.equal(state.status, 'playing');
    assert.equal(state.revealed, 1);
    assert.equal(state.cells[4].adjacent, 1);
  });

  it('cycles flags hidden -> flagged -> question -> hidden and blocks reveal while flagged', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.toggleFlag(state, 4);
    assert.equal(state.cells[4].state, 'flagged');
    assert.equal(state.flags, 1);

    const res = mine.revealCell(state, 4);
    assert.equal(res.changed, false);
    assert.equal(state.cells[4].state, 'flagged');

    mine.toggleFlag(state, 4);
    assert.equal(state.cells[4].state, 'question');
    assert.equal(state.flags, 0);

    mine.toggleFlag(state, 4);
    assert.equal(state.cells[4].state, 'hidden');
    assert.equal(state.flags, 0);
  });

  it('chord reveals safe neighbors when adjacent flags match count', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.revealCell(state, 4);
    mine.toggleFlag(state, 8);
    mine.chordCell(state, 4);
    assert.equal(state.status, 'won');
    assert.equal(state.revealed, 8);
  });

  it('chord with misplaced flag detonates adjacent mine', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.revealCell(state, 4);
    mine.toggleFlag(state, 7);
    mine.chordCell(state, 4);
    assert.equal(state.status, 'lost');
    assert.equal(state.explodedIndex, 8);
  });

  it('clicking mine ends game and locks board', () => {
    const state = mine.createCustomGame(3, 3, [8]);
    mine.revealCell(state, 8);
    assert.equal(state.status, 'lost');
    assert.equal(state.explodedIndex, 8);
    const after = mine.revealCell(state, 0);
    assert.equal(after.changed, false);
  });
});

describe('Solitaire engine', () => {
  const sol = require('./assets/games/solitaire.js');

  it('creates a 52-card unique deck and deals standard Klondike layout', () => {
    const deck = sol.createDeck();
    assert.equal(deck.length, 52);
    assert.equal(new Set(deck.map(c => c.id)).size, 52);

    const state = sol.dealGame({ drawCount: 1, deck });
    assert.deepEqual(state.tableau.map(p => p.length), [1, 2, 3, 4, 5, 6, 7]);
    assert.equal(state.stock.length, 24);
    assert.equal(state.waste.length, 0);
    assert.equal(state.foundations.length, 4);
    for (const pile of state.tableau) {
      assert.equal(pile[pile.length - 1].faceUp, true);
      for (let i = 0; i < pile.length - 1; i += 1) {
        assert.equal(pile[i].faceUp, false);
      }
    }
  });

  const foundationCases = [
    { name: 'Ace fits empty foundation', card: { suit: 'spades', rank: 1, faceUp: true }, pile: [], want: true },
    { name: 'Two does not fit empty foundation', card: { suit: 'spades', rank: 2, faceUp: true }, pile: [], want: false },
    { name: 'Two of same suit fits on Ace', card: { suit: 'spades', rank: 2, faceUp: true }, pile: [{ suit: 'spades', rank: 1, faceUp: true }], want: true },
    { name: 'Two of different suit is rejected', card: { suit: 'hearts', rank: 2, faceUp: true }, pile: [{ suit: 'spades', rank: 1, faceUp: true }], want: false },
    { name: 'Three skips rank on Ace and is rejected', card: { suit: 'spades', rank: 3, faceUp: true }, pile: [{ suit: 'spades', rank: 1, faceUp: true }], want: false },
  ];

  for (const tc of foundationCases) {
    it(tc.name, () => {
      assert.equal(sol.canPlaceOnFoundation(tc.card, tc.pile), tc.want);
    });
  }

  const tableauCases = [
    { name: 'King fits empty tableau column', card: { suit: 'hearts', rank: 13, faceUp: true }, pile: [], want: true },
    { name: 'Queen does not fit empty tableau column', card: { suit: 'hearts', rank: 12, faceUp: true }, pile: [], want: false },
    { name: 'Red 6 fits on face-up Black 7', card: { suit: 'hearts', rank: 6, faceUp: true }, pile: [{ suit: 'spades', rank: 7, faceUp: true }], want: true },
    { name: 'Black 6 is rejected on Black 7', card: { suit: 'clubs', rank: 6, faceUp: true }, pile: [{ suit: 'spades', rank: 7, faceUp: true }], want: false },
    { name: 'Red 8 is rejected on Black 7', card: { suit: 'diamonds', rank: 8, faceUp: true }, pile: [{ suit: 'spades', rank: 7, faceUp: true }], want: false },
    { name: 'Red 6 is rejected on face-down Black 7', card: { suit: 'hearts', rank: 6, faceUp: true }, pile: [{ suit: 'spades', rank: 7, faceUp: false }], want: false },
  ];

  for (const tc of tableauCases) {
    it(tc.name, () => {
      assert.equal(sol.canPlaceOnTableau(tc.card, tc.pile), tc.want);
    });
  }

  it('draws 3 cards at a time and recycles waste back to stock', () => {
    const state = sol.dealGame({ drawCount: 3, deck: sol.createDeck() });
    assert.equal(sol.drawFromStock(state), true);
    assert.equal(state.waste.length, 3);
    assert.equal(state.stock.length, 21);
    while (state.stock.length > 0) {
      sol.drawFromStock(state);
    }
    assert.equal(state.stock.length, 0);
    assert.equal(state.waste.length, 24);
    assert.equal(sol.drawFromStock(state), true);
    assert.equal(state.stock.length, 24);
    assert.equal(state.waste.length, 0);
    assert.equal(state.stock.every(c => !c.faceUp), true);
  });

  it('moves stacks, scores foundation moves, flips exposed cards, and supports undo', () => {
    const state = {
      drawCount: 1,
      stock: [],
      waste: [{ suit: 'spades', rank: 1, faceUp: true, id: 'spades-1' }],
      foundations: [[], [], [], []],
      tableau: [
        [
          { suit: 'clubs', rank: 9, faceUp: false, id: 'clubs-9' },
          { suit: 'hearts', rank: 6, faceUp: true, id: 'hearts-6' },
          { suit: 'spades', rank: 5, faceUp: true, id: 'spades-5' },
        ],
        [{ suit: 'clubs', rank: 7, faceUp: true, id: 'clubs-7' }],
        [], [], [], [], [],
      ],
      score: 0,
      moves: 0,
      history: [],
    };

    assert.equal(sol.moveCards(state, { zone: 'tableau', pile: 0, index: 1 }, { zone: 'tableau', pile: 1 }), true);
    assert.equal(state.tableau[1].length, 3);
    assert.equal(state.tableau[0][0].faceUp, true);
    assert.equal(state.score, 5);

    assert.equal(sol.moveCards(state, { zone: 'waste' }, { zone: 'foundation', pile: 0 }), true);
    assert.equal(state.foundations[0].length, 1);
    assert.equal(state.score, 15);

    assert.equal(sol.undoMove(state), true);
    assert.equal(state.foundations[0].length, 0);
    assert.equal(state.waste.length, 1);
    assert.equal(state.score, 5);
  });

  it('auto-completes an all-face-up board to victory', () => {
    const state = {
      drawCount: 1,
      stock: [],
      waste: [],
      foundations: [[], [], [], []],
      tableau: [
        [{ suit: 'spades', rank: 2, faceUp: true, id: 'spades-2' }, { suit: 'spades', rank: 1, faceUp: true, id: 'spades-1' }],
        [], [], [], [], [], [],
      ],
      score: 0,
      moves: 0,
      history: [],
    };
    for (let f = 1; f < 4; f += 1) {
      const suit = sol.SUITS[f];
      for (let r = 1; r <= 13; r += 1) {
        state.foundations[f].push({ suit, rank: r, faceUp: true, id: `${suit}-${r}` });
      }
    }
    for (let r = 13; r >= 3; r -= 1) {
      state.tableau[2].push({ suit: 'spades', rank: r, faceUp: true, id: `spades-${r}` });
    }

    assert.equal(sol.canAutoComplete(state), true);
    while (sol.stepAutoComplete(state)) {
      /* Advance until all spades reach foundation. */
    }
    assert.equal(sol.isWon(state), true);
  });
});

describe('SkiFree engine', () => {
  const ski = require('./assets/games/skifree.js');

  const velocityCases = [
    { name: 'stopped skier has zero velocity', dir: 'stop', fast: false, wantVx: 0, wantVy: 0 },
    { name: 'straight downhill moves at base speed', dir: 0, fast: false, wantVx: 0, wantVy: 260 },
    { name: 'diagonal left moves left and down', dir: -1, fast: false, wantVx: -95, wantVy: 210 },
    { name: 'hard right moves mostly right', dir: 2, fast: false, wantVx: 150, wantVy: 110 },
    { name: 'fast mode outruns Yeti chase speed', dir: 0, fast: true, wantVx: 0, wantVy: 429 },
  ];

  for (const tc of velocityCases) {
    it(tc.name, () => {
      const v = ski.directionVelocity(tc.dir, tc.fast);
      assert.equal(Math.round(v.vx), tc.wantVx);
      assert.equal(Math.round(v.vy), tc.wantVy);
    });
  }

  it('fast downhill speed exceeds Yeti chase speed while normal speed is slower', () => {
    const normal = ski.directionVelocity(0, false).vy;
    const fast = ski.directionVelocity(0, true).vy;
    assert.ok(normal < ski.YETI_SPEED);
    assert.ok(fast > ski.YETI_SPEED);
  });

  it('launches off ramp for air time and +50 style points', () => {
    const state = ski.createState();
    state.status = 'playing';
    state.dir = 0;
    state.obstacles = [{ kind: 'ramp', x: state.skierX, y: state.skierY + 8, hit: false }];
    ski.stepGame(state, 0.05, () => 0.5);
    assert.ok(state.airTime > 0.5);
    assert.equal(state.style, 50);
  });

  it('crashes into tree on ground but jumps safely over rocks while airborne', () => {
    const ground = ski.createState();
    ground.status = 'playing';
    ground.dir = 0;
    ground.obstacles = [{ kind: 'tree', x: ground.skierX, y: ground.skierY + 6, hit: false }];
    ski.stepGame(ground, 0.05, () => 0.5);
    assert.ok(ground.crashTimer > 0);

    const airborne = ski.createState();
    airborne.status = 'playing';
    airborne.dir = 0;
    airborne.airTime = 0.6;
    airborne.obstacles = [{ kind: 'rock', x: airborne.skierX, y: airborne.skierY + 6, hit: false }];
    ski.stepGame(airborne, 0.05, () => 0.5);
    assert.equal(airborne.crashTimer, 0);
  });

  it('spawns Yeti at 2000m and eats a normal-speed skier', () => {
    const state = ski.createState();
    state.status = 'playing';
    state.dir = 0;
    state.skierY = ski.YETI_TRIGGER_METERS * ski.PIXELS_PER_METER;
    state.obstacles = [];
    ski.stepGame(state, 0.05, () => 0.5);
    assert.equal(state.yeti.active, true);

    for (let i = 0; i < 120 && state.status === 'playing'; i += 1) {
      state.obstacles = [];
      ski.stepGame(state, 0.05, () => 0.5);
    }
    assert.equal(state.status, 'eaten');
  });
});
