import fs from "node:fs";
import path from "node:path";

const ROOT = path.resolve("D:/Projects/udysharma");
const DARK_DIR = path.join(ROOT, "readme-assets", "dark");
const LIGHT_DIR = path.join(ROOT, "readme-assets", "light");

fs.mkdirSync(DARK_DIR, { recursive: true });
fs.mkdirSync(LIGHT_DIR, { recursive: true });

const PALETTES = {
  dark: {
    bone: "#E6EDF3",
    accent: "#B0BAC5",
    muted: "#7D8590",
    dim: "#545D68",
    rule: "#30363D",
    ghost: "#1B2028",
    card: "#0D1117",
    chipBg: "#161B22",
    blue: "#3B82F6",
    emerald: "#10B981",
  },
  light: {
    bone: "#1F2328",
    accent: "#424A53",
    muted: "#656D76",
    dim: "#8C959F",
    rule: "#D0D7DE",
    ghost: "#EAEEF2",
    card: "#FFFFFF",
    chipBg: "#F6F8FA",
    blue: "#0969DA",
    emerald: "#1A7F37",
  },
};

const MONO = `ui-monospace, "SFMono-Regular", "SF Mono", Menlo, Consolas, "Liberation Mono", monospace`;

const baseCss = (p) => `
  .mono { font-family: ${MONO}; }
  .draw { stroke-dasharray: 1000; stroke-dashoffset: 1000; animation: draw 1.3s cubic-bezier(.6,0,.2,1) forwards; }
  @keyframes draw { to { stroke-dashoffset: 0; } }
  .rise { opacity: 0; animation: rise .85s cubic-bezier(.2,.7,.2,1) forwards; }
  @keyframes rise { from { opacity:0; transform:translateY(10px); } to { opacity:1; transform:translateY(0); } }
  .fade { opacity: 0; animation: fade .7s ease forwards; }
  @keyframes fade { to { opacity: 1; } }
  .pulse { animation: pulse 2.2s ease-in-out infinite; }
  @keyframes pulse { 0%,100%{opacity:1} 50%{opacity:.35} }
  .a1{animation-delay:.15s} .a2{animation-delay:.35s} .a3{animation-delay:.6s} .a4{animation-delay:.85s} .a5{animation-delay:1.1s}
  .rot { opacity:0; animation: rot 12s linear infinite; }
  .r1{animation-delay:0s} .r2{animation-delay:4s} .r3{animation-delay:8s}
  @keyframes rot { 0%{opacity:0} 3%{opacity:1} 30%{opacity:1} 33%{opacity:0} 100%{opacity:0} }
  @media (prefers-reduced-motion: reduce) {
    .draw,.rise,.fade,.pulse,.rot { animation: none; }
    .draw{stroke-dashoffset:0} .rise,.fade{opacity:1} .rot{opacity:0} .rot.r1{opacity:1}
  }
`;

function sectionDivider(num, title, slug, p) {
  return `<svg viewBox="0 0 1000 88" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Section ${num} — ${title}">
  <style>
    ${baseCss(p)}
  </style>
  <g class="fade a1">
    <text class="mono" x="48" y="66" font-size="50" font-weight="700" fill="${p.ghost}">${num}</text>
    <text class="mono" x="128" y="55" font-size="14" font-weight="700" fill="${p.accent}" letter-spacing="6">${title}</text>
    <text class="mono" x="952" y="55" font-size="11" fill="${p.muted}" letter-spacing="2" text-anchor="end">${slug}</text>
  </g>
  <line class="draw a2" x1="278" y1="50" x2="800" y2="50" stroke="${p.rule}" stroke-width="1"/>
</svg>`;
}

