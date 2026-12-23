<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import Icon from "./Icon.vue";
import TreeNodeItem from "./TreeNodeItem.vue";
import type { TreeNode } from "../types";
import {
  state,
  refreshTree,
  reloadPreview,
  selectById,
  requestFromPreview,
  copyText,
  duplicateSelected,
  removeSelected,
  toggleHidden,
} from "../store";

const query = ref("");
const localMatchIds = ref<Set<string>>(new Set());
const selectorMatchIds = ref<Set<string>>(new Set());
const searching = ref(false);
const menu = ref<{
  x: number;
  y: number;
  node: TreeNode;
  parent: TreeNode | null;
} | null>(null);
let searchTimer: number | undefined;
let searchSeq = 0;

const filterActive = computed(() => query.value.trim().length > 0);

const matchIds = computed(() => {
  const s = new Set<string>();
  for (const id of localMatchIds.value) s.add(id);
  for (const id of selectorMatchIds.value) s.add(id);
  return s;
});

function walk(
  node: TreeNode | null,
  cb: (n: TreeNode, parent: TreeNode | null) => void,
  parent: TreeNode | null = null,
) {
  if (!node) return;
  cb(node, parent);
  for (const c of node.children || []) walk(c, cb, node);
}

function findParent(root: TreeNode | null, id: string): TreeNode | null {
  let found: TreeNode | null = null;
  walk(root, (n, p) => {
    if (n.id === id) found = p;
  });
  return found;
}

function textMatch(node: TreeNode, q: string): boolean {
  const hay = [node.label, node.tag, node.text || "", node.id]
    .join(" ")
    .toLowerCase();
  return hay.includes(q);
}

function runLocalSearch(q: string) {
  const lower = q.toLowerCase();
  const set = new Set<string>();
  walk(state.tree, (n) => {
    if (textMatch(n, lower)) set.add(n.id);
  });
  localMatchIds.value = set;
}

async function runSearch() {
  const q = query.value.trim();
  const seq = ++searchSeq;
  if (!q) {
    localMatchIds.value = new Set();
    selectorMatchIds.value = new Set();
    searching.value = false;
    return;
  }
  runLocalSearch(q);
  selectorMatchIds.value = new Set();
  const looksLikeSelector = /[.#[\]>+~:*]/.test(q) || /\s/.test(q);
  if (looksLikeSelector) {
    searching.value = true;
    try {
      const ids = await requestFromPreview<string[]>(
        "querySelectorAll",
        { selector: q },
        2000,
      );
      if (seq === searchSeq && Array.isArray(ids))
        selectorMatchIds.value = new Set(ids.filter(Boolean));
    } catch {
      /* invalid selector or preview not ready — ignore */
    } finally {
      if (seq === searchSeq) searching.value = false;
    }
  }
}

watch(query, () => {
  if (searchTimer !== undefined) window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => {
    searchTimer = undefined;
    void runSearch();
  }, 260);
});

watch(
  () => state.tree,
  () => {
    if (filterActive.value) {
      runLocalSearch(query.value.trim());
    }
  },
);

const filterIds = computed(() => {
  if (!filterActive.value) return null;
  const keep = new Set<string>();
  const matches = matchIds.value;
  function collect(node: TreeNode): boolean {
    let hit = matches.has(node.id);
    for (const c of node.children || []) {
      if (collect(c)) hit = true;
    }
    if (hit) keep.add(node.id);
    return hit;
  }
  if (state.tree) collect(state.tree);
  return keep;
});

const matchCount = computed(() => matchIds.value.size);

function clearSearch() {
  query.value = "";
}

function onNodeMenu(ev: MouseEvent, node: TreeNode) {
  menu.value = {
    x: ev.clientX,
    y: ev.clientY,
    node,
    parent: findParent(state.tree, node.id),
  };
}

function closeMenu() {
  menu.value = null;
}

async function copyHtml() {
  const m = menu.value;
  if (!m) return;
  closeMenu();
  try {
    const html = await requestFromPreview<string>(
      "getOuterHTML",
      { id: m.node.id },
      2000,
    );
    if (typeof html === "string")
      void copyText(html, "HTML элемента скопирован");
  } catch (e) {
    void copyText("", "");
  }
}

async function copySelector() {
  const m = menu.value;
  if (!m) return;
  closeMenu();
  try {
    const sel = await requestFromPreview<string>(
      "getSelector",
      { id: m.node.id },
      2000,
    );
    if (typeof sel === "string")
      void copyText(sel, "Селектор скопирован: " + sel);
  } catch {
    /* ignore */
  }
}

function menuParent() {
  const m = menu.value;
  if (!m || !m.parent) return;
  closeMenu();
  selectById(m.parent.id);
}

function menuDuplicate() {
  const m = menu.value;
  if (!m) return;
  closeMenu();
  selectById(m.node.id);
  void duplicateSelected();
}

function menuToggleHidden() {
  const m = menu.value;
  if (!m) return;
  closeMenu();
  void toggleHidden(m.node.id, !m.node.hidden);
}

function menuDelete() {
  const m = menu.value;
  if (!m) return;
  closeMenu();
  selectById(m.node.id);
  void removeSelected();
}

const menuStyle = computed(() => {
  const m = menu.value;
  if (!m) return {};
  return {
    left: Math.min(m.x, window.innerWidth - 220) + "px",
    top: Math.min(m.y, window.innerHeight - 250) + "px",
  };
});

function onDocClick() {
  if (menu.value) closeMenu();
}

