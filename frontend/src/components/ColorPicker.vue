<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import Icon from "./Icon.vue";

const props = defineProps<{
  modelValue: string;
  fallback?: string;
  placeholder?: string;
  title?: string;
  compact?: boolean;
  cssVars?: { name: string; value: string }[];
}>();

const emit = defineEmits<{ (e: "update:modelValue", v: string): void }>();

const PALETTE: { name: string; colors: string[] }[] = [
  {
    name: "Нейтральные",
    colors: [
      "#000000",
      "#111827",
      "#1f2937",
      "#374151",
      "#4b5563",
      "#6b7280",
      "#9ca3af",
      "#d1d5db",
      "#e5e7eb",
      "#f3f4f6",
      "#ffffff",
    ],
  },
  {
    name: "Цвета",
    colors: [
      "#ef4444",
      "#f97316",
      "#f59e0b",
      "#eab308",
      "#84cc16",
      "#22c55e",
      "#10b981",
      "#14b8a6",
      "#06b6d4",
      "#0ea5e9",
      "#3b82f6",
      "#6366f1",
      "#8b5cf6",
      "#a855f7",
      "#d946ef",
      "#ec4899",
      "#f43f5e",
      "#78716c",
    ],
  },
  {
    name: "Светлые",
    colors: [
      "#fef2f2",
      "#fee2e2",
      "#ffedd5",
      "#fef3c7",
      "#ecfccb",
      "#dcfce7",
      "#ccfbf1",
      "#cffafe",
      "#dbeafe",
      "#e0e7ff",
      "#ede9fe",
      "#fae8ff",
      "#fce7f3",
      "#f5f5f4",
      "#f1f5f9",
      "#e2e8f0",
      "#cbd5e1",
      "#94a3b8",
    ],
  },
];

const SPECIALS = ["transparent", "currentColor", "inherit", "initial", "unset"];

const RECENT_KEY = "wailsgo-recent-colors";
const recent = ref<string[]>(loadRecent());

function loadRecent(): string[] {
  try {
    const raw = localStorage.getItem(RECENT_KEY);
    const arr = raw ? JSON.parse(raw) : [];
    return Array.isArray(arr)
      ? arr.filter((x) => typeof x === "string").slice(0, 12)
      : [];
  } catch {
    return [];
  }
}

function pushRecent(color: string) {
  const c = color.trim().toLowerCase();
  if (!c || !/^#([0-9a-f]{3}|[0-9a-f]{6})$/.test(c)) return;
  const next = [c, ...recent.value.filter((x) => x !== c)].slice(0, 12);
  recent.value = next;
  try {
    localStorage.setItem(RECENT_KEY, JSON.stringify(next));
  } catch {
    /* ignore */
  }
}

const text = ref(props.modelValue || "");
watch(
  () => props.modelValue,
  (v) => {
    text.value = v || "";
  },
);

const open = ref(false);
const triggerEl = ref<HTMLElement | null>(null);
const popEl = ref<HTMLElement | null>(null);
const popPos = ref({ left: 8, top: 8 });

const isSpecial = computed(() =>
  SPECIALS.includes((props.modelValue || "").trim()),
);
const isEmpty = computed(() => !(props.modelValue || "").trim());

// Expand 3-digit hex for native input.
function toHex6(v: string): string {
  const s = (v || "").trim().toLowerCase();
  const m3 = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/.exec(s);
  if (m3) return `#${m3[1]}${m3[1]}${m3[2]}${m3[2]}${m3[3]}${m3[3]}`;
  const m6 = /^#([0-9a-f]{6})$/.exec(s);
  if (m6) return s;
  const rgb = /^rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)/.exec(s);
  if (rgb) {
    const h = (n: string) =>
      Math.max(0, Math.min(255, Number(n)))
        .toString(16)
        .padStart(2, "0");
    return `#${h(rgb[1])}${h(rgb[2])}${h(rgb[3])}`;
  }
  return "";
}

function resolveVar(v: string): string {
  const s = (v || "").trim();
  const m = /^var\(\s*(--[A-Za-z0-9_-]+)\s*(?:,[^)]*)?\)$/.exec(s);
  if (!m) return s;
  const list = props.cssVars || [];
  let name = m[1];
  for (let depth = 0; depth < 4; depth++) {
    const found = list.find((x) => x.name === name);
    if (!found) return "";
    const val = found.value.trim();
    const inner = /^var\(\s*(--[A-Za-z0-9_-]+)/.exec(val);
    if (!inner) return val;
    name = inner[1];
  }
  return "";
}

