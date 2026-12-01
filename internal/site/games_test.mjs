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