onMounted(() => {
  window.addEventListener("mousedown", onDocClick, true);
});
onBeforeUnmount(() => {
  window.removeEventListener("mousedown", onDocClick, true);
  if (searchTimer !== undefined) window.clearTimeout(searchTimer);
});
</script>

<template>
  <div class="side-panel">
    <div class="panel-head">
      <span class="panel-title">Дерево слоёв</span>
      <span class="spacer"></span>
      <button class="icon-btn" title="Обновить дерево" @click="refreshTree">
        <Icon name="refresh" :size="14" />
      </button>
      <button
        class="icon-btn"
        title="Перезагрузить превью"
        @click="reloadPreview"
      >
        <Icon name="play" :size="13" />
      </button>
    </div>

    <div class="layers-search">
      <Icon name="search" :size="13" class="ls-ico" />
      <input
        v-model="query"
        class="ls-input"
        placeholder="Поиск: тег, класс, текст, CSS-селектор…"
        title="Поиск по дереву: тег, класс, id, текст или CSS-селектор (например, img:not([alt]) или button.primary)"
        spellcheck="false"
        @keydown.esc="clearSearch"
      />
      <span v-if="searching" class="ls-spin"><span class="spin"></span></span>
      <button
        v-if="query"
        class="ls-clear"
        title="Очистить поиск"
        @click="clearSearch"
      >
        <Icon name="x" :size="11" />
      </button>
    </div>
    <div v-if="filterActive" class="layers-search-info">
      Найдено: <b>{{ matchCount }}</b>
      <span v-if="!matchCount && !searching"> — ничего не найдено</span>
    </div>

    <div class="panel-scroll layers-scroll">
      <TreeNodeItem
        v-if="state.tree && (!filterActive || filterIds?.size)"
        :node="state.tree"
        :depth="0"
        :filter-ids="filterIds"
        :match-ids="matchIds"
        :filter-active="filterActive"
        @menu="onNodeMenu"
      />
      <div v-else-if="!state.tree" class="empty-hint">
        Дерево элементов появится после загрузки превью.
      </div>
      <div v-else class="empty-hint">
        Ничего не найдено по запросу «{{ query.trim() }}».
      </div>
    </div>
    <div class="layers-foot">
      Перетаскивайте узлы, чтобы менять порядок и вложенность. Ctrl/Shift+клик —
      несколько элементов. ПКМ — меню действий.
    </div>

    <Teleport to="body">
      <div v-if="menu" class="tree-menu" :style="menuStyle" @mousedown.stop>
        <div class="tm-head mono">{{ menu.node.label }}</div>
        <button class="tm-item" :disabled="!menu.parent" @click="menuParent">
          <Icon name="arrowUp" :size="12" /> Выбрать родителя
        </button>
        <button class="tm-item" @click="menuDuplicate">
          <Icon name="copy" :size="12" /> Дублировать
        </button>
        <button class="tm-item" @click="menuToggleHidden">
          <Icon :name="menu.node.hidden ? 'eye' : 'eyeOff'" :size="12" />
          {{ menu.node.hidden ? "Показать" : "Скрыть" }}
        </button>
        <button class="tm-item danger" @click="menuDelete">
          <Icon name="trash" :size="12" /> Удалить
        </button>
        <div class="tm-sep"></div>
        <button class="tm-item" @click="copyHtml">
          <Icon name="copy" :size="12" /> Копировать HTML
        </button>
        <button class="tm-item" @click="copySelector">
          <Icon name="route" :size="12" /> Копировать селектор
        </button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.layers-search {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 5px 6px 2px;
  padding: 0 6px;
  height: 28px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
}

.layers-search:focus-within {
  border-color: var(--accent);
}

.ls-ico {
  color: var(--text-faint);
  flex: none;
}

.ls-input {
  flex: 1;
  min-width: 0;
  border: none;
  background: transparent;
  outline: none;
  font-size: 11.5px;
  color: var(--text);
  height: 24px;
}

.ls-input::placeholder {
  color: var(--text-faint);
}

.ls-spin {
  flex: none;
  display: inline-flex;
}

.ls-clear {
  flex: none;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-faint);
  padding: 0;
}

.ls-clear:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.layers-search-info {
  flex: none;
  padding: 2px 9px 3px;
  font-size: 10.5px;
  color: var(--text-faint);
}

.layers-search-info b {
  color: var(--warn);
}

.layers-scroll {
  padding: 5px 4px;
}

.layers-foot {
  flex: none;
  padding: 6px 9px;
  border-top: 1px solid var(--border);
  color: var(--text-faint);
  font-size: 11px;
  line-height: 1.35;
}

.tree-menu {
  position: fixed;
  z-index: 95000;
  min-width: 210px;
  padding: 4px;
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  box-shadow: var(--shadow);
}

.tm-head {
  font-size: 10px;
  color: var(--text-faint);
  padding: 3px 7px 5px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 3px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tm-item {
  display: flex;
  align-items: center;
  gap: 7px;
  width: 100%;
  height: 27px;
  padding: 0 7px;
  border: none;
  border-radius: 5px;
  background: transparent;
  color: var(--text);
  font-size: 12px;
  text-align: left;
}

.tm-item:hover:not(:disabled) {
  background: var(--bg-hover);
}

.tm-item:disabled {
  opacity: 0.4;
  cursor: default;
}

.tm-item.danger {
  color: var(--danger);
}

.tm-sep {
  height: 1px;
  background: var(--border);
  margin: 4px 2px;
}
</style>
