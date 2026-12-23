import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { execFileSync } from "node:child_process";
import studioPlugin from "./vite-plugin-studio.mjs";

const root = fs.mkdtempSync(path.join(os.tmpdir(), "studio-engine-"));
const initial = {
  "src/App.vue": `<script setup lang="ts">\nimport { ref } from 'vue'\nconst msg = ref('hi')\n</script>\n\n<template>\n  <div class="app">\n    <h1 class="title">Привет</h1>\n    <button class="btn" @click="msg = 'x'">Жми</button>\n  </div>\n</template>\n\n<style scoped>\n.app { color: red; }\n</style>\n`,
  "src/Card.tsx": `import { useState } from 'react';\n\nexport default function Card() {\n  const [n, setN] = useState(0);\n  return (\n    <div className="card">\n      <h2>Заголовок</h2>\n      <button onClick={() => setN(n + 1)}>Счёт: {n}</button>\n    </div>\n  );\n}\n`,
  "index.html": `<!doctype html>\n<html lang="ru">\n  <head>\n    <meta charset="UTF-8" />\n    <title>Test</title>\n  </head>\n  <body>\n    <div id="app">\n      <h1 class="title">Привет</h1>\n      <button id="go" class="btn">Кнопка</button>\n    </div>\n    <script type="module" src="/src/main.ts"></script>\n  </body>\n</html>\n`,
  "src/dom.ts": `export function build(root: HTMLElement) {\n  const el = document.createElement('div');\n  el.className = 'row';\n  root.appendChild(el);\n  return el;\n}\n`,
};
for (const [f, c] of Object.entries(initial)) {
  const p = path.join(root, f);
  fs.mkdirSync(path.dirname(p), { recursive: true });
  fs.writeFileSync(p, c, "utf8");
}

function cli(req) {
  const out = execFileSync(
    process.execPath,
    [path.join(import.meta.dirname, "cli.mjs")],
    {
      input: JSON.stringify({ root, ...req }),
      encoding: "utf8",
    },
  );
  return JSON.parse(out);
}
const read = (f) => fs.readFileSync(path.join(root, f), "utf8");
let pass = 0,
  failCount = 0;
function check(name, cond, extra) {
  if (cond) {
    pass++;
    console.log("OK  ", name);
  } else {
    failCount++;
    console.log(
      "FAIL",
      name,
      typeof extra === "string" ? extra : JSON.stringify(extra),
    );
  }
}
const plugin = studioPlugin({ root });

function vueOffset(file, tag, attrTest) {
  const out = plugin.transform(read(file), path.join(root, file)).code;
  const re = new RegExp(`<${tag}([^>]*)>`, "g");
  let m;
  while ((m = re.exec(out))) {
    if (!attrTest || attrTest.test(m[0])) {
      const idm = /data-studio-id="([^"]+)"/.exec(m[0]);
      return idm ? idm[1] : null;
    }
  }
  return null;
}
function htmlId(file, tag, attrTest) {
  const res = plugin.transformIndexHtml.handler(read(file), {
    filename: path.join(root, file),
  });
  const re = new RegExp(`<${tag}([^>]*)>`, "g");
  let m;
  while ((m = re.exec(res.html))) {
    if (!attrTest || attrTest.test(m[0])) {
      const idm = /data-studio-id="([^"]+)"/.exec(m[0]);
      return idm ? idm[1] : null;
    }
  }
  return null;
}
function domOffset(file) {
  const out = plugin.transform(read(file), path.join(root, file)).code;
  return /"([^"]+:\d+)"\)/.exec(out)[1];
}

// plugin instrumentation
const vueOut = plugin.transform(
  initial["src/App.vue"],
  path.join(root, "src/App.vue"),
);
check(
  "vue instrumented",
  vueOut && /data-studio-id="src\/App\.vue:\d+"/.test(vueOut.code),
);
const tsxOut = plugin.transform(
  initial["src/Card.tsx"],
  path.join(root, "src/Card.tsx"),
);
check(
  "tsx instrumented",
  tsxOut && /data-studio-id="src\/Card\.tsx:\d+"/.test(tsxOut.code),
);
const htmlOut = plugin.transformIndexHtml.handler(initial["index.html"], {
  filename: path.join(root, "index.html"),
});
check(
  "html instrumented",
  /data-studio-id="index\.html#\d+"/.test(htmlOut.html),
);
const domOut = plugin.transform(
  initial["src/dom.ts"],
  path.join(root, "src/dom.ts"),
);
check(
  "imperative instrumented",
  domOut &&
    /__studioMark\(document\.createElement\('div'\),"src\/dom\.ts:\d+"\)/.test(
      domOut.code,
    ),
);