function headerSvg(p) {
  return `<svg viewBox="0 0 1000 380" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Uday Sharma — Full Stack Engineer and AI Developer">
  <style>
    ${baseCss(p)}
  </style>

  <line class="draw a1" x1="48" y1="54" x2="952" y2="54" stroke="${p.rule}" stroke-width="1"/>
  <g class="fade a1">
    <text class="mono" fill="${p.muted}" x="48" y="40" font-size="11" letter-spacing="3.5">PORTFOLIO — INDEX N° 001</text>
    <text class="mono" fill="${p.muted}" x="952" y="40" font-size="11" letter-spacing="3.5" text-anchor="end">INDIA (IST) — 28.67° N &amp; 77.45° E</text>
  </g>

  <g class="rise a2">
    <text fill="${p.bone}" class="mono" x="46" y="164" font-size="70" font-weight="700" letter-spacing="-2">Uday Sharma</text>
  </g>
  <g class="fade a3">
    <text fill="${p.muted}" class="mono" x="48" y="204" font-size="18.5">Full Stack Engineer &amp; AI Systems Builder — KIET Group of Institutions.</text>
  </g>

  <g class="fade a4">
    <text fill="${p.dim}" class="mono" x="48" y="258" font-size="12.5" letter-spacing="1">Focus    ▸</text>
    <text fill="${p.accent}" class="mono" x="142" y="258" font-size="12.5" letter-spacing="0.6">Full-Stack Web Platforms · Deep Learning &amp; Medical AI · AWS Cloud</text>
  </g>
  <g class="fade a5">
    <text fill="${p.dim}" class="mono" x="48" y="284" font-size="12.5" letter-spacing="1">Open to  ▸</text>
    <text fill="${p.accent}" class="mono" x="142" y="284" font-size="12.5" letter-spacing="0.6">Full-Time SDE · AI / ML Engineering · Freelance · Remote Worldwide</text>
  </g>

  <line class="draw a5" x1="48" y1="322" x2="952" y2="322" stroke="${p.rule}" stroke-width="1"/>

  <g class="fade a5">
    <circle class="pulse" cx="54" cy="346" r="4" fill="${p.emerald}"/>
    <text class="mono rot r1" fill="${p.muted}" x="68" y="350" font-size="11.5" letter-spacing="1.2">SHIPPING: DentSAM (YOLO11) · MediBook SaaS · Converso Voice AI</text>
    <text class="mono rot r2" fill="${p.muted}" x="68" y="350" font-size="11.5" letter-spacing="1.2">CREDENTIALS: 4x AWS Certified (ML Engineer &amp; CloudOps Associate)</text>
    <text class="mono rot r3" fill="${p.muted}" x="68" y="350" font-size="11.5" letter-spacing="1.2">LIVE SITE: https://udaysharma.me — Interactive 3D Portfolio</text>
    <text class="mono" fill="${p.blue}" x="952" y="350" font-size="11.5" letter-spacing="1.5" text-anchor="end">STATUS: ONLINE</text>
  </g>
</svg>`;
}

