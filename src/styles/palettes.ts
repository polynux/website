// Palette lab: alternative colour palettes to try on the real pages.
// Only loaded in `pnpm dev`, or in a build with PUBLIC_PALETTE_LAB=1 (see PaletteLab.astro);
// scripts/build.sh never ships it. The live palette is the one in global.css (LIVE below).
// Every pair used for text passes WCAG AA (4.5:1) in both themes.

type Base = {
  bg: string;
  surface: string;
  ink: string;
  ink2: string;
  /** Main accent: buttons, links, the line (token --accent, whatever its hue). */
  accent: string;
  accentDark: string;
  onAccent: string;
  line: string;
  amberInk: string;
  amberBg: string;
  orange: string;
  /** Colour the light stack layers are tinted with (default: the accent). */
  stackTint?: string;
  /** Explicit colours for the five stack layers, top to bottom (default: derived from the base). */
  stack?: [string, string, string, string, string];
};

/** The palette global.css holds; its entry here only feeds the switcher and the drift check. */
export const LIVE = "signal";

export type Palette = { id: string; name: string; note: string; light: Base; dark: Base };

export const palettes: Palette[] = [
  {
    id: "signal",
    name: "Signal",
    note: "Actuelle : noir et blanc, orange",
    light: {
      bg: "#f4f4f1",
      surface: "#ffffff",
      ink: "#111111",
      ink2: "#4f4f4c",
      accent: "#c2410c",
      accentDark: "#9a3412",
      onAccent: "#ffffff",
      line: "#d4d4ce",
      amberInk: "#7a4a00",
      amberBg: "#f3e9d8",
      orange: "#c2410c",
      stackTint: "#111111",
    },
    dark: {
      bg: "#121212",
      surface: "#1c1c1b",
      ink: "#f2f2ee",
      ink2: "#b0b0aa",
      accent: "#ff7a2e",
      accentDark: "#ff9a5c",
      onAccent: "#1a0a00",
      line: "#333331",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
    },
  },
  {
    id: "sapin",
    name: "Sapin",
    note: "Première version : vert profond, ardoise",
    light: {
      bg: "#f3f6f4",
      surface: "#ffffff",
      ink: "#12202b",
      ink2: "#4a5561",
      accent: "#0b6656",
      accentDark: "#08493e",
      onAccent: "#ffffff",
      line: "#c7d2cc",
      amberInk: "#8a4b00",
      amberBg: "#f7ede1",
      orange: "#c2410c",
      stack: ["#ffffff", "#e7eeea", "#d3dfda", "#2a4048", "#12202b"],
    },
    dark: {
      bg: "#0f1a1f",
      surface: "#16242b",
      ink: "#e9f0ed",
      ink2: "#a8b6b0",
      accent: "#3dbe96",
      accentDark: "#62d3af",
      onAccent: "#062219",
      line: "#2b3b42",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
      stack: ["#22343c", "#1c2d34", "#17262c", "#0d171c", "#070e12"],
    },
  },
  {
    id: "cuivre",
    name: "Cuivre",
    note: "Papier chaud, cuivre",
    light: {
      bg: "#f6f2ec",
      surface: "#fffdf9",
      ink: "#1f1a17",
      ink2: "#5a514a",
      accent: "#a8411b",
      accentDark: "#843214",
      onAccent: "#ffffff",
      line: "#ddd3c7",
      amberInk: "#7a4a00",
      amberBg: "#f3e7d3",
      orange: "#b4380a",
    },
    dark: {
      bg: "#1a1512",
      surface: "#241d19",
      ink: "#f3ece4",
      ink2: "#bfb2a5",
      accent: "#f08a5d",
      accentDark: "#f6a986",
      onAccent: "#2a1208",
      line: "#3d322b",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
    },
  },
  {
    id: "encre",
    name: "Encre",
    note: "Blanc froid, bleu encre",
    light: {
      bg: "#f3f5f9",
      surface: "#ffffff",
      ink: "#0f1b33",
      ink2: "#4a5670",
      accent: "#1d4ed8",
      accentDark: "#1e3a8a",
      onAccent: "#ffffff",
      line: "#cdd5e3",
      amberInk: "#8a4b00",
      amberBg: "#f7ede1",
      orange: "#c2410c",
    },
    dark: {
      bg: "#0c1222",
      surface: "#141c30",
      ink: "#e8edf7",
      ink2: "#a3aec4",
      accent: "#7aa2ff",
      accentDark: "#a3bfff",
      onAccent: "#0a1430",
      line: "#26314a",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
    },
  },
  {
    id: "causse",
    name: "Causse",
    note: "Calcaire, vert mousse",
    light: {
      bg: "#f2f0e8",
      surface: "#fbfaf5",
      ink: "#22261c",
      ink2: "#565b4c",
      accent: "#4a6619",
      accentDark: "#374d12",
      onAccent: "#ffffff",
      line: "#d6d3c4",
      amberInk: "#7f4600",
      amberBg: "#f2e6d0",
      orange: "#b23f0c",
    },
    dark: {
      bg: "#161812",
      surface: "#1f221a",
      ink: "#ecebe2",
      ink2: "#b3b4a5",
      accent: "#a9c46a",
      accentDark: "#c2d98e",
      onAccent: "#1a220a",
      line: "#343829",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
    },
  },
  {
    id: "prune",
    name: "Prune",
    note: "Aubergine, gris rosé",
    light: {
      bg: "#f6f3f6",
      surface: "#ffffff",
      ink: "#221626",
      ink2: "#5b4f60",
      accent: "#7a2a6e",
      accentDark: "#5c1f53",
      onAccent: "#ffffff",
      line: "#ddd2dc",
      amberInk: "#8a4b00",
      amberBg: "#f7ede1",
      orange: "#c2410c",
    },
    dark: {
      bg: "#170f19",
      surface: "#211724",
      ink: "#f1e9f2",
      ink2: "#bcaec0",
      accent: "#e08bd3",
      accentDark: "#ecaee3",
      onAccent: "#2a0f25",
      line: "#3a2c3e",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
    },
  },
  {
    id: "signal-pop",
    name: "Signal pop",
    note: "Signal, avec une coupe en couleurs",
    light: {
      bg: "#f4f4f1",
      surface: "#ffffff",
      ink: "#111111",
      ink2: "#4f4f4c",
      accent: "#c2410c",
      accentDark: "#9a3412",
      onAccent: "#ffffff",
      line: "#d4d4ce",
      amberInk: "#7a4a00",
      amberBg: "#f3e9d8",
      orange: "#c2410c",
      stack: ["#ffffff", "#ffd23f", "#ff7a2e", "#2445d4", "#111111"],
    },
    dark: {
      bg: "#121212",
      surface: "#1c1c1b",
      ink: "#f2f2ee",
      ink2: "#b0b0aa",
      accent: "#ff7a2e",
      accentDark: "#ff9a5c",
      onAccent: "#1a0a00",
      line: "#333331",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
      stack: ["#2a2a28", "#ffd23f", "#ff7a2e", "#3a55e6", "#000000"],
    },
  },
  {
    id: "pop",
    name: "Pop",
    note: "Blanc, cobalt, coupe jaune-rose-vert",
    light: {
      bg: "#fafaf7",
      surface: "#ffffff",
      ink: "#141414",
      ink2: "#4f4f4f",
      accent: "#2445d4",
      accentDark: "#1a32a0",
      onAccent: "#ffffff",
      line: "#dcdcd5",
      amberInk: "#7a4a00",
      amberBg: "#f6ead6",
      orange: "#c2410c",
      stack: ["#ffd23f", "#ff6fae", "#2bb673", "#2445d4", "#141414"],
    },
    dark: {
      bg: "#111114",
      surface: "#1b1b20",
      ink: "#f4f4f0",
      ink2: "#b2b2ad",
      accent: "#8ea2ff",
      accentDark: "#b3c0ff",
      onAccent: "#0a1030",
      line: "#30303a",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff7a2e",
      stack: ["#ffd23f", "#ff6fae", "#2bb673", "#3a55e6", "#000000"],
    },
  },
  {
    id: "citron",
    name: "Citron",
    note: "Fond jaune citron, violet",
    light: {
      bg: "#fff3b0",
      surface: "#fffdf0",
      ink: "#1a1626",
      ink2: "#4a4433",
      accent: "#5b2bd1",
      accentDark: "#43209e",
      onAccent: "#ffffff",
      line: "#e6d47e",
      amberInk: "#7a4a00",
      amberBg: "#ffe2a8",
      orange: "#b23a0a",
      stack: ["#fffdf0", "#ffe14d", "#ff8fb8", "#5b2bd1", "#1a1626"],
    },
    dark: {
      bg: "#17142a",
      surface: "#211d3a",
      ink: "#f5f1ff",
      ink2: "#bdb5d8",
      accent: "#ffe14d",
      accentDark: "#fff08f",
      onAccent: "#1a1626",
      line: "#3a3460",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
      stack: ["#2e2852", "#ffe14d", "#ff8fb8", "#8f6bff", "#0d0b18"],
    },
  },
  {
    id: "lagon",
    name: "Lagon",
    note: "Fond turquoise, corail",
    light: {
      bg: "#d6f3ee",
      surface: "#f7fffd",
      ink: "#0b2a33",
      ink2: "#3a565c",
      accent: "#b4302a",
      accentDark: "#8c241f",
      onAccent: "#ffffff",
      line: "#a9dcd3",
      amberInk: "#7a4a00",
      amberBg: "#fbe8cf",
      orange: "#a8380b",
      stack: ["#f7fffd", "#7fe0d0", "#ffb347", "#ff6b5b", "#0b2a33"],
    },
    dark: {
      bg: "#062027",
      surface: "#0c2d35",
      ink: "#e6fbf7",
      ink2: "#9fc5c0",
      accent: "#ff8a7a",
      accentDark: "#ffab9f",
      onAccent: "#2a0905",
      line: "#1c4650",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
      stack: ["#134049", "#2bb3a0", "#ffb347", "#ff6b5b", "#021115"],
    },
  },
  {
    id: "bonbon",
    name: "Bonbon",
    note: "Fond rose, framboise, bleu",
    light: {
      bg: "#ffe0ec",
      surface: "#fff7fa",
      ink: "#2a0f1e",
      ink2: "#5e3d4b",
      accent: "#b0164e",
      accentDark: "#8a1040",
      onAccent: "#ffffff",
      line: "#f2bcd0",
      amberInk: "#7a4a00",
      amberBg: "#ffe6c7",
      orange: "#ad3a0b",
      stack: ["#fff7fa", "#ffb3cf", "#ff5c8a", "#2c4bd6", "#2a0f1e"],
    },
    dark: {
      bg: "#1e0a15",
      surface: "#2a1020",
      ink: "#ffeef5",
      ink2: "#d6aabd",
      accent: "#ff7aa8",
      accentDark: "#ffa3c4",
      onAccent: "#2a0715",
      line: "#4a2238",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
      stack: ["#3a1530", "#ff5c8a", "#ff9fc2", "#6d86ff", "#10050b"],
    },
  },
  {
    id: "lilas",
    name: "Lilas",
    note: "Fond lilas, vert, coupe violet-citron vert",
    light: {
      bg: "#ebe4ff",
      surface: "#faf8ff",
      ink: "#1c1440",
      ink2: "#4b436e",
      accent: "#0d6e51",
      accentDark: "#09523c",
      onAccent: "#ffffff",
      line: "#cfc2f5",
      amberInk: "#7a4a00",
      amberBg: "#f7e8d4",
      orange: "#b23a0a",
      stack: ["#faf8ff", "#c9b8ff", "#8d6bff", "#c6f26b", "#1c1440"],
    },
    dark: {
      bg: "#140f2e",
      surface: "#1e1842",
      ink: "#f1edff",
      ink2: "#b6acd9",
      accent: "#c6f26b",
      accentDark: "#dbf79c",
      onAccent: "#1a2405",
      line: "#352d66",
      amberInk: "#f2b35e",
      amberBg: "#3a2a14",
      orange: "#ff8a4c",
      stack: ["#2a2259", "#8d6bff", "#c9b8ff", "#c6f26b", "#0a0718"],
    },
  },
];
const tokens = (b: Base) =>
  [
    `--bg:${b.bg}`,
    `--surface:${b.surface}`,
    `--ink:${b.ink}`,
    `--ink-2:${b.ink2}`,
    `--accent:${b.accent}`,
    `--accent-dark:${b.accentDark}`,
    `--on-accent:${b.onAccent}`,
    `--line:${b.line}`,
    `--amber-ink:${b.amberInk}`,
    `--amber-bg:${b.amberBg}`,
    `--orange:${b.orange}`,
    `--tint:${b.stackTint ?? b.accent}`,
  ].join(";");