const effective = computed(() => {
  const v = (props.modelValue || "").trim();
  if (v) return v;
  return (props.fallback || "").trim();
});

const swatchBg = computed(() => {
  const v = effective.value;
  if (!v || v === "transparent") return "";
  if (v.startsWith("var(")) return resolveVar(v) || "";
  if (
    v === "currentColor" ||
    v === "inherit" ||
    v === "initial" ||
    v === "unset"
  )
    return "";
  return v;
});

const nativeHex = computed(
  () =>
    toHex6(props.modelValue) ||
    toHex6(resolveVar(props.modelValue || "")) ||
    toHex6(props.fallback || "") ||
    "#000000",
);

const previewColor = computed(() => {
  const v = (props.modelValue || "").trim();
  if (v && v.startsWith("var(")) return resolveVar(v) || props.fallback || "";
  if (v && !SPECIALS.includes(v)) return v;
  return props.fallback || "";
});

const projectVars = computed(() =>
  (props.cssVars || [])
    .filter((v) => {
      const val = v.value.trim();
      return (
        /^#([0-9a-f]{3,8})$/i.test(val) ||
        /^(rgb|hsl)/i.test(val) ||
        val.startsWith("var(")
      );
    })
    .slice(0, 60),
);

const hasEyeDropper = typeof window !== "undefined" && "EyeDropper" in window;

const currentLabel = computed(() => {
  const v = (props.modelValue || "").trim();
  if (!v) return props.placeholder || "не задано (по умолчанию)";
  return v;
});

function apply(v: string) {
  const val = v.trim();
  emit("update:modelValue", val);
  if (val) pushRecent(val);
}

function commitText() {
  const v = text.value.trim();
  if (v === (props.modelValue || "")) return;
  apply(v);
}

function pick(color: string) {
  apply(color);
  open.value = false;
}

function clear() {
  apply("");
  open.value = false;
}

async function openPopover() {
  if (open.value) {
    open.value = false;
    return;
  }
  open.value = true;
  await nextTick();
  positionPopover();
  window.addEventListener("mousedown", onDocMouseDown, true);
  window.addEventListener("keydown", onDocKeyDown, true);
  window.addEventListener("resize", positionPopover, true);
  window.addEventListener("scroll", positionPopover, true);
}

function closePopover() {
  if (!open.value) return;
  open.value = false;
  window.removeEventListener("mousedown", onDocMouseDown, true);
  window.removeEventListener("keydown", onDocKeyDown, true);
  window.removeEventListener("resize", positionPopover, true);
  window.removeEventListener("scroll", positionPopover, true);
}

function positionPopover() {
  const t = triggerEl.value;
  const p = popEl.value;
  if (!t) return;
  const r = t.getBoundingClientRect();
  const w = p?.offsetWidth || 236;
  const h = p?.offsetHeight || 330;
  let left = r.left;
  if (left + w > window.innerWidth - 8) left = window.innerWidth - w - 8;
  left = Math.max(8, left);
  let top = r.bottom + 5;
  if (top + h > window.innerHeight - 8) top = Math.max(8, r.top - h - 5);
  popPos.value = { left, top };
}

function onDocMouseDown(e: MouseEvent) {
  const t = e.target as Node | null;
  if (!t) return;
  if (triggerEl.value && triggerEl.value.contains(t)) return;
  if (popEl.value && popEl.value.contains(t)) return;
  closePopover();
}

function onDocKeyDown(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.stopPropagation();
    closePopover();
  }
}

function onNativeInput(e: Event) {
  const v = (e.target as HTMLInputElement).value;
  text.value = v;
  apply(v);
}

async function eyeDrop() {
  try {
    const Ctor = (
      window as unknown as {
        EyeDropper: new () => { open: () => Promise<{ sRGBHex: string }> };
      }
    ).EyeDropper;
    const res = await new Ctor().open();
    if (res?.sRGBHex) {
      text.value = res.sRGBHex;
      apply(res.sRGBHex);
      open.value = false;
    }
  } catch {
    /* cancelled */
  }
}

onBeforeUnmount(() => closePopover());
</script>

