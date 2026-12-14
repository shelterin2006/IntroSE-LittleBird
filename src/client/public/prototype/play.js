// Little Bird – click-through mode for the story prototype. Active with ?play (play.html opens it)
// or <body data-play> (the single-file export used for Superdesign, where the URL cannot carry a query).
// One screen at a time; buttons navigate, answers are checked, and XP follows the rules in story-and-world.md, Section 5.2.
// Audio uses the browser's speech synthesis, so listening questions can really be heard.
(() => {
  if (!new URLSearchParams(location.search).has("play") && !document.body.hasAttribute("data-play")) return;

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];
  const fmt = n => n.toLocaleString("en-US");
  const on = (node, fn) => { if (!node) return; node.addEventListener("click", e => { e.stopPropagation(); fn(e); }); };
  // Find a control by its visible label: exact match first, then prefix, then substring (icons sit in front of some labels).
  const label = (root, text) => {
    const nodes = $$(".cb, .nav span, .acc, .pill, .logo", root), t = n => n.textContent.trim();
    return nodes.find(n => t(n) === text) || nodes.find(n => t(n).startsWith(text)) || nodes.find(n => t(n).includes(text));
  };

  // ---------- Rules (story-and-world.md 5.1 and 5.2) ----------
  const LEVELS = [[0, "New Arrival"], [200, "Street Kid"], [500, "Mercenary"], [1000, "Afterlife Regular"], [1700, "Netrunner"],
    [2500, "Solo"], [3500, "Elite Merc"], [4700, "Legend"], [6000, "Corpo Elite"], [7500, "Night City Legend"]];
  const XP = { firstTry: 10, firstTryHint: 5, explanation: 2, lesson: 10, reviewCorrect: 8, reviewSession: 10, testCorrect: 2, testFull: 30 };
  const SECTOR_AT_LEVEL = { 7: "Media Tower" };

  const state = { xp: 2860, credits: 1240, battery: 12, focus: 4, saved: 48, gigDone: 1, mockPassed: false };
  const levelIndex = xp => {
    let i = 0;
    while (i + 1 < LEVELS.length && xp >= LEVELS[i + 1][0]) i++;
    return i === 9 && !state.mockPassed ? 8 : i;   // Lv 10 also needs a full mock test ≥ 650
  };

  // ---------- Screens ----------
  document.body.classList.add("clickthrough");
  const sections = $$(".gallery > section");
  let current = null;
  const enter = {};
  const leave = {};
  function show(id) {
    if (!$(`#${id}`)) return;
    if (current && leave[current]) leave[current]();
    sections.forEach(s => s.classList.toggle("on", s.id === id));
    current = id;
    try { history.replaceState(null, "", `#${id}`); } catch { /* sandboxed preview frames may forbid URL changes */ }
    fit();
    if (enter[id]) enter[id]();
    speechSynthesis?.cancel();
  }
  function fit() {
    const z = Math.min(innerWidth / 1280, innerHeight / 800);
    sections.forEach(s => { s.style.zoom = z; });
  }
  addEventListener("resize", fit);

  // ---------- Feedback ----------
  function toast(text, kind = "") {
    const app = $(`#${current} .app`);
    let box = $(".toasts", app);
    if (!box) { box = document.createElement("div"); box.className = "toasts"; app.appendChild(box); }
    const t = document.createElement("div");
    t.className = `toast ${kind}`; t.textContent = text;
    box.appendChild(t);
    setTimeout(() => t.classList.add("out"), 2400);
    setTimeout(() => t.remove(), 2900);
  }
  function modal(title, body, buttons = [["Close", null, true]]) {
    const app = $(`#${current} .app`);
    const wrap = document.createElement("div");
    wrap.className = "confirm";
    const copy = uiNode("div", "sm", ...[body].flat());
    copy.style.marginBottom = "16px";
    const actions = uiNode("div", "hstack");
    actions.style.justifyContent = "flex-end";
    wrap.append(uiNode("div", "card", uiNode("h3", "", title), copy, actions));
    buttons.forEach(([text, fn, primary]) => {
      const b = document.createElement("span");
      b.className = `cb sm${primary ? " gold" : ""}`; b.textContent = text;
      on(b, () => { wrap.remove(); if (fn) fn(); });
      actions.append(b);
    });
    app.appendChild(wrap);
  }
  const bold = text => uiNode("b", "", text);
  const transcript = () => CONVO.flatMap(([text], index) =>
    [...(index ? [uiNode("br")] : []), bold(index % 2 ? "Daniel:" : "Grace:"), ` ${text}`]);
  // Speaks lines in order; onLine(i) fires when line i starts, onEnd when the last one ends (with a timer fallback).
  function say(lines, rate = 1, onLine = null, onEnd = null) {
    if (!("speechSynthesis" in window)) { toast("This browser has no speech audio."); if (onEnd) onEnd(); return; }
    speechSynthesis.cancel();
    let finished = false;
    const end = () => { if (!finished) { finished = true; if (onEnd) onEnd(); } };
    lines.forEach(([text, pitch = 1], i) => {
      const u = new SpeechSynthesisUtterance(text);
      u.lang = "en-GB"; u.rate = rate; u.pitch = pitch;
      if (onLine) u.onstart = () => onLine(i);
      if (i === lines.length - 1) u.onend = end;
      speechSynthesis.speak(u);
    });
    if (onEnd) setTimeout(end, lines.reduce((t, [text]) => t + text.length * 75, 800) / rate);
  }

  // ---------- Shared HUD ----------
  function syncHud() {
    const i = levelIndex(state.xp), lv = i + 1, [floor, rank] = LEVELS[i], next = LEVELS[i + 1] && LEVELS[i + 1][0];
    $$('.me .pill, [data-bind="lvrank"]').forEach(n => { n.textContent = `Lv ${lv} · ${rank}`; });
    $$('[data-bind="lv"]').forEach(n => { n.textContent = `Lv ${lv}`; });
    $$('[data-bind="rank"]').forEach(n => { n.textContent = `Rank · ${rank}`; });
    $$('[data-bind="lvnext"]').forEach(n => { n.textContent = next ? `Lv ${lv} → Lv ${lv + 1}` : `Lv ${lv}`; });
    $$('[data-bind="xp"]').forEach(n => { n.textContent = fmt(state.xp); });
    $$('[data-bind="xpnext"]').forEach(n => { n.textContent = next ? `/ ${fmt(next)}${n.closest("#hero") ? "" : " XP"}` : ""; });
    $$('[data-bind="xpmeter"]').forEach(n => { n.style.width = next ? `${Math.round((state.xp - floor) / (next - floor) * 100)}%` : "100%"; });
    $$('.stat canvas[data-art="credit"]').forEach(cv => { cv.parentElement.lastChild.textContent = fmt(state.credits); });
    $("#bat-val").textContent = `${state.battery} / 20`;
    $("#bat-bar").style.width = `${state.battery / 20 * 100}%`;
    $$('.stat canvas[data-art="heart"]').forEach(cv => { const t = cv.parentElement.lastChild; if (t.nodeType === 3) t.textContent = `${state.focus}/5`; });
    $("#rev-saved").textContent = `${state.saved} saved`;
  }
  // quiet: no toast (the Anki reviewer shows its own XP counter); level-ups always show.
  function addXP(n, why, quiet = false) {
    const before = levelIndex(state.xp);
    state.xp += n;
    if (!quiet) toast(`+${n} XP · ${why}`, "xp");
    const after = levelIndex(state.xp);
    if (after > before) {
      const lv = after + 1, sector = SECTOR_AT_LEVEL[lv];
      toast(`LEVEL UP · Lv ${lv} ${LEVELS[after][1]}${sector ? ` · ${sector} is now open` : ""}`, "gold");
      if (sector) $$("#world-map .lock").forEach(l => l.remove());
    }
    syncHud();
  }

  // Top bar, logo, player chip and "Ask Birdie" work the same on every screen.
  const NAV = { Map: "world-map", Tower: "tower", Hero: "hero", Words: "words", Birdie: "birdie" };
  sections.forEach(s => {
    $$(".nav span", s).forEach(n => {
      const to = NAV[n.textContent.trim()];
      if (to) on(n, () => show(to));
    });
    const logo = $(".logo", s);
    if (logo && logo.textContent.includes("Little Bird")) on(logo, () => show("landing"));
    on($(".me", s), () => show("hero"));
    $$(".cb", s).filter(b => b.textContent.trim() === "Ask Birdie").forEach(b => on(b, () => show("birdie")));
  });

  // ---------- 01 Landing ----------
  {
    const s = $("#landing");
    const story = () => ["Year 209X. In Night City, the rating system ", bold("NEXUS"),
      " decides who gets a job. Every citizen needs an international English standard, and a TOEIC certificate opens the better careers.",
      uiNode("br"), uiNode("br"), "You are a ", bold("New Arrival"),
      ": no money, no connections, no corporate training. Your only way up is a secret programme: ", bold("Operation 650"), "."];
    on(label(s, "Log in"), () => show("world-map"));
    on(label(s, "Sign up free"), () => show("onboarding"));
    on(label(s, "Join the operation"), () => show("onboarding"));
    on(label(s, "Watch the story"), () => modal("Operation 650", story(), [["Join the operation", () => show("onboarding"), true]]));
    on(label(s, "The story"), () => modal("The story", story()));
    on(label(s, "How it works"), () => modal("How it works", [
      bold("Training"), ": gigs in 7 sectors, one per level (+10 XP for a correct first try).", uiNode("br"),
      bold("Practice"), ": fix old mistakes and repair saved words (+5 / +8 XP).", uiNode("br"),
      bold("Test"), ": NEXUS Tower mock tests (+2 XP per correct answer, +30 for a full test).",
    ]));
    on(label(s, "Levels"), () => modal("10 levels · 7,500 XP", LEVELS.flatMap(([xp, rank], index) =>
      [...(index ? [uiNode("br")] : []), `Lv ${index + 1} `, bold(rank), ` · ${fmt(xp)} XP`])));
    const cards = $$(".card", s);
    on(cards[0], () => show("world-map"));
    on(cards[1], () => show("words"));
    on(cards[2], () => toast("NEXUS Tower: the full mock test opens at Lv 9.", "lock"));
  }

  // ---------- 02 Onboarding ----------
  {
    const s = $("#onboarding");
    $$(".pick", s).forEach(p => on(p, () => {
      $$(".pick", s).forEach(o => o.classList.toggle("on", o === p));
      const key = $("canvas", p).dataset.person;
      $$('.me canvas[data-person], #hero .panel-ornate canvas[data-person]').forEach(cv => { cv.dataset.person = key; });
      renderIcons();
    }));
    const swatches = $$(".card .hstack i", s);
    swatches.forEach(sw => on(sw, () => swatches.forEach(o => { o.style.boxShadow = o === sw ? "0 0 0 2px var(--sh-gold)" : "none"; })));
    $$(".row", s).forEach(row => {
      const chips = $$(".choice-chip", row);
      chips.forEach(c => on(c, () => chips.forEach(o => o.classList.toggle("on", o === c))));
    });
    on(label(s, "Sign the pact"), () => {
      const picked = $$(".row", s).map(r => $(".choice-chip.on", r)).filter(Boolean).map(c => c.textContent.replace("★", "").trim());
      show("placement");
      toast(`Pact signed · target ${picked[0]} · exam ${picked[1]} · ${picked[2]} a day`, "gold");
    });
  }

  // ---------- 03 Placement (NEXUS intake scan) ----------
  {
    const s = $("#placement"), TOTAL = 20;
    const STATEMENTS = ["A. A woman is standing on a balcony.", "B. People are walking along a busy street.", "C. A car is being repaired in a garage.", "D. The shops are closed for the night."];
    let q = 7, played = false;
    const opts = $$(".opt", s), next = label(s, "Next question");
    function render() {
      $("#pl-count").textContent = `Q ${q} / ${TOTAL}`;
      $("#pl-count2").textContent = `${q} of ${TOTAL}`;
      $$("#seg i").forEach((seg, i) => { seg.style.background = i + 1 < q ? "#fcee0a" : i + 1 === q ? "#fff" : "#1a1834"; });
      opts.forEach(o => o.classList.remove("sel"));
      next.textContent = q === TOTAL ? "Finish scan" : "Next question";
      played = false;
    }
    opts.forEach(o => on(o, () => opts.forEach(x => x.classList.toggle("sel", x === o))));
    on($(".play", s), () => {
      if (played) { toast("Audio plays once, like the real test."); return; }
      played = true; say(STATEMENTS.map(t => [t]));
    });
    on(next, () => {
      if (q < TOTAL) { q++; render(); return; }
      show("world-map");
      toast("NEXUS rating: 540 · weakest part: Part 4 · you start in Night City", "gold");
    });
    on(label(s, "Exit"), () => modal("Leave the scan?", "Your answers so far are saved. You can finish the scan later.", [["Stay", null, false], ["Leave", () => show("landing"), true]]));
    enter.placement = render;
  }

  // ---------- 04 World map ----------
  {
    const s = $("#world-map");
    // Same rules for clicking a sector tag and for walking up to its door in the Phaser world.
    function sectorAction(name) {
      const z = SECTORS.find(x => x.name === name);
      if (name === "Sim Room") show("words");
      else if (name === "Corpo Plaza") show("zone");
      else if (z.state === "locked" && $(".lock", s)) toast(`NEXUS LOCK · ${name} needs ${z.lv.replace("LV", "Lv ")} (you have ${fmt(state.xp)} / 3,500 XP)`, "lock");
      else if (z.state === "boss") toast("NEXUS Tower: the full mock test opens at Lv 9.", "lock");
      else toast(`${name} (${z.lv.replace("LV", "Lv ")}) is cleared ✓ · replaying old gigs is not in this prototype`);
    }
    on($("[data-sectors]", s), e => {
      if (e.target.closest(".lock")) { sectorAction("Media Tower"); return; }
      const tag = e.target.closest(".zone-tag");
      if (tag) sectorAction($(".sector-tag", tag).firstChild.textContent.trim());
    });
    on(label(s, "Continue"), () => show("scene"));
    const rows = $$(".card:nth-child(2) .vstack > .hstack", $(".vstack", s));
    on(rows[0], () => show("zone"));
    on(rows[1], () => show("words"));
    on(rows[2], () => toast("Replaying old mistakes is not in this prototype yet."));

    // The map is a walkable Phaser world. Phaser 4.2.1 comes from the npm package and is served at
    // /prototype/vendor/phaser.min.js by vite.config.ts; it loads the first time the map opens.
    const PHASER = "vendor/phaser.min.js";
    const hint = $(".birdie-bar span.spacer", s);
    let world = null, loading = null;
    enter["world-map"] = () => {
      if (world) { world.resume(); return; }
      loading = loading || new Promise((resolve, reject) => {
        const tag = document.createElement("script");
        tag.src = PHASER; tag.onload = resolve;
        tag.onerror = () => reject(new Error("Phaser could not load"));
        document.head.appendChild(tag);
      });
      loading.then(() => {
        const box = $(".crop.abs", s);
        box.appendChild($(".layer[data-sectors]", s));
        $(".world", s).remove();
        world = startNightCity(box, { show, toast, say, addXP, syncHud, state, sectorAction, levelIndex, LEVELS });
        hint.replaceChildren(bold("Birdie:"), " Walk with WASD / arrow keys, or click the street. Press ",
          bold("E"), " (or click) near people, doors and machines.");
      }).catch(() => toast("Phaser could not load (offline?). The map stays a static picture.", "lock"));
    };
    leave["world-map"] = () => { if (world) world.pause(); };
  }

  // ---------- 05 Sector page ----------
  {
    const s = $("#zone");
    function render() {
      $$(".step", s).slice(0, 5).forEach((step, i) => {
        const n = i + 1, dot = $(".dot", step), btn = $(".cb", step);
        dot.className = `dot${n <= state.gigDone ? " done" : n === state.gigDone + 1 ? " now" : ""}`;
        dot.textContent = n <= state.gigDone ? "✓" : n;
        btn.className = `cb sm${n <= state.gigDone ? "" : n === state.gigDone + 1 ? " gold" : " locked"}`;
        btn.textContent = n <= state.gigDone ? "Review" : n === state.gigDone + 1 ? "Continue" : "???";
        btn.onclick = e => {
          e.stopPropagation();
          if (n === 2) show("scene");
          else if (n > state.gigDone + 1) toast(`Locked · finish gig ${state.gigDone + 1} first`, "lock");
          else toast(`Gig ${n} content is not built in this prototype. Gig 2 "The Lost Booking" is playable.`);
        };
      });
      const gigs = $$(".card", s)[1].querySelector(".hstack .mute");
      gigs.textContent = `${state.gigDone} / 5`;
      gigs.parentElement.nextElementSibling.firstElementChild.style.width = `${state.gigDone * 20}%`;
    }
    on($$(".step", s)[5], () => toast("Sector Trial · finish all 5 gigs first", "lock"));
    enter.zone = render;
  }

  // ---------- 06 Gig: The Lost Booking ----------
  const CONVO = [
    ["Good morning. Welcome to Skyline Corp. How can I help you?", 1.2],
    ["Hi. I'm Daniel Ortiz. I booked the conference room for ten o'clock.", 0.8],
    ["I'm afraid we don't have your reservation for the conference room.", 1.2],
    ["Really? I made it last week, and my clients arrive in twenty minutes.", 0.8],
    ["Let me check what's free on the fifth floor. Room 504 is available.", 1.2],
  ];
  const GIG = [
    { q: "Where does the conversation take place?", opts: ["At a train station", "At an airport gate", "At an office reception desk", "At a restaurant"], ans: 2,
      line: "Good morning. Welcome to Skyline Corp. How can I help you?", clue: "Listen to the greeting. Which company does Grace name, and where do visitors usually wait?",
      why: "Grace says \"Welcome to Skyline Corp. How can I help you?\" and checks a booking: she works at an office reception desk." },
    { q: "What is the man's problem?", opts: ["His flight was delayed.", "A room booking is missing.", "He lost his ID card.", "The meeting was cancelled."], ans: 1,
      line: "I'm afraid we don't have your reservation for the conference room.", clue: "Listen right after \"I'm afraid…\". What can Grace not find on her screen?",
      why: "\"I'm afraid we don't have your reservation\" – the room booking is missing. \"I'm afraid\" is a polite way to give bad news." },
    { q: "What will the woman probably do next?", opts: ["Cancel the meeting", "Call a taxi", "Print a new ID card", "Find another room"], ans: 3,
      line: "Let me check what's free on the fifth floor…", clue: "Her last sentence starts with \"Let me…\". That is her next step.",
      why: "She says \"Let me check what's free on the fifth floor\", so she will find another room. (A) is a trap: you heard \"meeting\", but nobody cancels it." },
  ];
  // Key phrases taught before listening (Step 1 of the lesson).
  const PHRASES = [
    { p: "I'm afraid…", mean: "a polite way to give <b>bad news</b>", vi: "Tôi e là… (báo tin xấu một cách lịch sự)", ex: "I'm afraid we don't have your reservation.", tip: "In Part 3 the <b>problem</b> usually comes right after it." },
    { p: "reservation", mean: "an arrangement to keep a room, seat or table for you", vi: "sự đặt chỗ trước", ex: "I made a reservation for ten o'clock.", tip: "TOEIC options often say <b>booking</b> instead." },
    { p: "Let me check…", mean: "the speaker offers to do something <b>next</b>", vi: "Để tôi kiểm tra…", ex: "Let me check what's free on the fifth floor.", tip: "\"What will the woman do <b>next</b>?\" → listen for <b>Let me…</b> / <b>I'll…</b>" },
  ];
  // One lesson = Step 1 Learn → Step 2 Listen → Step 3 Answer → Result (story-and-world.md, Section 6).
  const gig = { phase: "learn", learned: new Set(), heard: false, subs: false, i: 0, sel: null, locked: false, hint: false, clues: 2, log: [] };
  {
    const s = $("#scene"), lockBtn = label(s, "Lock answer"), panel = $(".panel", s);
    const explainBtn = document.createElement("span");
    explainBtn.className = "cb sm"; explainBtn.textContent = "Read explanation · +2 XP"; explainBtn.style.display = "none";
    lockBtn.before(explainBtn);
    const tasks = $$(".pane-b.vstack .hstack", s);
    tasks[0].insertAdjacentHTML("beforebegin", '<div class="hstack"><span class="box" id="gig-learn-box"></span>Learn 3 key phrases <span class="mute" id="gig-learned">(0 / 3)</span></div>');
    const listenBox = $(".box", tasks[0]);

    // Actors: the scene picture is redrawn without people, and the people stand on top as animated sprites.
    const crop = $(".crop", s), stage = $("canvas[data-world]", crop), actors = {};
    function setupActors() {
      if (actors.grace) return;
      drawCity(stage, "game");
      const left = parseFloat(stage.style.left), top = parseFloat(stage.style.top);
      [...SCENE_PEOPLE.map(([key, tx, ty]) => [key, tx, ty, "person"]), ["bird", ...DRONE.scene, "art"]].forEach(([key, tx, ty, kind], n) => {
        const a = document.createElement("div");
        a.className = `actor${kind === "art" ? " drone" : ""}`;
        a.style.left = `${tx * T + left}px`; a.style.top = `${ty * T + top}px`; a.style.animationDelay = `${-n * 0.37}s`;
        a.append(actorCanvas("bird", kind === "person" ? key : null));
        stage.after(a);
        actors[key] = a;
      });
      renderIcons();
    }
    const talking = who => Object.entries(actors).forEach(([k, a]) => a.classList.toggle("talking", k === who));

    function speaker(name, person) {
      $(".ribbon span", panel).textContent = name;
      const holder = $(".panel-ornate", panel);
      holder.replaceChildren(actorCanvas("bird", person, 6));
      renderIcons();
    }
    function line(text, size = 25) {
      const node = $("#gig-line");
      node.textContent = text;
      node.style.fontSize = `${size}px`;
    }
    function step(label, pct) { $("#gig-count").textContent = label; $("#gig-progress").style.width = `${pct}%`; }
    function playConvo(rate = 1) {
      say(CONVO, rate, i => {
        const grace = i % 2 === 0;
        talking(grace ? "grace" : "visitor");
        speaker(grace ? "GRACE LEE" : "DANIEL ORTIZ", grace ? "grace" : "visitor");
        if (gig.subs || gig.phase !== "listen") {
          line(`"${CONVO[i][0]}"`, 22);
        } else {
          line("♪ … ", 22);
          const muted = uiNode("span", "mute", "(subtitles off – listen first)");
          muted.style.fontSize = "18px";
          $("#gig-line").append(muted);
        }
      }, () => {
        talking(null);
        if (gig.phase !== "listen") return;
        gig.heard = true; listenBox.classList.add("on");
        lockBtn.textContent = "Next: Answer 3 questions";
        speaker("BIRDIE", null); line("Got it? Now answer three questions. Press R to hear it again.", 22);
      });
    }

    function gigHeading(badge, title, detail, margin = "10px") {
      const label = bold(title);
      label.style.fontSize = "18px";
      const heading = uiNode("div", "hstack", uiNode("span", "d d-sm gold", badge), label);
      heading.style.marginBottom = margin;
      if (detail) heading.append(uiNode("span", "spacer"), uiNode("span", "sm mute", detail));
      return heading;
    }

    // ---------- Step 1: learn ----------
    function renderLearn() {
      gig.phase = "learn"; step("Step 1 / 3 · Learn", 5);
      speaker("GRACE LEE", "grace"); talking("grace");
      line("\"Before you start: three phrases you'll hear at reception today. Tap each card.\"", 22);
      setTimeout(() => talking(null), 1800);
      const cards = PHRASES.map((phrase, index) => {
        const title = uiNode("span", "d", phrase.p);
        title.style.fontSize = "30px";
        const translation = uiNode("div", "xs mute", phrase.vi);
        Object.assign(translation.style, { letterSpacing: "0", textTransform: "none", margin: "4px 0" });
        const example = uiNode("div", "sm", `"${phrase.ex}"`);
        example.style.color = "var(--sh-gold)";
        const meaning = uiNode("div", "sm");
        renderFormattedText(meaning, phrase.mean);
        const tip = uiNode("div", "xs");
        renderFormattedText(tip, phrase.tip);
        Object.assign(tip.style, { letterSpacing: "0", textTransform: "none", marginTop: "6px", color: "var(--sh-cyan)" });
        const card = uiNode("div", gig.learned.has(index) ? "phrase open" : "phrase",
          uiNode("div", "hstack", title, uiNode("span", "spacer"), uiNode("span", "play mini")),
          uiNode("div", "sm mute ph-hint", "Tap to learn"),
          uiNode("div", "ph-body", meaning, translation, example, tip));
        card.dataset.k = index;
        return card;
      });
      $("#gig-q").replaceChildren(gigHeading("STEP 1", "Learn the key phrases", "tap a card to hear it and see the meaning"),
        uiNode("div", "phrases", ...cards));
      $$("#gig-q .phrase").forEach(c => on(c, () => {
        const k = +c.dataset.k;
        c.classList.add("open"); gig.learned.add(k);
        say([[PHRASES[k].ex, 1.1]], 0.9);
        $("#gig-learned").textContent = `(${gig.learned.size} / 3)`;
        $("#gig-learn-box").classList.toggle("on", gig.learned.size === 3);
        if (gig.learned.size === 3) toast("All 3 phrases learned · now listen to the conversation", "gold");
      }));
      lockBtn.textContent = "Next: Listen";
      explainBtn.style.display = "none";
    }
    // ---------- Step 2: listen ----------
    function renderListen() {
      gig.phase = "listen"; step("Step 2 / 3 · Listen", 20);
      speaker("BIRDIE", null);
      line("Daniel Ortiz has just arrived at Skyline Corp. Listen to the whole conversation first.", 22);
      const play = uiNode("div", "play");
      play.id = "gig-play";
      const subtitles = uiNode("span", "pill", "Subtitles: off");
      subtitles.id = "gig-subs";
      subtitles.style.cursor = "pointer";
      const emphasis = bold("without subtitles");
      emphasis.style.color = "var(--sh-text)";
      const hint = uiNode("div", "sm mute", "Like the real test, try it once ", emphasis,
        ". Turn them on if you need help – the questions come next.");
      hint.style.marginTop = "12px";
      $("#gig-q").replaceChildren(gigHeading("STEP 2", "Listen to the conversation", "Part 3 · 2 speakers · about 20 s", "12px"),
        uiNode("div", "audio listen-box", play,
          uiNode("div", "sm", bold("Play the conversation"), uiNode("div", "mute", "Grace (receptionist) and Daniel (visitor)")),
          uiNode("span", "spacer"), subtitles),
        hint);
      on($("#gig-play"), () => playConvo());
      on($("#gig-subs"), () => { gig.subs = !gig.subs; $("#gig-subs").textContent = `Subtitles: ${gig.subs ? "on" : "off"}`; $("#gig-subs").classList.toggle("gold", gig.subs); });
      lockBtn.textContent = "Play the conversation first";
    }
    // ---------- Step 3: answer ----------
    function render() {
      gig.phase = "answer";
      const Q = GIG[gig.i];
      const options = Q.opts.map((text, index) => {
        const option = uiNode("div", "opt", uiNode("span", "k", "ABCD"[index]), uiNode("span", "", text), uiNode("span"));
        option.dataset.k = index;
        return option;
      });
      $("#gig-q").replaceChildren(gigHeading(`Q${gig.i + 1}`, Q.q), ...options);
      $$("#gig-q .opt").forEach(o => on(o, () => pick(+o.dataset.k)));
      step(`Step 3 / 3 · Q ${gig.i + 1} / 3`, 35 + gig.i / 3 * 65);
      $("#gig-answered").textContent = `(${gig.log.length} / 3)`;
      $("#gig-answered-box").classList.toggle("on", gig.log.length === 3);
      $("#gig-clue-left").textContent = `${gig.clues} left · +5 XP if used`;
      speaker("GRACE LEE", "grace"); line(`"${Q.line}"`);
      lockBtn.textContent = "Lock answer";
      explainBtn.style.display = "none";
    }
    function pick(k) {
      if (gig.phase !== "answer" || gig.locked) return;
      gig.sel = k;
      $$("#gig-q .opt").forEach(o => o.classList.toggle("sel", +o.dataset.k === k));
    }
    function primary() {
      if (gig.phase === "learn") { renderListen(); return; }
      if (gig.phase === "listen") { if (!gig.heard) { toast("Play the conversation first (▶ or R)."); return; } render(); return; }
      lock();
    }
    function lock() {
      const Q = GIG[gig.i];
      if (gig.locked) { nextQuestion(); return; }
      if (gig.sel === null) { toast("Choose an answer first (A–D)."); return; }
      gig.locked = true;
      const ok = gig.sel === Q.ans;
      $$("#gig-q .opt").forEach(o => {
        const k = +o.dataset.k;
        o.classList.remove("sel");
        if (k === Q.ans) { o.classList.add("ok"); o.lastElementChild.replaceWith(uiNode("span", "mark ok", "+")); }
        else if (k === gig.sel) { o.classList.add("bad"); o.lastElementChild.replaceWith(uiNode("span", "mark bad", "x")); }
      });
      const xp = ok ? (gig.hint ? XP.firstTryHint : XP.firstTry) : 0;
      gig.log.push({ ok, sel: gig.sel, hint: gig.hint, xp, explained: false });
      if (ok) addXP(xp, gig.hint ? "correct with a hint" : "correct on the first try");
      else { toast("Not quite – +0 XP. Read the explanation to learn why."); explainBtn.style.display = ""; }
      speaker("BIRDIE", null);
      line(ok ? `Correct! ${Q.why}` : "Not quite. Want to know why? Read the explanation.", ok ? 19 : 22);
      $("#gig-answered").textContent = `(${gig.log.length} / 3)`;
      lockBtn.textContent = gig.i === 2 ? "Finish gig" : "Next question";
    }
    function nextQuestion() {
      if (gig.i === 2) { finish(); return; }
      gig.i++; gig.sel = null; gig.locked = false; gig.hint = false;
      render();
    }
    function finish() {
      addXP(XP.lesson, "gig finished");
      state.credits += 40; syncHud();
      state.gigDone = Math.max(state.gigDone, 2);
      show("result");
    }
    on(explainBtn, () => {
      const entry = gig.log[gig.log.length - 1];
      speaker("BIRDIE", null); line(GIG[gig.i].why, 19);
      if (!entry.explained) { entry.explained = true; addXP(XP.explanation, "explanation read"); }
      explainBtn.style.display = "none";
    });
    on(lockBtn, primary);
    on($("#gig-clue"), () => {
      if (gig.phase !== "answer") { toast("Birdie's clues help with the questions in Step 3."); return; }
      if (gig.locked) { toast("The answer is locked. Clues help before you answer."); return; }
      if (gig.hint) { line(GIG[gig.i].clue, 20); return; }
      if (!gig.clues) { toast("No clues left in this gig."); return; }
      if (!state.battery) { toast("Birdie's battery is empty. She is back in 18 minutes."); return; }
      gig.hint = true; gig.clues--; state.battery--; syncHud();
      $("#gig-clue-left").textContent = `${gig.clues} left · +5 XP if used`;
      speaker("BIRDIE", null); line(GIG[gig.i].clue, 20);
    });
    const replay = rate => { if (gig.phase === "learn") { toast("First learn the 3 phrases, then listen."); return; } playConvo(rate); };
    on(label(s, "R · Replay"), () => replay(1));
    on(label(s, "Replay slowly"), () => replay(0.75));
    on(label(s, "Transcript"), () => {
      if (!gig.log.length) { toast("The transcript unlocks after you answer."); return; }
      modal("Transcript", transcript());
    });
    on(label(s, "Esc · Leave"), () => modal("Leave the gig?", "Answers you locked are saved. You can come back to this gig later.", [["Stay", null, false], ["Leave", () => show("zone"), true]]));
    on(label(s, "≡"), () => show("zone"));
    // Physical keys (event.code), so Vietnamese input methods do not change them.
    document.addEventListener("keydown", e => {
      if (current !== "scene" || $(".confirm", s)) return;
      const k = ["KeyA", "KeyB", "KeyC", "KeyD"].indexOf(e.code);
      if (k >= 0) pick(k);
      else if (e.code === "Enter" || e.code === "NumpadEnter") primary();
      else if (e.code === "KeyR") replay(1);
      else if (e.code === "Escape") label(s, "Esc · Leave").click();
    });
    enter.scene = () => {
      setupActors();
      Object.assign(gig, { phase: "learn", learned: new Set(), heard: false, subs: false, i: 0, sel: null, locked: false, hint: false, clues: 2, log: [] });
      $("#gig-learned").textContent = "(0 / 3)"; $("#gig-learn-box").classList.remove("on"); listenBox.classList.remove("on");
      $("#gig-answered").textContent = "(0 / 3)"; $("#gig-answered-box").classList.remove("on");
      renderLearn();
    };
    leave.scene = () => talking(null);
  }

  // ---------- 07 Result ----------
  {
    const s = $("#result");
    enter.result = () => {
      if (!gig.log.length) return;   // opened from the gallery order, keep the static example
      const correct = gig.log.filter(r => r.ok).length;
      const earned = gig.log.reduce((t, r) => t + r.xp + (r.explained ? XP.explanation : 0), 0) + XP.lesson;
      $$("#res-stars canvas").forEach((cv, i) => { cv.dataset.art = i < correct ? "star" : "starEmpty"; });
      renderIcons();
      $("#res-correct").textContent = `${correct} / 3 correct`;
      $("#res-xp").textContent = `+${earned} XP`;
      const i = levelIndex(state.xp), next = LEVELS[i + 1];
      $("#res-xpline").textContent = `${fmt(state.xp - earned)} → ${fmt(state.xp)} XP${next ? ` · ${fmt(next[0] - state.xp)} XP to Lv ${i + 2} ${next[1]}` : ""}`;
      const rows = gig.log.map((r, k) => [`Q${k + 1} ${r.ok ? `correct, ${r.hint ? "with a hint" : "no hint"}` : r.explained ? "wrong · explanation read" : "wrong"}`, r.ok ? `+${r.xp}` : r.explained ? "+0 +2" : "+0"]);
      rows.push(["Gig finished", `+${XP.lesson}`]);
      $("#res-breakdown").replaceChildren(...rows.map(([label, value]) => uiNode("div", "hstack",
        uiNode("span", "", label), uiNode("span", "spacer"), uiNode("span", "green", value))));
      $("#res-review").replaceChildren(...gig.log.map((r, k) => {
        const Q = GIG[k], letter = "ABCD"[r.sel];
        const result = r.ok ? "ok" : "bad";
        const correction = r.ok ? Q.opts[Q.ans] : `You: ${Q.opts[r.sel]} · Correct: (${"ABCD"[Q.ans]}) ${Q.opts[Q.ans]}`;
        return uiNode("div", `opt ${result}`, uiNode("span", "k", letter),
          uiNode("span", "", bold(`Q${k + 1}.`), ` ${Q.q} `, uiNode("span", "mute", correction)),
          uiNode("span", `mark ${result}`, r.ok ? "+" : "x"));
      }));
      const wrong = gig.log.findIndex(r => !r.ok);
      const tip = $("#res-tip");
      tip.replaceChildren(bold("Birdie:"), wrong < 0
        ? " All three correct! Your Crosstalk Decoder chip is getting stronger."
        : ` ${GIG[wrong].why}`);
      if (wrong >= 0) {
        const replay = uiNode("div", "gold mt-1", "Replay the conversation · Fix this mistake later in Practice (+5 XP)");
        replay.style.fontWeight = "800";
        tip.append(replay);
      }
    };
    on(label(s, "Back to Corpo Plaza"), () => show("zone"));
    on(label(s, "Next: Gig 3"), () => toast("Gig 3 \"Lobby Announcements\" is not built in this prototype."));
    on(label(s, "Show transcript"), () => modal("Transcript", transcript()));
  }

  // ---------- 08 NEXUS Tower mock test ----------
  {
    const s = $("#tower"), cells = () => $$("#qgrid i"), flagBtn = label(s, "⚑ Flag");
    const answered = new Set(Array.from({ length: 40 }, (_, i) => i + 1)), flagged = new Set([17, 33]);
    let cur = 41, seconds = 38 * 60 + 12, timer = null, played = false;
    function render() {
      cells().forEach((c, i) => {
        const n = i + 1;
        c.className = `${answered.has(n) ? "a" : ""}${n === cur ? " c" : ""}${flagged.has(n) ? " f" : ""}`.trim();
      });
      $("#mt-count").textContent = `Q ${cur} / 200`;
      flagBtn.textContent = flagged.has(cur) ? "⚑ Unflag" : "⚑ Flag";
      $$(".vstack.mt-2 > div", s).forEach((q, k) => { q.style.outline = 41 + k === cur ? "1px dashed var(--sh-gold)" : "none"; q.style.outlineOffset = "4px"; });
    }
    $$(".vstack.mt-2 > div", s).forEach((q, k) => {
      const opts = $$(".opt", q);
      opts.forEach(o => on(o, () => { opts.forEach(x => x.classList.toggle("sel", x === o)); answered.add(41 + k); cur = 41 + k; render(); }));
    });
    on($("#qgrid"), e => { const c = e.target.closest("i"); if (c) { cur = +c.textContent; render(); } });
    on(label(s, "Next"), () => {
      if (cur >= 43) { toast("This prototype contains conversation 14 (questions 41–43) only."); return; }
      cur++; render();
    });
    on(label(s, "Previous"), () => { if (cur > 1) { cur--; render(); } });
    on(flagBtn, () => { flagged.has(cur) ? flagged.delete(cur) : flagged.add(cur); render(); });
    on($(".play", s), () => {
      if (played) { toast("Exam mode: the audio plays once."); return; }
      played = true;
      say([["Questions 41 to 43 refer to the following conversation.", 1], ["Good evening. I'd like to check out, please. Could I also get a receipt for my stay?", 0.8], ["Of course. Let me check your schedule first – your car to the station is booked for nine.", 1.2]]);
    });
    on(label(s, "Quit test"), () => modal("Quit the test?", "Your answers are saved, but this attempt will not count as a valid test.", [["Stay", null, false], ["Quit", () => show("world-map"), true]]));
    enter.tower = () => {
      toast("Preview of the Lv 9 full mock test · no Birdie, audio plays once", "gold");
      render();
      timer = setInterval(() => {
        seconds = Math.max(0, seconds - 1);
        $("#mt-timer").textContent = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
      }, 1000);
    };
    leave.tower = () => clearInterval(timer);
  }

  // ---------- 10 Words: Rook's Sim Room = the Memory Chip deck, reviewed like Anki with flip cards ----------
  {
    const s = $("#words");
    const WORDS = [
      ["reservation", "/ˌrez.ərˈveɪ.ʃən/ · noun", "Corpo Plaza · The Lost Booking", "listen", "I'm afraid we don't have your <b class=\"gold\">reservation</b> for the conference room.", "Grace Lee", "an arrangement to keep a room, seat or table for someone", "sự đặt chỗ trước", "TOEIC family: reserve (v), reserved (adj) · Collocation: make / confirm a reservation", 70],
      ["available", "/əˈveɪ.lə.bəl/ · adjective", "Corpo Plaza · The Lost Booking", "listen", "Room 504 is <b class=\"gold\">available</b>.", "Grace Lee", "free to be used; ready to use", "còn trống, có sẵn", "TOEIC family: availability (n) · Collocation: make something available", 82],
      ["floor", "/flɔːr/ · noun", "Corpo Plaza · The Lost Booking", "listen", "Let me check what's free on the fifth <b class=\"gold\">floor</b>.", "Grace Lee", "one level of a building", "tầng (nhà)", "Collocation: on the fifth floor · floor plan", 76],
      ["itinerary", "/aɪˈtɪn.ə.rer.i/ · noun", "Corpo Plaza · Lobby Announcements", "listen", "Your updated <b class=\"gold\">itinerary</b> has been sent to your phone.", "Lobby announcement", "a plan of a journey, with times and places", "lịch trình", "Collocation: travel itinerary · change the itinerary", 70],
      ["refund", "/ˈriː.fʌnd/ · noun, verb", "Dispatch Hub · Not a Question", "listen", "Can I get a <b class=\"gold\">refund</b> if the delivery is late?", "Ava Reyes", "money that is paid back to you", "tiền hoàn lại; hoàn tiền", "Collocation: ask for / give a refund · full refund", 64],
      ["invoice", "/ˈɪn.vɔɪs/ · noun", "Data Archive · Quick Memos", "read", "Please attach the <b class=\"gold\">invoice</b> to your e-mail.", "Arthur Hale", "a document that lists work or goods and the price to pay", "hoá đơn", "Collocation: send / pay an invoice", 60],
      ["postpone", "/poʊstˈpoʊn/ · verb", "Data Archive · Linkers", "read", "The board meeting has been <b class=\"gold\">postponed</b> until Friday.", "Arthur Hale", "to move an event to a later time", "hoãn lại", "Synonym: put off · Noun: postponement", 51],
      ["receipt", "/rɪˈsiːt/ · noun", "Dispatch Hub · Incoming Call", "listen", "Do you need a <b class=\"gold\">receipt</b> for that?", "Ava Reyes", "a paper that shows you have paid", "biên lai", "Verb: receive · Collocation: keep the receipt", 45],
      ["attach", "/əˈtætʃ/ · verb", "Data Archive · Quick Memos", "read", "I have <b class=\"gold\">attached</b> the schedule to this message.", "Arthur Hale", "to add a file to an e-mail; to fix one thing to another", "đính kèm", "Noun: attachment · Collocation: attach a file", 38],
    ].map(([word, pron, src, part, quote, who, mean, vi, family], i) => ({ word, pron, src, part, quote, who, mean, vi, family,
      ivl: [3, 2, 4, 2, 5, 3, 6, 4, 7][i], ease: 2.5, state: "review" }));   // all 9 are review cards due today
    let queue = [...WORDS], again = 0, xpToday = 0, flipped = false;
    // Interval labels like Anki: minutes while learning, then days / months.
    const span = d => (d < 1 / 24 ? `<${Math.max(1, Math.round(d * 1440))}m` : d < 30 ? `${Math.round(d)}d` : `${(d / 30).toFixed(1)}mo`);
    // SM-2 style: Hard ×1.2, Good × ease, Easy × ease × 1.3; Again sends the card back to learning.
    function next(c) {
      if (c.state === "learning") return { again: 1 / 1440, hard: 6 / 1440, good: 1, easy: 4 };
      const hard = Math.max(c.ivl + 1, c.ivl * 1.2), good = Math.max(hard + 1, c.ivl * c.ease), easy = Math.max(good + 1, c.ivl * c.ease * 1.3);
      return { again: 10 / 1440, hard, good, easy };
    }
    // Practice rules: a due card answered Hard / Good / Easy +8; Again +0; the deck finished today +10.
    function answer(c, rating) {
      const d = next(c), wasReview = c.state === "review";
      queue.shift();
      if (rating === "again") {
        if (wasReview) c.ease = Math.max(1.3, c.ease - 0.2);
        c.state = "learning"; again++;
        queue.splice(Math.min(2, queue.length), 0, c);   // comes back after two other cards
        return;
      }
      if (!wasReview && rating === "hard") { queue.splice(Math.min(3, queue.length), 0, c); return; }
      if (wasReview) {
        if (rating === "hard") c.ease = Math.max(1.3, c.ease - 0.15);
        if (rating === "easy") c.ease += 0.15;
        xpToday += XP.reviewCorrect;
        addXP(XP.reviewCorrect, `"${c.word}" reviewed`, true);
      }
      c.ivl = d[rating]; c.state = "review";
      if (!queue.length) { xpToday += XP.reviewSession; addXP(XP.reviewSession, "deck finished for today", true); }
    }

    const flip = $("#flip"), bar = $("#anki-bar"), doneBox = $("#anki-done");
    function counts() {
      $("#n-learn").textContent = queue.filter(c => c.state === "learning").length;
      $("#n-due").textContent = queue.filter(c => c.state === "review").length;
      $("#rev-xp").textContent = `+${xpToday} XP today`;
    }
    function render() {
      counts();
      const c = queue[0];
      if (!c) {
        flip.hidden = true; bar.hidden = true; doneBox.hidden = false;
        $("#done-stats").replaceChildren("Reviewed today: ", bold(String(WORDS.length)), " · pressed Again: ",
          bold(String(again)), " · XP from the deck: ", uiNode("b", "green", `+${xpToday}`));
        return;
      }
      flip.hidden = false; bar.hidden = false; doneBox.hidden = true;
      $("#f-src").textContent = c.src; $("#f-src").className = `pill ${c.part}`;
      $("#f-word").textContent = c.word; $("#f-pron").textContent = c.pron;
      $("#b-word").textContent = c.word; $("#b-mean").textContent = c.mean; $("#b-vi").textContent = c.vi;
      $("#b-quote").replaceChildren(`"${c.quote}"`, uiNode("div", "sm mute", `— ${c.who} · ${c.src}`));
      $("#b-family").textContent = c.family;
      const labels = next(c);
      if (flipped) {
        bar.replaceChildren(...[["again", "Again"], ["hard", "Hard"], ["good", "Good"], ["easy", "Easy"]].map(([rating, label], index) => {
          const choice = uiNode("span", `cb ${rating}`, label);
          choice.dataset.rate = rating;
          return uiNode("div", "anki-btn", uiNode("span", "xs", span(labels[rating])), choice,
            uiNode("span", "xs mute", String(index + 1)));
        }));
      } else {
        bar.replaceChildren(uiNode("span", "cb gold anki-show", "Show Answer · Space"));
      }
      $$("[data-rate]", bar).forEach(b => on(b, () => rate(b.dataset.rate)));
      on($(".anki-show", bar), showAnswer);
      flip.classList.toggle("flipped", flipped);
    }
    function showAnswer() { if (!queue.length || flipped) return; flipped = true; render(); }
    function rate(r) {
      if (!flipped) return;
      const c = queue[0];
      answer(c, r);
      if (r === "again") toast(`"${c.word}" comes back after two cards`);
      flipped = false;
      flip.classList.add("swap");                      // the next card slides in, front side up
      setTimeout(() => flip.classList.remove("swap"), 260);
      render();
      if (queue[0]) say([[queue[0].word]], 0.85);
    }
    on(flip, () => (flipped ? null : showAnswer()));
    on($("#f-play"), () => say([[queue[0].word]], 0.85));
    on(label(s, "Back to the street"), () => show("world-map"));
    document.addEventListener("keydown", e => {
      if (current !== "words" || /^(INPUT|TEXTAREA)$/.test(e.target.tagName)) return;
      const k = ["Digit1", "Digit2", "Digit3", "Digit4"].indexOf(e.code);
      if (e.code === "Space" || e.code === "Enter") { e.preventDefault(); flipped ? rate("good") : showAnswer(); }
      else if (k >= 0 || ["Numpad1", "Numpad2", "Numpad3", "Numpad4"].includes(e.code)) rate(["again", "hard", "good", "easy"][k >= 0 ? k : +e.code.slice(-1) - 1]);
      else if (e.code === "KeyR" && queue[0]) say([[queue[0].word]], 0.85);
    });
    enter.words = () => { flipped = false; render(); if (queue[0]) say([[queue[0].word]], 0.85); };
  }

  // ---------- 11 Birdie chat ----------
  {
    const s = $("#birdie"), chat = $("#chat"), input = $("#chat-input");
    function bubble(html, me) {
      chat.insertAdjacentHTML("beforeend", me ? `<div class="msg me">${html}</div>`
        : `<div class="hstack" style="align-items:flex-start;gap:12px"><canvas data-art="bird" style="flex-shrink:0;margin-top:6px"></canvas><div class="msg">${html}</div></div>`);
      renderIcons();
      chat.scrollTop = chat.scrollHeight;
    }
    function reply(text) {
      const t = text.toLowerCase();
      if (/answer|đáp án|is it [abcd]|\b[abcd]\?/.test(t)) return "I can't tell you during a gig, but here is a clue: listen right after <b>\"I'm afraid…\"</b>. What can Grace not find?";
      if (/afraid/.test(t)) return "<b>\"I'm afraid…\"</b> is a polite way to give <b>bad news</b>. In Part 3, the problem usually comes right after it.";
      if (/trap/.test(t)) return "Three Part 3 traps: <b>1.</b> a word you heard, used in the wrong idea (\"meeting\" → cancel the meeting). <b>2.</b> the right topic but the wrong person. <b>3.</b> a detail that is true but does not answer the question.";
      if (/quiz|word|từ/.test(t)) return "Quick quiz: Grace says Room 504 is ____. (A) available (B) availability (C) avail. Type A, B or C!";
      if (/^\s*a\s*$/.test(t)) return "Correct – <b>available</b> is an adjective after \"is\". That word is safe in your chip for 3 more days.";
      if (/^\s*[bc]\s*$/.test(t)) return "Not quite. After \"is\" we need an adjective: <b>available</b>.";
      return "Good question! In the real app this reply comes from the AI tutor. I always give a clue first, never the answer.";
    }
    function send(text) {
      text = text.trim();
      if (!text) return;
      bubble(text.replace(/</g, "&lt;"), true);
      input.value = "";
      if (!state.battery) { setTimeout(() => bubble("My battery is empty. I'll be back in 18 minutes!"), 400); return; }
      state.battery--; syncHud();
      setTimeout(() => bubble(reply(text)), 500);
    }
    on($("#chat-send"), () => send(input.value));
    input.addEventListener("keydown", e => { if (e.key === "Enter") send(input.value); });
    $$(".ask", s).forEach(c => on(c, () => send(c.textContent)));
  }

  // City overlays and icons are drawn after fonts load (city.js); start once they exist.
  syncHud();
  show((location.hash || "#landing").slice(1));
})();
