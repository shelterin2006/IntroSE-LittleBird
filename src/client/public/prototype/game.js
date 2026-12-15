// Little Bird – walkable Night City (Phaser 4) for the click-through prototype.
// City, people and icons are drawn by city.js; this file adds movement, collisions, the camera, NPC dialogue,
// objects and animation (neon flicker, windows, cars, rain, idle / walking people). The Sim Room door opens the Words screen.
// World units are screen pixels of the ×3 city canvas (1 art px = 3 px).
// play.js calls startNightCity(container, api) the first time the World map screen opens.
// The React client reuses it with optional hooks: api.tagLayer (the element whose tags follow the
// camera), api.npcs({ talk }) (replaces the story NPCs), api.birdie({ talk }), api.extras = false (no
// vending machines or data shards) and api.width/api.height; destroy() removes listeners and the game.

function startNightCity(container, api) {
  const A = SCALE;                       // art pixel → world pixel
  const art = (x, y) => ({ x: x * A, y: y * A });
  const ZOOM = 2;
  const SPEED = 75 * A;                  // world px per second
  const $ = (sel, root = container) => root.querySelector(sel);
  const $$ = (sel, root = container) => [...root.querySelectorAll(sel)];
  const hex = c => parseInt(c.slice(1), 16);
  const rand = (a, b) => a + Math.random() * (b - a);

  // ---------- People frames: stand, two walk poses, back view and a blink, built from the city.js body ----------
  const STEP = [[14, "....OPPO.OPPO..."], [15, "...OBBO...OBBO.."]];
  const TOGETHER = [[14, ".....OPPPPO....."], [15, ".....OBBBBO....."]];
  const BACK = [[5, "...OHHHHHHHHO..."], [6, "...OHHHHHHHHO..."], [7, "...OHHHHHHHHO..."], [8, "....OHHHHHHO...."]];
  const BLINK = [[6, "...OSSSSSSSSO..."]];
  function frame(key, overlays) {
    const { grid, pal } = person(key);
    const rows = grid.map(r => [...r]);
    overlays.forEach(([j, over]) => [...over].forEach((ch, i) => { if (ch !== ".") rows[j][i] = ch; }));
    const cv = document.createElement("canvas");
    cv.width = cv.height = 16 * A;
    drawGrid(cv.getContext("2d"), rows.map(r => r.join("")), pal, 0, 0, A);
    return cv;
  }
  function addPeople(scene, keys) {
    keys.forEach(key => {
      if (scene.textures.exists(`${key}-down-0`)) return;
      const blink = PEOPLE[key].face ? [] : BLINK;
      [["down-0", []], ["down-1", STEP], ["down-2", TOGETHER], ["up-0", BACK], ["up-1", [...BACK, ...STEP]], ["up-2", [...BACK, ...TOGETHER]], ["blink", blink]]
        .forEach(([name, over]) => scene.textures.addCanvas(`${key}-${name}`, frame(key, over)));
    });
  }
  function iconCanvas(name, s = A) {
    const grid = ART[name], cv = document.createElement("canvas");
    cv.width = Math.max(...grid.map(r => r.length)) * s; cv.height = grid.length * s;
    drawGrid(cv.getContext("2d"), grid, ART_PAL, 0, 0, s);
    return cv;
  }
  const glowKey = (scene, c) => { const k = `glow-${c}`; if (!scene.textures.exists(k)) scene.textures.addCanvas(k, glowCanvas(c)); return k; };

  // ---------- DOM layers: tags follow the camera; prompt, dialogue, flashcard and HUD stay in screen space ----------
  container.classList.add("game");
  container.tabIndex = -1;
  const cityTags = api.tagLayer || $("[data-sectors]");
  const prompt = document.createElement("div");
  prompt.className = "game-prompt"; prompt.hidden = true;
  const dialog = document.createElement("div");
  dialog.className = "panel game-dialog"; dialog.hidden = true;
  const ribbon = uiNode("div", "abs", uiNode("div", "ribbon", uiNode("span")));
  Object.assign(ribbon.style, { left: "132px", top: "-38px" });
  const arrow = uiNode("div", "abs", uiNode("span", "tri down"));
  Object.assign(arrow.style, { right: "14px", bottom: "10px" });
  dialog.append(uiNode("div", "panel-ornate game-portrait"), ribbon, uiNode("div", "game-text"),
    uiNode("div", "game-choices"), arrow);
  const help = document.createElement("div");
  help.className = "game-help";
  renderFormattedText(help, "<b>WASD</b> / <b>↑↓←→</b> or <b>click</b> to walk · <b>E</b> talk / use · <b>B</b> Birdie · <b>1–4</b> choose");
  container.append(prompt, dialog, help);

  // ---------- Input: own listeners on event.code (the physical key), so Vietnamese input methods cannot block it ----------
  let active = true, goal = null, here = null;   // `here` = the city scene once Phaser has created it
  const held = new Set(), tapped = new Set();
  const typing = e => /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName);
  const onKeyDown = e => {
    if (!active || typing(e) || (e.repeat && !held.has(e.code))) return;
    if (!held.has(e.code)) tapped.add(e.code);
    held.add(e.code);
    if (e.code.startsWith("Arrow") || e.code === "Space") e.preventDefault();
  };
  const onKeyUp = e => held.delete(e.code);
  const onBlur = () => held.clear();
  addEventListener("keydown", onKeyDown);
  addEventListener("keyup", onKeyUp);
  addEventListener("blur", onBlur);
  const down = (...codes) => codes.some(c => held.has(c));
  const pressed = (...codes) => codes.some(c => tapped.has(c));
  const DIGITS = [["Digit1", "Numpad1"], ["Digit2", "Numpad2"], ["Digit3", "Numpad3"], ["Digit4", "Numpad4"]];

  // Mouse: click the floor to walk there; click a person, door, machine or terminal to walk up to it and use it.
  container.addEventListener("pointerdown", e => {
    container.focus({ preventScroll: true });
    if (!active || talking || !here || e.target.closest(".zone-tag, .lock, .game-dialog, .game-help")) return;
    const rect = container.getBoundingClientRect(), css = rect.width / container.offsetWidth, view = here.cameras.main.worldView;
    const wx = (view.x + (e.clientX - rect.left) / css / ZOOM) / A, wy = (view.y + (e.clientY - rect.top) / css / ZOOM) / A;
    const hit = here.targets.map(t => ({ t, d: Math.hypot(t.at[0] - wx, t.at[1] - (wy + 6)) })).filter(o => o.d < 12).sort((a, b) => a.d - b.d)[0];
    goal = hit ? { x: hit.t.at[0], y: hit.t.at[1] + 4, target: hit.t } : { x: wx, y: wy, target: null };
  });

  // ---------- Dialogue box (up to 4 choices) ----------
  let talking = null;   // { lines, i, choices, resolve, who }
  function talk(name, who, lines, choices = []) {
    return new Promise(resolve => {
      dialog.hidden = false;
      $(".ribbon span", dialog).textContent = name.toUpperCase();
      $(".game-portrait", dialog).replaceChildren(actorCanvas("bird", who, 6));
      renderIcons();
      talking = { lines, i: 0, choices, resolve, who };
      renderLine();
    });
  }
  function renderLine() {
    const t = talking, last = t.i === t.lines.length - 1;
    renderFormattedText($(".game-text", dialog), t.lines[t.i]);
    const box = $(".game-choices", dialog);
    box.replaceChildren();
    if (last) t.choices.forEach((choice, index) => {
      const option = uiNode("div", "opt", uiNode("span", "k", String(index + 1)), uiNode("span", "", choice));
      option.dataset.k = index;
      option.addEventListener("click", () => choose(index));
      box.append(option);
    });
    $(".tri", dialog).style.visibility = last && t.choices.length ? "hidden" : "visible";
  }
  function advance() {
    const t = talking;
    if (t.i < t.lines.length - 1) { t.i++; renderLine(); return; }
    if (!t.choices.length) close(-1);
  }
  function choose(k) { if (talking && talking.i === talking.lines.length - 1 && k < talking.choices.length) close(k); }
  function close(k) { const r = talking.resolve; talking = null; dialog.hidden = true; r(k); }
  dialog.addEventListener("click", e => { if (!e.target.closest(".opt")) advance(); });

  // ---------- Player, Birdie and the shared walking logic ----------
  function spawnPlayer(scene, x, y) {
    scene.playerShadow = scene.add.ellipse(x, y, 30, 9, 0x000000, 0.45);
    scene.player = scene.add.sprite(x, y, "dung-down-0").setOrigin(0.5, 1);
    scene.droneShadow = scene.add.ellipse(x, y, 16, 5, 0x000000, 0.3);
    scene.drone = scene.add.image(x + 30, y - 70, "birdie");
    scene.droneGlow = scene.add.image(x, y, glowKey(scene, PAL.cyan)).setBlendMode(Phaser.BlendModes.ADD).setScale(0.9).setAlpha(0.35);
    scene.facing = "down"; scene.step = 0; scene.stepTime = 0;
  }
  function placePlayer(scene, x, y, facing) {
    scene.player.setPosition(x * A, y * A);
    scene.drone.setPosition(x * A + 30, y * A - 70);
    scene.facing = facing; goal = null;
  }
  function stepPlayer(scene, time, delta, blocked) {
    const key = { up: ["KeyW", "ArrowUp"], down: ["KeyS", "ArrowDown"], left: ["KeyA", "ArrowLeft"], right: ["KeyD", "ArrowRight"] };
    const p = scene.player;
    if (!talking) {
      let vx = (down(...key.right) ? 1 : 0) - (down(...key.left) ? 1 : 0);
      let vy = (down(...key.down) ? 1 : 0) - (down(...key.up) ? 1 : 0);
      if (vx || vy) goal = null;
      else if (goal) {
        const gx = goal.x - p.x / A, gy = goal.y - p.y / A, d = Math.hypot(gx, gy);
        const t = goal.target, arrived = d < 1.5 || (t && Math.hypot(t.at[0] - p.x / A, t.at[1] - p.y / A) < t.r - 2);
        if (arrived) { goal = null; if (t) t.act(); }
        else { vx = gx / d; vy = gy / d; }
      }
      if (vx && vy && !goal) { vx *= Math.SQRT1_2; vy *= Math.SQRT1_2; }
      const dist = SPEED * delta / 1000, ox = p.x, oy = p.y;
      const nx = p.x + vx * dist, ny = p.y + vy * dist;
      if (!blocked(nx / A, p.y / A)) p.x = nx;
      if (!blocked(p.x / A, ny / A)) p.y = ny;
      if (goal && ox === p.x && oy === p.y) goal = null;   // walked into a wall: stop
      if (vy < 0) scene.facing = "up"; else if (vy > 0 || vx) scene.facing = "down";
      if (vx) p.setFlipX(vx < 0);
      if (vx || vy) { scene.stepTime += delta; if (scene.stepTime > 140) { scene.stepTime = 0; scene.step = scene.step === 1 ? 2 : 1; } }
      else scene.step = 0;

      const fx = p.x / A, fy = p.y / A;
      const near = scene.targets.map(t => ({ t, d: Math.hypot(t.at[0] - fx, t.at[1] - fy) })).filter(o => o.d < o.t.r).sort((a, b) => a.d - b.d)[0];
      scene.near = near && near.t;
      if (scene.near && pressed("KeyE", "Space", "Enter")) scene.near.act();
      else if (pressed("KeyB")) birdie(scene, fx, fy);
    } else if (talking) {
      if (pressed("KeyE", "Space", "Enter", "NumpadEnter")) advance();
      DIGITS.forEach((codes, i) => { if (pressed(...codes)) choose(i); });
    }
    p.setTexture(`dung-${scene.facing}-${scene.step}`);
    p.setDepth(p.y);
    scene.playerShadow.setPosition(p.x, p.y - 2).setDepth(p.y - 1);
    const bob = Math.sin(time / 260) * 6;
    scene.drone.x += (p.x + (p.flipX ? 34 : -34) - scene.drone.x) * 0.08;
    scene.drone.y += (p.y - 78 + bob - scene.drone.y) * 0.08;
    scene.drone.setFlipX(p.flipX).setDepth(p.y + 1);
    scene.droneGlow.setPosition(scene.drone.x, scene.drone.y + 6).setDepth(p.y + 2);
    scene.droneShadow.setPosition(scene.drone.x, p.y - 4).setDepth(p.y - 2);
  }
  function syncOverlays(scene, layer) {
    const view = scene.cameras.main.worldView;
    layer.style.transform = `scale(${ZOOM}) translate(${-view.x}px, ${-view.y}px)`;
    const t = scene.near;
    if (t && !talking) {
      prompt.hidden = false;
      prompt.replaceChildren(uiNode("b", "", "E"), ` · ${typeof t.label === "function" ? t.label() : t.label}`);
      prompt.style.left = `${(t.at[0] * A - view.x) * ZOOM}px`;
      prompt.style.top = `${(t.at[1] * A - view.y) * ZOOM - 150}px`;
    } else prompt.hidden = true;
    tapped.clear();
  }
  // Idle people breathe (1 art px), blink, look around, and bob faster while they talk.
  function animatePerson(sprite, key, baseY, time, phase) {
    const speaking = talking && talking.who === key;
    const beat = speaking ? Math.floor(time / 140) % 2 : Math.floor(time / 700 + phase) % 2;
    sprite.y = baseY - beat * A;
    const blink = !speaking && (time / 1000 + phase * 3) % 4.2 < 0.14;
    sprite.setTexture(`${key}-${blink ? "blink" : "down-0"}`);
    if (!speaking && Math.sin(time / 2300 + phase * 5) > 0.97) sprite.setFlipX(!sprite.flipX);
  }

  // ---------- City content: NPCs, walkers, doors and objects ----------
  const L = AVENUE.x, R = AVENUE.x + AVENUE.w;
  const SOLID = [
    [0, 0, L, STREET.topBot], [R, 0, W, STREET.topBot],
    [0, STREET.blockTop, L - 2, STREET.blockBot], [R + 2, STREET.blockTop, W, STREET.blockBot],
    [16, 84, 64, STREET.blockBot],
    [0, STREET.roofs, L - 2, H], [R + 2, STREET.roofs, W, H],
    [146, 104, 153, 108], [64, 200, 71, 204], [258, 104, 265, 108],
  ];
  // People never block the street: Grace and Rook stand on the only sidewalk next to the spawn
  // point, and a body-sized wall there stopped the player from walking east at all.
  const cityBlocked = (x, y) => x < 2 || y < 4 || x > W - 2 || y > H - 1 ||
    SOLID.some(([x0, y0, x1, y1]) => x > x0 - 3 && x < x1 + 3 && y > y0 - 1 && y < y1 + 1);

  const done = new Set();
  const levelName = () => api.LEVELS[api.levelIndex(api.state.xp)][1];
  const NPCS = api.npcs ? api.npcs({ talk }) : [
    { key: "grace", name: "Grace Lee", at: [236, 111], async act() {
      const k = await talk("Grace Lee", "grace", ["Oh, thank goodness – you're from Operation 650, right?", "A visitor's booking vanished from our system, and his clients arrive in twenty minutes. Can you help me?"],
        ["Start the lesson: The Lost Booking (Part 3)", "Not now"]);
      if (k === 0) api.show("scene");
    } },
    { key: "rook", name: "Rook", at: [272, 111], async act() {
      const k = await talk("Rook", "rook", [`Evening, ${levelName()}. NEXUS still rates you at 540.`, "My board has three gigs for you today. What do you need?"],
        ["What are today's gigs?", "How do I level up faster?", "Where is the sim room?", "See you later"]);
      if (k === 0) await talk("Rook", "rook", ["Grace at Corpo Plaza lost a booking. Part 3 conversations – up to 40 XP.", "Then come to my sim room behind the Afterlife and review your word cards."]);
      if (k === 1) await talk("Rook", "rook", ["Right on the first try, no clue from Birdie: 10 XP. With a clue: 5.", "Missed one? Read the explanation – 2 XP, and it's the lesson you actually need.",
        `You need ${(3500 - api.state.xp).toLocaleString("en-US")} more XP for Lv 7. Then NEXUS opens the Media Tower.`]);
      if (k === 2) await talk("Rook", "rook", ["East end of this street, past the Media Tower – the pink AFTERLIFE sign. The sim room is in the back.", "Flip through your word cards like Anki: every due card you remember pays 8 XP."]);
    } },
    { key: "p2", name: "Kira", at: [118, 111], async act() {
      if (done.has("kira")) { await talk("Kira", "p2", ["Platform three, right? Thanks again!"]); return; }
      api.say([["Where can I catch the night train?", 1.1]]);
      const k = await talk("Kira", "p2", ["Hey, quick question before my shift…", "<b>\"Where can I catch the night train?\"</b> <span class=\"mute\">(Part 2 · choose the best reply)</span>"],
        ["On platform three, across the avenue.", "Yes, I trained all night.", "At eleven forty-five."]);
      done.add("kira");
      if (k === 0) { api.addXP(10, "Part 2 reply, first try"); await talk("Kira", "p2", ["Perfect, thanks! You'd make a great dispatcher."]); }
      else await talk("Birdie", null, ["Not quite. The question starts with <b>WHERE</b>, so the answer must be a <b>place</b>. (B) repeats a similar sound – \"train / trained\" – a classic Part 2 trap. +0 XP."]);
    } },
    { key: "p3", name: "Jax", at: [128, 205], async act() {
      if (done.has("jax")) { await talk("Jax", "p3", ["This drone flies better than my last one. Thanks to you!"]); return; }
      const k = await talk("Jax", "p3", ["Hold on, I've almost got this old drone working again.", "<b>Which sentence best describes him?</b> <span class=\"mute\">(Part 1 style)</span>"],
        ["He's repairing a machine.", "He's flying over the market.", "He's buying a new drone."]);
      done.add("jax");
      if (k === 0) api.addXP(10, "Part 1 description, first try");
      else await talk("Birdie", null, ["Look at what he is doing <b>now</b>: his hands are on the drone and he is fixing it – \"repairing a machine\". +0 XP."]);
    } },
    { key: "p5", name: "Leo Martins", at: [60, 111], async act() {
      const k = await talk("Leo Martins", "p5", ["G'day! Noodles are <b>on special</b> tonight – half price after ten."], ["What does \"on special\" mean?", "No thanks, mate"]);
      if (k === 0) {
        await talk("Leo Martins", "p5", ["\"On special\" means the price is lower than usual for a short time. You'll see it in TOEIC ads all the time!"]);
        if (!done.has("special")) { done.add("special"); api.state.saved++; api.syncHud(); api.toast("Saved to your memory chip: \"on special\"", "gold"); }
      }
    } },
  ];
  // People walking along the sidewalks; they stop when you talk to them.
  const WALKERS = [
    { key: "p4", name: "Mei", path: [[20, 111], [140, 111]], lines: ["The night train is late again. Third time this week!"] },
    { key: "p6", name: "Rex", path: [[196, 205], [330, 205]], lines: ["Have you seen the new holo-ads in Pixel Alley? NEXUS paid for half of them."] },
    { key: "visitor", name: "Commuter", path: [[16, 205], [150, 205]], lines: ["Excuse me – is Corpo Plaza this way? I have an <b>appointment</b> at nine.", "<span class=\"mute\">appointment = a fixed time to meet someone (cuộc hẹn)</span>"] },
    { key: "ben", name: "Officer Ben Carter", path: [[176, 14], [176, 100]], lines: ["Routine NEXUS patrol. Keep your ID ready, citizen."] },
  ];
  // A door is a building slot: `part` (1-7) for a training building, `kind` for the tower and the Sim
  // Room. A host with doorLabel() names each slot after the current map's zone, so actions follow the
  // TOEIC Part rather than a fixed building name.
  const doors = SECTORS.map(z => {
    const p = { x: z.x * 16 + z.w * 8, y: (z.y === 3 ? STREET.topBot : STREET.blockBot) + 2 };
    const fallback = () => api.isSectorAvailable && !api.isSectorAvailable(z.name)
      ? `${z.name} is unavailable`
      : z.kind === "tower" ? "NEXUS Tower" : z.kind === "simroom" ? "Enter the Sim Room (Practice)" : `Enter ${z.name}`;
    const label = () => (api.doorLabel && api.doorLabel(z)) || fallback();
    return {
      door: z,
      label,
      at: [p.x, p.y],
      r: 12,
      act: () => api.sectorAction(z.name, z, here && here.player ? [Math.round(here.player.x / A), Math.round(here.player.y / A)] : undefined),
    };
  });
  const extras = api.extras !== false;
  const vending = (extras ? [[149, 109], [67, 205], [261, 109]] : []).map(at => ({ label: "Use the vending machine", at, r: 9, async act() {
    const k = await talk("Vending machine", null, ["<b>NEURO-COFFEE</b> · 20 credits · +1 Focus <span class=\"mute\">(Focus hearts: your energy for today)</span>"], ["Buy one (20 credits)", "Leave"]);
    if (k !== 0) return;
    if (api.state.focus >= 5) { api.toast("Focus is already full (5 / 5)."); return; }
    if (api.state.credits < 20) { api.toast("Not enough credits.", "lock"); return; }
    api.state.credits -= 20; api.state.focus++; api.syncHud();
    api.toast(`−20 credits · Focus ${api.state.focus} / 5`, "gold");
  } }));
  const SHARDS = extras ? [[100, 216, "deadline"], [300, 122, "budget"], [176, 40, "schedule"]] : [];
  const CARS = [[124, 1, PAL.magenta, 55], [124, 1, PAL.yellow, 48], [113, -1, PAL.cyan, 60], [113, -1, PAL.purple, 42], [216, 1, PAL.orange, 52], [207, -1, PAL.lime, 46]];

  const cityScene = {
    key: "city",
    create() {
      here = this;
      const city = document.createElement("canvas");
      const live = drawCity(city, "game");
      this.textures.addCanvas("city", city);
      this.add.image(0, 0, "city").setOrigin(0, 0);
      addPeople(this, ["dung", ...NPCS.map(n => n.key), ...WALKERS.map(w => w.key)]);
      this.textures.addCanvas("birdie", iconCanvas("bird"));
      this.textures.addCanvas("shard", iconCanvas("shard"));

      // Neon signs flicker: a glow on top, and a dark cover over the letters while the sign is "off".
      this.signs = live.signs.map(([x, y, w, c]) => ({
        glow: this.add.image(x * A, y * A, glowKey(this, c)).setBlendMode(Phaser.BlendModes.ADD).setDisplaySize(w * A * 1.5, 22 * A).setAlpha(0.45).setDepth(5),
        cover: this.add.rectangle((x - w / 2) * A, (y - 5) * A, w * A, 10 * A, 0x07060d, 0.82).setOrigin(0, 0).setVisible(false).setDepth(4),
        next: rand(800, 6000), flicks: 0, phase: Math.random() * 6,
      }));
      // Some lit windows switch off and on, like people at home.
      const pool = live.windows.filter(() => Math.random() < 0.22);
      this.windows = pool.map(([x, y, c]) => ({
        off: this.add.rectangle(x * A, y * A, 3 * A, 4 * A, hex(PAL.winOff)).setOrigin(0, 0).setVisible(false).setDepth(3),
        on: this.add.image((x + 1.5) * A, (y + 2) * A, glowKey(this, c)).setBlendMode(Phaser.BlendModes.ADD).setDisplaySize(12 * A, 12 * A).setAlpha(0.25).setDepth(3),
        next: rand(1000, 9000),
      }));
      // Hover cars drive the two streets; they pass behind the NEXUS Tower.
      this.cars = CARS.map(([y, dir, c, speed], i) => {
        const key = `car-${c}-${dir}`;
        if (!this.textures.exists(key)) this.textures.addCanvas(key, carCanvas(c, dir));
        return { y, dir, speed, x: (i * 97 + 30) % W, sprite: this.add.image(0, y * A, key).setOrigin(0, 0),
          lamp: this.add.image(0, 0, glowKey(this, "#fff2c0")).setBlendMode(Phaser.BlendModes.ADD).setDisplaySize(30 * A, 12 * A).setAlpha(0.35),
          under: this.add.image(0, 0, glowKey(this, c)).setBlendMode(Phaser.BlendModes.ADD).setDisplaySize(26 * A, 8 * A).setAlpha(0.45) };
      });
      // Rain over everything.
      this.rain = Array.from({ length: 170 }, () => this.add.rectangle(rand(0, W * A), rand(0, H * A), A, 4 * A, 0x9fb8ff, 0.22).setDepth(100000));

      const shadow = (x, y, w) => this.add.ellipse(x, y, w, 9, 0x000000, 0.45).setDepth(y - 1);
      this.npcs = NPCS.map((n, i) => {
        const p = art(...n.at);
        shadow(p.x, p.y, 30);
        return { ...n, baseY: p.y, sprite: this.add.sprite(p.x, p.y, `${n.key}-down-0`).setOrigin(0.5, 1).setDepth(p.y), phase: i * 1.7 };
      });
      this.walkers = WALKERS.map((w, i) => {
        const [x, y] = w.path[0], p = art(x, y);
        const walker = { ...w, x, y, leg: 1, t: i * 0.25, step: 0, stepTime: 0,
          shadow: this.add.ellipse(p.x, p.y, 30, 9, 0x000000, 0.45), sprite: this.add.sprite(p.x, p.y, `${w.key}-down-0`).setOrigin(0.5, 1) };
        walker.target = { label: `Talk to ${w.name}`, at: [x, y], r: 12, act: () => talk(w.name, w.key, w.lines) };
        return walker;
      });
      this.shards = SHARDS.map(([x, y, word]) => ({ word, x, y, sprite: this.add.image(x * A, y * A, "shard").setOrigin(0.5, 1).setDepth(y * A) }));

      const start = (() => {
        const saved = api.spawnAt;
        if (saved && Array.isArray(saved.at) && Number.isFinite(saved.at[0]) && Number.isFinite(saved.at[1]) && !cityBlocked(saved.at[0], saved.at[1])) {
          return art(saved.at[0], saved.at[1]);
        }
        const matched = saved && doors.find(d => (saved.part ? d.door.part === saved.part : saved.kind && d.door.kind === saved.kind));
        if (matched) {
          let [x, y] = matched.at;
          // Nudge horizontally if a building's door sits inside an overlapping solid (e.g. Night Market beside NEXUS Tower).
          for (let step = 2; cityBlocked(x, y) && step <= 24; step += 2) {
            if (!cityBlocked(x + step, y)) { x += step; break; }
            if (!cityBlocked(x - step, y)) { x -= step; break; }
          }
          if (!cityBlocked(x, y)) return art(x, y);
        }
        return art(200, 112);
      })();
      spawnPlayer(this, start.x, start.y);
      const cam = this.cameras.main;
      cam.setBounds(0, 0, W * A, H * A).setZoom(ZOOM);
      cam.startFollow(this.player, true, 0.12, 0.12);
      cam.setFollowOffset(-90, 40);   // keep the player left of the HUD cards on the right

      this.targets = [
        ...this.npcs.map(n => ({ label: `Talk to ${n.name}`, at: n.at, r: 12, act: n.act })),
        ...this.walkers.map(w => w.target), ...doors, ...vending,
      ];
      if (api.onReady) api.onReady();
    },

    update(time, delta) {
      const dt = delta / 1000;
      stepPlayer(this, time, delta, cityBlocked);
      const p = this.player, fx = p.x / A, fy = p.y / A;

      this.npcs.forEach(n => animatePerson(n.sprite, n.key, n.baseY, time, n.phase));
      this.walkers.forEach(w => {
        const stopped = talking && talking.who === w.key;
        const [a, b] = w.path, [tx, ty] = w.leg ? b : a, dx = tx - w.x, dy = ty - w.y, d = Math.hypot(dx, dy);
        if (!stopped) {
          if (d < 1) w.leg = 1 - w.leg;
          else { const v = 22 * dt; w.x += dx / d * v; w.y += dy / d * v; }
          w.stepTime += delta; if (w.stepTime > 180) { w.stepTime = 0; w.step = w.step === 1 ? 2 : 1; }
        }
        const dir = Math.abs(dy) > Math.abs(dx) ? (dy < 0 ? "up" : "down") : "down";
        w.sprite.setTexture(`${w.key}-${stopped ? "down" : dir}-${stopped ? 0 : w.step}`);
        if (Math.abs(dx) > 0.5 && !stopped) w.sprite.setFlipX(dx < 0);
        w.sprite.setPosition(w.x * A, w.y * A).setDepth(w.y * A);
        w.shadow.setPosition(w.x * A, w.y * A - 2).setDepth(w.y * A - 1);
        w.target.at = [w.x, w.y];
      });
      this.signs.forEach(s => {
        s.next -= delta;
        if (s.next <= 0) {
          if (!s.flicks) s.flicks = 2 + Math.floor(Math.random() * 5);
          const off = s.flicks % 2 === 1;
          s.cover.setVisible(off); s.glow.setAlpha(off ? 0.05 : 0.45);
          s.flicks--; s.next = s.flicks ? rand(50, 140) : rand(2500, 9000);
          if (!s.flicks) { s.cover.setVisible(false); s.glow.setAlpha(0.45); }
        } else if (!s.cover.visible) s.glow.setAlpha(0.4 + Math.sin(time / 400 + s.phase) * 0.06);
      });
      this.windows.forEach(w => {
        w.next -= delta;
        if (w.next <= 0) { const dark = !w.off.visible; w.off.setVisible(dark); w.on.setVisible(!dark); w.next = dark ? rand(2000, 7000) : rand(4000, 14000); }
      });
      this.cars.forEach(c => {
        c.x += c.dir * c.speed * dt;
        if (c.x > W + 20) c.x = -36; if (c.x < -36) c.x = W + 20;
        const behindTower = c.y < STREET.road1[1] && c.x > 4 && c.x < 66;
        const front = c.x + (c.dir > 0 ? 22 : -6);
        c.sprite.setPosition(c.x * A, c.y * A).setDepth((c.y + 8) * A).setVisible(!behindTower);
        c.lamp.setPosition(front * A, (c.y + 4) * A).setDepth((c.y + 8) * A).setVisible(!behindTower);
        c.under.setPosition((c.x + 8) * A, (c.y + 8) * A).setDepth((c.y + 7) * A).setVisible(!behindTower);
      });
      this.rain.forEach(r => {
        r.y += 560 * dt; r.x -= 60 * dt;
        if (r.y > H * A) { r.y -= H * A; r.x = rand(0, W * A); }
      });

      // Data shards are picked up by walking over them.
      this.shards.forEach(s => {
        if (s.taken) return;
        s.sprite.y = s.y * A - 6 - Math.sin(time / 300 + s.x) * 6;
        if (Math.hypot(s.x - fx, s.y - fy) > 8) return;
        s.taken = true; s.sprite.destroy();
        api.state.saved++; api.state.credits += 5; api.syncHud();
        api.toast(`Data shard: "${s.word}" saved to your chip · +5 credits`, "gold");
      });
      syncOverlays(this, cityTags);
    },
  };

  async function birdie(scene, fx, fy) {
    if (api.birdie) { await api.birdie({ talk }); return; }
    const tips = [Math.hypot(fx - 236, fy - 111) > 40 ? "Grace is waiting at <b>Corpo Plaza</b> – that's your current lesson (Part 3)." : "Talk to Grace to start the lesson.",
      "The pink <b>AFTERLIFE</b> sign at the east end is Rook's sim room: review your word cards there."];
    const k = await talk("Birdie", null, [tips[Math.floor(Math.random() * tips.length)]], ["Open the chat with Birdie", "Thanks, Birdie"]);
    if (k === 0) api.show("birdie");
  }

  const game = new Phaser.Game({
    type: Phaser.AUTO, parent: container, width: api.width || 1280, height: api.height || 744, backgroundColor: "#07060f",
    pixelArt: true, roundPixels: true, input: { keyboard: false }, scene: cityScene,
  });
  return {
    pause() { active = false; held.clear(); tapped.clear(); goal = null; },
    resume() { active = true; container.focus({ preventScroll: true }); },
    destroy() {
      active = false;
      removeEventListener("keydown", onKeyDown);
      removeEventListener("keyup", onKeyUp);
      removeEventListener("blur", onBlur);
      game.destroy(true);
      prompt.remove(); dialog.remove(); help.remove();
    },
  };
}
