<script setup lang="ts">
import { computed, ref, watch } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import {
  state,
  applyEdit,
  parseInlineStyle,
  fileFromId,
  pushToast,
} from "../store";

type Trigger = "none" | "hover" | "load" | "scroll";

const ALL_EFFECTS: { id: string; label: string }[] = [
  { id: "fade", label: "Fade — плавное появление" },
  { id: "fade-up", label: "Fade up — снизу вверх" },
  { id: "fade-down", label: "Fade down — сверху вниз" },
  { id: "fade-left", label: "Fade left — справа налево" },
  { id: "fade-right", label: "Fade right — слева направо" },
  { id: "zoom-in", label: "Zoom in — увеличение" },
  { id: "zoom-out", label: "Zoom out — уменьшение" },
  { id: "slide-up", label: "Slide up — выезд снизу" },
  { id: "slide-down", label: "Slide down — выезд сверху" },
  { id: "bounce", label: "Bounce — отскок" },
  { id: "pulse", label: "Pulse — пульсация" },
  { id: "shake", label: "Shake — тряска" },
  { id: "wobble", label: "Wobble — покачивание" },
  { id: "tada", label: "Tada — восторг" },
  { id: "swing", label: "Swing — качели" },
  { id: "flip", label: "Flip — переворот" },
  { id: "heartbeat", label: "Heartbeat — сердцебиение" },
  { id: "jello", label: "Jello — желе" },
  { id: "rubber-band", label: "Rubber band — резинка" },
  { id: "flash", label: "Flash — вспышка" },
];

const SCROLL_EFFECTS = new Set([
  "fade",
  "fade-up",
  "fade-down",
  "fade-left",
  "fade-right",
  "zoom-in",
  "zoom-out",
  "slide-up",
  "slide-down",
]);

const TRIGGERS: { id: Trigger; label: string; hint: string }[] = [
  { id: "none", label: "Нет", hint: "Без анимации" },
  {
    id: "hover",
    label: "При наведении",
    hint: "CSS :hover — срабатывает при наведении мыши",
  },
  {
    id: "load",
    label: "При загрузке",
    hint: "Сразу при появлении элемента на экране",
  },
  {
    id: "scroll",
    label: "При прокрутке",
    hint: "Плавное появление при прокрутке (scroll-driven CSS, Chromium/WebView2)",
  },
];

const sel = computed(() => state.selected);
const stylesheets = computed(() => state.project?.stylesheets || []);

const trigger = ref<Trigger>("none");
const effect = ref("fade-up");
const duration = ref(800);
const delay = ref(0);
const offset = ref(0);
const loop = ref(false);
const cssFile = ref("");
const busy = ref(false);

const effects = computed(() =>
  trigger.value === "scroll"
    ? ALL_EFFECTS.filter((e) => SCROLL_EFFECTS.has(e.id))
    : ALL_EFFECTS,
);

watch(
  stylesheets,
  (list) => {
    if (!list.length) return;
    if (!cssFile.value || !list.some((s) => s.file === cssFile.value)) {
      const preferred =
        list.find((s) => /(^|\/)(style|styles|main|app)\.css$/i.test(s.file)) ||
        list[0];
      cssFile.value = preferred.file;
    }
  },
  { immediate: true },
);

function parseMs(v: string | undefined, def: number): number {
  if (!v) return def;
  const s = v.trim();
  const ms = /^(-?\d+(?:\.\d+)?)ms$/i.exec(s);
  if (ms) return Math.max(0, Math.round(Number(ms[1])));
  const sec = /^(-?\d+(?:\.\d+)?)s$/i.exec(s);
  if (sec) return Math.max(0, Math.round(Number(sec[1]) * 1000));
  const n = Number(s);
  return Number.isFinite(n) ? Math.round(n) : def;
}

