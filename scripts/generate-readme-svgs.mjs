import fs from "node:fs";
import path from "node:path";

const ROOT = path.resolve(import.meta.dirname, "..");
const DARK_DIR = path.join(ROOT, "readme-assets", "dark");
const LIGHT_DIR = path.join(ROOT, "readme-assets", "light");

const DEFAULT_STATS = {
  repos: 18,
  contributions: 551,
  publicCommits: 95,
  languages: [
    { name: "JavaScript", pct: 38 },
    { name: "TypeScript", pct: 31 },
    { name: "Java", pct: 15 },
    { name: "Python", pct: 8 },
    { name: "HTML / CSS", pct: 8 },
  ],
  recentWeeks: [
    { date: "2025-12-07", count: 7 },
    { date: "2026-01-25", count: 11 },
    { date: "2026-02-22", count: 35 },
    { date: "2026-03-08", count: 11 },
    { date: "2026-04-12", count: 8 },
    { date: "2026-05-03", count: 4 },
    { date: "2026-06-28", count: 45 },
    { date: "2026-07-26", count: 41 },
    { date: "2026-08-02", count: 58 },
    { date: "2026-09-06", count: 89 },
    { date: "2026-10-11", count: 1 },
    { date: "2026-11-29", count: 149 },
  ],
};

