import path from "node:path";
import { parse as babelParse } from "@babel/parser";
import {
  applySplices,
  escapeAttr,
  escapeHtmlText,
  htmlToJsx,
  cssPropToCamel,
  parseStyle,
  lineIndentAt,
  lineRangeForRemoval,
  indentBlock,
  ok,
  fail,
} from "./util.mjs";

export function parseJS(src, file) {
  const isTs = /\.(tsx?|mts|cts)$/.test(file);
  const isJsx = /\.(jsx|tsx)$/.test(file) || isTs;
  const plugins = [];
  if (isTs) plugins.push("typescript");
  if (isJsx) plugins.push("jsx");
  plugins.push(
    "decorators-legacy",
    "importAttributes",
    "explicitResourceManagement",
  );
  return babelParse(src, {
    sourceType: "module",
    plugins,
    errorRecovery: false,
    ranges: false,
  });
}

export function walkAst(node, parent, cb) {
  if (!node || typeof node !== "object") return;
  if (Array.isArray(node)) {
    for (const n of node) walkAst(n, parent, cb);
    return;
  }
  if (typeof node.type !== "string") return;
  const stop = cb(node, parent);
  if (stop === false) return;
  for (const key of Object.keys(node)) {
    if (key === "loc" || key === "start" || key === "end" || key === "extra")
      continue;
    const v = node[key];
    if (v && typeof v === "object") walkAst(v, node, cb);
  }
}

const ATTR_ALIASES = {
  class: "className",
  for: "htmlFor",
  tabindex: "tabIndex",
  readonly: "readOnly",
  maxlength: "maxLength",
  minlength: "minLength",
  autocomplete: "autoComplete",
  autofocus: "autoFocus",
  colspan: "colSpan",
  rowspan: "rowSpan",
  contenteditable: "contentEditable",
  novalidate: "noValidate",
  spellcheck: "spellCheck",
  crossorigin: "crossOrigin",
  srcset: "srcSet",
  usemap: "useMap",
  datetime: "dateTime",
  enctype: "encType",
  formaction: "formAction",
  inputmode: "inputMode",
  autoplay: "autoPlay",
  playsinline: "playsInline",
  frameborder: "frameBorder",
  allowfullscreen: "allowFullScreen",
  "stroke-width": "strokeWidth",
  "stroke-linecap": "strokeLinecap",
  "stroke-linejoin": "strokeLinejoin",
  "fill-rule": "fillRule",
  "clip-rule": "clipRule",
  "stroke-dasharray": "strokeDasharray",
  "stroke-dashoffset": "strokeDashoffset",
  "text-anchor": "textAnchor",
  "font-size": "fontSize",
  "font-weight": "fontWeight",
  "font-family": "fontFamily",
  "stop-color": "stopColor",
  "stop-opacity": "stopOpacity",
  "fill-opacity": "fillOpacity",
  "stroke-opacity": "strokeOpacity",
};

function reactAttrName(name) {
  if (name.startsWith("data-") || name.startsWith("aria-")) return name;
  const lower = name.toLowerCase();
  if (ATTR_ALIASES[lower]) return ATTR_ALIASES[lower];
  if (name.includes("-")) return cssPropToCamel(name);
  return name;
}

function attrNameOf(attr) {
  if (attr.type !== "JSXAttribute") return null;
  if (attr.name.type === "JSXIdentifier") return attr.name.name;
  if (attr.name.type === "JSXNamespacedName")
    return `${attr.name.namespace.name}:${attr.name.name.name}`;
  return null;
}

function findJsxElement(ast, offset) {
  let found = null;
  walkAst(ast, null, (n) => {
    if (found) return false;
    if (
      n.type === "JSXElement" &&
      n.openingElement &&
      n.openingElement.start === offset
    ) {
      found = n;
      return false;
    }
  });
  return found;
}

function tagClosePos(src, opening) {
  // opening.end is index right after '>'
  let j = opening.end - 2;
  while (j > opening.start && /\s/.test(src[j])) j--;
  if (src[j] === "/") return { pos: j, selfClosing: true };
  return { pos: opening.end - 1, selfClosing: false };
}

function findJsxAttr(el, name) {
  const rname = reactAttrName(name);
  for (const a of el.openingElement.attributes || []) {
    const n = attrNameOf(a);
    if (n && (n === name || n === rname)) return a;
  }
  return null;
}

