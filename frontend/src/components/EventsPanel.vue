<script setup lang="ts">
import { computed, ref, watch } from "vue";
import Icon from "./Icon.vue";
import type { BindingMethod } from "../types";
import { state, bindEvent, pushToast } from "../store";

const EVENTS = [
  "click",
  "dblclick",
  "input",
  "change",
  "submit",
  "mouseenter",
  "mouseleave",
  "focus",
  "blur",
  "keydown",
];

interface MethodOption {
  key: string;
  service: string;
  method: BindingMethod;
}

const sel = computed(() => state.selected);
const eventName = ref("click");
const selectedKey = ref("");
const args = ref("");

const methods = computed<MethodOption[]>(() => {
  const out: MethodOption[] = [];
  for (const b of state.project?.bindings || []) {
    (b.methods || []).forEach((m, i) => {
      out.push({ key: `${b.service}#${i}`, service: b.service, method: m });
    });
  }
  return out;
});

const grouped = computed(() => {
  const map = new Map<string, MethodOption[]>();
  for (const m of methods.value) {
    if (!map.has(m.service)) map.set(m.service, []);
    map.get(m.service)!.push(m);
  }
  return Array.from(map.entries()).map(([service, items]) => ({
    service,
    items,
  }));
});

const current = computed(
  () => methods.value.find((m) => m.key === selectedKey.value) || null,
);

function defaultArgs(m: BindingMethod): string {
  return (m.params || [])
    .map((p) => {
      const t = (p.type || "").toLowerCase();
      if (t.includes("string")) return "''";
      if (t.includes("number") || t.includes("int") || t.includes("float"))
        return "0";
      if (t.includes("bool")) return "false";
      return "null";
    })
    .join(", ");
}

watch(current, (m) => {
  args.value = m ? defaultArgs(m.method) : "";
});

function onMethodChange(e: Event) {
  selectedKey.value = (e.target as HTMLSelectElement).value;
}

async function onBind() {
  const m = current.value;
  if (!m) {
    pushToast("warning", "Выберите метод сервиса");
    return;
  }
  await bindEvent(eventName.value, m.method, args.value.trim());
}
</script>

<template>
  <div class="side-panel">
    <div v-if="!sel" class="empty-hint">
      Выберите элемент в превью или в дереве слоёв, чтобы привязать к нему
      событие
    </div>

    <div v-else class="panel-scroll">
      <div class="ev-target">
        <span class="ev-tag mono">&lt;{{ sel.tag }}&gt;</span>
        <span class="ev-id mono" :title="sel.id">{{ sel.id }}</span>
      </div>

      <div class="section">
        <div class="section-title">Событие</div>
        <select v-model="eventName" class="select">
          <option v-for="ev in EVENTS" :key="ev" :value="ev">{{ ev }}</option>
        </select>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Метод сервиса</span>
          <span class="count">{{ methods.length }}</span>
        </div>
        <template v-if="methods.length">
          <select class="select" :value="selectedKey" @change="onMethodChange">
            <option value="" disabled>Выберите метод…</option>
            <optgroup v-for="g in grouped" :key="g.service" :label="g.service">
              <option v-for="m in g.items" :key="m.key" :value="m.key">
                {{ m.method.name }}({{
                  (m.method.params || [])
                    .map((p) => p.name + ": " + p.type)
                    .join(", ")
                }})
              </option>
            </optgroup>
          </select>
          <div v-if="current" class="method-info">
            <div class="kv">
              <span class="k">Импорт</span>
              <span class="v mono">{{ current.method.importPath }}</span>
            </div>
            <div class="kv">
              <span class="k">Вызов</span>
              <span class="v mono"
                >{{ current.method.name }}({{ args.trim() }})</span
              >
            </div>
          </div>
        </template>
        <div v-else class="note">
          В проекте не найдено биндингов сервисов. Убедитесь, что Go-сервисы
          зарегистрированы через application.NewService.
        </div>
      </div>

      <div v-if="current" class="section">
        <div class="section-title">Аргументы вызова</div>
        <input
          v-model="args"
          class="input mono"
          placeholder="'' , 0, false"
          @keydown.enter="onBind"
        />
        <div class="hint">
          Предзаполнено по параметрам метода: строка → <code>''</code>, число →
          <code>0</code>, булево → <code>false</code>.
        </div>
      </div>

      <div class="section">
        <button class="btn sm primary" :disabled="!current" @click="onBind">
          <Icon name="zap" :size="13" /> Привязать событие
        </button>
      </div>

      <div class="note">
        Импорт метода и обработчик события (например,
        <code
          >@{{ eventName }}="{{
            current ? current.method.name : "method"
          }}(…)"</code
        >) допишутся в файл элемента: <span class="mono">{{ sel.id }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ev-target {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 7px 8px;
  margin-bottom: 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
}

.ev-tag {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--accent);
}

.ev-id {
  font-size: 11px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.count {
  color: var(--text-faint);
  font-weight: 500;
}

.method-info {
  margin-top: 7px;
  padding: 6px 7px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
}

.method-info .kv .k {
  min-width: 58px;
}

.hint {
  margin-top: 4px;
  color: var(--text-faint);
  font-size: 11px;
  line-height: 1.4;
}

.hint code,
.note code {
  font-family: var(--mono);
  font-size: 10.5px;
  color: var(--text-dim);
}
</style>