// vue ops
let id = vueOffset("src/App.vue", "h1");
let r = cli({
  op: "setAttr",
  file: "src/App.vue",
  id,
  name: "data-x",
  value: "1",
});
check(
  "vue setAttr",
  r.ok && read("src/App.vue").includes('<h1 class="title" data-x="1">'),
  r,
);
id = vueOffset("src/App.vue", "h1");
r = cli({
  op: "setStyle",
  file: "src/App.vue",
  id,
  name: "color",
  value: "blue",
});
check(
  "vue setStyle",
  r.ok && read("src/App.vue").includes('style="color: blue;"'),
  r,
);
id = vueOffset("src/App.vue", "h1");
r = cli({ op: "setText", file: "src/App.vue", id, value: "Новый" });
check("vue setText", r.ok && read("src/App.vue").includes(">Новый</h1>"), r);
id = vueOffset("src/App.vue", "h1");
r = cli({
  op: "addElement",
  file: "src/App.vue",
  id,
  position: "after",
  html: '<p class="note">Заметка</p>',
});
check(
  "vue addElement",
  r.ok && read("src/App.vue").includes('<p class="note">Заметка</p>'),
  r,
);
id = vueOffset("src/App.vue", "button");
r = cli({
  op: "bindEvent",
  file: "src/App.vue",
  id,
  event: "click",
  call: "Greet()",
  importInfo: { path: "bindings/main/GreetService", names: ["Greet"] },
});
check(
  "vue bindEvent",
  r.ok &&
    read("src/App.vue").includes('@click="Greet()"') &&
    read("src/App.vue").includes(
      "import { Greet } from '../bindings/main/GreetService';",
    ),
  r,
);
id = vueOffset("src/App.vue", "h1");
r = cli({
  op: "createComponent",
  file: "src/App.vue",
  id,
  name: "Badge",
  position: "after",
});
check(
  "vue createComponent",
  r.ok &&
    fs.existsSync(path.join(root, "src/components/Badge.vue")) &&
    read("src/App.vue").includes("<Badge />"),
  r,
);
const pId = vueOffset("src/App.vue", "p");
check("vue p instrumented", !!pId, read("src/App.vue"));
if (pId) {
  r = cli({ op: "removeElement", file: "src/App.vue", id: pId });
  check(
    "vue removeElement",
    r.ok && !read("src/App.vue").includes("Заметка"),
    r,
  );
}
// move h1 after button
let h1MoveId = vueOffset("src/App.vue", "h1");
let btnId = vueOffset("src/App.vue", "button");
r = cli({
  op: "moveElement",
  file: "src/App.vue",
  id: h1MoveId,
  targetId: btnId,
  position: "after",
});
check(
  "vue moveElement",
  r.ok &&
    read("src/App.vue").indexOf("<h1") > read("src/App.vue").indexOf("<button"),
  r,
);

// tsx ops
const tsxFind = (tag, test) => {
  const out = plugin.transform(
    read("src/Card.tsx"),
    path.join(root, "src/Card.tsx"),
  ).code;
  const re = new RegExp(`<${tag}([^>]*?)\\/?>`, "g");
  let m;
  while ((m = re.exec(out))) {
    if (!test || test.test(m[0]))
      return /data-studio-id="([^"]+)"/.exec(m[0])[1];
  }
  return null;
};
let h2 = tsxFind("h2");
r = cli({
  op: "setAttr",
  file: "src/Card.tsx",
  id: h2,
  name: "class",
  value: "big",
});
check(
  "tsx setAttr class->className",
  r.ok && read("src/Card.tsx").includes('<h2 className="big">'),
  r,
);
h2 = tsxFind("h2");
r = cli({
  op: "setStyle",
  file: "src/Card.tsx",
  id: h2,
  name: "background-color",
  value: "red",
});
check(
  "tsx setStyle",
  r.ok && read("src/Card.tsx").includes('style={{ backgroundColor: "red" }}'),
  r,
);
h2 = tsxFind("h2");
r = cli({
  op: "setText",
  file: "src/Card.tsx",
  id: h2,
  value: "Новый заголовок",
});
check(
  "tsx setText",
  r.ok && read("src/Card.tsx").includes(">Новый заголовок</h2>"),
  r,
);
const div = tsxFind("div");
r = cli({
  op: "addElement",
  file: "src/Card.tsx",
  id: div,
  position: "append",
  html: '<p class="note" style="color: red">Текст</p>',
});
check(
  "tsx addElement",
  r.ok &&
    read("src/Card.tsx").includes(
      '<p className="note" style={{ color: "red" }}>Текст</p>',
    ),
  r,
);
const btn = tsxFind("button");
r = cli({
  op: "bindEvent",
  file: "src/Card.tsx",
  id: btn,
  event: "click",
  call: "Greet()",
  importInfo: { path: "bindings/main/GreetService", names: ["Greet"] },
});
check(
  "tsx bindEvent",
  r.ok &&
    read("src/Card.tsx").includes(
      "import { Greet } from '../bindings/main/GreetService';",
    ),
  r,
);
h2 = tsxFind("h2");
const btn2 = tsxFind("button");
r = cli({
  op: "moveElement",
  file: "src/Card.tsx",
  id: h2,
  targetId: btn2,
  position: "after",
});
check(
  "tsx moveElement",
  r.ok &&
    read("src/Card.tsx").indexOf("<button") <
      read("src/Card.tsx").indexOf("<h2"),
  r,
);
const p2 = tsxFind("p");
r = cli({ op: "removeElement", file: "src/Card.tsx", id: p2 });
check(
  "tsx removeElement",
  r.ok && !read("src/Card.tsx").includes("Текст</p>"),
  r,
);

