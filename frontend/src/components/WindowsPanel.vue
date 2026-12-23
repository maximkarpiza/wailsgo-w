<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import ColorPicker from "./ColorPicker.vue";
import type { WindowField, WindowInfo } from "../types";
import {
  state,
  activeWindow,
  setWindow,
  updateWindowOptions,
  pushToast,
} from "../store";

const win = computed<WindowInfo | null>(() => activeWindow());

const form = reactive<Record<string, any>>({});
const dirty = ref(false);

const FIELD_GROUPS: { title: string; names: string[] }[] = [
  { title: "Основные", names: ["Title", "URL"] },
  {
    title: "Размеры",
    names: [
      "Width",
      "Height",
      "MinWidth",
      "MinHeight",
      "MaxWidth",
      "MaxHeight",
    ],
  },
  { title: "Оформление", names: ["Frameless", "BackgroundColour"] },
];

const allGroupNames = new Set(FIELD_GROUPS.flatMap((g) => g.names));

const FIELD_HINTS: Record<string, string> = {
  Title: "Заголовок окна в системной рамке.",
  URL: "Стартовый URL/маршрут окна, например / или /#/settings.",
  Width: "Ширина окна при запуске, в пикселях.",
  Height: "Высота окна при запуске, в пикселях.",
  MinWidth:
    "Минимальная ширина при изменении размера окна (0 — без ограничения).",
  MinHeight:
    "Минимальная высота при изменении размера окна (0 — без ограничения).",
  MaxWidth: "Максимальная ширина окна (0 — без ограничения).",
  MaxHeight: "Максимальная высота окна (0 — без ограничения).",
  Frameless:
    "Окно без системной рамки и заголовка — интерфейс рисует свой title bar.",
  BackgroundColour:
    "Цвет фона окна до загрузки интерфейса (#rrggbb). Можно выбрать из палитры.",
};

const fieldGroups = computed(() => {
  const fields = win.value?.fields || [];
  const out = FIELD_GROUPS.map((g) => ({
    title: g.title,
    fields: g.names
      .map((n) => fields.find((f) => f.name === n))
      .filter((f): f is WindowField => !!f && f.editable !== false),
  })).filter((g) => g.fields.length);
  const extra = fields.filter(
    (f) => !allGroupNames.has(f.name) && f.editable !== false,
  );
  if (extra.length) out.push({ title: "Прочее", fields: extra });
  return out;
});

function resetForm() {
  for (const k of Object.keys(form)) delete form[k];
  const w = win.value;
  if (w) {
    for (const f of w.fields || []) form[f.name] = f.value;
  }
  dirty.value = false;
}

watch(
  () => win.value,
  () => resetForm(),
  { immediate: true },
);

function markDirty() {
  dirty.value = true;
}

function onColorPick(f: WindowField, v: string) {
  form[f.name] = v;
  markDirty();
}

function onNumberInput(f: WindowField, e: Event) {
  form[f.name] = Number((e.target as HTMLInputElement).value) || 0;
  markDirty();
}

function onBoolChange(f: WindowField, e: Event) {
  form[f.name] = (e.target as HTMLInputElement).checked;
  markDirty();
}

function onTextInput(f: WindowField, e: Event) {
  form[f.name] = (e.target as HTMLInputElement).value;
  markDirty();
}

async function apply() {
  const w = win.value;
  if (!w) return;
  const values: Record<string, any> = {};
  for (const g of fieldGroups.value) {
    for (const f of g.fields) {
      let next = form[f.name];
      if (f.kind === "int") next = Number(next) || 0;
      else if (f.kind === "bool") next = !!next;
      else next = next == null ? "" : String(next);
      const orig = f.value;
      const changed =
        f.kind === "bool"
          ? !!orig !== next
          : f.kind === "int"
            ? Number(orig || 0) !== next
            : String(orig == null ? "" : orig) !== next;
      if (changed) values[f.name] = next;
    }
  }
  if (!Object.keys(values).length) {
    pushToast("info", "Нет изменений для сохранения");
    return;
  }
  await updateWindowOptions(w, values);
}