function whoamiSvg(p) {
  return `<svg viewBox="0 0 1000 220" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="About Uday Sharma">
  <style>
    ${baseCss(p)}
  </style>
  <rect x="48" y="10" width="904" height="196" rx="10" fill="${p.chipBg}" stroke="${p.rule}" stroke-width="1"/>
  <line x1="600" y1="26" x2="600" y2="190" stroke="${p.rule}" stroke-width="1"/>

  <g class="fade a1">
    <text class="mono" x="76" y="46" font-size="11" fill="${p.blue}" letter-spacing="2.5">// BIO.MD</text>
    <text class="mono" x="76" y="78" font-size="13.5" fill="${p.bone}">I design and ship production full-stack applications,</text>
    <text class="mono" x="76" y="102" font-size="13.5" fill="${p.bone}">deep-learning diagnostic platforms, and cloud systems.</text>
    <text class="mono" x="76" y="136" font-size="12.5" fill="${p.muted}">CS undergraduate at KIET Group of Institutions focused</text>
    <text class="mono" x="76" y="158" font-size="12.5" fill="${p.muted}">on clean type-safe architecture, fast UIs, and MLOps.</text>
    <text class="mono" x="76" y="186" font-size="11" fill="${p.emerald}">▸ 15+ projects shipped · 4x AWS Certified</text>
  </g>

  <g class="fade a2">
    <text class="mono" x="628" y="46" font-size="11" fill="${p.blue}" letter-spacing="2.5">// TELEMETRY.ENV</text>
    <text class="mono" x="628" y="78" font-size="12" fill="${p.dim}">DEGREE   :</text>
    <text class="mono" x="716" y="78" font-size="12" fill="${p.bone}">B.Tech CSE (KIET)</text>

    <text class="mono" x="628" y="104" font-size="12" fill="${p.dim}">ZONE     :</text>
    <text class="mono" x="716" y="104" font-size="12" fill="${p.bone}">IST (UTC+5:30) / Remote</text>

    <text class="mono" x="628" y="130" font-size="12" fill="${p.dim}">PRIMARY  :</text>
    <text class="mono" x="716" y="130" font-size="12" fill="${p.bone}">TS · React · Python · AWS</text>

    <text class="mono" x="628" y="156" font-size="12" fill="${p.dim}">PORTFOLIO:</text>
    <text class="mono" x="716" y="156" font-size="12" fill="${p.blue}">udaysharma.me</text>

    <text class="mono" x="628" y="182" font-size="12" fill="${p.dim}">EMAIL    :</text>
    <text class="mono" x="716" y="182" font-size="12" fill="${p.accent}">udysharma@outlook.com</text>
  </g>
</svg>`;
}

function projectsSvg(p) {
  const cards = [
    {
      num: "01",
      name: "DentSAM",
      tag: "AI / MEDICAL",
      l1: "YOLO11 dental X-Ray &amp; OPG anomaly",
      l2: "detection with automated PDF reports.",
      stack: "React · TypeScript · FastAPI · PyTorch · Docker",
    },
    {
      num: "02",
      name: "MediBook",
      tag: "HEALTHCARE SAAS",
      l1: "Multi-role doctor, patient &amp; clinic",
      l2: "scheduling platform with admin control.",
      stack: "Next.js · TypeScript · PostgreSQL · Drizzle",
    },
    {
      num: "03",
      name: "Converso",
      tag: "VOICE AI SAAS",
      l1: "Adaptive AI companion builder with",
      l2: "real-time voice &amp; text interactions.",
      stack: "Next.js · Supabase · Clerk · Tailwind · Vapi",
    },
    {
      num: "04",
      name: "3D Portfolio",
      tag: "THREE.JS / WEBGL",
      l1: "Playable supercar night highway &amp;",
      l2: "live GitHub activity heatmap API.",
      stack: "React · Three.js · Vite · Framer Motion",
    },
    {
      num: "05",
      name: "Resumind",
      tag: "AI ATS TOOL",
      l1: "Resume ATS compatibility scorer &amp;",
      l2: "keyword optimization history tracker.",
      stack: "React · Zustand · Tailwind · JavaScript",
    },
    {
      num: "06",
      name: "Echo AI",
      tag: "GEMINI ASSISTANT",
      l1: "Anonymous &amp; authenticated streaming",
      l2: "Gemini 1.5 chatbot with Supabase DB.",
      stack: "Next.js · Gemini · Supabase · Clerk",
    },
  ];

  const cardEls = cards
    .map((c, idx) => {
      const col = idx % 2;
      const row = Math.floor(idx / 2);
      const x = 48 + col * 462;
      const y = 10 + row * 134;
      return `<g transform="translate(${x}, ${y})">
        <rect x="0" y="0" width="442" height="118" rx="10" fill="${p.chipBg}" stroke="${p.rule}" stroke-width="1"/>
        <text class="mono" x="20" y="30" font-size="11" fill="${p.dim}">${c.num}</text>
        <text class="mono" x="44" y="30" font-size="16" font-weight="700" fill="${p.bone}">${c.name}</text>
        <text class="mono" x="422" y="29" font-size="10" fill="${p.blue}" text-anchor="end" letter-spacing="1.5">${c.tag}</text>
        <text class="mono" x="20" y="56" font-size="12" fill="${p.muted}">${c.l1}</text>
        <text class="mono" x="20" y="74" font-size="12" fill="${p.muted}">${c.l2}</text>
        <line x1="20" y1="88" x2="422" y2="88" stroke="${p.rule}" stroke-width="0.8"/>
        <text class="mono" x="20" y="105" font-size="10.5" fill="${p.accent}">${c.stack}</text>
      </g>`;
    })
    .join("\n");

  return `<svg viewBox="0 0 1000 415" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Featured Projects">
  <style>
    ${baseCss(p)}
  </style>
  <g class="fade a1">
    ${cardEls}
  </g>
</svg>`;
}

