// Checks the palette lab (src/styles/palettes.ts): every text/background pair passes WCAG AA (4.5:1)
// in both themes, and the "sapin" swatches match the live tokens in global.css.
import { readFileSync } from "node:fs";
import { palettes } from "../src/styles/palettes.ts";

const lum = (hex: string) => {
  const c = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
  const [r, g, b] = c.map((x) => (x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const ratio = (a: string, b: string) => {
  const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m);
  return (x + 0.05) / (y + 0.05);
};
const pairs = [
  ["ink", "bg"],
  ["ink2", "bg"],
  ["ink2", "surface"],
  ["accent", "bg"],
  ["accent", "surface"],
  ["accentDark", "bg"],
  ["onAccent", "accent"],
  ["onAccent", "accentDark"],
  ["amberInk", "amberBg"],
  ["amberInk", "bg"],
  ["orange", "bg"],
] as const;

const errors: string[] = [];
for (const p of palettes) {
  for (const theme of ["light", "dark"] as const) {
    const t = p[theme];
    for (const [fg, bg] of pairs) {
      const r = ratio(t[fg], t[bg]);
      if (r < 4.5) errors.push(`${p.id} ${theme}: ${fg} ${t[fg]} sur ${bg} ${t[bg]} = ${r.toFixed(2)} (< 4.5)`);
    }
  }
}

// global.css is the live palette; its "sapin" copy in palettes.ts must not drift.
const css = readFileSync(new URL("../src/styles/global.css", import.meta.url), "utf8");
const block = (sel: string) => css.slice(css.indexOf(sel), css.indexOf("}", css.indexOf(sel)));
const names = {
  bg: "bg",
  surface: "surface",
  ink: "ink",
  ink2: "ink-2",
  accent: "green",
  accentDark: "green-dark",
  onAccent: "on-green",
  line: "line",
  amberInk: "amber-ink",
  amberBg: "amber-bg",
  orange: "orange",
} as const;
const long = (h: string) => (h.length === 4 ? "#" + [...h.slice(1)].map((c) => c + c).join("") : h).toLowerCase();
const sapin = palettes.find((p) => p.id === "sapin");
if (!sapin) errors.push("palette sapin absente");
else
  for (const [theme, sel] of [
    ["light", ":root {"],
    ["dark", 'html[data-theme="dark"] {'],
  ] as const) {
    const b = block(sel);
    for (const [key, token] of Object.entries(names)) {
      const m = b.match(new RegExp(`--${token}:\\s*(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3})\\s*;`));
      const want = sapin[theme][key as keyof typeof names];
      if (!m) errors.push(`global.css ${theme} : --${token} introuvable`);
      else if (long(m[1]) !== want.toLowerCase())
        errors.push(`sapin ${theme} : ${key} = ${want} dans palettes.ts, ${m[1]} dans global.css`);
    }
  }

if (errors.length) {
  console.error("palettes :\n  " + errors.join("\n  "));
  process.exit(1);
}
console.log(`palettes : ok (${palettes.length} palettes, contraste AA, sapin = global.css)`);
