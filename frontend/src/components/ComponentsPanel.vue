<script setup lang="ts">
import { computed, ref } from "vue";
import Icon from "./Icon.vue";
import { CATALOG, LIBRARIES } from "../catalog";
import type { CatalogItem, LibraryId } from "../catalog";
import {
  state,
  insertCatalogItem,
  addElement,
  createComponent,
  pushToast,
} from "../store";

const libs: { id: LibraryId | "all"; label: string; note: string }[] = [
  { id: "all", label: "Все", note: "Все библиотеки" },
  ...LIBRARIES.map((l) => ({ id: l.id, label: l.name, note: l.note })),
];

const query = ref("");
const library = ref<LibraryId | "all">("all");
const customHtml = ref("");
const compName = ref("");

const hasTailwind = computed(() => !!state.project?.hasTailwind);
const canComponents = computed(() => {
  const s = state.project?.stack;
  return s === "vue" || s === "react";
});

function libDisabled(id: LibraryId | "all"): boolean {
  return id === "daisyui" && !hasTailwind.value;
}

function libTitle(id: LibraryId | "all", label: string): string {
  if (libDisabled(id))
    return "daisyUI требует Tailwind CSS в проекте — подключите Tailwind, чтобы использовать библиотеку";
  return label;
}

function pickLibrary(id: LibraryId | "all") {
  if (libDisabled(id)) {
    pushToast("info", "daisyUI требует Tailwind CSS в проекте");
    return;
  }
  library.value = id;
}

const filtered = computed<CatalogItem[]>(() => {
  const q = query.value.trim().toLowerCase();
  const items = (CATALOG || []) as CatalogItem[];
  return items.filter((item) => {
    if (library.value !== "all" && item.library !== library.value) return false;
    if (!q) return true;
    const hay = [
      item.name,
      item.category,
      item.description || "",
      item.keywords || "",
    ]
      .join(" ")
      .toLowerCase();
    return hay.includes(q);
  });
});

const groups = computed(() => {
  const map = new Map<string, CatalogItem[]>();
  for (const item of filtered.value) {
    const cat = item.category || "Прочее";
    if (!map.has(cat)) map.set(cat, []);
    map.get(cat)!.push(item);
  }
  return Array.from(map.entries()).map(([category, items]) => ({
    category,
    items,
  }));
});

function insert(item: CatalogItem) {
  void insertCatalogItem(item);
}

async function insertCustom() {
  if (!customHtml.value.trim()) {
    pushToast("warning", "Введите HTML для вставки");
    return;
  }
  await addElement(customHtml.value);
}

async function createComp() {
  if (!canComponents.value) {
    pushToast(
      "warning",
      "Создание компонентов доступно только для Vue и React",
    );
    return;
  }
  await createComponent(compName.value);
}
</script>

<template>
  <div class="side-panel">
    <div class="panel-head comp-head">
      <input
        v-model="query"
        class="input"
        type="search"
        placeholder="Поиск компонентов…"
        aria-label="Поиск компонентов"
      />
    </div>
    <div class="chips-row">
      <button
        v-for="l in libs"
        :key="l.id"
        class="chip"
        :class="{ active: library === l.id }"
        :disabled="libDisabled(l.id)"
        :title="libTitle(l.id, l.note)"
        @click="pickLibrary(l.id)"
      >
        {{ l.label }}
      </button>
    </div>

    <div class="panel-scroll comp-list">
      <template v-if="groups.length">
        <div v-for="g in groups" :key="g.category" class="comp-group">
          <div class="section-title">
            <span>{{ g.category }}</span>
            <span class="count">{{ g.items.length }}</span>
          </div>
          <div
            v-for="item in g.items"
            :key="item.id"
            class="comp-item"
            :title="item.html"
            @click="insert(item)"
          >
            <div class="comp-main">
              <div class="comp-name">{{ item.name }}</div>
              <div v-if="item.description" class="comp-desc">
                {{ item.description }}
              </div>
              <div class="comp-meta">
                <span class="comp-lib">{{ item.library }}</span>
                <code class="comp-code">{{ item.html.slice(0, 80) }}</code>
              </div>
            </div>
            <button
              class="btn sm"
              title="Вставить после выбранного элемента"
              @click.stop="insert(item)"
            >
              Вставить
            </button>
          </div>
        </div>
      </template>
      <div v-else class="empty-hint">
        Ничего не найдено. Измените запрос или выберите другую библиотеку.
      </div>
    </div>

    <div class="comp-foot">
      <div class="foot-block">
        <div class="section-title">Свой HTML</div>
        <textarea
          v-model="customHtml"
          class="textarea mono"
          rows="2"
          placeholder='<div class="card">…</div>'
        ></textarea>
        <div class="row foot-actions">
          <span class="foot-hint">Вставится внутрь выбранного элемента</span>
          <span class="spacer"></span>
          <button class="btn sm primary" @click="insertCustom">Вставить</button>
        </div>
      </div>
      <div class="foot-block">
        <div class="section-title">Создать компонент</div>
        <div class="row">
          <input
            v-model="compName"
            class="input"
            placeholder="Card"
            :disabled="!canComponents"
            @keydown.enter="createComp"
          />
          <button class="btn sm" :disabled="!canComponents" @click="createComp">
            Создать
          </button>
        </div>
        <div v-if="!canComponents" class="foot-hint">
          Доступно только для Vue и React (стек: {{ state.project?.stack }})
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.comp-head {
  padding: 7px 8px;
}

.chips-row {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 0 8px 7px;
  border-bottom: 1px solid var(--border);
  flex: none;
}

.comp-list {
  padding: 6px 6px 10px;
}

.comp-group {
  margin-bottom: 8px;
}

.comp-group .section-title {
  padding: 3px 3px 4px;
  margin-bottom: 2px;
}

.comp-group .count {
  color: var(--text-faint);
  font-weight: 500;
}

.comp-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 6px;
  border-radius: 6px;
  border: 1px solid transparent;
  cursor: pointer;
}

.comp-item:hover {
  background: var(--bg-hover);
  border-color: var(--border);
}

.comp-main {
  min-width: 0;
  flex: 1;
}

.comp-name {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.comp-desc {
  color: var(--text-dim);
  font-size: 11px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.comp-meta {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-top: 2px;
  min-width: 0;
}

.comp-lib {
  font-size: 10px;
  color: var(--accent);
  background: var(--accent-soft);
  padding: 0 5px;
  border-radius: 4px;
  flex: none;
}

.comp-code {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--text-faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}

.comp-foot {
  flex: none;
  border-top: 1px solid var(--border);
  padding: 8px 9px;
  display: flex;
  flex-direction: column;
  gap: 9px;
  background: var(--bg-panel);
  max-height: 46%;
  overflow: auto;
}

.foot-block .section-title {
  margin-bottom: 4px;
}

.foot-actions {
  margin-top: 5px;
}

.foot-hint {
  color: var(--text-faint);
  font-size: 11px;
}
</style>