function telemetrySvg(p) {
  const stats = [
    { val: "15+", label: "PROJECTS BUILT", sub: "AI · SaaS · Mobile" },
    { val: "4x", label: "AWS CERTIFIED", sub: "ML &amp; CloudOps Assoc." },
    { val: "540+", label: "YEAR CONTRIBUTIONS", sub: "Live GitHub Activity" },
    { val: "99.9%", label: "TARGET UPTIME", sub: "Cloud-Native Design" },
  ];

  const blocks = stats
    .map((s, i) => {
      const x = 48 + i * 231;
      return `<g transform="translate(${x}, 10)">
        <rect x="0" y="0" width="211" height="114" rx="10" fill="${p.chipBg}" stroke="${p.rule}" stroke-width="1"/>
        <text class="mono" x="20" y="46" font-size="30" font-weight="700" fill="${p.bone}">${s.val}</text>
        <text class="mono" x="20" y="72" font-size="10.5" font-weight="700" fill="${p.blue}" letter-spacing="1.4">${s.label}</text>
        <text class="mono" x="20" y="94" font-size="10.5" fill="${p.muted}">${s.sub}</text>
      </g>`;
    })
    .join("\n");

  return `<svg viewBox="0 0 1000 136" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Engineering Telemetry">
  <style>
    ${baseCss(p)}
  </style>
  <g class="fade a1">
    ${blocks}
  </g>
</svg>`;
}

function credentialsSvg(p) {
  const rows = [
    { code: "AWS-MLA", title: "AWS Certified Machine Learning Engineer – Associate", org: "Amazon Web Services", badge: "ASSOCIATE" },
    { code: "AWS-SOA", title: "AWS Certified CloudOps Engineer – Associate", org: "Amazon Web Services", badge: "ASSOCIATE" },
    { code: "AWS-AIF", title: "AWS Certified AI Practitioner", org: "Amazon Web Services", badge: "FOUNDATIONAL" },
    { code: "AWS-CLF", title: "AWS Certified Cloud Practitioner", org: "Amazon Web Services", badge: "FOUNDATIONAL" },
    { code: "NASSCOM", title: "Cloud Computing Engineering Certificate", org: "FutureSkills / NASSCOM", badge: "161138285" },
  ];

  const rowEls = rows
    .map((r, i) => {
      const y = 26 + i * 44;
      const dotColor = i < 2 ? p.emerald : p.blue;
      return `<g transform="translate(72, ${y})">
        <circle cx="8" cy="14" r="4" fill="${dotColor}"/>
        <text class="mono" x="28" y="18" font-size="11" fill="${p.muted}" letter-spacing="1">${r.code}</text>
        <text class="mono" x="116" y="18" font-size="13" font-weight="700" fill="${p.bone}">${r.title}</text>
        <text class="mono" x="856" y="18" font-size="10.5" fill="${p.blue}" text-anchor="end" letter-spacing="1.2">${r.badge}</text>
      </g>`;
    })
    .join("\n");

  return `<svg viewBox="0 0 1000 264" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Verified Credentials">
  <style>
    ${baseCss(p)}
  </style>
  <rect x="48" y="10" width="904" height="240" rx="10" fill="${p.chipBg}" stroke="${p.rule}" stroke-width="1"/>
  <line x1="80" y1="44" x2="80" y2="218" stroke="${p.rule}" stroke-width="1.2"/>
  <g class="fade a1">
    ${rowEls}
  </g>
</svg>`;
}