<template>
  <div class="cp">
    <div ref="triggerEl" class="cp-control" :class="{ compact: props.compact }">
      <button
        type="button"
        class="cp-swatch"
        :class="{ empty: isEmpty, special: isSpecial }"
        :title="
          (props.title || 'Цвет') +
          ': ' +
          currentLabel +
          ' — нажмите, чтобы открыть палитру'
        "
        :style="swatchBg ? { background: swatchBg } : undefined"
        @click="openPopover"
      >
        <span v-if="isEmpty" class="cp-swatch-empty">авто</span>
      </button>
      <input
        class="input cp-text mono"
        :value="text"
        :placeholder="props.placeholder || 'напр. #4c8dff'"
        spellcheck="false"
        @input="text = ($event.target as HTMLInputElement).value"
        @change="commitText"
        @keydown.enter="commitText"
        @keydown.stop
      />
      <button
        type="button"
        class="cp-palette-btn"
        title="Открыть палитру цветов"
        @click="openPopover"
      >
        <Icon name="palette" :size="13" />
      </button>
    </div>

    <Teleport to="body">
      <div
        v-if="open"
        ref="popEl"
        class="cp-pop"
        :style="{ left: popPos.left + 'px', top: popPos.top + 'px' }"
        @mousedown.stop
      >
        <div class="cp-pop-head">
          <span class="cp-pop-title">Палитра</span>
          <span
            class="cp-preview"
            :style="previewColor ? { background: previewColor } : undefined"
          ></span>
          <span class="cp-preview-hex mono">{{
            (props.modelValue || props.fallback || "—").slice(0, 24)
          }}</span>
        </div>

        <div class="cp-quick">
          <label class="cp-native" title="Открыть системное окно выбора цвета">
            <input type="color" :value="nativeHex" @input="onNativeInput" />
            <span class="cp-native-btn">Системная палитра…</span>
          </label>
          <button
            v-if="hasEyeDropper"
            type="button"
            class="btn sm cp-eye"
            title="Пипетка: взять цвет с экрана"
            @click="eyeDrop"
          >
            <Icon name="pipette" :size="13" /> Пипетка
          </button>
        </div>

        <div v-if="projectVars.length" class="cp-section">
          <div class="cp-section-title">Переменные проекта</div>
          <div class="cp-vars">
            <button
              v-for="v in projectVars"
              :key="v.name"
              type="button"
              class="cp-var"
              :class="{
                active:
                  (props.modelValue || '').trim() === 'var(' + v.name + ')',
              }"
              :title="v.name + ': ' + v.value"
              @click="pick('var(' + v.name + ')')"
            >
              <span
                class="cp-var-swatch"
                :style="{
                  background: resolveVar('var(' + v.name + ')') || v.value,
                }"
              ></span>
              <span class="cp-var-name mono">{{ v.name }}</span>
            </button>
          </div>
        </div>

        <div v-if="recent.length" class="cp-section">
          <div class="cp-section-title">Недавние</div>
          <div class="cp-grid">
            <button
              v-for="c in recent"
              :key="'r' + c"
              type="button"
              class="cp-cell"
              :style="{ background: c }"
              :title="c"
              @click="pick(c)"
            ></button>
          </div>
        </div>

        <div v-for="g in PALETTE" :key="g.name" class="cp-section">
          <div class="cp-section-title">{{ g.name }}</div>
          <div class="cp-grid">
            <button
              v-for="c in g.colors"
              :key="g.name + c"
              type="button"
              class="cp-cell"
              :class="{ active: (props.modelValue || '').toLowerCase() === c }"
              :style="{ background: c }"
              :title="c"
              @click="pick(c)"
            ></button>
          </div>
        </div>

        <div class="cp-section">
          <div class="cp-section-title">Особые значения</div>
          <div class="cp-specials">
            <button
              v-for="s in SPECIALS"
              :key="s"
              type="button"
              class="cp-special-btn mono"
              :class="{ active: (props.modelValue || '') === s }"
              :title="
                s === 'transparent'
                  ? 'Прозрачный'
                  : s === 'currentColor'
                    ? 'Цвет текста элемента'
                    : 'Наследовать/сбросить'
              "
              @click="pick(s)"
            >
              {{ s }}
            </button>
          </div>
        </div>

        <div class="cp-foot">
          <button
            type="button"
            class="btn sm"
            title="Убрать inline-цвет (вернуть значение из стилей)"
            @click="clear"
          >
            <Icon name="x" :size="11" /> Сбросить
          </button>
          <span class="cp-foot-hint">Клик по цвету применит его сразу</span>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.cp {
  flex: 1;
  min-width: 0;
}

.cp-control {
  display: flex;
  align-items: center;
  gap: 3px;
}

.cp-swatch {
  position: relative;
  width: 24px;
  height: 24px;
  flex: none;
  border-radius: 5px;
  border: 1px solid var(--border-strong);
  padding: 0;
  overflow: hidden;
  background:
    linear-gradient(
        45deg,
        #2a303a 25%,
        transparent 25%,
        transparent 75%,
        #2a303a 75%
      )
      0 0 / 8px 8px,
    linear-gradient(45deg, #2a303a 25%, #1a1e25 25%, #1a1e25 75%, #2a303a 75%)
      4px 4px / 8px 8px;
  box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.25);
}

