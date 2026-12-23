<script setup lang="ts">
import { computed, ref, watch } from "vue";

const props = defineProps<{
  modelValue: string;
  placeholder?: string;
  units?: string[];
  keywords?: string[];
  min?: number;
  max?: number;
  step?: number;
  title?: string;
}>();

const emit = defineEmits<{ (e: "change", v: string): void }>();

const DEFAULT_UNITS = [
  "px",
  "%",
  "rem",
  "em",
  "vw",
  "vh",
  "vmin",
  "vmax",
  "ch",
  "pt",
];
const DEFAULT_KEYWORDS = [
  "auto",
  "fit-content",
  "min-content",
  "max-content",
  "inherit",
  "initial",
  "unset",
];

const num = ref("");
const unit = ref("px");
const keyword = ref("");
const extraUnits = ref<string[]>([]);

const unitList = computed(() => {
  const base = props.units && props.units.length ? props.units : DEFAULT_UNITS;
  const extra = extraUnits.value.filter((u) => !base.includes(u));
  return [...base, ...extra];
});

const keywordList = computed(() => props.keywords ?? DEFAULT_KEYWORDS);

const isKeyword = computed(() => keyword.value !== "");

const ph = computed(() => {
  const p = (props.placeholder || "").trim();
  if (!p) return "авто";
  return p;
});

function parse(v: string) {
  const s = (v || "").trim();
  if (!s) {
    num.value = "";
    keyword.value = "";
    unit.value = unitList.value[0] || "px";
    return;
  }
  const m = /^(-?(?:\d+\.?\d*|\.\d+))([a-z%]*)$/i.exec(s);
  if (m) {
    keyword.value = "";
    num.value = m[1];
    const u = (m[2] || "px").toLowerCase();
    if (!unitList.value.includes(u))
      extraUnits.value = [...extraUnits.value, u];
    unit.value = u;
    return;
  }
  keyword.value = s;
  num.value = "";
}

watch(
  () => [props.modelValue, props.placeholder, props.units, props.keywords],
  () => parse(props.modelValue),
  { immediate: true },
);

function commitNumber() {
  const n = num.value.trim().replace(",", ".");
  if (n === "") {
    emit("change", "");
    return;
  }
  const value = `${n}${unit.value}`;
  if (value !== (props.modelValue || "")) emit("change", value);
}

function onUnitSelect(e: Event) {
  const v = (e.target as HTMLSelectElement).value;
  if (keywordList.value.includes(v)) {
    keyword.value = v;
    num.value = "";
    emit("change", v);
    return;
  }
  keyword.value = "";
  unit.value = v;
  if (num.value.trim() !== "")
    emit("change", `${num.value.trim()}${unit.value}`);
}

function onNumberInput(e: Event) {
  num.value = (e.target as HTMLInputElement).value;
}

function onNumberKey(e: KeyboardEvent) {
  if (e.key === "Enter") {
    (e.target as HTMLInputElement).blur();
  } else if (e.key === "Escape") {
    parse(props.modelValue);
    (e.target as HTMLInputElement).blur();
  }
}

const unitTitle = computed(
  () =>
    "Единицы: px — пиксели, % — процент от родителя, rem/em — от размера шрифта, vw/vh — от окна; auto/fit-content и др. — ключевые слова",
);
</script>

<template>
  <div class="len" :title="props.title || 'Значение и единица измерения'">
    <input
      v-show="!isKeyword"
      class="input len-num mono"
      type="number"
      :value="num"
      :min="props.min"
      :max="props.max"
      :step="props.step ?? 'any'"
      :placeholder="ph"
      :title="'Значение. Сейчас (вычислено): ' + ph + '; Enter — применить'"
      @input="onNumberInput"
      @change="commitNumber"
      @keydown="onNumberKey"
      @keydown.stop
    />
    <select
      class="len-unit"
      :value="isKeyword ? keyword : unit"
      :title="unitTitle"
      @change="onUnitSelect"
    >
      <optgroup label="Единицы">
        <option v-for="u in unitList" :key="u" :value="u">{{ u }}</option>
      </optgroup>
      <optgroup label="Ключевые слова">
        <option v-for="k in keywordList" :key="k" :value="k">{{ k }}</option>
      </optgroup>
    </select>
  </div>
</template>

<style scoped>
.len {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 3px;
}

.len-num {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11px;
  padding: 0 5px;
}

.len-num::-webkit-outer-spin-button,
.len-num::-webkit-inner-spin-button {
  opacity: 0.5;
}

.len-unit {
  width: 72px;
  flex: none;
  height: 24px;
  padding: 0 3px;
  border: 1px solid var(--border-strong);
  border-radius: 5px;
  background: var(--bg-elevated);
  color: var(--text-dim);
  font-family: var(--mono);
  font-size: 10.5px;
  outline: none;
}

.len-unit:hover,
.len-unit:focus {
  border-color: var(--accent);
  color: var(--text);
}
</style>
