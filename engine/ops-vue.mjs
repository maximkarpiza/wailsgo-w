import path from "node:path";
import { parse as parseSFC } from "@vue/compiler-sfc";
import {
  applySplices,
  escapeAttr,
  escapeHtmlText,
  findTagEnd,
  lineIndentAt,
  lineRangeForRemoval,
  parseStyle,
  setStyleProp,
  indentBlock,
  ok,
  fail,
} from "./util.mjs";

const ELEMENT = 1;
const ATTRIBUTE = 6;

function parseVue(src, filename) {
  const { descriptor, errors } = parseSFC(src, { filename });
  if (errors && errors.length)
    throw new Error("Vue parse: " + errors[0].message);
  const tpl = descriptor.template;
  if (!tpl || !tpl.ast) throw new Error("В файле нет <template>");
  return { descriptor, tpl, ast: tpl.ast };
}

function walk(node, cb) {
  if (!node) return;
  cb(node);
  if (Array.isArray(node.children)) {
    for (const c of node.children) walk(c, cb);
  }
}

function findElementById(src, ast, id) {
  const offset = Number(String(id).split(":").pop());
  let found = null;
  walk(ast, (n) => {
    if (found) return;
    if (
      n.type === ELEMENT &&
      n.loc &&
      n.loc.start &&
      n.loc.start.offset === offset
    )
      found = n;
  });
  return found;
}

function findProp(el, name) {
  if (!el.props) return null;
  const plain = name.replace(/^(:|@|v-bind:|v-on:)/, "");
  for (const p of el.props) {
    if (p.type === ATTRIBUTE && p.name === name) return p;
    if (p.type === 7) {
      if (p.rawName === name) return p;
      // :class / @click / v-bind:class / v-on:click
      if (
        (p.name === "bind" || p.name === "on") &&
        p.arg &&
        p.arg.content === plain
      ) {
        const prefix = p.name === "bind" ? ":" : "@";
        if (
          name === prefix + plain ||
          name === (p.name === "bind" ? "v-bind:" : "v-on:") + plain
        )
          return p;
      }
    }
  }
  return null;
}

function tagInfo(src, el) {
  const start = el.loc.start.offset;
  const { end, selfClosing } = findTagEnd(src, start);
  let insertPos = end;
  if (selfClosing) {
    let j = end - 1;
    while (j > start && /\s/.test(src[j])) j--;
    if (src[j] === "/") insertPos = j;
  }
  return { start, end, selfClosing, insertPos };
}

function addOrReplaceAttr(src, el, name, value) {
  const existing = findProp(el, name);
  const attrText = `${name}="${escapeAttr(value)}"`;
  if (existing) {
    return {
      pos: existing.loc.start.offset,
      del: existing.loc.end.offset - existing.loc.start.offset,
      text: attrText,
    };
  }
  const ti = tagInfo(src, el);
  if (ti.end < 0) throw new Error("Не найден конец открывающего тега");
  return { pos: ti.insertPos, text: " " + attrText };
}

function getAttrValue(el, name) {
  const p = findProp(el, name);
  if (!p || p.type !== ATTRIBUTE) return "";
  if (p.value && p.value.content !== undefined) return p.value.content;
  return "";
}

function contentRange(src, el) {
  const ti = tagInfo(src, el);
  if (ti.selfClosing) return null;
  const end = el.loc.end.offset;
  const closeStart = src.lastIndexOf("</", end - 1);
  if (closeStart < 0) return null;
  return { start: ti.end + 1, end: closeStart, closeStart, openEnd: ti.end };
}

function hasElementChildren(el) {
  return (el.children || []).some((c) => c.type === ELEMENT);
}

function insertPositions(src, target, position) {
  const baseIndent = lineIndentAt(src, target.loc.start.offset);
  const childIndent = baseIndent + "  ";
  if (position === "append" || position === "prepend") {
    const cr = contentRange(src, target);
    if (!cr)
      throw new Error("Нельзя вставить внутрь самозакрывающегося элемента");
    if (position === "append")
      return {
        pos: cr.end,
        text: `\n${childIndent}${indentBlock(htmlPlaceholder, childIndent)}\n${baseIndent}`,
        baseIndent,
        childIndent,
        kind: "append",
      };
    return {
      pos: cr.start,
      text: `\n${childIndent}${indentBlock(htmlPlaceholder, childIndent)}`,
      baseIndent,
      childIndent,
      kind: "prepend",
    };
  }
  const lineStart = src.lastIndexOf("\n", target.loc.start.offset - 1) + 1;
  if (position === "before")
    return {
      pos: lineStart,
      text: `${indentBlock(htmlPlaceholder, baseIndent)}\n${baseIndent}`,
      baseIndent,
      childIndent,
      kind: "before",
    };
  return {
    pos: target.loc.end.offset,
    text: `\n${baseIndent}${indentBlock(htmlPlaceholder, baseIndent)}`,
    baseIndent,
    childIndent,
    kind: "after",
  };
}