const project = computed(() => state.project);
</script>

<template>
  <div class="side-panel">
    <div class="panel-scroll">
      <div class="section">
        <div class="section-title">Окна проекта</div>
        <div class="win-list">
          <button
            v-for="w in project?.windows || []"
            :key="w.name + ':' + w.line"
            class="win-item"
            :class="{ active: state.windowName === w.name }"
            @click="setWindow(w.name)"
          >
            <span class="win-radio"></span>
            <span class="win-main">
              <span class="win-title">{{ w.title || w.name }}</span>
              <span class="win-sub mono"
                >{{ w.name }} · {{ w.width }}×{{ w.height }}</span
              >
            </span>
          </button>
        </div>
        <div v-if="state.target === 'windows'" class="note win-note">
          Активное окно задаёт URL превью для цели Windows.
        </div>
      </div>

      <div v-if="win" class="section">
        <div class="section-title">
          <span>Параметры окна</span>
          <span
            v-if="dirty"
            class="dirty-dot"
            title="Есть несохранённые изменения"
          ></span>
        </div>
        <div class="win-file mono" :title="win.file">
          {{ win.file }}:{{ win.line }}
        </div>
        <div v-for="g in fieldGroups" :key="g.title" class="field-group">
          <div class="group-title">{{ g.title }}</div>
          <div v-for="f in g.fields" :key="f.name" class="field-row">
            <label class="field-label mono" :title="f.name">{{ f.name }}</label>
            <InfoTip v-if="FIELD_HINTS[f.name]" :text="FIELD_HINTS[f.name]" />
            <div
              class="field-control"
              :class="{ 'with-suffix': f.kind === 'int' }"
            >
              <input
                v-if="f.kind === 'bool'"
                type="checkbox"
                :checked="!!form[f.name]"
                @change="onBoolChange(f, $event)"
              />
              <template v-else-if="f.kind === 'color'">
                <ColorPicker
                  :model-value="String(form[f.name] ?? '')"
                  fallback="#0e1013"
                  placeholder="#rrggbb"
                  title="BackgroundColour"
                  :css-vars="state.project?.cssVars || []"
                  @update:model-value="(v) => onColorPick(f, v)"
                />
              </template>
              <template v-else-if="f.kind === 'int'">
                <input
                  class="input"
                  type="number"
                  :value="form[f.name]"
                  title="Значение в пикселях"
                  @input="onNumberInput(f, $event)"
                />
                <span class="unit-suffix">px</span>
              </template>
              <input
                v-else
                class="input"
                :value="form[f.name] ?? ''"
                @input="onTextInput(f, $event)"
              />
            </div>
          </div>
        </div>
        <div class="row apply-row">
          <button class="btn sm primary" @click="apply">
            <Icon name="check" :size="13" /> Применить
          </button>
          <button class="btn sm" :disabled="!dirty" @click="resetForm">
            Сбросить
          </button>
        </div>
      </div>

      <div v-if="project" class="section">
        <div class="section-title">Проект</div>
        <div class="kv">
          <span class="k">Стек</span
          ><span class="v mono"
            >{{ project.stack }} / {{ project.language }}</span
          >
        </div>
        <div class="kv">
          <span class="k">Wails</span
          ><span class="v mono">{{ project.wailsVersion || "—" }}</span>
        </div>
        <div class="kv">
          <span class="k">Пакеты</span
          ><span class="v mono">{{ project.packageManager }}</span>
        </div>
        <div class="kv">
          <span class="k">Frontend</span
          ><span class="v mono">{{ project.frontendDir }}</span>
        </div>
        <div class="kv">
          <span class="k">Меню</span>
          <span class="v" :class="{ 'not-found': !project.menuFound }">
            {{ project.menuFound ? "найдено" : "не найдено" }}
          </span>
        </div>
        <div class="kv">
          <span class="k">Трей</span>
          <span class="v" :class="{ 'not-found': !project.trayFound }">
            {{ project.trayFound ? "найдено" : "не найдено" }}
          </span>
        </div>
        <div class="kv">
          <span class="k">Tailwind</span>
          <span class="v">{{ project.hasTailwind ? "подключён" : "нет" }}</span>
        </div>
      </div>

      <div v-if="project?.warnings?.length" class="section">
        <div class="section-title">Предупреждения</div>
        <div
          v-for="(w, i) in project.warnings"
          :key="i"
          class="note warn warn-line"
        >
          {{ w }}
        </div>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Сервисы Go</span>
          <span class="count">{{ project?.services?.length || 0 }}</span>
        </div>
        <template v-if="project?.services?.length">
          <div v-for="s in project.services" :key="s.name" class="info-card">
            <div class="info-name mono">{{ s.name }}</div>
            <div v-if="s.methods?.length" class="methods">
              <span
                v-for="m in s.methods"
                :key="m.name"
                class="method-chip mono"
                >{{ m.name }}</span
              >
            </div>
            <div v-else class="dim">методы не найдены</div>
          </div>
        </template>
        <div v-else class="dim">Сервисы не найдены</div>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Биндинги</span>
          <span class="count">{{ project?.bindings?.length || 0 }}</span>
        </div>
        <template v-if="project?.bindings?.length">
          <div
            v-for="b in project.bindings"
            :key="b.service + b.importPath"
            class="info-card"
          >
            <div class="info-name mono">{{ b.service }}</div>
            <div class="dim mono import-path">{{ b.importPath }}</div>
            <div v-for="m in b.methods" :key="m.name" class="binding-method">
              <span class="mono">{{ m.name }}</span>
              <span class="dim mono"
                >({{
                  (m.params || [])
                    .map((p) => p.name + ": " + p.type)
                    .join(", ")
                }})</span
              >
            </div>
          </div>
        </template>
        <div v-else class="dim">Биндинги не найдены</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.win-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.win-item {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 5px 7px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  text-align: left;
  color: var(--text);
}

