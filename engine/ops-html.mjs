import { parse as parseHtml } from "parse5";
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

function parseDoc(src) {
  return parseHtml(src, { sourceCodeLocationInfo: true });
}

function findBody(doc) {
  let body = null;
  const walk = (n) => {
    if (!n || body) return;
    if (n.tagName === "body") {
      body = n;
      return;
    }
    for (const c of n.childNodes || []) walk(c);
  };
  walk(doc);
  return body;
}

export function collectHtmlElements(doc) {
  const out = [];
  const body = findBody(doc) || doc;
  const walk = (n) => {
    if (!n) return;
    if (n.tagName) {
      if (
        ![
          "script",
          "style",
          "meta",
          "link",
          "title",
          "base",
          "noscript",
        ].includes(n.tagName)
      )
        out.push(n);
      const kids =
        n.tagName === "template" && n.content
          ? n.content.childNodes
          : n.childNodes;
      for (const c of kids || []) walk(c);
      return;
    }
    for (const c of n.childNodes || []) walk(c);
  };
  for (const c of body.childNodes || []) walk(c);
  return out;
}

function findElement(src, id) {
  const doc = parseDoc(src);
  const idx = Number(String(id).split("#").pop());
  const list = collectHtmlElements(doc);
  return { doc, list, el: list[idx] || null };
}

function attrLoc(el, name) {
  const loc = el.sourceCodeLocation;
  if (!loc || !loc.startTag) return null;
  const attrs = loc.attrs || loc.startTag.attrs;
  if (attrs && attrs[name]) return attrs[name];
  return null;
}

function tagClosePos(src, el) {
  const loc = el.sourceCodeLocation;
  const start = loc.startTag.startOffset;
  const end = loc.startTag.endOffset;
  const ti = findTagEnd(src, start);
  let pos = end - 1;
  if (ti.selfClosing) {
    let j = end - 2;
    while (j > start && /\s/.test(src[j])) j--;
    if (src[j] === "/") pos = j;
  }
  return { pos, selfClosing: ti.selfClosing, openEnd: end };
}

function findAttrSplice(src, el, name) {
  const l = attrLoc(el, name);
  if (l) return { pos: l.startOffset, del: l.endOffset - l.startOffset };
  return null;
}

function addOrReplaceAttr(src, el, name, value) {
  const existing = findAttrSplice(src, el, name);
  const text =
    value === "" &&
    /^(disabled|checked|readonly|required|hidden|selected|multiple|autofocus|novalidate|open)$/i.test(
      name,
    )
      ? name
      : `${name}="${escapeAttr(value)}"`;
  if (existing) return { pos: existing.pos, del: existing.del, text };
  const tc = tagClosePos(src, el);
  return { pos: tc.pos, text: " " + text };
}

function getAttr(el, name) {
  const a = (el.attrs || []).find((x) => x.name === name);
  return a ? a.value : "";
}

function hasElementChildren(el) {
  return (el.childNodes || []).some((c) => c.tagName);
}

function buildInsertion(src, el, position, html) {
  const loc = el.sourceCodeLocation;
  const baseIndent = lineIndentAt(src, loc.startOffset);
  const childIndent = baseIndent + "  ";
  if (position === "append") {
    if (!loc.endTag)
      throw new Error("Нельзя вставить внутрь элемента без закрывающего тега");
    return {
      pos: loc.endTag.startOffset,
      text: `\n${childIndent}${indentBlock(html, childIndent)}\n${baseIndent}`,
    };
  }
  if (position === "prepend") {
    return {
      pos: loc.startTag.endOffset,
      text: `\n${childIndent}${indentBlock(html, childIndent)}`,
    };
  }
  if (position === "before") {
    const lineStart = src.lastIndexOf("\n", loc.startOffset - 1) + 1;
    return {
      pos: lineStart,
      text: `${indentBlock(html, baseIndent)}\n${baseIndent}`,
    };
  }
  return {
    pos: loc.endOffset,
    text: `\n${baseIndent}${indentBlock(html, baseIndent)}`,
  };
}

