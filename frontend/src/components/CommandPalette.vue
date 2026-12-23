<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import Icon from "./Icon.vue";
import { CATALOG } from "../catalog";
import {
  state,
  navigateToScreen,
  setWindow,
  addElement,
  insertCatalogItem,
  setText,
  pushToast,
  pickAndOpenProject,
  reloadPreview,
  setMode,
  applyTheme,
  undo,
  redo,
  duplicateSelected,
  hideSelected,
  removeSelected,
  launchRealApp,
  openAndroidModal,
  runIssues,
  loadBackups,
  openPreviewInBrowser,
  copyPreviewURL,
  setShowBoxModel,
} from "../store";

interface Cmd {
  id: string;
  kind: string;
  title: string;
  hint?: string;
  run: () => void | Promise<void>;
}

const query = ref("");
const index = ref(0);
const inputEl = ref<HTMLInputElement | null>(null);
const listEl = ref<HTMLElement | null>(null);

const LOREM =
  "lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore magna aliqua enim ad minim veniam quis nostrud exercitation ullamco laboris nisi aliquip ex ea commodo consequat duis aute irure in reprehenderit voluptate velit esse cillum eu fugiat nulla pariatur excepteur sint occaecat cupidatat non proident sunt culpa qui officia deserunt mollit anim id est laborum".split(
    " ",
  );

const VOID_TAGS = new Set([
  "img",
  "input",
  "br",
  "hr",
  "meta",
  "link",
  "area",
  "base",
  "col",
  "embed",
  "param",
  "track",
  "wbr",
]);