// html ops
let h1 = htmlId("index.html", "h1");
let hbtn = htmlId("index.html", "button");
r = cli({ op: "setText", file: "index.html", id: h1, value: "Привет, мир" });
check(
  "html setText",
  r.ok && read("index.html").includes(">Привет, мир</h1>"),
  r,
);
h1 = htmlId("index.html", "h1");
r = cli({
  op: "setStyle",
  file: "index.html",
  id: h1,
  name: "font-size",
  value: "32px",
});
check(
  "html setStyle",
  r.ok && read("index.html").includes('style="font-size: 32px;"'),
  r,
);
hbtn = htmlId("index.html", "button");
r = cli({
  op: "setAttr",
  file: "index.html",
  id: hbtn,
  name: "title",
  value: "Подсказка",
});
check(
  "html setAttr",
  r.ok && read("index.html").includes('title="Подсказка"'),
  r,
);
h1 = htmlId("index.html", "h1");
r = cli({
  op: "addElement",
  file: "index.html",
  id: h1,
  position: "after",
  html: '<p class="note">Абзац</p>',
});
check(
  "html addElement",
  r.ok && read("index.html").includes('<p class="note">Абзац</p>'),
  r,
);
hbtn = htmlId("index.html", "button");
r = cli({
  op: "bindEvent",
  file: "index.html",
  id: hbtn,
  event: "click",
  call: "Greet()",
  importInfo: { path: "bindings/main/GreetService", names: ["Greet"] },
});
check(
  "html bindEvent",
  r.ok &&
    read("index.html").includes("addEventListener('click'") &&
    read("index.html").includes(
      "import { Greet } from '/bindings/main/GreetService';",
    ),
  r,
);
h1 = htmlId("index.html", "h1");
r = cli({ op: "removeElement", file: "index.html", id: h1 });
check(
  "html removeElement",
  r.ok && !read("index.html").includes("Привет, мир"),
  r,
);
const hp = htmlId("index.html", "p");
const hdiv = htmlId("index.html", "div");
r = cli({
  op: "moveElement",
  file: "index.html",
  id: hp,
  targetId: hdiv,
  position: "prepend",
});
check(
  "html moveElement",
  r.ok &&
    read("index.html").indexOf('<p class="note">Абзац</p>') <
      read("index.html").indexOf("<button"),
  r,
);

// imperative ops
let off = domOffset("src/dom.ts");
r = cli({
  op: "setAttr",
  file: "src/dom.ts",
  id: off,
  name: "title",
  value: "Привет",
});
check(
  "imp setAttr",
  r.ok && read("src/dom.ts").includes('el.setAttribute("title", "Привет");'),
  r,
);
off = domOffset("src/dom.ts");
r = cli({
  op: "setStyle",
  file: "src/dom.ts",
  id: off,
  name: "color",
  value: "green",
});
check(
  "imp setStyle",
  r.ok &&
    read("src/dom.ts").includes('el.style.setProperty("color", "green");'),
  r,
);
off = domOffset("src/dom.ts");
r = cli({
  op: "addElement",
  file: "src/dom.ts",
  id: off,
  position: "append",
  html: "<span>x</span>",
});
check(
  "imp addElement",
  r.ok &&
    read("src/dom.ts").includes(
      'el.insertAdjacentHTML("beforeend", "<span>x</span>");',
    ),
  r,
);
off = domOffset("src/dom.ts");
r = cli({ op: "setText", file: "src/dom.ts", id: off, value: "abc" });
check(
  "imp setText",
  r.ok && read("src/dom.ts").includes('el.textContent = "abc";'),
  r,
);
off = domOffset("src/dom.ts");
r = cli({
  op: "bindEvent",
  file: "src/dom.ts",
  id: off,
  event: "click",
  call: "Greet()",
  importInfo: { path: "bindings/main/GreetService", names: ["Greet"] },
});
check(
  "imp bindEvent",
  r.ok &&
    read("src/dom.ts").includes(
      'el.addEventListener("click", (event) => { Greet(); });',
    ) &&
    read("src/dom.ts").includes(
      "import { Greet } from '../bindings/main/GreetService';",
    ),
  r,
);
off = domOffset("src/dom.ts");
r = cli({ op: "removeElement", file: "src/dom.ts", id: off });
check(
  "imp removeElement",
  r.ok && read("src/dom.ts").includes("el.remove();"),
  r,
);

console.log(`\n${pass} passed, ${failCount} failed`);
if (failCount) console.log("ROOT", root);
else fs.rmSync(root, { recursive: true, force: true });
process.exit(failCount ? 1 : 0);