.cp-swatch:hover {
  border-color: var(--accent);
}

.cp-swatch.special {
  background: repeating-linear-gradient(
    135deg,
    var(--bg-elevated) 0 4px,
    var(--bg-hover) 4px 8px
  );
}

.cp-swatch-empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 8px;
  color: var(--text-faint);
  background: var(--bg-elevated);
}

.cp-text {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11px;
  padding: 0 5px;
}

.cp-palette-btn {
  width: 24px;
  height: 24px;
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--border-strong);
  border-radius: 5px;
  background: var(--bg-elevated);
  color: var(--text-dim);
  padding: 0;
}

.cp-palette-btn:hover {
  color: var(--accent);
  border-color: var(--accent);
  background: var(--accent-soft);
}

.cp-pop {
  position: fixed;
  z-index: 90000;
  width: 236px;
  max-height: min(420px, 82vh);
  overflow: auto;
  padding: 9px;
  border-radius: 9px;
  border: 1px solid var(--border-strong);
  background: var(--bg-panel);
  box-shadow: var(--shadow);
  color: var(--text);
}

.cp-pop-head {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 7px;
}

.cp-pop-title {
  font-size: 11.5px;
  font-weight: 600;
}

.cp-preview {
  width: 14px;
  height: 14px;
  border-radius: 4px;
  border: 1px solid var(--border-strong);
  margin-left: auto;
  flex: none;
  background:
    linear-gradient(
        45deg,
        #2a303a 25%,
        transparent 25%,
        transparent 75%,
        #2a303a 75%
      )
      0 0 / 6px 6px,
    linear-gradient(45deg, #2a303a 25%, #1a1e25 25%, #1a1e25 75%, #2a303a 75%)
      3px 3px / 6px 6px;
}

.cp-preview-hex {
  font-size: 10px;
  color: var(--text-dim);
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cp-quick {
  display: flex;
  gap: 5px;
  margin-bottom: 8px;
}

.cp-native {
  position: relative;
  flex: 1;
  display: inline-flex;
  cursor: pointer;
}

.cp-native input[type="color"] {
  position: absolute;
  inset: 0;
  opacity: 0;
  width: 100%;
  height: 100%;
  cursor: pointer;
}

.cp-native-btn {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 26px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--border-strong);
  background: var(--bg-elevated);
  font-size: 11px;
  font-weight: 500;
  white-space: nowrap;
}

.cp-native:hover .cp-native-btn {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--accent-soft);
}

.cp-eye {
  height: 26px;
  padding: 0 8px;
  font-size: 11px;
}

.cp-section {
  margin-top: 7px;
}

.cp-vars {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: 112px;
  overflow: auto;
}

.cp-var {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 22px;
  padding: 0 4px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--text-dim);
  text-align: left;
}

.cp-var:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.cp-var.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}

.cp-var-swatch {
  width: 14px;
  height: 14px;
  border-radius: 4px;
  border: 1px solid var(--border-strong);
  flex: none;
}

.cp-var-name {
  font-size: 10px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cp-section-title {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-faint);
  margin-bottom: 4px;
}

.cp-grid {
  display: grid;
  grid-template-columns: repeat(11, 1fr);
  gap: 3px;
}

.cp-cell {
  width: 100%;
  aspect-ratio: 1;
  min-height: 15px;
  border-radius: 4px;
  border: 1px solid rgba(0, 0, 0, 0.28);
  padding: 0;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.06);
}

.cp-cell:hover {
  transform: scale(1.14);
  border-color: var(--accent);
  z-index: 1;
}

.cp-cell.active {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.cp-specials {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
}

.cp-special-btn {
  height: 21px;
  padding: 0 6px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-dim);
  font-size: 10px;
}

.cp-special-btn:hover {
  color: var(--accent);
  border-color: var(--accent);
}

.cp-special-btn.active {
  color: var(--accent);
  border-color: var(--accent);
  background: var(--accent-soft);
}

.cp-foot {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 9px;
  padding-top: 7px;
  border-top: 1px solid var(--border);
}

.cp-foot .btn {
  height: 24px;
  font-size: 11px;
  padding: 0 7px;
}

.cp-foot-hint {
  font-size: 9.5px;
  color: var(--text-faint);
  line-height: 1.25;
}
</style>
