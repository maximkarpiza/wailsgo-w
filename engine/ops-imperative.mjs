import path from "node:path";
import { parseJS, walkAst } from "./ops-jsx.mjs";
import { applySplices, lineIndentAt, ok, fail } from "./util.mjs";

function findCreateCall(ast, offset) {
  let found = null;
  let parent = null;
  walkAst(ast, null, (n, p) => {
    if (found) return false;
    if (
      n.type === "CallExpression" &&
      n.start === offset &&
      n.callee &&
      n.callee.type === "MemberExpression" &&
      n.callee.object &&
      n.callee.object.type === "Identifier" &&
      n.callee.object.name === "document" &&
      n.callee.property &&
      (n.callee.property.name === "createElement" ||
        n.callee.property.name === "createElementNS")
    ) {
      found = n;
      parent = p;
      return false;
    }
  });
  if (!found) return null;
  // build parent map
  const parents = new Map();
  walkAst(ast, null, (n, p) => {
    if (n && n.type) parents.set(n, p);
  });
  return { call: found, parents };
}

function enclosingStatement(call, parents) {
  let cur = call;
  while (cur) {
    const p = parents.get(cur);
    if (!p) return null;
    if (p.type === "VariableDeclarator" && p.init === cur) {
      // climb to VariableDeclaration
      let d = p;
      while (
        parents.get(d) &&
        parents.get(d).type !== "Program" &&
        !/Statement$/.test(parents.get(d).type) &&
        parents.get(d).type !== "VariableDeclaration"
      )
        d = parents.get(d);
      const decl =
        parents.get(p) && parents.get(p).type === "VariableDeclaration"
          ? parents.get(p)
          : null;
      return {
        stmt: decl || p,
        varName: p.id && p.id.type === "Identifier" ? p.id.name : null,
      };
    }
    if (p.type === "AssignmentExpression" && p.right === cur) {
      let s = p;
      while (parents.get(s) && !/Statement$/.test(parents.get(s).type))
        s = parents.get(s);
      const stmt =
        parents.get(s) && /Statement$/.test(parents.get(s).type)
          ? parents.get(s)
          : s;
      const left = p.left;
      return { stmt, varName: left ? null : null, leftNode: left };
    }
    if (/Statement$/.test(p.type)) {
      return { stmt: p, varName: null };
    }
    cur = p;
  }
  return null;
}

function resolveTarget(callInfo, src) {
  const { call, parents } = callInfo;
  const info = enclosingStatement(call, parents);
  if (!info) return { error: "Не найдено объемлющее выражение для элемента" };
  if (info.leftNode) {
    return {
      stmt: info.stmt,
      varExpr: src.slice(info.leftNode.start, info.leftNode.end),
    };
  }
  if (info.varName) return { stmt: info.stmt, varExpr: info.varName };
  return {
    error:
      "Элемент создаётся без переменной (например, сразу передаётся в appendChild) — операция недоступна",
  };
}