function jsxAttrText(name, value) {
  const rname = reactAttrName(name);
  if (value === "" || value === undefined || value === null) return rname;
  return `${rname}="${escapeAttr(value)}"`;
}

function objectLiteralFromStylePairs(pairs) {
  const entries = pairs.map(([p, v]) => {
    const key = cssPropToCamel(p);
    const keyOut = /^[A-Za-z_$][\w$]*$/.test(key) ? key : JSON.stringify(key);
    const numericProps =
      /^(width|height|minWidth|minHeight|maxWidth|maxHeight|top|left|right|bottom|margin|marginTop|marginRight|marginBottom|marginLeft|padding|paddingTop|paddingRight|paddingBottom|paddingLeft|gap|rowGap|columnGap|borderRadius|borderWidth|fontSize|zIndex|opacity|lineHeight|flex|flexGrow|flexShrink|order)$/;
    const valOut =
      /^-?\d+(\.\d+)?$/.test(v) && numericProps.test(cssPropToCamel(p))
        ? v
        : JSON.stringify(v);
    return `${keyOut}: ${valOut}`;
  });
  return `{ ${entries.join(", ")} }`;
}

function parseStyleObject(src, expr) {
  const pairs = [];
  if (!expr || expr.type !== "ObjectExpression") return pairs;
  for (const prop of expr.properties) {
    if (prop.type !== "ObjectProperty") continue;
    const key =
      prop.key.type === "Identifier"
        ? prop.key.name
        : prop.key.type === "StringLiteral"
          ? prop.key.value
          : null;
    if (key === null) continue;
    let val = null;
    if (prop.value.type === "StringLiteral") val = prop.value.value;
    else if (prop.value.type === "NumericLiteral")
      val = String(prop.value.value);
    else if (
      prop.value.type === "TemplateLiteral" &&
      prop.value.expressions.length === 0
    )
      val = prop.value.quasis[0].value.cooked;
    if (val !== null) pairs.push([key, val]);
  }
  return pairs;
}