export function handleHtml(req, src, ctx) {
  const { file, op, id } = req;
  const { el } = findElement(src, id);
  if (!el) return fail(file, `HTML-элемент ${id} не найден в ${file}`);
  const loc = el.sourceCodeLocation;

  if (op === "setAttr") {
    if (!req.name) return fail(file, "Не указано имя атрибута");
    return {
      result: ok(file, `Атрибут ${req.name} обновлён`),
      out: applySplices(src, [
        addOrReplaceAttr(src, el, req.name, req.value ?? ""),
      ]),
    };
  }

  if (op === "removeAttr") {
    const ex = findAttrSplice(src, el, req.name);
    if (!ex) return fail(file, `Атрибут ${req.name} не найден`);
    let s = ex.pos;
    while (s > 0 && (src[s - 1] === " " || src[s - 1] === "\t")) s--;
    return {
      result: ok(file, `Атрибут ${req.name} удалён`),
      out: applySplices(src, [{ pos: s, del: ex.pos + ex.del - s, text: "" }]),
    };
  }

  if (op === "setStyle") {
    const cur = getAttr(el, "style");
    const next = setStyleProp(cur, req.name, req.value ?? "");
    return {
      result: ok(file, `Стиль ${req.name} обновлён`),
      out: applySplices(src, [addOrReplaceAttr(src, el, "style", next)]),
    };
  }

  if (op === "setText") {
    if (hasElementChildren(el))
      return fail(
        file,
        "У элемента есть дочерние элементы — редактирование текста недоступно.",
      );
    if (!loc.endTag) return fail(file, "У элемента нет закрывающего тега");
    const start = loc.startTag.endOffset;
    const end = loc.endTag.startOffset;
    return {
      result: ok(file, "Текст обновлён"),
      out: applySplices(src, [
        { pos: start, del: end - start, text: escapeHtmlText(req.value ?? "") },
      ]),
    };
  }

  if (op === "addElement") {
    if (!req.html) return fail(file, "Пустой HTML");
    const target = req.targetId ? findElement(src, req.targetId).el : el;
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    try {
      return {
        result: ok(file, "Элемент добавлен"),
        out: applySplices(src, [
          buildInsertion(src, target, req.position || "append", req.html),
        ]),
      };
    } catch (e) {
      return fail(file, e.message);
    }
  }

  if (op === "duplicateElement") {
    const indent = lineIndentAt(src, loc.startOffset);
    const copy = src.slice(loc.startOffset, loc.endOffset);
    return {
      result: ok(file, "Элемент продублирован"),
      out: applySplices(src, [
        { pos: loc.endOffset, text: `\n${indent}${copy}` },
      ]),
    };
  }

  if (op === "removeElement") {
    const [s, e] = lineRangeForRemoval(src, loc.startOffset, loc.endOffset);
    return {
      result: ok(file, "Элемент удалён"),
      out: applySplices(src, [{ pos: s, del: e - s, text: "" }]),
    };
  }

  if (op === "moveElement") {
    const target = findElement(src, req.targetId).el;
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    if (target === el)
      return fail(file, "Нельзя переместить элемент в самого себя");
    const tloc = target.sourceCodeLocation;
    if (
      tloc.startOffset >= loc.startOffset &&
      tloc.startOffset <= loc.endOffset
    )
      return fail(file, "Нельзя переместить элемент внутрь себя");
    let ins;
    try {
      ins = buildInsertion(
        src,
        target,
        req.position || "append",
        src.slice(loc.startOffset, loc.endOffset),
      );
    } catch (e) {
      return fail(file, e.message);
    }
    const [ds, de] = lineRangeForRemoval(src, loc.startOffset, loc.endOffset);
    return {
      result: ok(file, "Элемент перемещён"),
      out: applySplices(src, [{ pos: ds, del: de - ds, text: "" }, ins]),
    };
  }

  if (op === "bindEvent") {
    if (!req.event || !req.call)
      return fail(file, "Не указаны событие или вызов");
    const splices = [];
    let elId = getAttr(el, "id");
    if (!elId) {
      elId = "studio-el-" + String(loc.startOffset);
      splices.push(addOrReplaceAttr(src, el, "id", elId));
    }
    const importSpec =
      "/" +
      String(req.importInfo?.path || "")
        .replace(/\\/g, "/")
        .replace(/^\//, "");
    const names = (req.importInfo?.names || []).join(", ");
    const importLine = names
      ? `import { ${names} } from '${importSpec}';\n`
      : "";
    const script = `\n<script type="module">\n${importLine}const __studioEl = document.getElementById('${elId}');\n__studioEl?.addEventListener('${req.event}', (event) => { ${req.call}; });\n</script>\n`;
    const lower = src.toLowerCase();
    const bodyClose = lower.lastIndexOf("</body>");
    if (bodyClose >= 0) splices.push({ pos: bodyClose, text: script });
    else splices.push({ pos: src.length, text: script });
    return {
      result: ok(file, `Событие ${req.event} привязано`),
      out: applySplices(src, splices),
    };
  }

  if (op === "createComponent") {
    return fail(file, "Создание компонентов доступно для Vue и React проектов");
  }

  return fail(file, `Операция ${op} не поддерживается для HTML`);
}