async function fetchLiveStats() {
  const token = process.env.GITHUB_TOKEN;
  const login = process.env.GITHUB_REPOSITORY_OWNER || "Udysharma";
  if (!token) return DEFAULT_STATS;

  const query = `query($login: String!) {
    user(login: $login) {
      contributionsCollection {
        totalCommitContributions
        contributionCalendar {
          totalContributions
          weeks {
            contributionDays {
              date
              contributionCount
            }
          }
        }
      }
      repositories(first: 100, ownerAffiliations: OWNER) {
        totalCount
        nodes { primaryLanguage { name } }
      }
    }
  }`;

  try {
    const res = await fetch("https://api.github.com/graphql", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${token}`,
        "Content-Type": "application/json",
        "User-Agent": "udysharma-profile-generator",
      },
      body: JSON.stringify({ query, variables: { login } }),
    });
    if (!res.ok) return DEFAULT_STATS;
    const json = await res.json();
    const user = json?.data?.user;
    if (!user) return DEFAULT_STATS;

    const counts = new Map();
    for (const repo of user.repositories?.nodes || []) {
      const lang = repo?.primaryLanguage?.name;
      if (lang) counts.set(lang, (counts.get(lang) || 0) + 1);
    }
    const sorted = [...counts.entries()].sort((a, b) => b[1] - a[1]).slice(0, 5);
    const totalLangRepos = sorted.reduce((acc, [, n]) => acc + n, 0) || 1;
    const languages =
      sorted.length > 0
        ? sorted.map(([name, n]) => ({
            name: name === "HTML" ? "HTML / CSS" : name,
            pct: Math.max(1, Math.round((n / totalLangRepos) * 100)),
          }))
        : DEFAULT_STATS.languages;

    const recentWeeks = (user.contributionsCollection?.contributionCalendar?.weeks || []).map(
      (w) => {
        const days = w.contributionDays || [];
        return {
          date: days[0]?.date || "",
          count: days.reduce((acc, d) => acc + (d.contributionCount || 0), 0),
        };
      }
    );

    return {
      repos: user.repositories?.totalCount ?? DEFAULT_STATS.repos,
      contributions:
        user.contributionsCollection?.contributionCalendar?.totalContributions ??
        DEFAULT_STATS.contributions,
      publicCommits:
        user.contributionsCollection?.totalCommitContributions ??
        DEFAULT_STATS.publicCommits,
      languages,
      recentWeeks:
        recentWeeks.length > 0 ? recentWeeks : DEFAULT_STATS.recentWeeks,
    };
  } catch {
    return DEFAULT_STATS;
  }
}

fs.mkdirSync(DARK_DIR, { recursive: true });
fs.mkdirSync(LIGHT_DIR, { recursive: true });

const THEMES = {
  dark: {
    bone: "#DDDDDD",
    ink: "#FFFFFF",
    accent: "#AAAAAA",
    muted: "#777777",
    dim: "#666666",
    rule: "#444444",
    ghost: "#2A2A2A",
    nodeBg: "#0D1117",
    coreBg: "#161B22",
  },
  light: {
    bone: "#333333",
    ink: "#000000",
    accent: "#555555",
    muted: "#777777",
    dim: "#999999",
    rule: "#C0C0C0",
    ghost: "#DCDCDC",
    nodeBg: "#FFFFFF",
    coreBg: "#F4F4F4",
  },
};

const MONO = `ui-monospace, "SFMono-Regular", "SF Mono", Menlo, Consolas, "Liberation Mono", monospace`;

const esc = (s) =>
  String(s)
    .replace(/&(?!(?:amp|lt|gt|quot|apos|#\d+|#x[\da-fA-F]+);)/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");

function sectionDivider(num, title, slug, t) {
  return `<svg viewBox="0 0 1000 92" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Section ${num} &#8212; ${esc(title)}">
  <style>
    .mono { font-family: ${MONO}; }
    .draw { stroke: ${t.rule}; stroke-width: 1; stroke-dasharray: 760; stroke-dashoffset: 760; animation: d 1.3s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes d { to { stroke-dashoffset: 0; } }
    .fade { opacity: 0; animation: f .6s ease forwards; }
    @keyframes f { to { opacity: 1; } }
    @media (prefers-reduced-motion: reduce) { .draw,.fade { animation: none; } .draw { stroke-dashoffset: 0; } .fade { opacity: 1; } }
  </style>
  <g class="fade">
    <text class="mono" x="48" y="68" font-size="52" font-weight="700" fill="${t.ghost}">${num}</text>
    <text class="mono" x="132" y="56" font-size="14" font-weight="700" fill="${t.accent}" letter-spacing="6">${esc(title)}</text>
    <text class="mono" x="952" y="56" font-size="11" fill="${t.muted}" letter-spacing="2" text-anchor="end">${esc(slug)}</text>
  </g>
  <line class="draw" x1="296" y1="51" x2="790" y2="51"/>
</svg>`;
}

function headerSvg(t) {
  return `<svg viewBox="0 0 1000 400" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Uday Sharma &#8212; Full Stack and AI Developer">
  <style>
    .mono { font-family: ${MONO}; }
    .draw { stroke-dasharray: 1000; stroke-dashoffset: 1000; animation: draw 1.4s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .rise { opacity: 0; animation: rise .9s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(12px); } to { opacity:1; transform:translateY(0); } }
    .fade { opacity: 0; animation: fade .7s ease forwards; }
    @keyframes fade { to { opacity: 1; } }
    .a1{animation-delay:.2s} .a2{animation-delay:.5s} .a3{animation-delay:.9s} .a4{animation-delay:1.2s} .a5{animation-delay:1.4s} .a6{animation-delay:1.7s}
    @media (prefers-reduced-motion: reduce) {
      .draw,.rise,.fade { animation: none; }
      .draw{stroke-dashoffset:0} .rise,.fade{opacity:1}
    }
  </style>

  <line class="draw a1" x1="48" y1="58" x2="952" y2="58" stroke="${t.rule}" stroke-width="1"/>
  <g class="fade a1">
    <text class="mono" fill="${t.muted}" x="48" y="44" font-size="11" letter-spacing="3.5">PORTFOLIO &#8212; INDEX N&#176; 001</text>
    <text class="mono" fill="${t.muted}" x="952" y="44" font-size="11" letter-spacing="3.5" text-anchor="end">INDIA (IST) &#8212; 28.67&#176; N</text>
  </g>

  <g class="rise a2">
    <text fill="${t.bone}" class="mono" x="46" y="176" font-size="72" letter-spacing="-2">Uday Sharma</text>
  </g>
  <g class="fade a3">
    <text fill="${t.muted}" class="mono" x="48" y="214" font-size="19">Full-Stack &amp; AI Systems Builder &#8212; India.</text>
  </g>

  <g class="fade a4">
    <text fill="${t.dim}" class="mono" x="48" y="274" font-size="12.5" letter-spacing="1">focus  &#9656;</text>
    <text fill="${t.accent}" class="mono" x="128" y="274" font-size="12.5" letter-spacing="1">full-stack web &#183; medical AI &amp; computer vision &#183; AWS cloud systems</text>
  </g>
  <g class="fade a5">
    <text fill="${t.dim}" class="mono" x="48" y="300" font-size="12.5" letter-spacing="1">open to SDE roles &#183; AI/ML engineering &#183; freelance &#183; collaboration</text>
  </g>

  <line class="draw a5" x1="48" y1="342" x2="952" y2="342" stroke="${t.rule}" stroke-width="1"/>
  <g class="fade a6">
    <text fill="${t.muted}" class="mono" x="48" y="374" font-size="11.5" letter-spacing="3">FULL-STACK SYSTEMS</text>
    <text fill="${t.accent}" class="mono" x="268" y="374" font-size="11.5">&#183;</text>
    <text fill="${t.muted}" class="mono" x="294" y="374" font-size="11.5" letter-spacing="3">AI &amp; DEEP LEARNING</text>
    <text fill="${t.accent}" class="mono" x="514" y="374" font-size="11.5">&#183;</text>
    <text fill="${t.muted}" class="mono" x="540" y="374" font-size="11.5" letter-spacing="3">4x AWS CERTIFIED</text>
    <text fill="${t.muted}" class="mono" x="952" y="374" font-size="11.5" letter-spacing="3" text-anchor="end">KIET &#8212; B.TECH CSE</text>
  </g>
</svg>`;
}

function whoamiSvg(t) {
  return `<svg viewBox="0 0 1000 236" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="whoami &#8212; bio, focus, status, credentials">
  <style>
    .mono { font-family: ${MONO}; }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(8px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.1s} .a2{animation-delay:.2s} .a3{animation-delay:.35s} .a4{animation-delay:.5s} .a5{animation-delay:.65s} .a6{animation-delay:.8s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <text class="mono rise a1" x="48" y="32" font-size="16" fill="${t.bone}">computer science undergraduate at KIET Group of Institutions, India.</text>
  <text class="mono rise a2" x="48" y="60" font-size="16" fill="${t.bone}">building across the full stack &#8212; Go &#183; TypeScript &#183; React &#183; Next.js &#183; FastAPI &#183; AWS.</text>
  <text class="mono rise a3" x="48" y="88" font-size="15" fill="${t.muted}">drawn to systems where clean interface craft meets applied machine learning and cloud reliability.</text>

  <line class="rise a4" x1="48" y1="116" x2="952" y2="116" stroke="${t.rule}" stroke-width="1" opacity=".5"/>

  <text class="mono rise a4" x="48"  y="148" font-size="11" fill="${t.muted}" letter-spacing="2.5">FOCUS</text>
  <text class="mono rise a4" x="154" y="148" font-size="15" fill="${t.bone}">Full-Stack Web &#183; Medical Vision AI &#183; Voice &amp; LLM SaaS &#183; Cloud Architecture</text>

  <text class="mono rise a5" x="48"  y="182" font-size="11" fill="${t.muted}" letter-spacing="2.5">STATUS</text>
  <text class="mono rise a5" x="154" y="182" font-size="15" fill="${t.accent}">open to SDE / AI-ML roles &#183; internships &#183; freelance &#183; collaboration</text>

  <text class="mono rise a6" x="48"  y="216" font-size="11" fill="${t.muted}" letter-spacing="2.5">CERTS</text>
  <text class="mono rise a6" x="154" y="216" font-size="15" fill="${t.bone}">4x AWS Certified (ML Engineer &amp; CloudOps Assoc.) &#183; NASSCOM Cloud Engineering</text>
</svg>`;
}

function ecosystemSvg(t) {
  const nodes = [
    // Left cluster — AI & Vision
    { x: 75, y: 138, w: 180, h: 54, title: "DentSAM", sub: "YOLO11 dental X-Ray", delay: "p1" },
    { x: 30, y: 268, w: 180, h: 54, title: "Resumind", sub: "AI ATS resume scorer", delay: "p2" },
    { x: 85, y: 388, w: 180, h: 54, title: "Echo AI", sub: "Gemini streaming chat", delay: "p3" },
    // Top cluster — Healthcare & Voice SaaS
    { x: 300, y: 76, w: 180, h: 54, title: "MediBook", sub: "multi-role clinic SaaS", delay: "p4" },
    { x: 545, y: 83, w: 180, h: 54, title: "Converso", sub: "real-time voice AI", delay: "p5" },
    // Right cluster — Mobile & Interactive Web
    { x: 755, y: 158, w: 180, h: 54, title: "MediCare", sub: "React Native mobile", delay: "p6" },
    { x: 760, y: 293, w: 180, h: 54, title: "3D Portfolio", sub: "Three.js + live stats API", delay: "p7" },
    // Mid-bottom ring
    { x: 270, y: 438, w: 180, h: 54, title: "U-Cab", sub: "ride dispatch & maps", delay: "p8" },
    { x: 630, y: 393, w: 180, h: 54, title: "4x AWS Cloud", sub: "MLA · CloudOps · AI · CLF", delay: "p9" },
    // Foundation / Infrastructure tier
    { x: 100, y: 554, w: 180, h: 54, title: "FastAPI · Node", sub: "Spring Boot · REST", delay: "p10" },
    { x: 410, y: 525, w: 180, h: 54, title: "Postgres · Drizzle", sub: "Supabase · MongoDB", delay: "p11" },
    { x: 720, y: 554, w: 180, h: 54, title: "Docker · CI/CD", sub: "GitHub Actions · Linux", delay: "p12" },
  ];

  const wires = [
    [419, 252, 244, 192, "w1"],
    [405, 284, 210, 291, "w2"],
    [433, 308, 240, 388, "w3"],
    [483, 252, 407, 130, "w4"],
    [522, 252, 614, 137, "w5"],
    [595, 254, 755, 194, "w6"],
    [595, 288, 760, 314, "w7"],
    [467, 308, 380, 438, "w8"],
    [556, 308, 668, 393, "w9"],
    [352, 492, 224, 554, "w7"],
    [500, 308, 500, 525, "w8"],
    [720, 447, 795, 554, "w9"],
  ];

  const cutouts = nodes
    .map((n) => `<rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" fill="black"/>`)
    .join("\n      ");

  const wireLines = wires
    .map(
      ([x1, y1, x2, y2, cls]) =>
        `<line class="wire ${cls}" x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}"/>\n    <line class="flow" x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}"/>`
    )
    .join("\n    ");

  const nodeCards = nodes
    .map(
      (n) => `<g class="pop ${n.delay}">
      <rect class="node" x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="2"/>
      <text class="mono" x="${n.x + n.w / 2}" y="${n.y + 23}" font-size="12.5" font-weight="700" fill="${t.bone}" text-anchor="middle">${esc(n.title)}</text>
      <text class="mono" x="${n.x + n.w / 2}" y="${n.y + 40}" font-size="10" fill="${t.muted}" text-anchor="middle">${esc(n.sub)}</text>
    </g>`
    )
    .join("\n    ");

  return `<svg viewBox="0 0 1000 680" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="System map: AI tools, SaaS apps, mobile, cloud infrastructure from one engineering pipeline">
  <style>
    .mono { font-family: ${MONO}; }
    .node { fill: ${t.nodeBg}; stroke: ${t.rule}; stroke-width: 1; }
    .nodeC { fill: ${t.coreBg}; stroke: ${t.bone}; stroke-width: 1.2; }
    .wire { stroke: ${t.rule}; stroke-width: 1; stroke-dasharray: 500; stroke-dashoffset: 500; animation: draw 1.6s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .w1{animation-delay:.2s}.w2{animation-delay:.32s}.w3{animation-delay:.44s}.w4{animation-delay:.56s}.w5{animation-delay:.68s}.w6{animation-delay:.8s}.w7{animation-delay:.92s}.w8{animation-delay:1.04s}.w9{animation-delay:1.16s}
    .flow { stroke: ${t.muted}; stroke-width: 1; opacity: .28; stroke-dasharray: 3 9; animation: march 1.4s linear infinite; }
    @keyframes march { to { stroke-dashoffset: -12; } }
    .pop { opacity: 0; animation: pop .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes pop { from{opacity:0;transform:translateY(10px)} to{opacity:1;transform:translateY(0)} }
    .p0{animation-delay:.1s}.p1{animation-delay:.9s}.p2{animation-delay:1.0s}.p3{animation-delay:1.1s}.p4{animation-delay:1.2s}.p5{animation-delay:1.3s}.p6{animation-delay:1.4s}.p7{animation-delay:1.5s}.p8{animation-delay:1.6s}.p9{animation-delay:1.7s}.p10{animation-delay:1.9s}.p11{animation-delay:2.0s}.p12{animation-delay:2.1s}
    .core { animation: breathe 3.2s ease-in-out infinite; }
    @keyframes breathe { 0%,100%{opacity:1} 50%{opacity:.58} }
    @media (prefers-reduced-motion: reduce) {
      .wire,.flow,.pop,.core { animation: none; }
      .wire{stroke-dashoffset:0} .pop{opacity:1} .flow{opacity:.15}
    }
  </style>

  <defs>
    <mask id="node-cutouts" maskUnits="userSpaceOnUse" x="0" y="0" width="1000" height="680">
      <rect x="0" y="0" width="1000" height="680" fill="white"/>
      <rect x="405" y="252" width="190" height="56" fill="black"/>
      ${cutouts}
    </mask>
  </defs>

  <line x1="48" y1="40" x2="952" y2="40" stroke="${t.rule}" stroke-width="1"/>
  <text fill="${t.muted}" class="mono" x="48" y="28" font-size="11" letter-spacing="3.5">SYSTEM MAP &#8212; EVERYTHING FROM ONE PIPELINE</text>
  <text fill="${t.muted}" class="mono" x="952" y="28" font-size="11" letter-spacing="3.5" text-anchor="end">FIG. 01</text>

  <g mask="url(#node-cutouts)">
    ${wireLines}
  </g>

  <g class="pop p0">
    <rect class="nodeC core" x="405" y="252" width="190" height="56" rx="2"/>
    <text class="mono" x="500" y="276" font-size="13" font-weight="700" fill="${t.ink}" text-anchor="middle" letter-spacing="1.5">UDAY SHARMA</text>
    <text class="mono" x="500" y="294" font-size="10" fill="${t.accent}" text-anchor="middle">full stack &#183; AI &#183; AWS cloud</text>
  </g>

  ${nodeCards}

  <line x1="48" y1="642" x2="952" y2="642" stroke="${t.rule}" stroke-width="1"/>
  <text fill="${t.dim}" class="mono" x="48" y="662" font-size="10" letter-spacing="2">AI &amp; COMPUTER VISION &#183; HEALTHCARE &amp; VOICE SAAS &#183; MOBILE &amp; WEBGL &#183; CLOUD &amp; BACKEND</text>
  <text fill="${t.muted}" class="mono" x="952" y="662" font-size="10" letter-spacing="2" text-anchor="end">12 MODULES</text>
</svg>`;
}

function projectsSvg(t) {
  const items = [
    {
      num: "01",
      name: "DENTSAM",
      l1: "Deep-learning dental radiography assistant detecting caries, periapical lesions, and jaw pathologies",
      l2: "using YOLO11 models with FastAPI inference pipelines and automated downloadable diagnostic PDF reports.",
      meta: "REACT · TYPESCRIPT · FASTAPI · PYTORCH · YOLO11 · DOCKER",
    },
    {
      num: "02",
      name: "MEDIBOOK",
      l1: "Full-stack clinical appointment and practice SaaS supporting patient onboarding, doctor schedules,",
      l2: "real-time booking status workflows, and unified administrative control backed by PostgreSQL.",
      meta: "NEXT.JS · TYPESCRIPT · POSTGRESQL · DRIZZLE ORM · TAILWIND",
    },
    {
      num: "03",
      name: "CONVERSO",
      l1: "Adaptive AI learning companion platform where users configure custom voice tutors and conduct",
      l2: "low-latency bidirectional audio conversations with persistent session transcripts and billing.",
      meta: "NEXT.JS · SUPABASE · CLERK · VAPI VOICE · TAILWIND",
    },
    {
      num: "04",
      name: "MEDICARE",
      l1: "Cross-platform mobile healthcare companion built for booking consultations, managing prescriptions,",
      l2: "and syncing doctor-patient updates cleanly on iOS and Android via Expo and Appwrite.",
      meta: "REACT NATIVE · EXPO · TYPESCRIPT · APPWRITE · NATIVEWIND",
    },
    {
      num: "05",
      name: "3D INTERACTIVE PORTFOLIO",
      l1: "Interactive WebGL experience featuring a playable night-highway supercar with steering physics,",
      l2: "smooth camera transitions, and a custom serverless Vercel API for live GitHub activity heatmaps.",
      meta: "REACT · THREE.JS · VITE · VERCEL FUNCTIONS · FRAMER MOTION",
    },
    {
      num: "06",
      name: "RESUMIND",
      l1: "AI-powered ATS compatibility analyzer that parses resumes against target role descriptions,",
      l2: "scores keyword coverage, highlights structural gaps, and tracks iterations in client state.",
      meta: "REACT · ZUSTAND · TAILWIND · JAVASCRIPT · ATS SCORING",
    },
    {
      num: "07",
      name: "ECHO AI",
      l1: "Streaming conversational assistant powered by Gemini 1.5 supporting anonymous trial threads,",
      l2: "Clerk authentication, markdown code rendering, and persistent Supabase conversation history.",
      meta: "NEXT.JS · GEMINI API · SUPABASE · CLERK · STREAMING",
    },
    {
      num: "08",
      name: "U-CAB",
      l1: "End-to-end ride booking and dispatch web application implementing live route distance lookup,",
      l2: "captain/rider workflows, real-time ride confirmation, and modular REST backend services.",
      meta: "REACT · NODE.JS · EXPRESS · MONGODB · GOOGLE MAPS",
    },
  ];

  const rowH = 110;
  const totalH = 30 + items.length * rowH;

  const rows = items
    .map((p, idx) => {
      const y = 20 + idx * rowH;
      const delay = (0.05 * (idx + 1)).toFixed(2);
      return `<g class="row" style="animation-delay:${delay}s" transform="translate(0 ${y})">
      <text class="title" x="48" y="24">${p.num} / ${esc(p.name)}</text>
      <text class="copy" x="48" y="49">${esc(p.l1)}</text>
      <text class="copy" x="48" y="68">${esc(p.l2)}</text>
      <text class="meta" x="48" y="87">${esc(p.meta)}</text>
      <line class="rule" x1="48" y1="104" x2="952" y2="104"/>
    </g>`;
    })
    .join("\n    ");

  return `<svg viewBox="0 0 1000 ${totalH}" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Eight projects by Uday Sharma">
  <style>
    .mono { font-family: ${MONO}; }
    .row { opacity: 0; animation: reveal .55s cubic-bezier(.2,.7,.2,1) forwards; }
    .rule { stroke: ${t.rule}; stroke-width: 1; }
    .title { fill: ${t.ink}; font-size: 17px; font-weight: 700; letter-spacing: .8px; }
    .copy { fill: ${t.bone}; font-size: 12px; }
    .meta { fill: ${t.muted}; font-size: 11px; letter-spacing: .4px; }
    @keyframes reveal { from { opacity:0; } to { opacity:1; } }
    @media (prefers-reduced-motion:reduce) { .row { animation: none; opacity: 1; } }
  </style>
  <g class="mono">
    ${rows}
  </g>
</svg>`;
}

function telemetrySvg(t, stats) {
  const langs = stats.languages.slice(0, 5);
  const maxPct = Math.max(...langs.map((l) => l.pct), 1);
  const langRows = langs
    .map((l, i) => {
      const y = 114 + i * 42;
      const barW = Math.max(24, Math.round((l.pct / maxPct) * 228));
      const fill = i === 0 ? t.accent : t.bone;
      return `<text fill="${t.bone}" x="48" y="${y}">${esc(l.name.toLowerCase())}</text> <rect class="bar g${i + 1}" x="48" y="${y + 8}" width="${barW}" height="6" fill="${fill}"/><text fill="${t.muted}" x="${58 + barW}" y="${y + 15}" font-size="10">${l.pct}%</text>`;
    })
    .join("\n    ");

  return `<svg viewBox="0 0 1000 340" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Animated development telemetry">
  <style>
    .mono { font-family: ${MONO}; }
    .bar { transform: scaleX(0); transform-origin: 48px center; animation: grow 1s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes grow { to { transform: scaleX(1); } }
    .g1{animation-delay:.2s}.g2{animation-delay:.35s}.g3{animation-delay:.5s}.g4{animation-delay:.65s}.g5{animation-delay:.8s}
    .spark { stroke-dasharray: 420; stroke-dashoffset: 420; animation: draw 1.6s cubic-bezier(.6,0,.2,1) .4s forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .dot { opacity: 0; animation: pop .4s ease forwards; }
    .d1{animation-delay:.7s}.d2{animation-delay:.9s}.d3{animation-delay:1.1s}.d4{animation-delay:1.3s}.d5{animation-delay:1.5s}.d6{animation-delay:1.7s}
    @keyframes pop { to { opacity: 1; } }
    .ping { animation: ping 2.2s ease-out infinite; transform-origin: 622px 112px; }
    @keyframes ping { 0%{transform:scale(.4);opacity:.9} 100%{transform:scale(2.8);opacity:0} }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from{opacity:0;transform:translateY(8px)} to{opacity:1;transform:translateY(0)} }
    .n1{animation-delay:.3s}.n2{animation-delay:.5s}.n3{animation-delay:.7s}.n4{animation-delay:.9s}
    @media (prefers-reduced-motion: reduce) {
      .bar,.spark,.dot,.ping,.rise { animation: none; }
      .bar{transform:scaleX(1)} .spark{stroke-dashoffset:0} .dot,.rise{opacity:1} .ping{opacity:0}
    }
  </style>

  <line x1="48" y1="40" x2="952" y2="40" stroke="${t.rule}"/>
  <text fill="${t.muted}" class="mono" x="48" y="28" font-size="11" letter-spacing="3.5">TELEMETRY &#8212; WHAT THE HANDS ARE DOING</text>
  <text fill="${t.muted}" class="mono" x="952" y="28" font-size="11" letter-spacing="3.5" text-anchor="end">FIG. 02</text>
  <line x1="360" y1="64" x2="360" y2="306" stroke="${t.rule}" opacity=".4"/>
  <line x1="688" y1="64" x2="688" y2="306" stroke="${t.rule}" opacity=".4"/>

  <text fill="${t.dim}" class="mono" x="48" y="78" font-size="10" letter-spacing="2.5">LANGUAGE DISTRIBUTION &#183; REPOS</text>
  <g class="mono" font-size="11">
    ${langRows}
  </g>

  <text fill="${t.dim}" class="mono" x="392" y="78" font-size="10" letter-spacing="2.5">SHIPPING VELOCITY &#183; 2024 &#8211; 2026</text>
  <g>
    <line x1="392" y1="252" x2="656" y2="252" stroke="${t.rule}"/>
    <polyline class="spark" points="392,240 440,230 488,212 536,184 584,148 622,112 656,92" stroke="${t.accent}" stroke-width="1.5" fill="none"/>
    <circle class="dot d1" cx="440" cy="230" r="2.5" fill="${t.bone}"/>
    <circle class="dot d2" cx="488" cy="212" r="2.5" fill="${t.bone}"/>
    <circle class="dot d3" cx="536" cy="184" r="2.5" fill="${t.bone}"/>
    <circle class="dot d4" cx="584" cy="148" r="2.5" fill="${t.bone}"/>
    <circle class="ping" cx="622" cy="112" r="4" stroke="${t.accent}" fill="none"/>
    <circle class="dot d5" cx="622" cy="112" r="3" fill="${t.accent}"/>
    <text fill="${t.dim}" class="mono" x="392" y="272" font-size="9.5" letter-spacing="1.5">'24</text>
    <text fill="${t.dim}" class="mono" x="524" y="272" font-size="9.5" letter-spacing="1.5">'25</text>
    <text fill="${t.dim}" class="mono" x="640" y="272" font-size="9.5" letter-spacing="1.5">'26</text>
    <text fill="${t.muted}" class="mono dot d6" x="392" y="300" font-size="10" letter-spacing="1.5">trend &#8212; <tspan fill="${t.accent}">accelerating</tspan></text>
  </g>

  <g>
    <g class="rise n1"><text fill="${t.bone}" class="mono" x="714" y="118" font-size="38">${stats.repos}</text><text fill="${t.muted}" class="mono" x="794" y="112" font-size="10" letter-spacing="2.2">REPOSITORIES</text></g>
    <g class="rise n2"><text fill="${t.bone}" class="mono" x="714" y="178" font-size="38">15+</text><text fill="${t.muted}" class="mono" x="794" y="172" font-size="10" letter-spacing="2.2">PROJECTS SHIPPED</text></g>
    <g class="rise n3"><text fill="${t.bone}" class="mono" x="714" y="238" font-size="38">4x</text><text fill="${t.muted}" class="mono" x="794" y="232" font-size="10" letter-spacing="2.2">AWS CERTIFIED</text></g>
    <g class="rise n4"><text fill="${t.accent}" class="mono" x="712" y="298" font-size="38">${stats.contributions}</text><text fill="${t.muted}" class="mono" x="794" y="292" font-size="10" letter-spacing="2.2">YEAR CONTRIBUTIONS</text></g>
  </g>
</svg>`;
}

function githubStatsSvg(t, stats) {
  const langs = stats.languages.slice(0, 5);
  const langBars = langs
    .map((l, i) => {
      const y = 105 + i * 36;
      const w = Math.max(24, Math.round((l.pct / 55) * 270));
      const growCls = i === 0 ? "fill grow" : `fill grow g${i + 1}`;
      return `<text x="548" y="${y}" font-size="10" fill="${t.bone}">${esc(l.name.toUpperCase())}</text><rect class="bar" x="660" y="${y - 11}" width="270" height="12"/><rect class="${growCls}" x="660" y="${y - 11}" width="${Math.min(270, w)}" height="12"/>`;
    })
    .join("\n    ");

  return `<svg viewBox="0 0 1000 310" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="GitHub statistics and repository languages">
  <style>
    .mono { font-family: ${MONO}; fill: ${t.ink}; }
    .panel,.rule,.bar { fill: none; stroke: ${t.rule}; stroke-width: 1; }
    .fill { fill: ${t.ink}; }
    .grow { transform: scaleX(0); transform-origin: left; animation: grow .8s cubic-bezier(.2,.7,.2,1) forwards; }
    .g2{animation-delay:.1s}.g3{animation-delay:.2s}.g4{animation-delay:.3s}.g5{animation-delay:.4s}
    @keyframes grow { to { transform: scaleX(1); } }
    @media (prefers-reduced-motion:reduce) { .grow { animation: none; transform: scaleX(1); } }
  </style>
  <rect class="panel" x="24" y="20" width="456" height="270" rx="2"/>
  <rect class="panel" x="520" y="20" width="456" height="270" rx="2"/>

  <g class="mono">
    <text x="52" y="58" font-size="15" font-weight="700" letter-spacing="2">GITHUB STATS</text>
    <line class="rule" x1="52" y1="72" x2="452" y2="72"/>
    <text x="52" y="110" font-size="11" letter-spacing="1" fill="${t.bone}">PUBLIC REPOSITORIES</text><text x="436" y="110" font-size="13" text-anchor="end">${stats.repos}</text>
    <text x="52" y="146" font-size="11" letter-spacing="1" fill="${t.bone}">YEAR CONTRIBUTIONS</text><text x="436" y="146" font-size="13" text-anchor="end">${stats.contributions}</text>
    <text x="52" y="182" font-size="11" letter-spacing="1" fill="${t.bone}">PUBLIC COMMITS</text><text x="436" y="182" font-size="13" text-anchor="end">${stats.publicCommits}</text>
    <text x="52" y="218" font-size="11" letter-spacing="1" fill="${t.bone}">AWS CERTIFICATIONS</text><text x="436" y="218" font-size="13" text-anchor="end">4</text>
    <text x="52" y="254" font-size="11" letter-spacing="1" fill="${t.bone}">PROJECTS SHIPPED</text><text x="436" y="254" font-size="13" text-anchor="end">15+</text>

    <text x="548" y="58" font-size="15" font-weight="700" letter-spacing="2">LANGUAGES BY REPOSITORY</text>
    <line class="rule" x1="548" y1="72" x2="948" y2="72"/>
    ${langBars}
  </g>
</svg>`;
}

function timelineSvg(t) {
  return `<svg viewBox="0 0 1200 250" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Timeline: KIET CSE foundation, full-stack platforms, medical AI systems, 4x AWS certifications, now shipping">
  <style>
    .mono { font-family: ${MONO}; }
    .axis { stroke: ${t.rule}; stroke-width: 1; stroke-dasharray: 1110; stroke-dashoffset: 1110; animation: draw 2.4s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .m { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from{opacity:0;transform:translateY(8px)} to{opacity:1;transform:translateY(0)} }
    .m1{animation-delay:.4s}.m2{animation-delay:.9s}.m3{animation-delay:1.4s}.m4{animation-delay:1.7s}.m5{animation-delay:2.0s}.m6{animation-delay:2.3s}.m7{animation-delay:2.6s}
    .pulse { animation: pulse 2.6s ease-in-out infinite; }
    @keyframes pulse { 0%,100%{opacity:1} 50%{opacity:.35} }
    .ring { animation: ring 2.6s ease-out infinite; transform-origin: 1030px 125px; }
    @keyframes ring { 0%{transform:scale(.4);opacity:.8} 80%,100%{transform:scale(3);opacity:0} }
    @media (prefers-reduced-motion: reduce) {
      .axis,.m,.pulse,.ring { animation: none; } .axis{stroke-dashoffset:0} .m{opacity:1} .ring{opacity:0}
    }
  </style>

  <line class="axis" x1="48" y1="125" x2="1152" y2="125"/>

  <g class="m m1">
    <circle cx="88" cy="125" r="4" fill="${t.bone}"/>
    <line x1="88" y1="121" x2="88" y2="96" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="88" y="74" font-size="11" letter-spacing="2" text-anchor="middle">B.TECH</text>
    <text fill="${t.bone}" class="mono" x="88" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">KIET CSE &#183; core CS</text>
  </g>

  <g class="m m2">
    <circle cx="290" cy="125" r="4" fill="${t.bone}"/>
    <line x1="290" y1="129" x2="290" y2="154" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="290" y="172" font-size="11" letter-spacing="2" text-anchor="middle">2024</text>
    <text fill="${t.bone}" class="mono" x="290" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">Full-Stack Web &#183; U-Cab</text>
  </g>

  <g class="m m3">
    <circle cx="515" cy="125" r="4" fill="${t.bone}"/>
    <line x1="515" y1="121" x2="515" y2="96" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="515" y="74" font-size="11" letter-spacing="2" text-anchor="middle">2025</text>
    <text fill="${t.bone}" class="mono" x="515" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">DentSAM &#183; MediBook &#183; Converso</text>
  </g>

  <g class="m m4">
    <circle cx="725" cy="125" r="4" fill="${t.bone}"/>
    <line x1="725" y1="129" x2="725" y2="154" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="725" y="172" font-size="11" letter-spacing="2" text-anchor="middle">2025 &#8211; 26</text>
    <text fill="${t.bone}" class="mono" x="725" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">NASSCOM + Cloud Practitioner</text>
  </g>

  <g class="m m5">
    <circle cx="885" cy="125" r="4" fill="${t.bone}"/>
    <line x1="885" y1="121" x2="885" y2="96" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="885" y="74" font-size="11" letter-spacing="2" text-anchor="middle">2026</text>
    <text fill="${t.bone}" class="mono" x="885" y="90" font-size="10.5" letter-spacing="1" text-anchor="middle">AWS ML Eng &amp; CloudOps Assoc.</text>
  </g>

  <g class="m m6">
    <circle class="ring" cx="1030" cy="125" r="4" stroke="${t.accent}" fill="none"/>
    <circle class="pulse" cx="1030" cy="125" r="4.5" fill="${t.accent}"/>
    <line x1="1030" y1="129" x2="1030" y2="154" stroke="${t.rule}"/>
    <text fill="${t.accent}" class="mono" x="1030" y="172" font-size="11" letter-spacing="2" text-anchor="middle">NOW</text>
    <text fill="${t.bone}" class="mono" x="1030" y="188" font-size="10.5" letter-spacing="1" text-anchor="middle">open to SDE &amp; AI/ML</text>
  </g>

  <g class="m m7">
    <circle cx="1152" cy="125" r="3" fill="${t.dim}"/>
    <text fill="${t.dim}" class="mono" x="1152" y="105" font-size="10" letter-spacing="2" text-anchor="end">NEXT &#8594;</text>
    <text fill="${t.dim}" class="mono" x="1152" y="150" font-size="13" text-anchor="end">building at scale</text>
  </g>
</svg>`;
}

function experienceSvg(t) {
  return `<svg viewBox="0 0 1000 370" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Credentials and Engineering Journey">
  <style>
    .mono { font-family: ${MONO}; }
    .rise { opacity: 0; animation: rise .7s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(8px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.15s} .a2{animation-delay:.35s} .a3{animation-delay:.55s} .a4{animation-delay:.75s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <line x1="120" y1="10" x2="120" y2="360" stroke="${t.rule}" stroke-width="1" opacity=".4"/>

  <g class="rise a1">
    <text class="mono" x="48" y="42"  font-size="12" fill="${t.accent}" letter-spacing="2">2026</text>
    <text class="mono" x="136" y="42"  font-size="15" fill="${t.bone}">Amazon Web Services &#183; Machine Learning Engineer &amp; CloudOps Associate</text>
    <text class="mono" x="136" y="68"  font-size="14" fill="${t.muted}">validated SageMaker, Bedrock &amp; MLOps pipelines alongside CloudWatch observability &amp; IAM security</text>
    <text class="mono" x="136" y="90"  font-size="14" fill="${t.muted}">4x AWS Certified (MLA &#183; CloudOps &#183; AI Practitioner &#183; Cloud Practitioner)</text>
  </g>

  <g class="rise a2">
    <text class="mono" x="48" y="138" font-size="12" fill="${t.accent}" letter-spacing="2">2025&#8211;26</text>
    <text class="mono" x="136" y="138" font-size="15" fill="${t.bone}">Full Stack &amp; AI Systems Builder &#183; 15+ Production &amp; Open-Source Projects</text>
    <text class="mono" x="136" y="164" font-size="14" fill="${t.muted}">shipped DentSAM (YOLO11 FastAPI diagnostics) &#183; MediBook (Drizzle Postgres clinic SaaS)</text>
    <text class="mono" x="136" y="186" font-size="14" fill="${t.muted}">built Converso Voice AI &#183; MediCare React Native mobile &#183; Echo AI Gemini assistant</text>
  </g>

  <g class="rise a3">
    <text class="mono" x="48" y="234" font-size="12" fill="${t.accent}" letter-spacing="2">2025</text>
    <text class="mono" x="136" y="234" font-size="15" fill="${t.bone}">FutureSkills / NASSCOM &#183; Cloud Computing Engineering Certificate</text>
    <text class="mono" x="136" y="260" font-size="14" fill="${t.muted}">credential ID 161138285 &#8212; distributed compute architecture, Linux automation &amp; CI/CD workflows</text>
    <text class="mono" x="136" y="282" font-size="14" fill="${t.muted}">built live serverless Vercel endpoints &amp; Dockerized inference containers</text>
  </g>

  <g class="rise a4">
    <text class="mono" x="48" y="330" font-size="12" fill="${t.accent}" letter-spacing="2">B.TECH</text>
    <text class="mono" x="136" y="330" font-size="15" fill="${t.bone}">KIET Group of Institutions &#183; Computer Science &amp; Engineering</text>
    <text class="mono" x="136" y="356" font-size="14" fill="${t.muted}">algorithms &#183; operating systems &#183; distributed systems &#183; applied deep learning</text>
  </g>
</svg>`;
}

function stackSvg(t) {
  return `<svg viewBox="0 0 1000 245" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Technical stack: Languages, Frontend, Mobile, Backend, Data, AI/ML, Cloud">
  <style>
    .mono { font-family: ${MONO}; }
    .rise { opacity: 0; animation: rise .65s cubic-bezier(.2,.7,.2,1) forwards; }
    @keyframes rise { from { opacity:0; transform:translateY(6px); } to { opacity:1; transform:translateY(0); } }
    .a1{animation-delay:.1s}.a2{animation-delay:.2s}.a3{animation-delay:.3s}.a4{animation-delay:.4s}.a5{animation-delay:.5s}.a6{animation-delay:.6s}.a7{animation-delay:.7s}
    @media (prefers-reduced-motion: reduce) { .rise { animation: none; opacity: 1; } }
  </style>

  <line x1="138" y1="8" x2="138" y2="230" stroke="${t.rule}" stroke-width="1" opacity=".4"/>

  <text class="mono rise a1" x="48"  y="32"  font-size="12" fill="${t.muted}" letter-spacing="2">LANGUAGES</text>
  <text class="mono rise a1" x="154" y="32"  font-size="15" fill="${t.bone}">Go &#183; TypeScript &#183; JavaScript &#183; Python &#183; Java &#183; SQL &#183; C++</text>

  <text class="mono rise a2" x="48"  y="64"  font-size="12" fill="${t.muted}" letter-spacing="2">FRONTEND</text>
  <text class="mono rise a2" x="154" y="64"  font-size="15" fill="${t.bone}">React &#183; Next.js &#183; Three.js &#183; Vue.js &#183; Tailwind CSS &#183; Shadcn UI</text>

  <text class="mono rise a3" x="48"  y="96"  font-size="12" fill="${t.muted}" letter-spacing="2">MOBILE</text>
  <text class="mono rise a3" x="154" y="96"  font-size="15" fill="${t.bone}">React Native (Expo) &#183; NativeWind &#183; Appwrite</text>

  <text class="mono rise a4" x="48"  y="128" font-size="12" fill="${t.muted}" letter-spacing="2">BACKEND</text>
  <text class="mono rise a4" x="154" y="128" font-size="15" fill="${t.bone}">Go (Gin / Fiber) &#183; Node.js &#183; Express &#183; FastAPI &#183; Spring Boot &#183; Clerk</text>

  <text class="mono rise a5" x="48"  y="160" font-size="12" fill="${t.muted}" letter-spacing="2">DATA</text>
  <text class="mono rise a5" x="154" y="160" font-size="15" fill="${t.bone}">PostgreSQL &#183; Drizzle ORM &#183; Prisma &#183; Supabase &#183; MongoDB &#183; Neon</text>

  <text class="mono rise a6" x="48"  y="192" font-size="12" fill="${t.muted}" letter-spacing="2">AI / ML</text>
  <text class="mono rise a6" x="154" y="192" font-size="15" fill="${t.bone}">PyTorch &#183; YOLO11 &#183; AWS SageMaker &#183; Bedrock &#183; Gemini &#183; Vapi Voice</text>

  <text class="mono rise a7" x="48"  y="224" font-size="12" fill="${t.muted}" letter-spacing="2">CLOUD / OPS</text>
  <text class="mono rise a7" x="154" y="224" font-size="15" fill="${t.bone}">AWS &#183; Docker &#183; Kubernetes &#183; Linux &#183; GitHub Actions &#183; Vercel</text>
</svg>`;
}

function footerSvg(t) {
  return `<svg viewBox="0 0 1000 110" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Status: building. India. udaysharma.me">
  <style>
    .mono { font-family: ${MONO}; }
    .draw { stroke: ${t.rule}; stroke-width: 1; stroke-dasharray: 1000; stroke-dashoffset: 1000; animation: d 1.6s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes d { to { stroke-dashoffset: 0; } }
    .dot { animation: p 2.4s ease-in-out infinite; }
    .ring { animation: r 2.4s ease-out infinite; transform-origin: 60px 64px; }
    @keyframes p { 0%,100%{opacity:1} 50%{opacity:.35} }
    @keyframes r { 0%{transform:scale(.4);opacity:.8} 80%,100%{transform:scale(2.6);opacity:0} }
    @media (prefers-reduced-motion: reduce) { .draw,.dot,.ring{animation:none} .draw{stroke-dashoffset:0} .ring{opacity:0} }
  </style>
  <line class="draw" x1="48" y1="24" x2="952" y2="24"/>
  <circle class="ring" cx="60" cy="64" r="5" stroke="${t.accent}" stroke-width="1" fill="none"/>
  <circle class="dot" cx="60" cy="64" r="4" fill="${t.accent}"/>
  <text class="mono" x="82" y="62" font-size="12" letter-spacing="3" fill="${t.bone}">STATUS &#8212; BUILDING</text>
  <text class="mono" x="82" y="82" font-size="11" letter-spacing="2" fill="${t.muted}">shipping full-stack platforms, medical AI &amp; cloud architectures</text>
  <text class="mono" x="952" y="66" font-size="15" text-anchor="end" fill="${t.muted}">udaysharma.me&#160;&#160;&#183;&#160;&#160;India&#160;&#160;&#183;&#160;&#160;&#169; 2026</text>
</svg>`;
}

function badgeSvg(label, iconSvg, t) {
  const charW = 8.0;
  const textW = Math.round(label.length * charW);
  const padL = 12;
  const iconW = 14;
  const gap = 8;
  const padR = 14;
  const width = padL + iconW + gap + textW + padR;
  const textX = padL + iconW + gap;
  return `<svg width="${width}" height="28" viewBox="0 0 ${width} 28" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="${esc(label)}">
  <rect x="0.5" y="0.5" width="${width - 1}" height="27" rx="2" fill="${t.nodeBg}" stroke="${t.rule}" stroke-width="1"/>
  <g transform="translate(${padL}, 7)">
    ${iconSvg(t.ink)}
  </g>
  <text x="${textX}" y="18" font-family='${MONO}' font-size="11" font-weight="700" letter-spacing="1.2" fill="${t.ink}">${esc(label)}</text>
</svg>`;
}

const BADGE_ICONS = {
  portfolio: (c) =>
    `<circle cx="7" cy="7" r="5.5" stroke="${c}" stroke-width="1.25"/><ellipse cx="7" cy="7" rx="2.6" ry="5.5" stroke="${c}" stroke-width="1.15"/><line x1="1.8" y1="7" x2="12.2" y2="7" stroke="${c}" stroke-width="1.15"/>`,
  resume: (c) =>
    `<path d="M3 1.5H8.5L11.5 4.5V12.5H3V1.5Z" stroke="${c}" stroke-width="1.25" stroke-linejoin="round"/><path d="M8.5 1.5V4.5H11.5" stroke="${c}" stroke-width="1.2" stroke-linejoin="round"/><line x1="5" y1="7.5" x2="9.5" y2="7.5" stroke="${c}" stroke-width="1.15"/><line x1="5" y1="10" x2="9.5" y2="10" stroke="${c}" stroke-width="1.15"/>`,
  linkedin: (c) =>
    `<rect x="1.5" y="1.5" width="11" height="11" rx="1.8" stroke="${c}" stroke-width="1.25"/><circle cx="4.3" cy="4.7" r="0.9" fill="${c}"/><line x1="4.3" y1="6.6" x2="4.3" y2="10.2" stroke="${c}" stroke-width="1.4"/><path d="M6.8 10.2V6.6M6.8 8.0C6.8 6.9 9.7 6.8 9.7 8.1V10.2" stroke="${c}" stroke-width="1.35" stroke-linecap="round"/>`,
  leetcode: (c) =>
    `<path d="M8.4 2.2L3.5 7.1L8.4 11.8" stroke="${c}" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/><path d="M6.8 4.4L9.2 6.8C9.8 7.4 9.8 8.4 9.2 9.0L6.8 11.4" stroke="${c}" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/><line x1="6.4" y1="7.1" x2="11.8" y2="7.1" stroke="${c}" stroke-width="1.35" stroke-linecap="round"/>`,
  email: (c) =>
    `<rect x="1.5" y="2.8" width="11" height="8.4" rx="1.2" stroke="${c}" stroke-width="1.25"/><path d="M2.2 3.5L7 7.6L11.8 3.5" stroke="${c}" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"/>`,
};

function contributionGraphSvg(t, stats) {
  const weeks =
    stats.recentWeeks && stats.recentWeeks.length > 1
      ? stats.recentWeeks
      : DEFAULT_STATS.recentWeeks;
  const maxCount = Math.max(...weeks.map((w) => w.count), 10);
  const niceMax = Math.ceil(maxCount / 10) * 10;
  const x0 = 64;
  const x1 = 944;
  const yTop = 86;
  const yBot = 248;
  const chartW = x1 - x0;
  const chartH = yBot - yTop;

  const coords = weeks.map((w, i) => {
    const x = x0 + (i / Math.max(weeks.length - 1, 1)) * chartW;
    const y = yBot - (w.count / Math.max(niceMax, 1)) * chartH;
    return { ...w, x: Math.round(x * 10) / 10, y: Math.round(y * 10) / 10 };
  });

  const linePts = coords.map((c) => `${c.x},${c.y}`).join(" ");
  const areaPts = `${x0},${yBot} ${linePts} ${x1},${yBot}`;
  const midTick = Math.round(niceMax / 2);

  const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const seenMonths = new Set();
  const xLabels = coords
    .filter((c) => {
      if (!c.date || c.date.length < 7) return false;
      const ym = c.date.slice(0, 7);
      if (seenMonths.has(ym)) return false;
      seenMonths.add(ym);
      return c.x >= x0 + 18 && c.x <= x1 - 12;
    })
    .map((c) => {
      const mIdx = Number(c.date.slice(5, 7)) - 1;
      const label = MONTHS[mIdx] || c.date.slice(5, 7);
      return `<text class="mono" x="${c.x}" y="272" font-size="9.5" fill="${t.muted}" text-anchor="middle">${esc(label)}</text>`;
    })
    .join("\n    ");

  const dots = coords
    .map(
      (c, i) =>
        `<circle class="pt" style="animation-delay:${(0.35 + i * 0.02).toFixed(2)}s" cx="${c.x}" cy="${c.y}" r="${c.count > 0 ? 2.6 : 1.6}" fill="${c.count > 0 ? t.ink : t.rule}"/>`
    )
    .join("\n    ");

  return `<svg viewBox="0 0 1000 306" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Contribution telemetry across the past 53 weeks">
  <style>
    .mono { font-family: ${MONO}; }
    .panel { fill: none; stroke: ${t.rule}; stroke-width: 1; }
    .grid { stroke: ${t.rule}; stroke-width: 0.8; stroke-dasharray: 3 4; opacity: 0.55; }
    .line { stroke: ${t.ink}; stroke-width: 1.8; fill: none; stroke-dasharray: 2200; stroke-dashoffset: 2200; animation: draw 1.8s cubic-bezier(.6,0,.2,1) forwards; }
    @keyframes draw { to { stroke-dashoffset: 0; } }
    .area { opacity: 0; animation: fade .9s ease .5s forwards; }
    .pt { opacity: 0; animation: fade .35s ease forwards; }
    @keyframes fade { to { opacity: 1; } }
    @media (prefers-reduced-motion: reduce) { .line,.area,.pt { animation: none; } .line { stroke-dashoffset: 0; } .area,.pt { opacity: 1; } }
  </style>
  <defs>
    <linearGradient id="contribGrad" x1="0" y1="${yTop}" x2="0" y2="${yBot}" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="${t.ink}" stop-opacity="0.22"/>
      <stop offset="100%" stop-color="${t.ink}" stop-opacity="0"/>
    </linearGradient>
  </defs>

  <rect class="panel" x="24" y="16" width="952" height="274" rx="2"/>
  <text class="mono" x="52" y="48" font-size="13" font-weight="700" letter-spacing="2.5" fill="${t.ink}">CONTRIBUTION TELEMETRY &#183; ${weeks.length} WEEKS</text>
  <text class="mono" x="948" y="48" font-size="11" letter-spacing="1.5" text-anchor="end" fill="${t.muted}">${stats.contributions} YEAR CONTRIBUTIONS &#183; PEAK ${maxCount}/WK</text>
  <line x1="52" y1="62" x2="948" y2="62" stroke="${t.rule}" stroke-width="1"/>

  <line class="grid" x1="${x0}" y1="${yTop}" x2="${x1}" y2="${yTop}"/>
  <line class="grid" x1="${x0}" y1="${Math.round((yTop + yBot) / 2)}" x2="${x1}" y2="${Math.round((yTop + yBot) / 2)}"/>
  <line x1="${x0}" y1="${yBot}" x2="${x1}" y2="${yBot}" stroke="${t.rule}" stroke-width="1"/>

  <text class="mono" x="54" y="${yTop + 3}" font-size="9.5" text-anchor="end" fill="${t.dim}">${niceMax}</text>
  <text class="mono" x="54" y="${Math.round((yTop + yBot) / 2) + 3}" font-size="9.5" text-anchor="end" fill="${t.dim}">${midTick}</text>
  <text class="mono" x="54" y="${yBot + 3}" font-size="9.5" text-anchor="end" fill="${t.dim}">0</text>

  <polygon class="area" points="${areaPts}" fill="url(#contribGrad)"/>
  <polyline class="line" points="${linePts}"/>
  ${dots}
  ${xLabels}
</svg>`;
}

async function main() {
  const stats = await fetchLiveStats();

  for (const [mode, theme] of Object.entries(THEMES)) {
    const dir = mode === "dark" ? DARK_DIR : LIGHT_DIR;
    const files = {
      "badge-portfolio.svg": badgeSvg("PORTFOLIO", BADGE_ICONS.portfolio, theme),
      "badge-resume.svg": badgeSvg("RESUME", BADGE_ICONS.resume, theme),
      "badge-linkedin.svg": badgeSvg("LINKEDIN", BADGE_ICONS.linkedin, theme),
      "badge-leetcode.svg": badgeSvg("LEETCODE", BADGE_ICONS.leetcode, theme),
      "badge-email.svg": badgeSvg("EMAIL", BADGE_ICONS.email, theme),
      "header-v1.svg": headerSvg(theme),
      "s01.svg": sectionDivider("01", "WHOAMI", "~/01-whoami", theme),
      "whoami.svg": whoamiSvg(theme),
      "s02.svg": sectionDivider("02", "SYSTEM MAP", "~/02-system-map", theme),
      "ecosystem.svg": ecosystemSvg(theme),
      "s03.svg": sectionDivider("03", "PROJECTS", "~/03-projects", theme),
      "projects.svg": projectsSvg(theme),
      "s04.svg": sectionDivider("04", "TELEMETRY", "~/04-telemetry", theme),
      "telemetry.svg": telemetrySvg(theme, stats),
      "github-stats.svg": githubStatsSvg(theme, stats),
      "contribution-graph.svg": contributionGraphSvg(theme, stats),
      "s05.svg": sectionDivider("05", "THE ROUTE", "~/05-the-route", theme),
      "timeline.svg": timelineSvg(theme),
      "experience.svg": experienceSvg(theme),
      "s06.svg": sectionDivider("06", "STACK", "~/06-stack", theme),
      "stack.svg": stackSvg(theme),
      "footer.svg": footerSvg(theme),
    };

    for (const [name, content] of Object.entries(files)) {
      fs.writeFileSync(path.join(dir, name), content, "utf8");
    }
  }

  console.log(
    `Generated monochrome dark/light SVGs (44 files) — repos=${stats.repos}, contributions=${stats.contributions}.`
  );
}

main();
