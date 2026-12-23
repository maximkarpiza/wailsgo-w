import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { execFileSync } from "node:child_process";

const root = fs.mkdtempSync(path.join(os.tmpdir(), "studio-engine2-"));
const files = {
  "src/App.vue": `<template>\n  <div class="app">\n    <h1 class="title">Привет</h1>\n  </div>\n</template>\n`,
  "src/styles.css": `:root {\n  --color-accent: #4c8dff;\n  --gap: 8px;\n}\n\n.btn {\n  color: white;\n}\n`,
};
for (const [f, c] of Object.entries(files)) {
  const p = path.join(root, f);
  fs.mkdirSync(path.dirname(p), { recursive: true });
  fs.writeFileSync(p, c, "utf8");
}
const cli = (req) =>
  JSON.parse(
    execFileSync(
      process.execPath,
      [path.join(import.meta.dirname, "cli.mjs")],
      { input: JSON.stringify({ root, ...req }), encoding: "utf8" },
    ),
  );
const read = (f) => fs.readFileSync(path.join(root, f), "utf8");
let pass = 0,
  fail = 0;
const check = (n, c, x) => {
  if (c) {
    pass++;
    console.log("OK  ", n);
  } else {
    fail++;
    console.log("FAIL", n, JSON.stringify(x));
  }
};

// duplicateElement in Vue
const h1Off = files["src/App.vue"].indexOf("<h1");
let r = cli({
  op: "duplicateElement",
  file: "src/App.vue",
  id: "src/App.vue:" + h1Off,
});
const vue = read("src/App.vue");
check("vue duplicate", r.ok && (vue.match(/<h1/g) || []).length === 2, r);

// CSS setStyle creates rule
r = cli({
  op: "setStyle",
  file: "src/styles.css",
  selector: ".card",
  name: "padding",
  value: "12px",
});
check(
  "css create rule",
  r.ok &&
    read("src/styles.css").includes(".card") &&
    read("src/styles.css").includes("padding: 12px"),
  r,
);
// CSS update existing rule/decl
r = cli({
  op: "setStyle",
  file: "src/styles.css",
  selector: ".btn",
  name: "color",
  value: "black",
});
check(
  "css update decl",
  r.ok && read("src/styles.css").includes("color: black"),
  r,
);
// CSS add second decl to existing rule
r = cli({
  op: "setStyle",
  file: "src/styles.css",
  selector: ".btn",
  name: "border-radius",
  value: "6px",
});
check(
  "css add decl",
  r.ok && /\.btn\s*\{[^}]*border-radius:\s*6px/.test(read("src/styles.css")),
  r,
);
// CSS remove decl
r = cli({
  op: "setStyle",
  file: "src/styles.css",
  selector: ".btn",
  name: "color",
  value: "",
});
check(
  "css remove decl",
  r.ok && !/\.btn\s*\{[^}]*color:/.test(read("src/styles.css")),
  r,
);
// CSS var
r = cli({
  op: "setCssVar",
  file: "src/styles.css",
  name: "--color-accent",
  value: "#ff0000",
});
check(
  "css var update",
  r.ok && read("src/styles.css").includes("--color-accent: #ff0000"),
  r,
);
r = cli({
  op: "setCssVar",
  file: "src/styles.css",
  name: "--new-var",
  value: "10px",
});
check(
  "css var add",
  r.ok && read("src/styles.css").includes("--new-var: 10px"),
  r,
);
// ensureAnimations
r = cli({ op: "ensureAnimations", file: "src/styles.css" });
const css1 = read("src/styles.css");
check(
  "ensureAnimations",
  r.ok &&
    css1.includes("studio-animations") &&
    css1.includes(".studio-anim-hover-pulse:hover"),
  r,
);
r = cli({ op: "ensureAnimations", file: "src/styles.css" });
check(
  "ensureAnimations idempotent",
  r.ok &&
    (read("src/styles.css").match(/studio-animations/g) || []).length === 1,
  r,
);

console.log(`\n${pass} passed, ${fail} failed`);
fs.rmSync(root, { recursive: true, force: true });
process.exit(fail ? 1 : 0);
