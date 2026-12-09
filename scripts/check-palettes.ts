// Checks the palette lab (src/styles/palettes.ts): every text/background pair passes WCAG AA (4.5:1)
// in both themes, and the live palette's entry matches the tokens in global.css.
import { readFileSync } from "node:fs";
import { contrast as ratio, LIVE, palettes, stackText } from "../src/styles/palettes.ts";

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
    const text = stackText(t);
    (t.stack ?? []).forEach((layer, i) => {
      const r = ratio(text[i], layer);
      if (r < 4.5)
        errors.push(`${p.id} ${theme}: texte ${text[i]} sur la couche ${i + 1} ${layer} = ${r.toFixed(2)} (< 4.5)`);
    });
  }
}

// global.css is the live palette; its copy in palettes.ts must not drift.
const css = readFileSync(new URL("../src/styles/global.css", import.meta.url), "utf8");
const block = (sel: string) => css.slice(css.indexOf(sel), css.indexOf("}", css.indexOf(sel)));
const names = {
  bg: "bg",
  surface: "surface",
  ink: "ink",
  ink2: "ink-2",
  accent: "accent",
  accentDark: "accent-dark",
  onAccent: "on-accent",
  line: "line",
  amberInk: "amber-ink",
  amberBg: "amber-bg",
  orange: "orange",
} as const;
const long = (h: string) => (h.length === 4 ? "#" + [...h.slice(1)].map((c) => c + c).join("") : h).toLowerCase();
const live = palettes.find((p) => p.id === LIVE);
if (!live) errors.push(`palette ${LIVE} absente`);
else
  for (const [theme, sel] of [
    ["light", ":root {"],
    ["dark", 'html[data-theme="dark"] {'],
  ] as const) {
    const b = block(sel);
    for (const [key, token] of Object.entries(names)) {
      const m = b.match(new RegExp(`--${token}:\\s*(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3})\\s*;`));
      const want = live[theme][key as keyof typeof names];
      if (!m) errors.push(`global.css ${theme} : --${token} introuvable`);
      else if (long(m[1]) !== want.toLowerCase())
        errors.push(`${LIVE} ${theme} : ${key} = ${want} dans palettes.ts, ${m[1]} dans global.css`);
    }
  }

if (errors.length) {
  console.error("palettes :\n  " + errors.join("\n  "));
  process.exit(1);
}
console.log(`palettes : ok (${palettes.length} palettes, contraste AA, ${LIVE} = global.css)`);