function styleAttrSplice(src, el, prop, value) {
  const existing = findJsxAttr(el, "style");
  const rprop = cssPropToCamel(prop);
  if (existing) {
    const expr =
      existing.value && existing.value.type === "JSXExpressionContainer"
        ? existing.value.expression
        : null;
    if (!expr || expr.type !== "ObjectExpression") return null;
    const pairs = parseStyleObject(src, expr);
    const idx = pairs.findIndex(
      ([k]) => k.toLowerCase() === rprop.toLowerCase(),
    );
    if (!value) {
      if (idx >= 0) pairs.splice(idx, 1);
    } else if (idx >= 0) pairs[idx] = [pairs[idx][0], value];
    else pairs.push([rprop, value]);
    return {
      pos: expr.start,
      del: expr.end - expr.start,
      text: objectLiteralFromStylePairs(pairs),
    };
  }
  if (!value) return null;
  const { pos } = tagClosePos(src, el.openingElement);
  const obj = objectLiteralFromStylePairs([[rprop, value]]);
  return { pos, text: ` style={${obj}}` };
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

function addEsImport(src, ast, fileRel, importInfo) {
  const names = (importInfo.names || []).filter(Boolean);
  if (!names.length) return null;
  const spec = relImport(fileRel, importInfo.path);
  let lastImport = null;
  for (const n of ast.program.body) {
    if (n.type === "ImportDeclaration") lastImport = n;
  }
  if (lastImport) {
    const existing = src.slice(lastImport.start, lastImport.end);
    if (names.every((n) => new RegExp(`\\b${n}\\b`).test(src))) return null;
    return {
      pos: lastImport.end,
      text: `\nimport { ${names.join(", ")} } from '${spec}';`,
    };
  }
  return { pos: 0, text: `import { ${names.join(", ")} } from '${spec}';\n` };
}

function childContentRange(src, el) {
  const tc = tagClosePos(src, el.openingElement);
  if (tc.selfClosing || !el.closingElement) return null;
  return {
    start: el.openingElement.end,
    end: el.closingElement.start,
    selfClosing: false,
  };
}

function buildJsxInsertion(src, el, position, jsx) {
  const baseIndent = lineIndentAt(src, el.start);
  const childIndent = baseIndent + "  ";
  if (position === "append") {
    const cr = childContentRange(src, el);
    if (!cr)
      throw new Error("Нельзя вставить внутрь самозакрывающегося JSX-элемента");
    return {
      pos: cr.end,
      text: `\n${childIndent}${indentBlock(jsx, childIndent)}\n${baseIndent}`,
    };
  }
  if (position === "prepend") {
    const cr = childContentRange(src, el);
    if (!cr)
      throw new Error("Нельзя вставить внутрь самозакрывающегося JSX-элемента");
    return {
      pos: cr.start,
      text: `\n${childIndent}${indentBlock(jsx, childIndent)}`,
    };
  }
  if (position === "before") {
    const lineStart = src.lastIndexOf("\n", el.start - 1) + 1;
    return {
      pos: lineStart,
      text: `${indentBlock(jsx, baseIndent)}\n${baseIndent}`,
    };
  }
  return {
    pos: el.end,
    text: `\n${baseIndent}${indentBlock(jsx, baseIndent)}`,
  };
}

export function handleJsx(req, src, ctx) {
  const { file, op, id } = req;
  let ast;
  try {
    ast = parseJS(src, file);
  } catch (e) {
    return fail(file, "Ошибка разбора JS/TS: " + e.message);
  }
  const offset = Number(String(id).split(":").pop());
  const el = findJsxElement(ast, offset);
  if (!el) return fail(file, `JSX-элемент ${id} не найден в ${file}`);

  if (op === "setAttr") {
    if (!req.name) return fail(file, "Не указано имя атрибута");
    if (req.name === "style") return handleJsxSetStyle(req, src, el, file);
    const existing = findJsxAttr(el, req.name);
    const text = jsxAttrText(req.name, req.value ?? "");
    if (existing)
      return {
        result: ok(file, `Атрибут ${req.name} обновлён`),
        out: applySplices(src, [
          { pos: existing.start, del: existing.end - existing.start, text },
        ]),
      };
    const { pos } = tagClosePos(src, el.openingElement);
    return {
      result: ok(file, `Атрибут ${req.name} добавлен`),
      out: applySplices(src, [{ pos, text: " " + text }]),
    };
  }

  if (op === "removeAttr") {
    const existing = findJsxAttr(el, req.name);
    if (!existing) return fail(file, `Атрибут ${req.name} не найден`);
    let s = existing.start;
    while (
      s > 0 &&
      (src[s - 1] === " " || src[s - 1] === "\t" || src[s - 1] === "\n")
    )
      s--;
    return {
      result: ok(file, `Атрибут ${req.name} удалён`),
      out: applySplices(src, [{ pos: s, del: existing.end - s, text: "" }]),
    };
  }

  if (op === "setStyle") {
    return handleJsxSetStyle(req, src, el, file);
  }

  if (op === "setText") {
    const children = el.children || [];
    const elemChildren = children.filter(
      (c) =>
        c.type === "JSXElement" ||
        c.type === "JSXFragment" ||
        (c.type === "JSXExpressionContainer" &&
          c.expression.type !== "StringLiteral"),
    );
    if (elemChildren.length)
      return fail(
        file,
        "У элемента есть дочерние элементы или выражения — редактирование текста недоступно.",
      );
    if (!children.length) {
      const cr = childContentRange(src, el);
      if (!cr)
        return fail(file, "Нельзя задать текст самозакрывающемуся элементу");
      const text = escapeHtmlText(req.value ?? "").replace(/[{}]/g, (c) =>
        c === "{" ? "&#123;" : "&#125;",
      );
      return {
        result: ok(file, "Текст обновлён"),
        out: applySplices(src, [
          { pos: cr.start, del: cr.end - cr.start, text },
        ]),
      };
    }
    const splices = [];
    for (const c of children) {
      if (c.type === "JSXText")
        splices.push({ pos: c.start, del: c.end - c.start, text: "" });
      else if (
        c.type === "JSXExpressionContainer" &&
        c.expression.type === "StringLiteral"
      )
        splices.push({
          pos: c.expression.start,
          del: c.expression.end - c.expression.start,
          text: JSON.stringify(req.value ?? ""),
        });
    }
    const first = children[0];
    const text = escapeHtmlText(req.value ?? "").replace(/[{}]/g, (ch) =>
      ch === "{" ? "&#123;" : "&#125;",
    );
    splices.push({ pos: first.start, del: 0, text });
    return {
      result: ok(file, "Текст обновлён"),
      out: applySplices(src, splices),
    };
  }

  if (op === "addElement") {
    if (!req.html) return fail(file, "Пустой HTML");
    const target = req.targetId
      ? findJsxElement(ast, Number(String(req.targetId).split(":").pop()))
      : el;
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    try {
      const sp = buildJsxInsertion(
        src,
        target,
        req.position || "append",
        htmlToJsx(req.html),
      );
      return {
        result: ok(file, "Элемент добавлен"),
        out: applySplices(src, [sp]),
      };
    } catch (e) {
      return fail(file, e.message);
    }
  }

  if (op === "duplicateElement") {
    const indent = lineIndentAt(src, el.start);
    const copy = src.slice(el.start, el.end);
    return {
      result: ok(file, "Элемент продублирован"),
      out: applySplices(src, [{ pos: el.end, text: `\n${indent}${copy}` }]),
    };
  }

  if (op === "removeElement") {
    const [s, e] = lineRangeForRemoval(src, el.start, el.end);
    return {
      result: ok(file, "Элемент удалён"),
      out: applySplices(src, [{ pos: s, del: e - s, text: "" }]),
    };
  }

  if (op === "moveElement") {
    const target = findJsxElement(
      ast,
      Number(String(req.targetId).split(":").pop()),
    );
    if (!target) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    if (target === el)
      return fail(file, "Нельзя переместить элемент в самого себя");
    if (target.start >= el.start && target.start <= el.end)
      return fail(file, "Нельзя переместить элемент внутрь себя");
    let insertion;
    try {
      insertion = buildJsxInsertion(
        src,
        target,
        req.position || "append",
        src.slice(el.start, el.end),
      );
    } catch (e) {
      return fail(file, e.message);
    }
    const [ds, de] = lineRangeForRemoval(src, el.start, el.end);
    return {
      result: ok(file, "Элемент перемещён"),
      out: applySplices(src, [{ pos: ds, del: de - ds, text: "" }, insertion]),
    };
  }

  if (op === "bindEvent") {
    if (!req.event || !req.call)
      return fail(file, "Не указаны событие или вызов");
    const reactEvent = "on" + req.event[0].toUpperCase() + req.event.slice(1);
    const existing = findJsxAttr(el, reactEvent);
    const text = `${reactEvent}={() => ${req.call}}`;
    const splices = [];
    if (existing)
      splices.push({
        pos: existing.start,
        del: existing.end - existing.start,
        text,
      });
    else {
      const { pos } = tagClosePos(src, el.openingElement);
      splices.push({ pos, text: " " + text });
    }
    if (req.importInfo) {
      const imp = addEsImport(src, ast, file, req.importInfo);
      if (imp) splices.push(imp);
    }
    return {
      result: ok(file, `Событие ${req.event} привязано`),
      out: applySplices(src, splices),
    };
  }

  if (op === "createComponent") {
    return createComponentReact(req, src, ast, file, ctx);
  }

  return fail(file, `Операция ${op} не поддерживается для JSX`);
}

function handleJsxSetStyle(req, src, el, file) {
  const sp = styleAttrSplice(src, el, req.name, req.value ?? "");
  if (!sp)
    return fail(
      file,
      "Не удалось изменить style (неподдерживаемая форма style в JSX)",
    );
  return {
    result: ok(file, `Стиль ${req.name} обновлён`),
    out: applySplices(src, [sp]),
  };
}

function createComponentReact(req, src, ast, file, ctx) {
  const name = String(req.name || "").replace(/[^A-Za-z0-9]/g, "");
  if (!name) return fail(file, "Некорректное имя компонента");
  const Pascal = name[0].toUpperCase() + name.slice(1);
  const compRel = `src/components/${Pascal}.tsx`;
  const compSrc = req.template
    ? req.template
    : `import type { ReactNode } from 'react';\n\nexport default function ${Pascal}({ children }: { children?: ReactNode }) {\n  return <div className="studio-component">{children}</div>;\n}\n`;
  const el = req.targetId
    ? findJsxElement(ast, Number(String(req.targetId).split(":").pop()))
    : null;
  let target = el;
  if (!target) {
    walkAst(ast, null, (n) => {
      if (!target && n.type === "JSXElement") {
        target = n;
        return false;
      }
    });
  }
  if (!target)
    return fail(file, "Не найден JSX-элемент для вставки компонента");
  const splices = [];
  splices.push(
    buildJsxInsertion(src, target, req.position || "append", `<${Pascal} />`),
  );
  const imp = addEsImport(src, ast, file, {
    path: compRel.replace(/\.tsx$/, ""),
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