// WCAG contrast ratio between two #rgb or #rrggbb colours (also used by scripts/check-palettes.ts).
const lum = (color: string) => {
  const hex = /^#[0-9a-fA-F]{3}$/.test(color) ? "#" + [...color.slice(1)].map((c) => c + c).join("") : color;
  if (!/^#[0-9a-fA-F]{6}$/.test(hex)) throw new Error(`palette colour must be #rgb or #rrggbb: ${color}`);
  const [r, g, b] = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((x) => (x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
export const contrast = (a: string, b: string) => {
  const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m);
  return (x + 0.05) / (y + 0.05);
};

/** Text on each explicit stack layer: the palette's ink or white, whichever reads better. */
export const stackText = (b: Base): string[] =>
  (b.stack ?? []).map((l) => {
    const dark = contrast(b.ink, "#ffffff") > 1 && lum(b.ink) < 0.2 ? b.ink : "#111111";
    return contrast(dark, l) >= contrast("#ffffff", l) ? dark : "#ffffff";
  });

const stackTokens = (b: Base) => {
  if (!b.stack) return "";
  const text = stackText(b);
  return b.stack
    .map(
      (l, i) =>
        `--l${i + 1}:${l};--e${i + 1}:color-mix(in oklab,${l},black 28%);--t${i + 1}:${text[i]};--d${i + 1}:${text[i]}`,
    )
    .join(";");
};

// Without an explicit stack, the 3D stack's layers and slab edges are derived from the base colours.
const ALT = `html[data-palette]:not([data-palette="${LIVE}"])`;
const derived = `
${ALT}{--l1:var(--surface);--l2:color-mix(in oklab,var(--surface),var(--tint) 9%);--l3:color-mix(in oklab,var(--surface),var(--tint) 18%);--l4:color-mix(in oklab,var(--ink),var(--surface) 14%);--l5:var(--ink);--e1:color-mix(in oklab,var(--l1),var(--ink) 20%);--e2:color-mix(in oklab,var(--l2),var(--ink) 22%);--e3:color-mix(in oklab,var(--l3),var(--ink) 26%);--e4:color-mix(in oklab,var(--l4),black 35%);--e5:color-mix(in oklab,var(--l5),black 45%);--on-dark:#fff;--on-dark-2:color-mix(in oklab,#fff 88%,var(--accent))}
${ALT}[data-theme="dark"]{--l1:color-mix(in oklab,var(--surface),var(--ink) 9%);--l2:color-mix(in oklab,var(--surface),var(--ink) 5%);--l3:var(--surface);--l4:color-mix(in oklab,var(--bg),black 30%);--l5:color-mix(in oklab,var(--bg),black 55%);--e1:color-mix(in oklab,var(--l1),black 40%);--e2:color-mix(in oklab,var(--l2),black 40%);--e3:color-mix(in oklab,var(--l3),black 40%);--e4:color-mix(in oklab,var(--l4),black 40%);--e5:color-mix(in oklab,var(--l5),black 40%)}`;

export function paletteCss(): string {
  const alt = palettes.filter((p) => p.id !== LIVE);
  // Explicit stacks come after the derived rules and match them in specificity, so they win.
  const stacks = alt
    .map((p) => {
      const sel = `html[data-palette="${p.id}"][data-palette]`;
      return (
        (p.light.stack ? `${sel}{${stackTokens(p.light)}}\n` : "") +
        (p.dark.stack ? `${sel}[data-theme="dark"]{${stackTokens(p.dark)}}\n` : "")
      );
    })
    .join("");
  return (
    alt
      .map(
        (p) =>
          `html[data-palette="${p.id}"]{${tokens(p.light)}}\n` +
          `html[data-palette="${p.id}"][data-theme="dark"]{${tokens(p.dark)};color-scheme:dark}`,
      )
      .join("\n") +
    derived +
    "\n" +
    stacks
  );
}