function loadFromSelected() {
  const el = sel.value;
  if (!el) return;
  const animClass = (el.classes || []).find((c) =>
    /^studio-anim-(hover|load|scroll)-/.test(c),
  );
  if (animClass) {
    const m = /^studio-anim-(hover|load|scroll)-(.+)$/.exec(animClass);
    if (m) {
      trigger.value = m[1] as Trigger;
      effect.value = m[2];
    }
  } else {
    trigger.value = "none";
  }
  loop.value = (el.classes || []).includes("studio-anim-loop");
  const inline = parseInlineStyle(el.inlineStyle || "");
  duration.value = parseMs(inline["--studio-anim-duration"], 800);
  delay.value = parseMs(inline["--studio-anim-delay"], 0);
  const off = inline["--studio-anim-offset"];
  offset.value = off ? parseInt(off, 10) || 0 : 0;
}

watch(sel, () => loadFromSelected(), { immediate: true, deep: false });
watch(trigger, () => {
  if (!effects.value.some((e) => e.id === effect.value)) {
    effect.value = effects.value[0]?.id || "fade-up";
  }
});

async function setStyleVar(prop: string, value: string) {
  const el = sel.value;
  if (!el) return;
  await applyEdit(
    { op: "setStyle", file: fileFromId(el.id), id: el.id, name: prop, value },
    { live: true },
  );
}