function stackSvg(p) {
  const groups = [
    { k: "LANGUAGES", v: "TypeScript · JavaScript · Python · Java · SQL · C++" },
    { k: "FRONTEND ", v: "React · Next.js · Vue.js · React Native (Expo) · Tailwind CSS · Shadcn UI" },
    { k: "BACK &amp; AI", v: "Node.js · Express · FastAPI · Spring Boot · PyTorch · Vercel AI SDK · Auth.js" },
    { k: "DATA/ORM ", v: "PostgreSQL · MongoDB · Supabase · Neon DB · Firebase · Drizzle ORM · Prisma" },
    { k: "CLOUD/OPS", v: "AWS · Docker · Kubernetes · Linux · Jenkins · Git · GitHub Actions" },
  ];

  const lines = groups
    .map((g, i) => {
      const y = 48 + i * 38;
      return `<g transform="translate(76, ${y})">
        <text class="mono" x="0" y="0" font-size="11.5" font-weight="700" fill="${p.blue}" letter-spacing="1.5">${g.k}</text>
        <text class="mono" x="128" y="0" font-size="12.5" fill="${p.bone}">${g.v}</text>
      </g>`;
    })
    .join("\n");

  return `<svg viewBox="0 0 1000 228" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Technical Stack">
  <style>
    ${baseCss(p)}
  </style>
  <rect x="48" y="10" width="904" height="206" rx="10" fill="${p.chipBg}" stroke="${p.rule}" stroke-width="1"/>
  <g class="fade a1">
    ${lines}
  </g>
</svg>`;
}

function footerSvg(p) {
  return `<svg viewBox="0 0 1000 84" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Footer">
  <style>
    ${baseCss(p)}
  </style>
  <line class="draw a1" x1="48" y1="18" x2="952" y2="18" stroke="${p.rule}" stroke-width="1"/>
  <g class="fade a2">
    <text class="mono" x="48" y="48" font-size="11.5" fill="${p.muted}" letter-spacing="1.5">UDAY SHARMA — FULL STACK &amp; AI ENGINEER</text>
    <circle class="pulse" cx="764" cy="44" r="3.5" fill="${p.emerald}"/>
    <text class="mono" x="776" y="48" font-size="11.5" fill="${p.accent}" letter-spacing="1.2">UDAYSHARMA.ME</text>
  </g>
</svg>`;
}

for (const [mode, palette] of Object.entries(PALETTES)) {
  const dir = mode === "dark" ? DARK_DIR : LIGHT_DIR;
  const files = {
    "header-v1.svg": headerSvg(palette),
    "s01.svg": sectionDivider("01", "WHOAMI", "~/01-whoami", palette),
    "whoami.svg": whoamiSvg(palette),
    "s02.svg": sectionDivider("02", "PROJECTS", "~/02-projects", palette),
    "projects.svg": projectsSvg(palette),
    "s03.svg": sectionDivider("03", "TELEMETRY", "~/03-telemetry", palette),
    "telemetry.svg": telemetrySvg(palette),
    "s04.svg": sectionDivider("04", "CREDENTIALS", "~/04-credentials", palette),
    "credentials.svg": credentialsSvg(palette),
    "s05.svg": sectionDivider("05", "STACK", "~/05-stack", palette),
    "stack.svg": stackSvg(palette),
    "footer.svg": footerSvg(palette),
  };

  for (const [name, content] of Object.entries(files)) {
    fs.writeFileSync(path.join(dir, name), content, "utf8");
  }
}

console.log("Generated dark and light SVG sets cleanly.");
