import path from "node:path";
import { parse as parseSFC } from "@vue/compiler-sfc";
import { parse as babelParse } from "@babel/parser";
import { parse as parseHtml } from "parse5";
import { collectHtmlElements } from "./ops-html.mjs";

function toPosix(p) {
  return p.split(path.sep).join("/");
}

function spliceMany(src, splices) {
  const sorted = [...splices].sort((a, b) => b.pos - a.pos);
  let out = src;
  for (const s of sorted) out = out.slice(0, s.pos) + s.text + out.slice(s.pos);
  return out;
}

const HELPER = `window.__studioMark = window.__studioMark || function (el, id) { try { if (el && el.setAttribute) el.setAttribute('data-studio-id', id); } catch (e) {} return el; };`;

function instrumentVue(code, rel, filename) {
  let descriptor;
  try {
    const parsed = parseSFC(code, { filename });
    descriptor = parsed.descriptor;
  } catch {
    return null;
  }
  const ast = descriptor.template && descriptor.template.ast;
  if (!ast) return null;
  const splices = [];
  const walk = (node) => {
    if (!node) return;
    if (node.type === 1) {
      const tag = node.tag || "";
      const lower = tag.toLowerCase();
      const native = lower === tag;
      const skip = [
        "template",
        "slot",
        "script",
        "style",
        "component",
        "transition",
        "transitiongroup",
        "keepalive",
        "teleport",
        "suspense",
      ].includes(lower);
      if (native && !skip && node.loc && node.loc.start) {
        const off = node.loc.start.offset;
        splices.push({
          pos: off + 1 + tag.length,
          text: ` data-studio-id="${rel}:${off}"`,
        });
      }
    }
    if (Array.isArray(node.children)) for (const c of node.children) walk(c);
  };
  walk(ast);
  if (!splices.length) return null;
  return { code: spliceMany(code, splices), map: null };
}

function instrumentJs(code, rel, filename, ext) {
  const isTs = /\.(tsx?|mts)$/.test(filename);
  const isJsx = ext === ".tsx" || ext === ".jsx";
  const plugins = [];
  if (isTs) plugins.push("typescript");
  if (isJsx) plugins.push("jsx");
  plugins.push(
    "decorators-legacy",
    "importAttributes",
    "explicitResourceManagement",
  );
  let ast;
  try {
    ast = babelParse(code, {
      sourceType: "module",
      plugins,
      errorRecovery: true,
    });
  } catch {
    return null;
  }
  const splices = [];
  const walk = (node) => {
    if (!node || typeof node !== "object") return;
    if (Array.isArray(node)) {
      for (const n of node) walk(n);
      return;
    }
    if (typeof node.type !== "string") return;
    if (
      node.type === "JSXOpeningElement" &&
      node.name &&
      node.name.type === "JSXIdentifier"
    ) {
      const tag = node.name.name;
      if (tag && /^[a-z]/.test(tag) && node.name.end) {
        splices.push({
          pos: node.name.end,
          text: ` data-studio-id="${rel}:${node.start}"`,
        });
      }
    }
    if (
      node.type === "CallExpression" &&
      node.callee &&
      node.callee.type === "MemberExpression" &&
      node.callee.object &&
      node.callee.object.type === "Identifier" &&
      node.callee.object.name === "document" &&
      node.callee.property &&
      (node.callee.property.name === "createElement" ||
        node.callee.property.name === "createElementNS")
    ) {
      splices.push({ pos: node.end, text: `,"${rel}:${node.start}")` });
      splices.push({ pos: node.start, text: "window.__studioMark(" });
    }
    for (const key of Object.keys(node)) {
      if (key === "loc" || key === "start" || key === "end" || key === "extra")
        continue;
      const v = node[key];
      if (v && typeof v === "object") walk(v);
    }
  };
  walk(ast.program || ast);
  if (!splices.length) return null;
  return { code: spliceMany(code, splices), map: null };
}

function instrumentHtml(html, rel) {
  let doc;
  try {
    doc = parseHtml(html, { sourceCodeLocationInfo: true });
  } catch {
    return null;
  }
  const list = collectHtmlElements(doc);
  const splices = [];
  list.forEach((el, i) => {
    const loc = el.sourceCodeLocation;
    if (!loc || !loc.startTag) return;
    const tag = el.tagName;
    const pos = loc.startTag.startOffset + 1 + tag.length;
    splices.push({ pos, text: ` data-studio-id="${rel}#${i}"` });
  });
  return spliceMany(html, splices);
}

export default function studioPlugin(options = {}) {
  const root = path.resolve(options.root || process.cwd());
  return {
    name: "wails-studio-instrument",
    enforce: "pre",
    transform(code, id) {
      const cleanId = id.split("?")[0];
      if (!cleanId) return null;
      if (
        cleanId.includes("/node_modules/") ||
        cleanId.includes("\\node_modules\\")
      )
        return null;
      if (cleanId.includes("/bindings/") || cleanId.includes("\\bindings\\"))
        return null;
      if (
        cleanId.endsWith(".wailsgo.vite.config.mts") ||
        cleanId.endsWith(".wailsstudio.vite.config.mts")
      )
        return null;
      const rel = toPosix(path.relative(root, cleanId));
      if (rel.startsWith("..")) return null;
      const ext = path.extname(cleanId).toLowerCase();
      if (ext === ".vue") {
        if (id.includes("?")) return null;
        return instrumentVue(code, rel, cleanId);
      }
      if ([".tsx", ".jsx", ".ts", ".js", ".mts", ".mjs"].includes(ext)) {
        return instrumentJs(code, rel, cleanId, ext);
      }
      return null;
    },
    transformIndexHtml: {
      order: "pre",
      handler(html, ctx) {
        const file = (ctx && ctx.filename) || path.join(root, "index.html");
        const rel = toPosix(path.relative(root, file));
        const out = instrumentHtml(html, rel);
        return {
          html: out === null || out === undefined ? html : out,
          tags: [
            {
              tag: "script",
              attrs: {},
              children: HELPER,
              injectTo: "head-prepend",
            },
          ],
        };
      },
    },
  };
}