// placeholder token replaced with the real snippet
const htmlPlaceholder = "\u0000HTML\u0000";

function buildInsertion(src, target, position, html) {
  const p = insertPositions(src, target, position);
  p.text = p.text.replace(htmlPlaceholder, html);
  return p;
}

function relImport(fromFileRel, modulePath) {
  let target = String(modulePath || "").replace(/\\/g, "/");
  if (target.startsWith("/")) target = target.slice(1);
  if (target.startsWith(".")) return target;
  const dir = path.posix.dirname(fromFileRel.replace(/\\/g, "/"));
  let rel = path.posix.relative(dir, target);
  if (!rel.startsWith(".")) rel = "./" + rel;
  return rel;
}

export function addImportToScript(src, descriptor, fileRel, importInfo) {
  // importInfo: { path: 'bindings/main/GreetService', names: ['Greet'] }
  const names = (importInfo.names || []).filter(Boolean);
  if (!names.length) return null;
  const spec = relImport(fileRel, importInfo.path);
  const stmt = `import { ${names.join(", ")} } from '${spec}';`;
  const scriptBlock = descriptor.scriptSetup || descriptor.script;
  if (scriptBlock) {
    const content = src.slice(
      scriptBlock.loc.start.offset,
      scriptBlock.loc.end.offset,
    );
    if (names.every((n) => new RegExp(`\\b${n}\\b`).test(content))) return null;
    // insert after opening <script ...> tag
    const openEnd = content.indexOf(">") + scriptBlock.loc.start.offset + 1;
    return { pos: openEnd, text: `\n${stmt}` };
  }
  // no script at all: create <script setup lang="ts"> before template
  const firstTemplate = src.indexOf("<template");
  const block = `<script setup lang="ts">\n${stmt}\n</script>\n\n`;
  return { pos: firstTemplate >= 0 ? firstTemplate : 0, text: block };
}