function insertAfterStmt(src, stmt, code) {
  let pos = stmt.end;
  if (src[pos] === ";") pos++;
  const indent = lineIndentAt(src, stmt.start);
  return { pos, text: `\n${indent}${code}` };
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

function importSplice(src, ast, fileRel, importInfo) {
  const names = (importInfo.names || []).filter(Boolean);
  if (!names.length) return null;
  if (names.every((n) => new RegExp(`\\b${n}\\b`).test(src))) return null;
  const spec = relImport(fileRel, importInfo.path);
  let lastImport = null;
  for (const n of ast.program.body)
    if (n.type === "ImportDeclaration") lastImport = n;
  if (lastImport)
    return {
      pos: lastImport.end,
      text: `\nimport { ${names.join(", ")} } from '${spec}';`,
    };
  return { pos: 0, text: `import { ${names.join(", ")} } from '${spec}';\n` };
}

export function handleImperative(req, src, ctx) {
  const { file, op, id } = req;
  let ast;
  try {
    ast = parseJS(src, file);
  } catch (e) {
    return fail(file, "Ошибка разбора TS/JS: " + e.message);
  }
  const offset = Number(String(id).split(":").pop());
  const callInfo = findCreateCall(ast, offset);
  if (!callInfo)
    return fail(
      file,
      `Вызов createElement по смещению ${offset} не найден в ${file}`,
    );
  const target = resolveTarget(callInfo, src);
  if (target.error) return fail(file, target.error);
  const v = target.varExpr;

  if (op === "setText") {
    return {
      result: ok(file, "Текст обновлён"),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          target.stmt,
          `${v}.textContent = ${JSON.stringify(req.value ?? "")};`,
        ),
      ]),
    };
  }
  if (op === "setAttr") {
    if (!req.name) return fail(file, "Не указано имя атрибута");
    return {
      result: ok(file, `Атрибут ${req.name} обновлён`),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          target.stmt,
          `${v}.setAttribute(${JSON.stringify(req.name)}, ${JSON.stringify(req.value ?? "")});`,
        ),
      ]),
    };
  }
  if (op === "removeAttr") {
    return {
      result: ok(file, `Атрибут ${req.name} удалён`),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          target.stmt,
          `${v}.removeAttribute(${JSON.stringify(req.name)});`,
        ),
      ]),
    };
  }
  if (op === "setStyle") {
    return {
      result: ok(file, `Стиль ${req.name} обновлён`),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          target.stmt,
          `${v}.style.setProperty(${JSON.stringify(req.name)}, ${JSON.stringify(req.value ?? "")});`,
        ),
      ]),
    };
  }
  if (op === "addElement") {
    const map = {
      append: "beforeend",
      prepend: "afterbegin",
      before: "beforebegin",
      after: "afterend",
    };
    const adj = map[req.position || "append"] || "beforeend";
    return {
      result: ok(file, "Элемент добавлен"),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          target.stmt,
          `${v}.insertAdjacentHTML(${JSON.stringify(adj)}, ${JSON.stringify(req.html || "")});`,
        ),
      ]),
    };
  }
  if (op === "duplicateElement") {
    return {
      result: ok(file, "Элемент продублирован"),
      out: applySplices(src, [
        insertAfterStmt(src, target.stmt, `${v}.after(${v}.cloneNode(true));`),
      ]),
    };
  }
  if (op === "removeElement") {
    return {
      result: ok(file, "Элемент удалён"),
      out: applySplices(src, [
        insertAfterStmt(src, target.stmt, `${v}.remove();`),
      ]),
    };
  }
  if (op === "moveElement") {
    const toff = Number(String(req.targetId).split(":").pop());
    const tinfo = findCreateCall(ast, toff);
    if (!tinfo) return fail(file, `Целевой элемент ${req.targetId} не найден`);
    const tt = resolveTarget(tinfo, src);
    if (tt.error) return fail(file, "Целевой элемент: " + tt.error);
    const map = {
      append: "beforeend",
      prepend: "afterbegin",
      before: "beforebegin",
      after: "afterend",
    };
    const adj = map[req.position || "append"] || "beforeend";
    return {
      result: ok(file, "Элемент перемещён"),
      out: applySplices(src, [
        insertAfterStmt(
          src,
          tt.stmt,
          `${tt.varExpr}.insertAdjacentElement(${JSON.stringify(adj)}, ${v});`,
        ),
      ]),
    };
  }
  if (op === "bindEvent") {
    if (!req.event || !req.call)
      return fail(file, "Не указаны событие или вызов");
    const splices = [
      insertAfterStmt(
        src,
        target.stmt,
        `${v}.addEventListener(${JSON.stringify(req.event)}, (event) => { ${req.call}; });`,
      ),
    ];
    if (req.importInfo) {
      const imp = importSplice(src, ast, file, req.importInfo);
      if (imp) splices.push(imp);
    }
    return {
      result: ok(file, `Событие ${req.event} привязано`),
      out: applySplices(src, splices),
    };
  }
  if (op === "createComponent") {
    return fail(file, "Создание компонентов доступно для Vue и React проектов");
  }
  return fail(file, `Операция ${op} не поддерживается для императивного DOM`);
}

export function isJsxElementAt(src, file, offset) {
  try {
    const ast = parseJS(src, file);
    let found = false;
    walkAst(ast, null, (n) => {
      if (found) return false;
      if (
        n.type === "JSXElement" &&
        n.openingElement &&
        n.openingElement.start === offset
      ) {
        found = true;
        return false;
      }
    });
    return found;
  } catch {
    return false;
  }
}