async function applyAnimation() {
  const el = sel.value;
  if (!el) return;
  const trig = trigger.value;
  const eff = effect.value;
  busy.value = true;
  try {
    const rest = (el.classes || []).filter(
      (c) => !c.startsWith("studio-anim-"),
    );
    if (trig !== "none") {
      if (!cssFile.value) {
        pushToast("warning", "В проекте не найден CSS-файл для анимаций");
        return;
      }
      await applyEdit(
        { op: "ensureAnimations", file: cssFile.value },
        { live: false },
      );
      rest.push(`studio-anim-${trig}-${eff}`);
      if (loop.value && trig !== "scroll") rest.push("studio-anim-loop");
    }
    const file = fileFromId(el.id);
    if (rest.length) {
      await applyEdit(
        {
          op: "setAttr",
          file,
          id: el.id,
          name: "class",
          value: rest.join(" "),
        },
        { live: true },
      );
    } else if ((el.classes || []).length) {
      await applyEdit(
        { op: "removeAttr", file, id: el.id, name: "class" },
        { live: true },
      );
    }
    if (trig === "none") {
      await setStyleVar("--studio-anim-duration", "");
      await setStyleVar("--studio-anim-delay", "");
      await setStyleVar("--studio-anim-offset", "");
      state.lastStatus = "Анимация убрана";
    } else {
      const dur = Math.max(50, Number(duration.value) || 800) + "ms";
      const dly = Math.max(0, Number(delay.value) || 0) + "ms";
      const off = Math.max(0, Number(offset.value) || 0) + "px";
      await setStyleVar("--studio-anim-duration", dur);
      await setStyleVar("--studio-anim-delay", dly);
      if (trig === "scroll") await setStyleVar("--studio-anim-offset", off);
      else await setStyleVar("--studio-anim-offset", "");
      state.lastStatus = `Анимация применена: ${trig} · ${eff}`;
    }
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="side-panel">
    <div class="panel-scroll anim-panel">
      <div v-if="!sel" class="empty-hint anim-empty">
        <Icon name="zap" :size="20" />
        <div>Выберите элемент, чтобы добавить анимацию</div>
      </div>
      <template v-else>
        <div class="anim-head">
          <span class="anim-title">Анимация элемента</span>
          <InfoTip
            text="Готовые CSS-анимации: при наведении, при загрузке или при прокрутке. Редактор сам добавит нужные keyframes и классы в CSS-файл проекта (блок «studio-animations») и классы studio-anim-* на элемент. Никаких внешних библиотек не требуется."
          />
        </div>

        <div class="anim-field">
          <label class="anim-label">Триггер</label>
          <select
            v-model="trigger"
            class="select"
            title="Когда запускается анимация"
          >
            <option
              v-for="t in TRIGGERS"
              :key="t.id"
              :value="t.id"
              :title="t.hint"
            >
              {{ t.label }}
            </option>
          </select>
          <div class="hint">
            {{ TRIGGERS.find((t) => t.id === trigger)?.hint }}
          </div>
        </div>

        <template v-if="trigger !== 'none'">
          <div class="anim-field">
            <label class="anim-label">Эффект</label>
            <select v-model="effect" class="select" title="Эффект анимации">
              <option v-for="e in effects" :key="e.id" :value="e.id">
                {{ e.label }}
              </option>
            </select>
          </div>

          <div class="anim-grid">
            <div class="anim-field">
              <label class="anim-label">Длительность, мс</label>
              <input
                v-model.number="duration"
                class="input"
                type="number"
                min="50"
                max="10000"
                step="50"
                title="Длительность анимации в миллисекундах"
              />
            </div>
            <div class="anim-field">
              <label class="anim-label">Задержка, мс</label>
              <input
                v-model.number="delay"
                class="input"
                type="number"
                min="0"
                max="10000"
                step="50"
                title="Пауза перед началом анимации"
              />
            </div>
          </div>

          <div v-if="trigger === 'scroll'" class="anim-field">
            <label class="anim-label">Смещение старта, px</label>
            <input
              v-model.number="offset"
              class="input"
              type="number"
              min="0"
              max="2000"
              step="10"
              title="На сколько пикселей раньше/позже начать анимацию при прокрутке"
            />
            <div class="hint">
              Работает в Chromium/WebView2 (CSS scroll-driven animations).
            </div>
          </div>

          <label
            v-if="trigger !== 'scroll'"
            class="anim-check"
            title="Повторять анимацию бесконечно"
          >
            <input v-model="loop" type="checkbox" />
            <span>Повторять бесконечно</span>
          </label>

          <div class="anim-field">
            <label class="anim-label">CSS-файл для keyframes</label>
            <select
              v-model="cssFile"
              class="select"
              title="Куда добавить блок анимаций"
            >
              <option v-for="s in stylesheets" :key="s.file" :value="s.file">
                {{ s.file }}
              </option>
            </select>
            <div v-if="!stylesheets.length" class="hint">
              CSS-файлы проекта не найдены.
            </div>
          </div>
        </template>

        <div class="row anim-actions">
          <button
            class="btn sm primary"
            :disabled="busy || (trigger !== 'none' && !stylesheets.length)"
            :title="
              trigger === 'none'
                ? 'Убрать анимацию с элемента'
                : 'Применить анимацию'
            "
            @click="applyAnimation"
          >
            <Icon :name="trigger === 'none' ? 'trash' : 'zap'" :size="12" />
            {{ trigger === "none" ? "Убрать анимацию" : "Применить анимацию" }}
          </button>
          <span class="spacer"></span>
          <span v-if="busy" class="anim-busy"
            ><span class="spin"></span> применение…</span
          >
        </div>

        <div class="anim-note">
          <Icon name="lightbulb" :size="12" class="note-ico" />
          <div>
            После применения наведите мышь на элемент (hover) или прокрутите
            превью (scroll), чтобы увидеть эффект. Классы
            <span class="mono">studio-anim-*</span> и переменные
            <span class="mono">--studio-anim-*</span> пишутся в исходники.
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.anim-panel {
  padding: 8px 9px;
}

.anim-empty {
  padding: 30px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  text-align: center;
}

.anim-head {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 8px;
}

.anim-title {
  font-size: 11.5px;
  font-weight: 600;
}

.anim-field {
  margin-bottom: 8px;
}

.anim-label {
  display: block;
  font-size: 10.5px;
  color: var(--text-dim);
  margin-bottom: 3px;
}

.anim-field .select,
.anim-field .input {
  width: 100%;
  height: 26px;
  font-size: 11.5px;
}

.anim-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.anim-check {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--text-dim);
  margin-bottom: 8px;
  cursor: pointer;
}

.anim-actions {
  margin-top: 2px;
  margin-bottom: 8px;
}

.anim-busy {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 10.5px;
  color: var(--text-faint);
}

.anim-note {
  display: flex;
  gap: 6px;
  align-items: flex-start;
  padding: 6px 7px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  font-size: 10.5px;
  line-height: 1.45;
  color: var(--text-dim);
}

.note-ico {
  color: var(--accent);
  margin-top: 1px;
  flex: none;
}
</style>
