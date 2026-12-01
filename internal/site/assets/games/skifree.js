/* Windows 95 SkiFree (ski32.exe) - pure physics engine + crisp pixel canvas renderer.
   Zero dependencies, zero HTML inline style attributes (CSP style-src safe). */

(root => {
  const VIEW_W = 560;
  const VIEW_H = 420;
  const PIXELS_PER_METER = 18;
  const YETI_TRIGGER_METERS = 2000;
  const YETI_SPEED = 360;
  const FAST_MULT = 1.65;

  const BASE_VEL = {
    stop: { vx: 0, vy: 0 },
    '-2': { vx: -150, vy: 110 },
    '-1': { vx: -95, vy: 210 },
    0: { vx: 0, vy: 260 },
    1: { vx: 95, vy: 210 },
    2: { vx: 150, vy: 110 },
  };

  const directionVelocity = (dir, fast) => {
    const key = String(dir);
    const base = BASE_VEL[key] || BASE_VEL.stop;
    const mult = fast ? FAST_MULT : 1;
    return {
      vx: base.vx * mult,
      vy: base.vy * mult,
    };
  };

  const pickObstacleKind = r => {
    if (r < 0.42) return 'tree';
    if (r < 0.56) return 'tall-tree';
    if (r < 0.67) return 'rock';
    if (r < 0.77) return 'stump';
    if (r < 0.87) return 'mogul';
    if (r < 0.95) return 'ramp';
    return 'dog';
  };

  const createState = () => ({
    status: 'ready', /* 'ready' | 'playing' | 'paused' | 'eaten' */
    skierX: 0,
    skierY: 0,
    dir: 'stop',
    fast: false,
    airTime: 0,
    crashTimer: 0,
    elapsed: 0,
    style: 0,
    nextSpawnY: 320,
    obstacles: [
      { kind: 'tree', x: -165, y: 70, vx: 0, hit: false },
      { kind: 'tall-tree', x: 145, y: 85, vx: 0, hit: false },
      { kind: 'mogul', x: -55, y: 120, vx: 0, hit: false },
      { kind: 'ramp', x: 42, y: 155, vx: 0, hit: false },
      { kind: 'tree', x: -120, y: 195, vx: 0, hit: false },
      { kind: 'rock', x: 115, y: 215, vx: 0, hit: false },
      { kind: 'stump', x: -18, y: 245, vx: 0, hit: false },
      { kind: 'tall-tree', x: 185, y: 255, vx: 0, hit: false },
    ],
    tracks: [],
    yeti: {
      active: false,
      x: 0,
      y: 0,
      animPhase: 0,
      eatTimer: 0,
    },
  });

  const spawnBand = (state, y, rng) => {
    const count = 2 + Math.floor(rng() * 3);
    for (let i = 0; i < count; i += 1) {
      const kind = pickObstacleKind(rng());
      const x = state.skierX + (rng() - 0.5) * (VIEW_W * 1.9);
      const oy = y + rng() * 90;
      state.obstacles.push({
        kind,
        x,
        y: oy,
        vx: kind === 'dog' ? (rng() > 0.5 ? 55 : -55) : 0,
        hit: false,
      });
    }
  };

  const triggerJump = state => {
    if (state.status !== 'playing' || state.airTime > 0 || state.crashTimer > 0) return false;
    state.airTime = 0.42;
    state.style += 10;
    return true;
  };

  const stepGame = (state, dt, rng = Math.random) => {
    if (state.status !== 'playing') return;
    const clampedDt = Math.min(Math.max(dt, 0), 0.1);
    state.elapsed += clampedDt;

    if (state.crashTimer > 0) {
      state.crashTimer = Math.max(0, state.crashTimer - clampedDt);
    }

    if (state.airTime > 0) {
      state.airTime = Math.max(0, state.airTime - clampedDt);
    }

    let vx = 0;
    let vy = 0;
    if (state.crashTimer <= 0) {
      const vel = directionVelocity(state.dir, state.fast);
      vx = vel.vx;
      vy = vel.vy;
      state.skierX += vx * clampedDt;
      state.skierY += vy * clampedDt;

      if (vy > 0 && state.airTime <= 0) {
        state.tracks.push({ x: state.skierX, y: state.skierY });
        if (state.tracks.length > 90) state.tracks.shift();
      }
    }

    while (state.nextSpawnY < state.skierY + VIEW_H + 140) {
      spawnBand(state, state.nextSpawnY, rng);
      state.nextSpawnY += 95;
    }

    /* Update moving obstacles & test collisions */
    const pruneTop = state.skierY - VIEW_H;
    for (let i = state.obstacles.length - 1; i >= 0; i -= 1) {
      const ob = state.obstacles[i];
      if (ob.y < pruneTop) {
        state.obstacles.splice(i, 1);
        continue;
      }
      if (ob.vx) {
        ob.x += ob.vx * clampedDt;
      }
      if (ob.hit) continue;

      const dx = Math.abs(ob.x - state.skierX);
      const dy = Math.abs(ob.y - state.skierY);
      if (dx < 16 && dy < 14) {
        if (ob.kind === 'ramp') {
          ob.hit = true;
          state.airTime = Math.max(state.airTime, 0.85);
          state.style += 50;
        } else if (ob.kind === 'mogul') {
          ob.hit = true;
          if (state.airTime <= 0) {
            state.airTime = 0.35;
            state.style += 15;
          }
        } else if (state.airTime <= 0 && state.crashTimer <= 0) {
          ob.hit = true;
          state.crashTimer = 0.7;
          state.fast = false;
        }
      }
    }

    /* Abominable Snowman spawns at 2,000m */
    const distMeters = Math.floor(state.skierY / PIXELS_PER_METER);
    if (!state.yeti.active && distMeters >= YETI_TRIGGER_METERS) {
      state.yeti.active = true;
      state.yeti.x = state.skierX + 210;
      state.yeti.y = state.skierY - 60;
    }

    if (state.yeti.active) {
      state.yeti.animPhase += clampedDt * 8;
      const dx = state.skierX - state.yeti.x;
      const dy = state.skierY - state.yeti.y;
      const dist = Math.hypot(dx, dy);
      if (dist < 18) {
        state.status = 'eaten';
        state.yeti.x = state.skierX;
        state.yeti.y = state.skierY;
        state.yeti.eatTimer = 0;
        return;
      }
      const step = Math.min(dist, YETI_SPEED * clampedDt);
      state.yeti.x += (dx / dist) * step;
      state.yeti.y += (dy / dist) * step;
    }
  };

  /* --- Pixel Sprite Drawing --- */
  const drawTree = (ctx, x, y, tall) => {
    ctx.fillStyle = '#6b4226';
    ctx.fillRect(x - 3, y - 4, 6, 9);
    const layers = tall ? 4 : 3;
    for (let i = 0; i < layers; i += 1) {
      const w = 22 - i * 4;
      const ly = y - 4 - i * 9;
      ctx.fillStyle = i % 2 === 0 ? '#116622' : '#1a8430';
      ctx.beginPath();
      ctx.moveTo(x, ly - 12);
      ctx.lineTo(x - w / 2, ly);
      ctx.lineTo(x + w / 2, ly);
      ctx.closePath();
      ctx.fill();
    }
  };

  const drawRock = (ctx, x, y) => {
    ctx.fillStyle = '#6e737b';
    ctx.fillRect(x - 10, y - 5, 20, 10);
    ctx.fillStyle = '#9aa1ab';
    ctx.fillRect(x - 8, y - 7, 13, 4);
    ctx.fillStyle = '#3d4147';
    ctx.fillRect(x - 10, y + 3, 20, 2);
  };

  const drawStump = (ctx, x, y) => {
    ctx.fillStyle = '#7c4d2b';
    ctx.fillRect(x - 8, y - 5, 16, 10);
    ctx.fillStyle = '#cfa77d';
    ctx.fillRect(x - 7, y - 6, 14, 4);
  };

  const drawRamp = (ctx, x, y) => {
    const stripes = ['#e52521', '#f7c600', '#1fa036', '#1c6dd0'];
    stripes.forEach((color, idx) => {
      ctx.fillStyle = color;
      ctx.fillRect(x - 14, y - 6 + idx * 3, 28, 3);
    });
    ctx.strokeStyle = '#0a0a0a';
    ctx.lineWidth = 1;
    ctx.strokeRect(x - 14, y - 6, 28, 12);
  };

  const drawMogul = (ctx, x, y) => {
    ctx.strokeStyle = '#9bb2c9';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(x, y + 4, 11, Math.PI * 1.15, Math.PI * 1.85);
    ctx.stroke();
  };

  const drawDog = (ctx, x, y, vx) => {
    const dir = vx >= 0 ? 1 : -1;
    ctx.fillStyle = '#8b5a2b';
    ctx.fillRect(x - 7, y - 4, 14, 7);
    ctx.fillRect(x + (dir > 0 ? 5 : -10), y - 8, 5, 5);
    ctx.fillStyle = '#0a0a0a';
    ctx.fillRect(x - 6, y + 3, 2, 4);
    ctx.fillRect(x + 4, y + 3, 2, 4);
  };

  const drawSkier = (ctx, x, y, state) => {
    const lift = state.airTime > 0 ? Math.sin(Math.min(1, state.airTime / 0.85) * Math.PI) * 18 : 0;

    /* Shadow on snow */
    ctx.fillStyle = 'rgba(0, 0, 0, 0.16)';
    ctx.fillRect(x - 8, y + 6, 16, 4);

    const sy = y - lift;

    if (state.crashTimer > 0) {
      /* Tumbled in snow */
      ctx.fillStyle = '#1c4fb8';
      ctx.fillRect(x - 10, sy - 2, 20, 6);
      ctx.fillStyle = '#d62828';
      ctx.fillRect(x - 6, sy - 7, 12, 6);
      ctx.fillStyle = '#ffd1a9';
      ctx.fillRect(x - 3, sy - 11, 6, 5);
      ctx.strokeStyle = '#0a0a0a';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.moveTo(x - 14, sy + 4);
      ctx.lineTo(x + 12, sy - 6);
      ctx.stroke();
      return;
    }

    /* Skis */
    const angle = state.dir === 'stop' ? 0 : Number(state.dir) * 4;
    ctx.strokeStyle = '#1a1a1a';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(x - 4 - angle, sy - 1);
    ctx.lineTo(x - 4 + angle, sy + 10);
    ctx.moveTo(x + 4 - angle, sy - 1);
    ctx.lineTo(x + 4 + angle, sy + 10);
    ctx.stroke();

    /* Pants */
    ctx.fillStyle = '#1c4fb8';
    ctx.fillRect(x - 4, sy - 4, 8, 7);

    /* Jacket */
    ctx.fillStyle = '#d62828';
    ctx.fillRect(x - 5, sy - 12, 10, 9);

    /* Arms / trick spread when airborne */
    ctx.strokeStyle = '#d62828';
    ctx.lineWidth = 2;
    ctx.beginPath();
    if (state.airTime > 0) {
      ctx.moveTo(x - 10, sy - 16);
      ctx.lineTo(x + 10, sy - 16);
    } else {
      ctx.moveTo(x - 8, sy - 7);
      ctx.lineTo(x + 8, sy - 7);
    }
    ctx.stroke();

    /* Head + knit cap */
    ctx.fillStyle = '#ffd1a9';
    ctx.fillRect(x - 3, sy - 17, 6, 5);
    ctx.fillStyle = '#000080';
    ctx.fillRect(x - 4, sy - 20, 8, 4);
  };

  const drawYeti = (ctx, x, y, phase, eaten) => {
    const armUp = Math.floor(phase) % 2 === 0;
    /* Fur body */
    ctx.fillStyle = '#8b939c';
    ctx.fillRect(x - 11, y - 24, 22, 24);
    ctx.fillStyle = '#c8cfd6';
    ctx.fillRect(x - 8, y - 22, 16, 18);

    /* Arms */
    ctx.fillStyle = '#8b939c';
    ctx.fillRect(x - 18, armUp ? y - 30 : y - 16, 7, 14);
    ctx.fillRect(x + 11, armUp ? y - 16 : y - 30, 7, 14);

    /* Legs */
    ctx.fillRect(x - 9, y, 6, 10);
    ctx.fillRect(x + 3, y, 6, 10);

    /* Red eyes & fangs */
    ctx.fillStyle = '#e00000';
    ctx.fillRect(x - 5, y - 19, 3, 3);
    ctx.fillRect(x + 2, y - 19, 3, 3);

    ctx.fillStyle = '#0a0a0a';
    ctx.fillRect(x - 6, y - 12, 12, eaten ? 6 : 4);
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(x - 4, y - 12, 2, 2);
    ctx.fillRect(x + 2, y - 12, 2, 2);
  };

  const BEST_KEY = 'rustatian-skifree-best';

  const readBest = () => {
    try {
      const v = Number(localStorage.getItem(BEST_KEY));
      return Number.isFinite(v) && v > 0 ? Math.floor(v) : 0;
    } catch {
      return 0;
    }
  };

  const writeBest = meters => {
    try {
      localStorage.setItem(BEST_KEY, String(Math.floor(meters)));
    } catch {
      /* Ignore storage restrictions. */
    }
  };

  const mount = (container, api) => {
    let state = createState();
    let bestMeters = readBest();
    let rafId = 0;
    let lastTs = 0;

    const menubar = document.createElement('div');
    menubar.className = 'w95-menubar';
    menubar.setAttribute('role', 'toolbar');
    menubar.setAttribute('aria-label', 'SkiFree controls');

    const newBtn = document.createElement('button');
    newBtn.type = 'button';
    newBtn.className = 'w95-menu-btn';
    newBtn.textContent = 'New Run';

    const pauseBtn = document.createElement('button');
    pauseBtn.type = 'button';
    pauseBtn.className = 'w95-menu-btn';
    pauseBtn.textContent = 'Pause (P)';

    const fastBtn = document.createElement('button');
    fastBtn.type = 'button';
    fastBtn.className = 'w95-menu-btn';
    fastBtn.textContent = 'Fast Mode (F)';
    fastBtn.setAttribute('aria-pressed', 'false');

    menubar.append(newBtn, pauseBtn, fastBtn);

    const stageWrap = document.createElement('div');
    stageWrap.className = 'w95-pane ski-stage';

    const canvas = document.createElement('canvas');
    canvas.className = 'ski-canvas';
    canvas.width = VIEW_W;
    canvas.height = VIEW_H;
    canvas.tabIndex = 0;
    canvas.setAttribute('aria-label', 'SkiFree snow slope');

    stageWrap.appendChild(canvas);
    container.append(menubar, stageWrap);

    const ctx = canvas.getContext('2d');

    const syncButtons = () => {
      fastBtn.setAttribute('aria-pressed', state.fast ? 'true' : 'false');
      pauseBtn.textContent = state.status === 'paused' ? 'Resume (P)' : 'Pause (P)';
    };

    const drawFrame = () => {
      if (!ctx) return;
      ctx.fillStyle = '#f8fbff';
      ctx.fillRect(0, 0, VIEW_W, VIEW_H);

      const camX = state.skierX - VIEW_W / 2;
      const camY = state.skierY - 135;

      /* Ski tracks */
      ctx.fillStyle = '#d3e0ee';
      for (const t of state.tracks) {
        const tx = Math.round(t.x - camX);
        const ty = Math.round(t.y - camY);
        if (ty >= -10 && ty <= VIEW_H + 10) {
          ctx.fillRect(tx - 5, ty + 6, 2, 5);
          ctx.fillRect(tx + 3, ty + 6, 2, 5);
        }
      }

      /* Obstacles sorted by y */
      const sorted = state.obstacles.slice().sort((a, b) => a.y - b.y);
      for (const ob of sorted) {
        const sx = Math.round(ob.x - camX);
        const sy = Math.round(ob.y - camY);
        if (sx < -40 || sx > VIEW_W + 40 || sy < -50 || sy > VIEW_H + 50) continue;
        if (ob.kind === 'tree') drawTree(ctx, sx, sy, false);
        else if (ob.kind === 'tall-tree') drawTree(ctx, sx, sy, true);
        else if (ob.kind === 'rock') drawRock(ctx, sx, sy);
        else if (ob.kind === 'stump') drawStump(ctx, sx, sy);
        else if (ob.kind === 'ramp') drawRamp(ctx, sx, sy);
        else if (ob.kind === 'mogul') drawMogul(ctx, sx, sy);
        else if (ob.kind === 'dog') drawDog(ctx, sx, sy, ob.vx);
      }

      /* Skier (hidden after eaten) */
      const skierScreenX = Math.round(state.skierX - camX);
      const skierScreenY = Math.round(state.skierY - camY);
      if (state.status !== 'eaten') {
        drawSkier(ctx, skierScreenX, skierScreenY, state);
      }

      /* Yeti */
      if (state.yeti.active) {
        const yx = Math.round(state.yeti.x - camX);
        const yy = Math.round(state.yeti.y - camY);
        drawYeti(ctx, yx, yy, state.yeti.animPhase, state.status === 'eaten');
      }

      /* Classic Win95 top-right scoreboard HUD */
      const dist = Math.floor(state.skierY / PIXELS_PER_METER);
      const vel = state.crashTimer > 0 ? { vy: 0 } : directionVelocity(state.dir, state.fast);
      const speedMs = Math.round(vel.vy / PIXELS_PER_METER);

      ctx.fillStyle = '#ffffff';
      ctx.strokeStyle = '#0a0a0a';
      ctx.lineWidth = 1.5;
      ctx.fillRect(VIEW_W - 144, 8, 136, 92);
      ctx.strokeRect(VIEW_W - 144, 8, 136, 92);

      ctx.fillStyle = '#0a0a0a';
      ctx.font = 'bold 12px monospace';
      ctx.fillText(`Time:  ${state.elapsed.toFixed(1)}s`, VIEW_W - 136, 26);
      ctx.fillText(`Dist:  ${dist}m`, VIEW_W - 136, 44);
      ctx.fillText(`Speed: ${speedMs}m/s`, VIEW_W - 136, 62);
      ctx.fillText(`Style: ${state.style}`, VIEW_W - 136, 80);
      ctx.fillText(`Best:  ${bestMeters}m`, VIEW_W - 136, 95);

      /* Context banners */
      if (state.status === 'ready') {
        ctx.fillStyle = 'rgba(255, 255, 255, 0.92)';
        ctx.fillRect(60, VIEW_H - 64, VIEW_W - 120, 44);
        ctx.strokeRect(60, VIEW_H - 64, VIEW_W - 120, 44);
        ctx.fillStyle = '#000080';
        ctx.font = 'bold 13px monospace';
        ctx.fillText('Press Down / Arrow Keys or click slope to ski', 96, VIEW_H - 44);
        ctx.fillStyle = '#0a0a0a';
        ctx.font = '12px monospace';
        ctx.fillText('Space = Jump  |  F = Fast Mode (outrun Yeti at 2000m)', 84, VIEW_H - 28);
      } else if (state.yeti.active && state.status === 'playing' && !state.fast) {
        ctx.fillStyle = '#fff3cd';
        ctx.fillRect(10, 8, 250, 26);
        ctx.strokeRect(10, 8, 250, 26);
        ctx.fillStyle = '#b00020';
        ctx.font = 'bold 12px monospace';
        ctx.fillText('YETI CHASE! Press F to go FAST!', 20, 25);
      } else if (state.status === 'eaten') {
        ctx.fillStyle = '#c0c0c0';
        ctx.fillRect(120, 150, 320, 100);
        ctx.strokeRect(120, 150, 320, 100);
        ctx.fillStyle = '#000080';
        ctx.fillRect(122, 152, 316, 22);
        ctx.fillStyle = '#ffffff';
        ctx.font = 'bold 12px monospace';
        ctx.fillText('SkiFree - Eaten by the Yeti!', 132, 167);
        ctx.fillStyle = '#0a0a0a';
        ctx.font = 'bold 13px monospace';
        ctx.fillText(`Distance: ${dist}m · Style: ${state.style}`, 142, 200);
        ctx.font = '12px monospace';
        ctx.fillText('Press Enter or click New Run to try again', 136, 226);
      } else if (state.status === 'paused') {
        ctx.fillStyle = 'rgba(192, 192, 192, 0.94)';
        ctx.fillRect(190, 175, 180, 54);
        ctx.strokeRect(190, 175, 180, 54);
        ctx.fillStyle = '#000080';
        ctx.font = 'bold 15px monospace';
        ctx.fillText('PAUSED', 252, 207);
      }
    };

    const stopLoop = () => {
      if (rafId) {
        window.cancelAnimationFrame(rafId);
        rafId = 0;
      }
    };

    const tick = ts => {
      if (!api.isVisible()) {
        stopLoop();
        return;
      }
      const dt = lastTs ? (ts - lastTs) / 1000 : 0.016;
      lastTs = ts;

      if (state.status === 'playing') {
        stepGame(state, dt);
        const dist = Math.floor(state.skierY / PIXELS_PER_METER);
        if (dist > bestMeters) {
          bestMeters = dist;
          writeBest(bestMeters);
        }
        if (state.status === 'eaten') {
          api.setStatus(`Eaten at ${dist}m · Best: ${bestMeters}m · Press Enter to restart`);
          api.announce(`SkiFree game over at ${dist} meters`);
        } else {
          const fastNote = state.fast ? ' · FAST' : '';
          api.setStatus(`Dist: ${dist}m · Style: ${state.style} · Best: ${bestMeters}m${fastNote}`);
        }
      } else if (state.status === 'eaten') {
        state.yeti.animPhase += dt * 6;
      }

      drawFrame();
      rafId = window.requestAnimationFrame(tick);
    };

    const ensureLoop = () => {
      if (rafId || !api.isVisible()) return;
      lastTs = 0;
      rafId = window.requestAnimationFrame(tick);
    };

    const resetRun = () => {
      state = createState();
      syncButtons();
      api.setStatus(`Arrows or Mouse to ski · F = Fast · Best: ${bestMeters}m`);
      drawFrame();
      ensureLoop();
      canvas.focus();
    };

    const startIfReady = dir => {
      if (state.status === 'ready') {
        state.status = 'playing';
      }
      if (state.status === 'playing') {
        state.dir = dir;
        ensureLoop();
      }
    };

    const handleKey = event => {
      if (!api.isActive()) return;
      const key = event.key;
      if (key === 'ArrowDown' || key === 's' || key === 'S') {
        event.preventDefault();
        startIfReady(0);
      } else if (key === 'ArrowLeft' || key === 'a' || key === 'A') {
        event.preventDefault();
        if (state.status === 'ready') startIfReady(-1);
        else if (state.status === 'playing') {
          const cur = state.dir === 'stop' ? 0 : Number(state.dir);
          state.dir = Math.max(-2, cur - 1);
        }
      } else if (key === 'ArrowRight' || key === 'd' || key === 'D') {
        event.preventDefault();
        if (state.status === 'ready') startIfReady(1);
        else if (state.status === 'playing') {
          const cur = state.dir === 'stop' ? 0 : Number(state.dir);
          state.dir = Math.min(2, cur + 1);
        }
      } else if (key === 'ArrowUp' || key === 'w' || key === 'W') {
        event.preventDefault();
        if (state.status === 'playing') state.dir = 'stop';
      } else if (key === ' ') {
        event.preventDefault();
        if (state.status === 'ready') startIfReady(0);
        else triggerJump(state);
      } else if (key === 'f' || key === 'F') {
        event.preventDefault();
        state.fast = !state.fast;
        syncButtons();
      } else if (key === 'p' || key === 'P') {
        event.preventDefault();
        if (state.status === 'playing') state.status = 'paused';
        else if (state.status === 'paused') state.status = 'playing';
        syncButtons();
      } else if ((key === 'Enter' || key === 'r' || key === 'R') && state.status === 'eaten') {
        event.preventDefault();
        resetRun();
      }
    };

    const steerFromPointer = event => {
      const rect = canvas.getBoundingClientRect();
      const px = ((event.clientX - rect.left) / rect.width) * VIEW_W;
      const py = ((event.clientY - rect.top) / rect.height) * VIEW_H;
      const dx = px - VIEW_W / 2;
      const dy = py - 135;
      if (dy < -12) {
        if (state.status === 'ready') {
          startIfReady(0);
        } else if (state.status === 'playing') {
          state.dir = 'stop';
        }
        return;
      }
      let dir = 0;
      if (dx < -130) dir = -2;
      else if (dx < -35) dir = -1;
      else if (dx > 130) dir = 2;
      else if (dx > 35) dir = 1;
      startIfReady(dir);
    };

    canvas.addEventListener('pointermove', event => {
      if (state.status === 'playing') steerFromPointer(event);
    });

    canvas.addEventListener('click', event => {
      canvas.focus();
      if (state.status === 'eaten') {
        resetRun();
      } else if (state.status === 'ready') {
        steerFromPointer(event);
      } else if (state.status === 'playing') {
        triggerJump(state);
      }
    });

    window.addEventListener('keydown', handleKey);

    newBtn.addEventListener('click', resetRun);
    pauseBtn.addEventListener('click', () => {
      if (state.status === 'playing') state.status = 'paused';
      else if (state.status === 'paused') state.status = 'playing';
      syncButtons();
      drawFrame();
    });
    fastBtn.addEventListener('click', () => {
      state.fast = !state.fast;
      syncButtons();
    });

    api.onVisibilityChange(visible => {
      if (!visible) {
        stopLoop();
        if (state.status === 'playing') {
          state.status = 'paused';
          syncButtons();
        }
      } else {
        drawFrame();
        ensureLoop();
      }
    });

    resetRun();
  };

  const exportsObj = {
    VIEW_W,
    VIEW_H,
    PIXELS_PER_METER,
    YETI_TRIGGER_METERS,
    YETI_SPEED,
    directionVelocity,
    createState,
    triggerJump,
    stepGame,
    mount,
  };

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = exportsObj;
  } else {
    root.RustatianGames = root.RustatianGames || {};
    root.RustatianGames.skifree = exportsObj;
  }
})(typeof window !== 'undefined' ? window : globalThis);
