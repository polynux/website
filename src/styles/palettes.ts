// Palette lab: alternative colour palettes to try on the real pages.
// Only loaded in `pnpm dev`, or in a build with PUBLIC_PALETTE_LAB=1 (see PaletteLab.astro);
// scripts/build.sh never ships it. The live palette is the one in global.css ("sapin").
// Every pair used for text passes WCAG AA (4.5:1) in both themes.

type Base = {
  bg: string;
  surface: string;
  ink: string;
  ink2: string;
  /** Main accent: buttons, links, the line (token --green, whatever its hue). */
  accent: string;
  accentDark: string;
  onAccent: string;
  line: string;
  amberInk: string;
  amberBg: string;
  orange: string;
  /** Colour the light stack layers are tinted with (default: the accent). */
  stackTint?: string;
};

export type Palette = { id: string; name: string; note: string; light: Base; dark: Base };

export const palettes: Palette[] = [
  {
    id: "sapin",
    name: "Sapin",
    note: "Actuelle : vert profond, ardoise",
    // Swatches only: this palette is global.css itself.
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
    id: "signal",
    name: "Signal",
    note: "Noir et blanc, orange",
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
];

const tokens = (b: Base) =>
  [
    `--bg:${b.bg}`,
    `--surface:${b.surface}`,
    `--ink:${b.ink}`,
    `--ink-2:${b.ink2}`,
    `--green:${b.accent}`,
    `--green-dark:${b.accentDark}`,
    `--on-green:${b.onAccent}`,
    `--line:${b.line}`,
    `--amber-ink:${b.amberInk}`,
    `--amber-bg:${b.amberBg}`,
    `--orange:${b.orange}`,
    `--tint:${b.stackTint ?? b.accent}`,
  ].join(";");

// The 3D stack's layers and slab edges are derived from the base colours, so a palette is only its Base.
const ALT = 'html[data-palette]:not([data-palette="sapin"])';
const derived = `
${ALT}{--l1:var(--surface);--l2:color-mix(in oklab,var(--surface),var(--tint) 9%);--l3:color-mix(in oklab,var(--surface),var(--tint) 18%);--l4:color-mix(in oklab,var(--ink),var(--surface) 14%);--l5:var(--ink);--e1:color-mix(in oklab,var(--l1),var(--ink) 20%);--e2:color-mix(in oklab,var(--l2),var(--ink) 22%);--e3:color-mix(in oklab,var(--l3),var(--ink) 26%);--e4:color-mix(in oklab,var(--l4),black 35%);--e5:color-mix(in oklab,var(--l5),black 45%);--on-dark:#fff;--on-dark-2:color-mix(in oklab,#fff 88%,var(--green))}
${ALT}[data-theme="dark"]{--l1:color-mix(in oklab,var(--surface),var(--ink) 9%);--l2:color-mix(in oklab,var(--surface),var(--ink) 5%);--l3:var(--surface);--l4:color-mix(in oklab,var(--bg),black 30%);--l5:color-mix(in oklab,var(--bg),black 55%);--e1:color-mix(in oklab,var(--l1),black 40%);--e2:color-mix(in oklab,var(--l2),black 40%);--e3:color-mix(in oklab,var(--l3),black 40%);--e4:color-mix(in oklab,var(--l4),black 40%);--e5:color-mix(in oklab,var(--l5),black 40%)}`;

export function paletteCss(): string {
  return (
    palettes
      .filter((p) => p.id !== "sapin")
      .map(
        (p) =>
          `html[data-palette="${p.id}"]{${tokens(p.light)}}\n` +
          `html[data-palette="${p.id}"][data-theme="dark"]{${tokens(p.dark)};color-scheme:dark}`,
      )
      .join("\n") + derived
  );
}
