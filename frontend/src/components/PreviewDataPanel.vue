<script setup lang="ts">
import { onMounted, ref } from "vue";
import Icon from "./Icon.vue";
import {
  state,
  previewSnapshot,
  previewFill,
  previewClick,
  errText,
} from "../store";

const emit = defineEmits<{ (e: "close"): void }>();

interface FieldInfo {
  selector: string;
  tag: string;
  id: string;
  type: string;
  label: string;
  placeholder: string;
  value: string;
  secret?: boolean;
  multiline?: boolean;
}

interface ActionInfo {
  selector: string;
  tag: string;
  id: string;
  text: string;
  disabled?: boolean;
}

const fields = ref<FieldInfo[]>([]);
const buttons = ref<ActionInfo[]>([]);
const values = ref<Record<string, string>>({});
const originals = ref<Record<string, string>>({});
const dialogs = ref<string[]>([]);
const loading = ref(false);
const busyKey = ref("");
const error = ref("");

function wait(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function applySnapshot(snap: any) {
  const f: FieldInfo[] = Array.isArray(snap?.fields) ? snap.fields : [];
  fields.value = f;
  const next: Record<string, string> = {};
  for (const x of f) next[x.selector] = x.secret ? "" : x.value || "";
  values.value = next;
  originals.value = { ...next };
  const els: any[] = Array.isArray(snap?.elements) ? snap.elements : [];
  buttons.value = els
    .filter((e) => {
      if (!e || !e.selector) return false;
      if (e.tag === "input") return /^(submit|button)$/i.test(e.type || "");
      return e.tag !== "textarea" && e.tag !== "select";
    })
    .slice(0, 60)
    .map((e) => ({
      selector: String(e.selector),
      tag: String(e.tag || ""),
      id: String(e.id || ""),
      text: String(e.text || ""),
      disabled: !!e.disabled,
    }));
  dialogs.value = (Array.isArray(snap?.dialogs) ? snap.dialogs : [])
    .map((d: any) => String(d?.id || d?.text || ""))
    .filter(Boolean);
}

async function refresh() {
  loading.value = true;
  error.value = "";
  try {
    if (!state.session) throw new Error("Превью не запущено");
    const snap = await previewSnapshot();
    applySnapshot(snap);
  } catch (e) {
    error.value = errText(e);
  } finally {
    loading.value = false;
  }
}

async function flushDirty() {
  for (const f of fields.value) {
    const cur = values.value[f.selector] ?? "";
    if (cur === (originals.value[f.selector] ?? "")) continue;
    await previewFill({ selector: f.selector, value: cur });
    originals.value[f.selector] = cur;
  }
}

async function fillField(f: FieldInfo) {
  if (busyKey.value) return;
  busyKey.value = "f:" + f.selector;
  error.value = "";
  try {
    await flushDirty();
    await previewFill({
      selector: f.selector,
      value: values.value[f.selector] ?? "",
    });
    await wait(120);
    await refresh();
  } catch (e) {
    error.value = errText(e);
  } finally {
    busyKey.value = "";
  }
}

async function clickButton(b: ActionInfo) {
  if (busyKey.value || b.disabled) return;
  busyKey.value = "b:" + b.selector;
  error.value = "";
  try {
    await flushDirty();
    await previewClick({ selector: b.selector });
    await wait(450);
    await refresh();
  } catch (e) {
    error.value = errText(e);
  } finally {
    busyKey.value = "";
  }
}

onMounted(() => {
  void refresh();
});
</script>

<template>
  <div class="data-pop">
    <div class="data-head">
      <Icon name="sliders" :size="13" />
      <span class="data-title">Данные превью</span>
      <span v-if="dialogs.length" class="badge" :title="dialogs.join(', ')">
        диалог
      </span>
      <span class="spacer"></span>
      <button
        class="icon-btn"
        :disabled="loading || !!busyKey"
        title="Перечитать поля и кнопки из превью"
        @click="refresh"
      >
        <Icon name="refresh" :size="13" />
      </button>
      <button class="icon-btn" title="Закрыть" @click="emit('close')">
        <Icon name="x" :size="13" />
      </button>
    </div>
    <div class="data-body">
      <div v-if="error" class="data-error">{{ error }}</div>
      <div class="data-hint">
        Введите значения в поля приложения и нажмите ✓ (или сразу кнопку
        действия — поля подставятся перед кликом).
      </div>
      <div v-if="loading && !fields.length" class="data-empty">
        <span class="spin"></span> Чтение полей…
      </div>
      <template v-else>
        <div class="data-section-title">Поля ввода</div>
        <div v-if="!fields.length" class="data-empty">
          Видимых полей нет — откройте нужный экран или диалог в превью.
        </div>
        <div v-for="f in fields" :key="f.selector" class="data-field">
          <div class="data-label" :title="f.selector">
            {{ f.label || f.placeholder || f.id || f.tag }}
          </div>
          <div class="data-row">
            <textarea
              v-if="f.multiline"
              v-model="values[f.selector]"
              class="textarea data-input"
              rows="2"
              :placeholder="f.placeholder"
              @keydown.ctrl.enter.prevent="fillField(f)"
            ></textarea>
            <input
              v-else
              v-model="values[f.selector]"
              class="input data-input"
              :type="f.secret ? 'password' : 'text'"
              :placeholder="f.placeholder"
              spellcheck="false"
              @keydown.enter.prevent="fillField(f)"
            />
            <button
              class="btn sm data-apply"
              :disabled="!!busyKey"
              title="Подставить значение в поле превью (Ctrl+Enter в поле)"
              @click="fillField(f)"
            >
              <span v-if="busyKey === 'f:' + f.selector" class="spin"></span>
              <Icon v-else name="check" :size="12" />
            </button>
          </div>
        </div>

        <div class="data-section-title">Кнопки и действия</div>
        <div v-if="!buttons.length" class="data-empty">Кнопок нет</div>
        <div v-else class="data-actions">
          <button
            v-for="b in buttons"
            :key="b.selector"
            class="btn sm data-btn"
            :disabled="!!busyKey || b.disabled"
            :title="b.selector"
            @click="clickButton(b)"
          >
            <span v-if="busyKey === 'b:' + b.selector" class="spin"></span>
            {{ b.text || b.id || b.tag }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.data-pop {
  position: absolute;
  top: 76px;
  left: 8px;
  z-index: 41;
  width: min(360px, calc(100% - 16px));
  max-height: calc(100% - 92px);
  display: flex;
  flex-direction: column;
  border: 1px solid var(--border-strong);
  border-radius: 9px;
  background: var(--bg-panel);
  box-shadow: var(--shadow);
  overflow: hidden;
}

.data-head {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 7px 8px;
  border-bottom: 1px solid var(--border);
  color: var(--text-dim);
  flex: none;
}

.data-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.data-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 9px 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.data-hint {
  font-size: 11px;
  line-height: 1.4;
  color: var(--text-faint);
}

.data-error {
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--danger);
  background: var(--danger-soft);
  color: var(--danger);
  font-size: 11.5px;
  line-height: 1.4;
}

.data-empty {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--text-dim);
}

.data-section-title {
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--text-dim);
}

.data-field {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.data-label {
  font-size: 11px;
  color: var(--text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.data-row {
  display: flex;
  align-items: flex-start;
  gap: 4px;
}

.data-input {
  flex: 1;
  min-width: 0;
  font-size: 11.5px;
}

textarea.data-input {
  min-height: 44px;
  max-height: 110px;
  resize: vertical;
}

.data-apply {
  flex: none;
  width: 28px;
  padding: 0;
  justify-content: center;
}

.data-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.data-btn {
  max-width: 100%;
  height: auto;
  min-height: 24px;
  padding: 2px 7px;
  white-space: normal;
  text-align: left;
  line-height: 1.3;
}
</style>