export function handleVue(req, src, ctx) {
  const { file, op, id } = req;
  const { descriptor, ast } = parseVue(src, file);
  const el = findElementById(src, ast, id);
  if (!el) return fail(file, `Элемент ${id} не найден в ${file}`);
  const tag = el.tag;

  if (op === "setAttr") {
    if (!req.name) return fail(file, "Не указано имя атрибута");
    const sp = addOrReplaceAttr(src, el, req.name, req.value ?? "");
    return {
      result: ok(file, `Атрибут ${req.name} обновлён`),
      out: applySplices(src, [sp]),
    };
  }

  if (op === "removeAttr") {
    const p = findProp(el, req.name);
    if (!p) return fail(file, `Атрибут ${req.name} не найден`);
    let s = p.loc.start.offset;
    while (s > 0 && (src[s - 1] === " " || src[s - 1] === "\t")) s--;
    return {
      result: ok(file, `Атрибут ${req.name} удалён`),
      out: applySplices(src, [{ pos: s, del: p.loc.end.offset - s, text: "" }]),
    };
  }

  if (op === "setStyle") {
    const cur = getAttrValue(el, "style");
    const next = setStyleProp(cur, req.name, req.value ?? "");
    const sp = addOrReplaceAttr(src, el, "style", next);
    return {
      result: ok(file, `Стиль ${req.name} обновлён`),
      out: applySplices(src, [sp]),
    };
  }

  if (op === "setText") {
    if (hasElementChildren(el))
      return fail(
        file,
        "У элемента есть дочерние элементы — редактирование текста заменит их. Удалите или измените дочерние элементы.",
      );
    const cr = contentRange(src, el);
    if (!cr)
      return fail(file, "Нельзя задать текст самозакрывающемуся элементу");
    const raw = src.slice(cr.start, cr.end);
    if (/\{\{[\s\S]*?\}\}/.test(raw))
      return fail(
        file,
        "Текст содержит интерполяцию {{ }} — отредактируйте его в коде или удалите привязку.",
      );
    const text = escapeHtmlText(req.value ?? "");
    return {
      result: ok(file, "Текст обновлён"),
      out: applySplices(src, [{ pos: cr.start, del: cr.end - cr.start, text }]),
    };
  }

  if (op === "addElement") {
    if (!req.html) return fail(file, "Пустой HTML");
    const target = req.targetId ? findElementById(src, ast, req.targetId) : el;
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    const position = req.position || "append";
    const sp = buildInsertion(src, target, position, req.html);
    return {
      result: ok(file, "Элемент добавлен"),
      out: applySplices(src, [sp]),
    };
  }

  if (op === "duplicateElement") {
    const s0 = el.loc.start.offset;
    const e0 = el.loc.end.offset;
    const indent = lineIndentAt(src, s0);
    const copy = src.slice(s0, e0);
    return {
      result: ok(file, "Элемент продублирован"),
      out: applySplices(src, [{ pos: e0, text: `\n${indent}${copy}` }]),
    };
  }

  if (op === "removeElement") {
    const [s, e] = lineRangeForRemoval(
      src,
      el.loc.start.offset,
      el.loc.end.offset,
    );
    return {
      result: ok(file, "Элемент удалён"),
      out: applySplices(src, [{ pos: s, del: e - s, text: "" }]),
    };
  }

  if (op === "moveElement") {
    const target = findElementById(src, ast, req.targetId);
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    if (target === el)
      return fail(file, "Нельзя переместить элемент в самого себя");
    const ts = target.loc.start.offset;
    const te = target.loc.end.offset;
    if (ts >= el.loc.start.offset && ts <= el.loc.end.offset)
      return fail(file, "Нельзя переместить элемент внутрь себя");
    const position = req.position || "append";
    const insertion = buildInsertion(
      src,
      target,
      position,
      src.slice(el.loc.start.offset, el.loc.end.offset),
    );
    const [ds, de] = lineRangeForRemoval(
      src,
      el.loc.start.offset,
      el.loc.end.offset,
    );
    return {
      result: ok(file, "Элемент перемещён"),
      out: applySplices(src, [{ pos: ds, del: de - ds, text: "" }, insertion]),
    };
  }

  if (op === "bindEvent") {
    if (!req.event || !req.call)
      return fail(file, "Не указаны событие или вызов");
    const attrName = "@" + req.event;
    const sp = addOrReplaceAttr(src, el, attrName, req.call);
    const splices = [sp];
    const imp = req.importInfo
      ? addImportToScript(src, descriptor, file, req.importInfo)
      : null;
    if (imp) splices.push(imp);
    return {
      result: ok(file, `Событие ${req.event} привязано`),
      out: applySplices(src, splices),
    };
  }

  if (op === "createComponent") {
    return createComponentVue(req, src, descriptor, ast, file, ctx);
  }

  return fail(file, `Операция ${op} не поддерживается для Vue`);
}

function createComponentVue(req, src, descriptor, ast, file, ctx) {
  const name = String(req.name || "").replace(/[^A-Za-z0-9]/g, "");
  if (!name) return fail(file, "Некорректное имя компонента");
  const Pascal = name[0].toUpperCase() + name.slice(1);
  const compRel = `src/components/${Pascal}.vue`;
  const compAbs = path.join(ctx.root, compRel);
  const compSrc = req.template
    ? req.template
    : `<template>\n  <div class="studio-component">\n    <slot />\n  </div>\n</template>\n\n<script setup lang="ts">\n</script>\n`;
  const el = req.targetId ? findElementById(src, ast, req.targetId) : null;
  const target =
    el ||
    (() => {
      let found = null;
      walk(ast, (n) => {
        if (!found && n.type === ELEMENT && n.tag !== "template") found = n;
      });
      return found;
    })();
  if (!target) return fail(file, "Не найден элемент для вставки компонента");
  const splices = [];
  const usage =
    req.selfClosing === false ? `<${Pascal}></${Pascal}>` : `<${Pascal} />`;
  splices.push(buildInsertion(src, target, req.position || "append", usage));
  const imp = addImportToScript(src, descriptor, file, {
    path: compRel.replace(/\.vue$/, ""),
    names: [Pascal],
  });
  if (imp) splices.push(imp);
  return {
    result: ok(file, `Компонент ${Pascal} создан и вставлен`),
    out: applySplices(src, splices),
    files: [{ file: compRel, content: compSrc }],
    createdComponent: compRel,
  };
}
