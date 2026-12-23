import fs from "node:fs";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { handleVue } from "./ops-vue.mjs";
import { handleJsx } from "./ops-jsx.mjs";
import { handleHtml } from "./ops-html.mjs";
import { handleImperative, isJsxElementAt } from "./ops-imperative.mjs";
import { handleCss } from "./ops-css.mjs";
import { fail } from "./util.mjs";

function readStdin() {
  return new Promise((resolve, reject) => {
    let data = "";
    process.stdin.setEncoding("utf8");
    process.stdin.on("data", (c) => {
      data += c;
    });
    process.stdin.on("end", () => resolve(data));
    process.stdin.on("error", reject);
  });
}

function normalizeEol(original, out) {
  const crlf = original.includes("\r\n");
  if (crlf) return out.replace(/\r?\n/g, "\r\n");
  return out;
}

function runTypeCheck(root, timeoutMs = 25000) {
  const binDir = path.join(root, "node_modules", ".bin");
  const candidates = ["vue-tsc.cmd", "vue-tsc", "tsc.cmd", "tsc"];
  let bin = null;
  for (const c of candidates) {
    const p = path.join(binDir, c);
    if (fs.existsSync(p)) {
      bin = p;
      break;
    }
  }
  if (!bin)
    return {
      skipped: true,
      ok: true,
      output:
        "Проверка типов пропущена: не найден vue-tsc/tsc в node_modules/.bin",
    };
  let res;
  if (process.platform === "win32" && bin.endsWith(".cmd")) {
    res = spawnSync("cmd.exe", ["/d", "/s", "/c", `"${bin}" --noEmit`], {
      cwd: root,
      encoding: "utf8",
      timeout: timeoutMs,
      windowsHide: true,
    });
  } else {
    res = spawnSync(bin, ["--noEmit"], {
      cwd: root,
      encoding: "utf8",
      timeout: timeoutMs,
    });
  }
  const output = `${res.stdout || ""}\n${res.stderr || ""}`.trim();
  if (res.error)
    return {
      skipped: false,
      ok: false,
      output: String(res.error.message || res.error),
    };
  return { skipped: false, ok: res.status === 0, output: output.slice(-2000) };
}

async function main() {
  const raw = await readStdin();
  let req;
  try {
    req = JSON.parse(raw);
  } catch (e) {
    process.stdout.write(
      JSON.stringify(fail("", "Некорректный JSON запроса: " + e.message)),
    );
    return;
  }
  const root = path.resolve(req.root || "");
  const relFile = String(req.file || "").replace(/\\/g, "/");
  const absFile = path.join(root, relFile);
  let src;
  try {
    src = fs.readFileSync(absFile, "utf8");
  } catch (e) {
    process.stdout.write(
      JSON.stringify(
        fail(relFile, `Не удалось прочитать ${relFile}: ${e.message}`),
      ),
    );
    return;
  }

  const ext = path.extname(relFile).toLowerCase();
  const ctx = { root };
  let res;
  let imperative = false;
  try {
    if (ext === ".vue") {
      res = handleVue(req, src, ctx);
    } else if (ext === ".css") {
      res = handleCss(req, src, ctx);
    } else if (ext === ".html" || ext === ".htm") {
      res = handleHtml(req, src, ctx);
    } else if (
      ext === ".tsx" ||
      ext === ".jsx" ||
      ext === ".ts" ||
      ext === ".js" ||
      ext === ".mts" ||
      ext === ".mjs"
    ) {
      const offset = Number(
        String(req.id || "")
          .split(":")
          .pop(),
      );
      if (
        (ext === ".tsx" || ext === ".jsx") &&
        isJsxElementAt(src, relFile, offset)
      ) {
        res = handleJsx(req, src, ctx);
      } else {
        imperative = true;
        res = handleImperative(req, src, ctx);
      }
    } else {
      res = fail(relFile, `Тип файла ${ext} не поддерживается`);
    }
  } catch (e) {
    res = fail(
      relFile,
      "Ошибка движка: " +
        (e && e.stack
          ? e.stack.split("\n").slice(0, 3).join(" | ")
          : String(e)),
    );
  }

  if (res && res.result === undefined && res.ok !== undefined) {
    res = { result: res };
  }
  if (res && res.result && res.result.ok && res.out !== undefined) {
    try {
      const finalText = normalizeEol(src, res.out);
      fs.writeFileSync(absFile, finalText, "utf8");
      for (const f of res.files || []) {
        const p = path.join(root, f.file);
        fs.mkdirSync(path.dirname(p), { recursive: true });
        fs.writeFileSync(p, f.content, "utf8");
      }
      if (imperative) {
        res.result.typeCheck = runTypeCheck(root);
      }
      res.result.files = (res.files || []).map((f) => f.file);
      if (res.createdComponent)
        res.result.createdComponent = res.createdComponent;
    } catch (e) {
      res.result = fail(relFile, "Не удалось записать файл: " + e.message);
    }
  }
  const out =
    res && res.result ? res.result : fail(relFile, "Пустой результат");
  process.stdout.write(JSON.stringify(out));
}

main().catch((e) => {
  process.stdout.write(
    JSON.stringify(
      fail("", "Ошибка CLI: " + (e && e.message ? e.message : String(e))),
    ),
  );
});
