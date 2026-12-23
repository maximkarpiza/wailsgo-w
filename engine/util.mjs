import fs from "node:fs";
import path from "node:path";

export function readText(p) {
  return fs.readFileSync(p, "utf8");
}

export function writeText(p, s) {
  fs.writeFileSync(p, s, "utf8");
}

export function toPosix(p) {
  return p.split(path.sep).join("/");
}

export function relFromRoot(root, file) {
  return toPosix(path.relative(root, file));
}

export function escapeHtmlText(s) {
  return String(s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function escapeAttr(s) {
  return String(s)
    .replace(/&/g, "&amp;")
    .replace(/"/g, "&quot;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function unescapeAttr(s) {
  return String(s)
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&amp;/g, "&");
}

export function applySplices(src, splices) {
  const sorted = [...splices].sort(
    (a, b) => b.pos - a.pos || (b.del || 0) - (a.del || 0),
  );
  let out = src;
  for (const s of sorted) {
    out = out.slice(0, s.pos) + s.text + out.slice(s.pos + (s.del || 0));
  }
  return out;
}

export function lineIndentAt(src, pos) {
  const lineStart = src.lastIndexOf("\n", pos - 1) + 1;
  const line = src.slice(lineStart, pos);
  const m = /^[ \t]*/.exec(line);
  return m ? m[0] : "";
}

export function indentBlock(html, indent) {
  const lines = String(html).replace(/\r\n/g, "\n").split("\n");
  return lines
    .map((l, i) => (i === 0 ? l : l.trim() ? indent + l : l))
    .join("\n");
}

// Finds the '>' that closes a tag starting at `start` (index of '<').
// Returns { end, selfClosing } where `end` is index of '>' (or -1).
export function findTagEnd(src, start) {
  let quote = null;
  for (let i = start + 1; i < src.length; i++) {
    const ch = src[i];
    if (quote) {
      if (ch === quote) quote = null;
      continue;
    }
    if (ch === '"' || ch === "'" || ch === "`") {
      quote = ch;
      continue;
    }
    if (ch === ">") {
      let j = i - 1;
      while (j > start && /\s/.test(src[j])) j--;
      return { end: i, selfClosing: src[j] === "/" };
    }
  }
  return { end: -1, selfClosing: false };
}

// Splits an inline style string into ordered [prop, value] pairs.
export function parseStyle(style) {
  const out = [];
  if (!style) return out;
  let depth = 0;
  let quote = null;
  let cur = "";
  const push = () => {
    const idx = cur.indexOf(":");
    if (idx > 0) {
      const prop = cur.slice(0, idx).trim();
      const val = cur.slice(idx + 1).trim();
      if (prop) out.push([prop, val]);
    }
    cur = "";
  };
  for (const ch of style) {
    if (quote) {
      cur += ch;
      if (ch === quote) quote = null;
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      cur += ch;
      continue;
    }
    if (ch === "(") depth++;
    if (ch === ")") depth = Math.max(0, depth - 1);
    if (ch === ";" && depth === 0) {
      push();
      continue;
    }
    cur += ch;
  }
  push();
  return out;
}

export function setStyleProp(style, prop, value) {
  const pairs = parseStyle(style);
  const norm = prop.trim();
  const idx = pairs.findIndex(([p]) => p.toLowerCase() === norm.toLowerCase());
  if (!value) {
    if (idx >= 0) pairs.splice(idx, 1);
  } else if (idx >= 0) {
    pairs[idx] = [pairs[idx][0], value];
  } else {
    pairs.push([norm, value]);
  }
  return pairs.map(([p, v]) => `${p}: ${v};`).join(" ");
}

export function cssPropToCamel(prop) {
  if (prop.startsWith("--")) return prop;
  return prop.replace(/-([a-z])/g, (_, c) => c.toUpperCase());
}

export function cssPropToKebab(prop) {
  if (prop.startsWith("--")) return prop;
  return prop.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
}

const VOID_TAGS = new Set([
  "area",
  "base",
  "br",
  "col",
  "embed",
  "hr",
  "img",
  "input",
  "link",
  "meta",
  "param",
  "source",
  "track",
  "wbr",
]);

// Converts an HTML snippet to JSX-compatible markup.
export function htmlToJsx(html) {
  const s = String(html);
  const tagRe = /<\/?([A-Za-z][A-Za-z0-9:-]*)((?:\s+[^<>]*?)?)(\/?)>/g;
  return s.replace(tagRe, (m, tag, attrs, selfClose, offset) => {
    const lower = tag.toLowerCase();
    const closing = m.startsWith("</");
    if (closing) return `</${tag}>`;
    const map = {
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
      accesskey: "accessKey",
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
    let outAttrs = attrs || "";
    // attribute renames and style conversion
    outAttrs = outAttrs.replace(
      /(\s)([A-Za-z_:][-A-Za-z0-9_:.]*)(\s*=\s*)("[^"]*"|'[^']*')?/g,
      (am, sp, name, eq, val) => {
        const lname = name.toLowerCase();
        if (lname === "style" && val) {
          const raw = val.slice(1, -1);
          const pairs = parseStyle(raw);
          const entries = pairs.map(([p, v]) => {
            const key = cssPropToCamel(p);
            const keyOut = /^[A-Za-z_$][\w$]*$/.test(key)
              ? key
              : JSON.stringify(key);
            const num = /^-?\d+(\.\d+)?$/.test(v) ? v : null;
            const valOut =
              num !== null &&
              !/^(0|line-height|opacity|z-index|font-weight|flex|order|zoom|scale|columns|column-count|fill-opacity|stroke-opacity)$/.test(
                p,
              )
                ? num
                : JSON.stringify(v);
            return `${keyOut}: ${valOut}`;
          });
          return `${sp}style={{ ${entries.join(", ")} }}`;
        }
        if (lname === "style" && !val) return "";
        const mapped =
          map[lname] ||
          (lname.startsWith("data-") || lname.startsWith("aria-")
            ? lname
            : name);
        if (val === undefined) return `${sp}${mapped}`;
        return `${sp}${mapped}${eq}${val}`;
      },
    );
    if (VOID_TAGS.has(lower) || selfClose) {
      return `<${tag}${outAttrs} />`;
    }
    return `<${tag}${outAttrs}>`;
  });
}

export function lineRangeForRemoval(src, start, end) {
  // Expands [start, end) to full lines when the node occupies whole lines.
  let s = start;
  let e = end;
  let i = s - 1;
  while (i >= 0 && (src[i] === " " || src[i] === "\t")) i--;
  if (i >= 0 && src[i] === "\n") {
    let j = e;
    while (j < src.length && (src[j] === " " || src[j] === "\t")) j++;
    if (j < src.length && src[j] === "\r") j++;
    if (j < src.length && src[j] === "\n") {
      s = i + 1;
      // remove preceding indentation too
      while (s > 0 && (src[s - 1] === " " || src[s - 1] === "\t")) s--;
      if (s > 0 && src[s - 1] === "\n") s = s;
      e = j + 1;
      return [s, e];
    }
  }
  // inline: also swallow trailing spaces
  while (e < src.length && (src[e] === " " || src[e] === "\t")) e++;
  return [s, e];
}

export function ok(file, message, extra = {}) {
  return { ok: true, file, message: message || "", ...extra };
}

export function fail(file, message) {
  return { ok: false, file: file || "", message };
}