function emmetNode(spec: string, inner: string): string {
  let s = spec.trim();
  if (!s) return "";
  let rep = 1;
  const star = /\*(\d+)$/.exec(s);
  if (star) {
    rep = Math.max(1, Math.min(30, Number(star[1])));
    s = s.slice(0, star.index);
  }
  const m = /^([a-zA-Z][\w-]*)?((?:[#.][\w-]+)*)$/.exec(s);
  if (!m) return "";
  const tag = m[1] || "div";
  const rest = m[2] || "";
  let id = "";
  const classes: string[] = [];
  const re = /([#.])([\w-]+)/g;
  let mm: RegExpExecArray | null;
  while ((mm = re.exec(rest))) {
    if (mm[1] === "#") id = mm[2];
    else classes.push(mm[2]);
  }
  let open = tag;
  if (id) open += ` id="${id}"`;
  if (classes.length) open += ` class="${classes.join(" ")}"`;
  const single = VOID_TAGS.has(tag.toLowerCase())
    ? `<${open} />`
    : `<${open}>${inner}</${tag}>`;
  return Array.from({ length: rep }, () => single).join("");
}

function buildEmmet(expr: string): string {
  const levels = expr
    .split(">")
    .map((s) => s.trim())
    .filter(Boolean);
  if (!levels.length) return "";
  let inner = "";
  for (let i = levels.length - 1; i >= 0; i--) {
    const siblings = levels[i]
      .split("+")
      .map((s) => s.trim())
      .filter(Boolean);
    inner = siblings.map((s) => emmetNode(s, inner)).join("");
  }
  return inner;
}

function baseActions(): Cmd[] {
  const cmds: Cmd[] = [
    {
      id: "act-open",
      kind: "действие",
      title: "Открыть проект…",
      run: () => pickAndOpenProject(),
    },
    {
      id: "act-reload",
      kind: "действие",
      title: "Обновить превью",
      run: () => reloadPreview(),
    },
    {
      id: "act-mode-select",
      kind: "режим",
      title: "Режим: Выбор элемента",
      run: () => setMode("select"),
    },
    {
      id: "act-mode-interact",
      kind: "режим",
      title: "Режим: Взаимодействие с приложением",
      run: () => setMode("interact"),
    },
    {
      id: "act-theme",
      kind: "действие",
      title: "Переключить тему (тёмная / светлая)",
      run: () => applyTheme(state.theme === "dark" ? "light" : "dark"),
    },
    {
      id: "act-undo",
      kind: "действие",
      title: "Отменить (Ctrl+Z)",
      run: () => undo(),
    },
    {
      id: "act-redo",
      kind: "действие",
      title: "Повторить (Ctrl+Y)",
      run: () => redo(),
    },
    {
      id: "act-dup",
      kind: "элемент",
      title: "Дублировать выбранный элемент (Ctrl+D)",
      run: () => duplicateSelected(),
    },
    {
      id: "act-hide",
      kind: "элемент",
      title: "Скрыть выбранный элемент",
      run: () => hideSelected(),
    },
    {
      id: "act-del",
      kind: "элемент",
      title: "Удалить выбранный элемент (Delete)",
      run: () => removeSelected(),
    },
    {
      id: "act-browser",
      kind: "превью",
      title: "Открыть превью в браузере",
      run: () => openPreviewInBrowser(),
    },
    {
      id: "act-copyurl",
      kind: "превью",
      title: "Скопировать URL превью",
      run: () => copyPreviewURL(),
    },
    {
      id: "act-boxmodel",
      kind: "превью",
      title: state.showBoxModel
        ? "Выключить подсветку box-model при наведении"
        : "Включить подсветку box-model при наведении",
      run: () => setShowBoxModel(!state.showBoxModel),
    },
    {
      id: "act-issues",
      kind: "проверка",
      title: "Проверка экрана (аудиты)",
      run: () => runIssues(),
    },
    {
      id: "act-backups",
      kind: "действие",
      title: "Бэкапы проекта…",
      run: () => loadBackups(),
    },
    {
      id: "act-shortcuts",
      kind: "справка",
      title: "Горячие клавиши и приёмы (?)",
      run: () => {
        state.shortcutsOpen = true;
      },
    },
    {
      id: "act-launch",
      kind: "запуск",
      title: "Запустить приложение",
      run: () => launchRealApp(),
    },
    {
      id: "act-android",
      kind: "запуск",
      title: "Запустить на Android…",
      run: () => openAndroidModal(),
    },
  ];
  return cmds;
}

const commands = computed<Cmd[]>(() => {
  const q = query.value.trim();
  const lower = q.toLowerCase();
  const out: Cmd[] = [];

  if (lower.startsWith("add ")) {
    const expr = q.slice(4).trim();
    const html = buildEmmet(expr);
    if (html) {
      out.push({
        id: "dyn-add",
        kind: "вставить",
        title: "add " + expr,
        hint: html.length > 90 ? html.slice(0, 90) + "…" : html,
        run: async () => {
          const ok = await addElement(html);
          if (ok) pushToast("success", "HTML вставлен: " + expr);
        },
      });
    }
  }
  if (/^lorem\b/i.test(lower)) {
    const m = /^lorem\s*(\d+)?/i.exec(lower);
    const n = Math.max(1, Math.min(200, m && m[1] ? Number(m[1]) : 30));
    const text = Array.from(
      { length: n },
      (_, i) => LOREM[i % LOREM.length],
    ).join(" ");
    out.push({
      id: "dyn-lorem",
      kind: "вставить",
      title: "lorem " + n,
      hint: text.slice(0, 90) + "…",
      run: async () => {
        const el = state.selected;
        if (!el) {
          pushToast("warning", "Выберите элемент для вставки текста");
          return;
        }
        if (el.hasElementChildren) {
          pushToast(
            "warning",
            "У элемента есть дочерние элементы — выберите элемент без вложенных тегов",
          );
          return;
        }
        await setText(text);
      },
    });
  }

  const tokens = lower.split(/\s+/).filter(Boolean);
  const matches = (c: Cmd) => {
    if (!tokens.length) return true;
    const hay = (c.title + " " + (c.hint || "") + " " + c.kind).toLowerCase();
    return tokens.every((t) => hay.includes(t));
  };

  if (state.project) {
    for (const s of state.project.screens || []) {
      out.push({
        id: "screen-" + s.path,
        kind: "экран",
        title: "Экран: " + s.label,
        hint: s.path,
        run: () => navigateToScreen(s.path),
      });
    }
    for (const w of state.project.windows || []) {
      out.push({
        id: "win-" + w.name,
        kind: "окно",
        title: "Окно: " + (w.title || w.name),
        hint: w.name,
        run: () => setWindow(w.name),
      });
    }
  }
  out.push(...baseActions().filter(matches));

  if (
    lower.length >= 2 &&
    !lower.startsWith("add ") &&
    !lower.startsWith("lorem")
  ) {
    let count = 0;
    for (const item of CATALOG) {
      const hay = (
        item.name +
        " " +
        item.category +
        " " +
        (item.keywords || "") +
        " " +
        item.library
      ).toLowerCase();
      if (tokens.every((t) => hay.includes(t))) {
        out.push({
          id: "comp-" + item.id,
          kind: "компонент",
          title: "Вставить: " + item.name,
          hint: item.library + " · " + item.category,
          run: async () => {
            await insertCatalogItem({
              library: item.library,
              html: item.html,
              name: item.name,
            });
          },
        });
        count++;
        if (count >= 10) break;
      }
    }
  }
  return out.slice(0, 80);
});

watch(commands, () => {
  index.value = 0;
});

function close() {
  state.paletteOpen = false;
  query.value = "";
}

function execute(c: Cmd | undefined) {
  if (!c) return;
  close();
  void Promise.resolve(c.run()).catch((e) =>
    pushToast("error", String(e?.message || e)),
  );
}

function onKey(e: KeyboardEvent) {
  const list = commands.value;
  if (e.key === "ArrowDown") {
    e.preventDefault();
    if (list.length) index.value = (index.value + 1) % list.length;
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    if (list.length)
      index.value = (index.value - 1 + list.length) % list.length;
  } else if (e.key === "Enter") {
    e.preventDefault();
    execute(list[index.value]);
  } else if (e.key === "Escape") {
    e.preventDefault();
    e.stopPropagation();
    close();
  }
  nextTick(() => {
    const el = listEl.value?.querySelector(
      ".cp-item.active",
    ) as HTMLElement | null;
    el?.scrollIntoView({ block: "nearest" });
  });
}

onMounted(() => {
  void nextTick(() => inputEl.value?.focus());
});
</script>

<template>
  <div class="modal-backdrop palette-backdrop" @click.self="close">
    <div class="palette" role="dialog" aria-label="Палитра команд">
      <div class="pal-head">
        <Icon name="terminal" :size="15" />
        <input
          ref="inputEl"
          v-model="query"
          class="pal-input"
          placeholder="Команда, экран, компонент, add div.card>h3+p, lorem 25…"
          spellcheck="false"
          @keydown="onKey"
        />
        <span class="pal-kbd mono">Esc</span>
      </div>
      <div ref="listEl" class="pal-list">
        <div v-if="!commands.length" class="pal-empty">Ничего не найдено</div>
        <button
          v-for="(c, i) in commands"
          :key="c.id"
          class="pal-item"
          :class="{ active: i === index }"
          @mouseenter="index = i"
          @click="execute(c)"
        >
          <span class="pal-kind">{{ c.kind }}</span>
          <span class="pal-title">{{ c.title }}</span>
          <span v-if="c.hint" class="pal-hint mono">{{ c.hint }}</span>
        </button>
      </div>
      <div class="pal-foot">
        <span><b>↑↓</b> выбор</span>
        <span><b>Enter</b> выполнить</span>
        <span><b>Esc</b> закрыть</span>
        <span class="spacer"></span>
        <span><b>Ctrl+P</b> палитра команд</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.palette-backdrop {
  align-items: flex-start;
  padding-top: 9vh;
}

.palette {
  width: min(620px, calc(100vw - 32px));
  max-height: 72vh;
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--bg-panel);
  box-shadow: 0 18px 50px rgba(0, 0, 0, 0.55);
  overflow: hidden;
}

.pal-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 11px;
  border-bottom: 1px solid var(--border);
  color: var(--text-dim);
  flex: none;
}

.pal-input {
  flex: 1;
  min-width: 0;
  height: 28px;
  border: none;
  background: transparent;
  color: var(--text);
  font-size: 13px;
  outline: none;
}

.pal-input::placeholder {
  color: var(--text-faint);
}

.pal-kbd {
  font-size: 9.5px;
  color: var(--text-faint);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 1px 4px;
}

.pal-list {
  flex: 1;
  min-height: 60px;
  overflow: auto;
  padding: 5px;
}

.pal-empty {
  padding: 18px 10px;
  text-align: center;
  font-size: 12px;
  color: var(--text-faint);
}

.pal-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text);
  text-align: left;
  font-size: 12px;
}

.pal-item.active {
  background: var(--accent-soft);
}

.pal-kind {
  flex: none;
  font-size: 9.5px;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--bg-elevated);
  color: var(--text-faint);
  border: 1px solid var(--border);
  min-width: 62px;
  text-align: center;
}

.pal-item.active .pal-kind {
  color: var(--accent);
  border-color: var(--accent);
}

.pal-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pal-hint {
  flex: none;
  max-width: 46%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10px;
  color: var(--text-faint);
}

.pal-foot {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 6px 11px;
  border-top: 1px solid var(--border);
  font-size: 10.5px;
  color: var(--text-faint);
  flex: none;
}

.pal-foot b {
  color: var(--text-dim);
  font-weight: 600;
}
</style>