.win-item:hover {
  background: var(--bg-hover);
  border-color: var(--border);
}

.win-item.active {
  background: var(--accent-soft);
  border-color: var(--accent);
}

.win-radio {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 1.5px solid var(--border-strong);
  flex: none;
  position: relative;
}

.win-item.active .win-radio {
  border-color: var(--accent);
}

.win-item.active .win-radio::after {
  content: "";
  position: absolute;
  inset: 2px;
  border-radius: 50%;
  background: var(--accent);
}

.win-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.3;
}

.win-title {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.win-sub {
  font-size: 10.5px;
  color: var(--text-dim);
}

.win-note {
  margin-top: 6px;
}

.win-file {
  font-size: 11px;
  color: var(--text-dim);
  margin-bottom: 7px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dirty-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--warn);
}

.field-group {
  margin-bottom: 8px;
}

.group-title {
  font-size: 11px;
  color: var(--text-faint);
  margin-bottom: 3px;
}

.field-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 2px 0;
}

.field-label {
  width: 118px;
  flex: none;
  font-size: 11.5px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.field-control {
  flex: 1;
  min-width: 0;
}

.field-control.with-suffix {
  display: flex;
  align-items: center;
  gap: 4px;
}

.field-control.with-suffix .input {
  flex: 1;
  min-width: 0;
}

.unit-suffix {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--text-faint);
  flex: none;
}

.color-row .input {
  flex: 1;
}

.apply-row {
  margin-top: 8px;
}

.kv .v.not-found {
  color: var(--text-faint);
}

.warn-line {
  margin-bottom: 4px;
}

.count {
  color: var(--text-faint);
  font-weight: 500;
}

.info-card {
  padding: 6px 7px;
  margin-bottom: 5px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
}

.info-name {
  font-size: 12px;
  font-weight: 600;
}

.dim {
  color: var(--text-faint);
  font-size: 11px;
}

.import-path {
  margin: 2px 0 4px;
  word-break: break-all;
}

.methods {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  margin-top: 4px;
}

.method-chip {
  font-size: 10.5px;
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--bg-hover);
  border: 1px solid var(--border);
  color: var(--text-dim);
}

.binding-method {
  font-size: 11.5px;
  padding: 1px 0;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
