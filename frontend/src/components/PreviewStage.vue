<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import Icon from "./Icon.vue";
import PreviewDataPanel from "./PreviewDataPanel.vue";
import type { DisplayPanel } from "../types";
import {
  state,
  registerPreviewIframe,
  reloadPreview,
  startPreview,
  setMode,
  activeWindow,
  setWindow,
  currentPresets,
  applyPreset,
  setViewportSize,
  rotateViewport,
  routeMatches,
  navigateToScreen,
  openPreviewInBrowser,
  copyPreviewURL,
  setShowBoxModel,
  openPanelHint,
  startDisplayAnalysis,
} from "../store";

const ZOOMS = [25, 33, 40, 50, 67, 75, 90, 100, 110, 125, 150];

const fitMode = ref(true);
const canvasEl = ref<HTMLElement | null>(null);
let canvasRO: ResizeObserver | null = null;

function fitZoomPercent(): number {
  const el = canvasEl.value;
  if (!el) return state.zoom || 100;
  const availW = Math.max(120, el.clientWidth - 40);
  const availH = Math.max(120, el.clientHeight - 44);
  const w = Math.max(200, state.viewportW);
  const h = Math.max(200, state.viewportH);
  const pct = Math.floor(Math.min(availW / w, availH / h) * 100);
  return Math.max(10, Math.min(100, pct));
}

function applyFitZoom() {
  if (!canvasEl.value) return;
  const pct = fitZoomPercent();
  if (state.zoom !== pct) state.zoom = pct;
}

function toggleFit() {
  fitMode.value = !fitMode.value;
  if (fitMode.value) applyFitZoom();
}

const zoomSelectValue = computed(() =>
  fitMode.value ? "fit" : String(state.zoom),
);

const zoomOptions = computed(() => {
  const set = new Set<number>(ZOOMS);
  if (state.zoom > 0) set.add(state.zoom);
  return Array.from(set).sort((a, b) => a - b);
});

const dataOpen = ref(false);

const hintsOpen = computed({
  get: () => state.previewHintsOpen,
  set: (v: boolean) => {
    state.previewHintsOpen = v;
    if (v) dataOpen.value = false;
  },
});

function toggleDataPanel() {
  dataOpen.value = !dataOpen.value;
  if (dataOpen.value) state.previewHintsOpen = false;
}

const displayProfile = computed(() => state.displayProfile);
const panelsCount = computed(() => state.displayProfile?.panels?.length || 0);
const hintBusy = ref(false);

async function clickHint(panel: DisplayPanel) {
  if (hintBusy.value) return;
  hintBusy.value = true;
  try {
    await openPanelHint(panel);
  } finally {
    hintBusy.value = false;
  }
}

function rerunAnalysis() {
  void startDisplayAnalysis(true);
}

watch(
  () => state.zoomFitTick,
  () => {
    fitMode.value = true;
    void nextTick(() => applyFitZoom());
  },
);

watch(
  () => state.session?.url || "",
  (url) => {
    if (url) {
      fitMode.value = true;
      void nextTick(() => applyFitZoom());
    }
  },
);

watch([() => state.viewportW, () => state.viewportH], () => {
  if (fitMode.value) void nextTick(() => applyFitZoom());
});

onMounted(() => {
  if (canvasEl.value && typeof ResizeObserver !== "undefined") {
    canvasRO = new ResizeObserver(() => {
      if (fitMode.value) applyFitZoom();
    });
    canvasRO.observe(canvasEl.value);
  }
  if (state.session) {
    fitMode.value = true;
    void nextTick(() => applyFitZoom());
  }
});

onBeforeUnmount(() => {
  canvasRO?.disconnect();
});

function swapViewport() {
  const w = state.viewportW;
  state.viewportW = state.viewportH;
  state.viewportH = w;
  state.deviceId = "custom";
}

let frameDrag: {
  x: number;
  y: number;
  w: number;
  h: number;
  dir: "e" | "s" | "se";
} | null = null;

function onFrameDragMove(ev: MouseEvent) {
  if (!frameDrag) return;
  const z = state.zoom / 100;
  const dx = (ev.clientX - frameDrag.x) / z;
  const dy = (ev.clientY - frameDrag.y) / z;
  if (frameDrag.dir !== "s")
    state.viewportW = Math.max(200, Math.round(frameDrag.w + dx));
  if (frameDrag.dir !== "e")
    state.viewportH = Math.max(200, Math.round(frameDrag.h + dy));
  state.deviceId = "custom";
}

function onFrameDragUp() {
  frameDrag = null;
  window.removeEventListener("mousemove", onFrameDragMove, true);
  window.removeEventListener("mouseup", onFrameDragUp, true);
}

function startFrameResize(e: MouseEvent, dir: "e" | "s" | "se") {
  e.preventDefault();
  e.stopPropagation();
  fitMode.value = false;
  frameDrag = {
    x: e.clientX,
    y: e.clientY,
    w: state.viewportW,
    h: state.viewportH,
    dir,
  };
  window.addEventListener("mousemove", onFrameDragMove, true);
  window.addEventListener("mouseup", onFrameDragUp, true);
}

const win = computed(() => activeWindow());
const presets = computed(() => currentPresets());
const screens = computed(() => state.project?.screens || []);
const activeScreenPath = computed(
  () => screens.value.find((s) => routeMatches(s.path))?.path || "",
);

function onScreenChange(e: Event) {
  const v = (e.target as HTMLSelectElement).value;
  if (v) navigateToScreen(v);
}
const zoomFactor = computed(() => state.zoom / 100);
const frameW = computed(() => state.viewportW * zoomFactor.value);
const frameH = computed(() => state.viewportH * zoomFactor.value);
const iframeKey = computed(
  () => `${state.session?.url || ""}|${state.reloadCounter}`,
);
const winTitle = computed(
  () => win.value?.title || win.value?.name || "WailsGo Studio",
);
const isFrameless = computed(
  () => state.target === "windows" && !!win.value?.frameless,
);

const recentLogs = computed(() => (state.previewLogs || []).slice(-10));

function setIframe(el: any) {
  registerPreviewIframe((el as HTMLIFrameElement | null) || null);
}

function onPresetChange(e: Event) {
  applyPreset((e.target as HTMLSelectElement).value);
}

function onZoomChange(e: Event) {
  const v = (e.target as HTMLSelectElement).value;
  if (v === "fit") {
    fitMode.value = true;
    applyFitZoom();
    return;
  }
  fitMode.value = false;
  const next = Number(v) || 100;
  if (next === state.zoom) return;
  const sc = canvasEl.value;
  const cx =
    sc && sc.scrollWidth > sc.clientWidth
      ? (sc.scrollLeft + sc.clientWidth / 2) / sc.scrollWidth
      : 0.5;
  const cy =
    sc && sc.scrollHeight > sc.clientHeight
      ? (sc.scrollTop + sc.clientHeight / 2) / sc.scrollHeight
      : 0.5;
  state.zoom = next;
  void nextTick(() => {
    const el = canvasEl.value;
    if (!el) return;
    if (el.scrollWidth > el.clientWidth) {
      el.scrollLeft = Math.max(0, cx * el.scrollWidth - el.clientWidth / 2);
    }
    if (el.scrollHeight > el.clientHeight) {
      el.scrollTop = Math.max(0, cy * el.scrollHeight - el.clientHeight / 2);
    }
  });
}

function onWindowChange(e: Event) {
  void setWindow((e.target as HTMLSelectElement).value);
}

function onWidthInput(e: Event) {
  setViewportSize(
    Number((e.target as HTMLInputElement).value) || state.viewportW,
    state.viewportH,
  );
}

function onHeightInput(e: Event) {
  setViewportSize(
    state.viewportW,
    Number((e.target as HTMLInputElement).value) || state.viewportH,
  );
}
</script>

<template>
  <div class="stage">
    <div class="stage-toolbar">
      <div class="tb-row">
        <select
          v-if="screens.length"
          class="select screen-select"
          :value="activeScreenPath"
          title="Экран приложения — переключить маршрут в превью"
          @change="onScreenChange"
        >
          <option v-if="!activeScreenPath" value="">
            {{
              state.currentRoute && state.currentRoute !== "/"
                ? "Экран: " + state.currentRoute
                : "Экран: выберите…"
            }}
          </option>
          <option v-for="s in screens" :key="s.path" :value="s.path">
            {{ s.label }} ({{ s.path }})
          </option>
        </select>

        <select
          v-if="state.target === 'windows'"
          class="select win-select"
          :value="state.windowName"
          title="Окно для превью"
          @change="onWindowChange"
        >
          <option
            v-for="w in state.project?.windows || []"
            :key="w.name"
            :value="w.name"
          >
            {{ w.title || w.name }} ({{ w.name }})
          </option>
        </select>

        <select
          class="select preset-select"
          :value="state.deviceId"
          title="Пресет размера"
          @change="onPresetChange"
        >
          <option v-for="p in presets" :key="p.id" :value="p.id">
            {{ p.label }}
          </option>
        </select>

        <div class="size-box">
          <input
            class="input size-input"
            type="number"
            min="200"
            :value="state.viewportW"
            title="Ширина"
            aria-label="Ширина"
            @change="onWidthInput"
          />
          <span class="dim">×</span>
          <input
            class="input size-input"
            type="number"
            min="200"
            :value="state.viewportH"
            title="Высота"
            aria-label="Высота"
            @change="onHeightInput"
          />
        </div>

        <button
          v-if="state.target === 'android'"
          class="icon-btn"
          :title="
            state.orientation === 'portrait'
              ? 'Повернуть в ландшафт'
              : 'Повернуть в портрет'
          "
          @click="rotateViewport"
        >
          <Icon name="rotate" :size="15" />
        </button>

        <button
          class="icon-btn"
          title="Поменять ширину и высоту местами"
          @click="swapViewport"
        >
          <Icon name="swap" :size="15" />
        </button>
      </div>

      <div class="tb-row">
        <div class="segmented">
          <button
            class="seg-btn"
            :class="{ active: state.mode === 'select' }"
            title="Выбор элемента: клик выбирает его для правки и вставляет ссылку в сообщение ИИ"
            @click="setMode('select')"
          >
            Выбор
          </button>
          <button
            class="seg-btn"
            :class="{ active: state.mode === 'interact' }"
            title="Взаимодействие: клики и ввод работают как в приложении — нажать кнопку, открыть карту или диалог"
            @click="setMode('interact')"
          >
            Взаимодействие
          </button>
        </div>

        <select
          class="select zoom-select"
          :value="zoomSelectValue"
          title="Масштаб превью (окно при этом не меняет размер)"
          @change="onZoomChange"
        >
          <option value="fit">По размеру</option>
          <option v-for="z in zoomOptions" :key="z" :value="String(z)">
            {{ z }}%
          </option>
        </select>

        <button
          class="icon-btn"
          :class="{ active: fitMode }"
          title="Вписать окно в холст — подобрать масштаб под размер панели"
          @click="toggleFit"
        >
          <Icon name="maximize" :size="15" />
        </button>

        <button
          class="icon-btn"
          :class="{ active: state.showBoxModel }"
          title="Подсветка box-model при наведении: margin / padding / content"
          @click="setShowBoxModel(!state.showBoxModel)"
        >
          <Icon name="layers" :size="15" />
        </button>

        <button
          class="icon-btn"
          title="Перезагрузить превью"
          @click="reloadPreview"
        >
          <Icon name="refresh" :size="15" />
        </button>

        <button
          class="icon-btn"
          :class="{ active: dataOpen }"
          title="Данные превью: ввести значения в поля приложения и нажать кнопки"
          @click="toggleDataPanel"
        >
          <Icon name="sliders" :size="15" />
        </button>

        <button
          class="icon-btn hints-btn"
          :class="{ active: state.previewHintsOpen }"
          title="Подсказки проекта: панели, карты, диалоги и как их открыть"
          @click="hintsOpen = !hintsOpen"
        >
          <Icon name="lightbulb" :size="15" />
          <span v-if="panelsCount" class="hint-badge">{{ panelsCount }}</span>
        </button>

        <label class="frame-toggle" title="Показывать рамку окна / устройства">
          <input v-model="state.showFrame" type="checkbox" />
          <span>Рамка ОС</span>
        </label>

        <span class="spacer"></span>
        <span
          v-if="state.session"
          class="url-label mono"
          :title="state.session.url"
        >
          {{ state.session.url }}
        </span>
        <button
          v-if="state.session"
          class="icon-btn"
          title="Открыть превью в системном браузере (удобно для проверки на телефоне/другом экране)"
          @click="openPreviewInBrowser"
        >
          <Icon name="external" :size="14" />
        </button>
        <button
          v-if="state.session"
          class="icon-btn"
          title="Скопировать URL превью"
          @click="copyPreviewURL"
        >
          <Icon name="copy" :size="14" />
        </button>
      </div>
    </div>

    <PreviewDataPanel v-if="dataOpen" @close="dataOpen = false" />

    <div v-if="state.previewHintsOpen" class="hints-pop">
      <div class="hints-head">
        <Icon name="lightbulb" :size="13" />
        <span class="hints-title">Подсказки проекта</span>
        <span v-if="state.displayStatus === 'running'" class="hints-status">
          <span class="spin"></span> ИИ-разбор…
        </span>
        <span v-else-if="state.displayStatus === 'done'" class="hints-status ok"
          >ИИ-профиль</span
        >
        <span class="spacer"></span>
        <button
          class="icon-btn"
          :disabled="state.displayStatus === 'running'"
          title="Повторить ИИ-разбор проекта"
          @click="rerunAnalysis"
        >
          <Icon name="refresh" :size="13" />
        </button>
        <button
          class="icon-btn"
          title="Закрыть подсказки"
          @click="state.previewHintsOpen = false"
        >
          <Icon name="x" :size="13" />
        </button>
      </div>
      <div class="hints-body">
        <div v-if="state.displayStatus === 'error'" class="hints-error">
          {{ state.displayError || "ИИ-разбор не удался" }} — используется
          автоопределение студии.
        </div>
        <div
          v-if="state.displayStatus === 'running' && !displayProfile"
          class="hints-empty"
        >
          <span class="spin"></span> Агент изучает проект: размер окна,
          брейкпоинты и скрытые панели…
        </div>
        <div
          v-else-if="!displayProfile && state.displayStatus !== 'error'"
          class="hints-empty"
        >
          <div>Профиля проекта пока нет.</div>
          <div class="row">
            <button class="btn sm primary" @click="rerunAnalysis">
              <Icon name="lightbulb" :size="12" /> Разобрать проект с ИИ
            </button>
          </div>
          <div class="hint">
            Если ИИ не настроен или не ответил, студия открывает проект сама:
            размер окна и экраны берутся из автоопределения.
          </div>
        </div>
        <template v-else-if="displayProfile">
          <p v-if="displayProfile.summary" class="hints-summary">
            {{ displayProfile.summary }}
          </p>
          <div v-if="displayProfile.windowWidth" class="hints-param">
            Окно приложения:
            <span class="mono"
              >{{ displayProfile.windowWidth }}×{{
                displayProfile.windowHeight
              }}</span
            >
          </div>
          <div v-if="displayProfile.notes?.length" class="hints-notes">
            <div
              v-for="(n, i) in displayProfile.notes"
              :key="i"
              class="hints-note"
            >
              • {{ n }}
            </div>
          </div>
          <div v-if="displayProfile.breakpoints?.length" class="hints-section">
            <div class="hints-section-title">Брейкпоинты раскладки</div>
            <div
              v-for="(b, i) in displayProfile.breakpoints"
              :key="i"
              class="hints-bp"
            >
              ≤ {{ b.maxWidth }}px — {{ b.note }}
            </div>
          </div>
          <div v-if="displayProfile.panels?.length" class="hints-section">
            <div class="hints-section-title">Панели, карты и диалоги</div>
            <div
              v-for="(p, i) in displayProfile.panels"
              :key="i"
              class="hint-panel"
            >
              <div class="hint-panel-head">
                <span class="hint-panel-name">{{ p.name }}</span>
                <span class="badge">{{ p.kind || "panel" }}</span>
                <span v-if="p.initiallyVisible" class="badge ok">видна</span>
                <span class="spacer"></span>
                <button
                  v-if="p.clickText || p.clickSelector"
                  class="btn sm"
                  :disabled="hintBusy || !state.session"
                  title="Нажать в превью"
                  @click="clickHint(p)"
                >
                  <span v-if="hintBusy" class="spin"></span>
                  Открыть
                </button>
              </div>
              <div v-if="p.howToOpen" class="hint-panel-how">
                {{ p.howToOpen }}
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>

    <div ref="canvasEl" class="stage-canvas">
      <!-- ошибка запуска -->
      <div v-if="state.previewError && !state.session" class="stage-state">
        <div class="state-card error-card">
          <div class="state-title">
            <Icon name="alert" :size="16" /> Не удалось запустить превью
          </div>
          <div class="state-text">{{ state.previewError }}</div>
          <div v-if="state.previewLogs.length" class="state-logs mono">
            <div v-for="(l, i) in state.previewLogs.slice(-15)" :key="i">
              {{ l }}
            </div>
          </div>
          <div class="row">
            <button class="btn primary" @click="startPreview">
              <Icon name="refresh" :size="14" /> Повторить
            </button>
          </div>
        </div>
      </div>

      <!-- запуск без сессии -->
      <div
        v-else-if="state.previewLoading && !state.session"
        class="stage-state"
      >
        <div class="state-card">
          <div class="state-title">
            <span class="spin"></span> Запуск превью…
          </div>
          <div class="state-text">
            Vite-сервер, Go-бэкенд и прокси с инспектором. Это может занять до
            минуты при первом запуске.
          </div>
          <div v-if="recentLogs.length" class="state-logs mono">
            <div v-for="(l, i) in recentLogs" :key="i">{{ l }}</div>
          </div>
        </div>
      </div>

      <!-- нет сессии -->
      <div v-else-if="!state.session" class="stage-state">
        <div class="state-card">
          <div class="state-title">Превью не запущено</div>
          <div class="state-text">
            Запустите превью, чтобы увидеть приложение и выбрать элементы.
          </div>
          <div class="row">
            <button class="btn primary" @click="startPreview">
              <Icon name="play" :size="14" /> Запустить превью
            </button>
          </div>
        </div>
      </div>

      <!-- превью -->
      <div v-else class="canvas-scroll">
        <div v-if="state.previewLoading" class="loading-pill">
          <span class="spin"></span> Запуск превью…
        </div>
        <div
          class="scaler"
          :style="{ width: frameW + 'px', height: frameH + 'px' }"
        >
          <div
            class="frame-resize rh-e"
            title="Потяните, чтобы изменить ширину (в пикселях)"
            @mousedown="startFrameResize($event, 'e')"
          ></div>
          <div
            class="frame-resize rh-s"
            title="Потяните, чтобы изменить высоту (в пикселях)"
            @mousedown="startFrameResize($event, 's')"
          ></div>
          <div
            class="frame-resize rh-se"
            title="Потяните, чтобы изменить ширину и высоту"
            @mousedown="startFrameResize($event, 'se')"
          ></div>
          <div
            class="device"
            :class="[
              state.target === 'android' ? 'android' : 'windows',
              state.orientation,
              { noframe: !state.showFrame, frameless: isFrameless },
            ]"
            :style="{
              width: state.viewportW + 'px',
              height: state.viewportH + 'px',
              transform: 'scale(' + zoomFactor + ')',
            }"
          >
            <div
              v-if="
                state.showFrame && state.target === 'windows' && !isFrameless
              "
              class="win-chrome"
            >
              <span class="win-icon"><Icon name="layers" :size="11" /></span>
              <span class="win-title">{{ winTitle }}</span>
              <span class="win-ctrls">
                <span class="wc">—</span>
                <span class="wc">□</span>
                <span class="wc close">×</span>
              </span>
            </div>

            <div
              v-if="state.showFrame && state.target === 'android'"
              class="and-status"
            >
              <span class="and-time">9:41</span>
              <span class="and-icons">
                <span class="sig">▮▮▮▯</span>
                <span class="wifi">◗</span>
                <span class="batt">▰</span>
              </span>
            </div>

            <div class="content">
              <iframe
                :key="iframeKey"
                :ref="setIframe"
                class="preview-frame"
                :src="state.session.url"
                allow="clipboard-read; clipboard-write"
                title="Превью приложения"
              ></iframe>
            </div>

            <div
              v-if="state.showFrame && state.target === 'android'"
              class="and-nav"
            >
              <span>◁</span>
              <span>○</span>
              <span>□</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.stage {
  position: relative;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
}

.stage-toolbar {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 6px 8px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
}

.tb-row {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
  flex-wrap: wrap;
}

.win-select {
  width: 150px;
}

.screen-select {
  width: 150px;
}

.preset-select {
  width: 140px;
}

.size-box {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.size-input {
  width: 62px;
  text-align: center;
}

.zoom-select {
  width: 92px;
}

.dim {
  color: var(--text-faint);
  font-size: 11px;
}

.segmented {
  display: inline-flex;
  padding: 2px;
  border: 1px solid var(--border-strong);
  border-radius: 6px;
  background: var(--bg);
  gap: 2px;
}

.seg-btn {
  height: 22px;
  padding: 0 8px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-dim);
  font-size: 11.5px;
  font-weight: 500;
  white-space: nowrap;
}

.seg-btn:hover {
  color: var(--text);
  background: var(--bg-hover);
}

.seg-btn.active {
  background: var(--accent);
  color: #fff;
}

.frame-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--text-dim);
  cursor: pointer;
  white-space: nowrap;
}

.url-label {
  font-size: 10.5px;
  color: var(--text-faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 190px;
  min-width: 0;
}

.stage-canvas {
  position: relative;
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background-color: var(--bg);
  background-image: radial-gradient(var(--border) 1px, transparent 1px);
  background-size: 18px 18px;
}

.canvas-scroll {
  position: relative;
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  align-items: flex-start;
  justify-content: flex-start;
  padding: 22px 20px;
}

.scaler {
  position: relative;
  flex: none;
  margin: auto;
}

.frame-resize {
  position: absolute;
  z-index: 6;
  opacity: 0;
  transition: opacity 0.12s ease;
}

.scaler:hover .frame-resize {
  opacity: 1;
}

.rh-e {
  top: 50%;
  right: -8px;
  width: 10px;
  height: 46px;
  transform: translateY(-50%);
  cursor: ew-resize;
  border-radius: 5px;
  background: linear-gradient(
    90deg,
    transparent 0 3px,
    var(--accent) 3px 7px,
    transparent 7px
  );
}

.rh-s {
  left: 50%;
  bottom: -8px;
  width: 46px;
  height: 10px;
  transform: translateX(-50%);
  cursor: ns-resize;
  border-radius: 5px;
  background: linear-gradient(
    180deg,
    transparent 0 3px,
    var(--accent) 3px 7px,
    transparent 7px
  );
}

.rh-se {
  right: -7px;
  bottom: -7px;
  width: 14px;
  height: 14px;
  cursor: nwse-resize;
  border-right: 3px solid var(--accent);
  border-bottom: 3px solid var(--accent);
  border-bottom-right-radius: 4px;
}

.icon-btn.active {
  color: var(--accent);
  border-color: var(--accent);
  background: var(--accent-soft);
}

.device {
  position: absolute;
  top: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  transform-origin: top left;
  background: #fff;
  box-shadow:
    0 14px 40px rgba(0, 0, 0, 0.4),
    0 0 0 1px var(--border-strong);
}

.device.windows {
  border-radius: 8px;
}

.device.android {
  border-radius: 22px;
  border: 7px solid #1c2129;
  background: #0c0f13;
}

.device.android .content {
  background: #fff;
}

.device.noframe {
  border-radius: 0;
  border: none;
}

.win-chrome {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  flex: none;
  padding: 0 0 0 9px;
  background: #1b2028;
  color: #c9d1dc;
  border-bottom: 1px solid #2a313c;
  font-size: 12px;
}

.win-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border-radius: 4px;
  background: var(--accent);
  color: #fff;
  flex: none;
}

.win-title {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: 500;
}

.win-ctrls {
  display: inline-flex;
  align-self: stretch;
  flex: none;
}

.win-ctrls .wc {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  font-size: 12px;
  color: #9aa5b4;
}

.win-ctrls .wc.close:hover {
  background: #d64545;
  color: #fff;
}

.and-status {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 24px;
  flex: none;
  padding: 0 14px;
  background: #0c0f13;
  color: #d5dbe4;
  font-size: 11px;
  font-weight: 600;
}

.and-icons {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 10px;
  letter-spacing: -0.02em;
}

.and-nav {
  display: flex;
  align-items: center;
  justify-content: space-around;
  height: 28px;
  flex: none;
  background: #0c0f13;
  color: #9aa5b4;
  font-size: 12px;
  padding: 0 34px;
}

.content {
  position: relative;
  flex: 1;
  min-height: 0;
  background: #fff;
}

.preview-frame {
  display: block;
  width: 100%;
  height: 100%;
  border: 0;
  background: #fff;
}

.loading-pill {
  position: absolute;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 5;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 11px;
  border-radius: 16px;
  border: 1px solid var(--border-strong);
  background: var(--bg-panel);
  box-shadow: var(--shadow);
  font-size: 11.5px;
  color: var(--text-dim);
}

.stage-state {
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.state-card {
  width: min(520px, 100%);
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg-panel);
  box-shadow: var(--shadow);
}

.state-card.error-card {
  border-color: var(--danger);
}

.state-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 600;
}

.error-card .state-title {
  color: var(--danger);
}

.state-text {
  color: var(--text-dim);
  font-size: 12px;
  line-height: 1.5;
}

.state-logs {
  max-height: 180px;
  overflow: auto;
  padding: 7px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg);
  font-size: 10.5px;
  line-height: 1.5;
  color: var(--text-dim);
  white-space: pre-wrap;
  word-break: break-word;
}

.hints-btn {
  position: relative;
}

.hint-badge {
  position: absolute;
  top: -3px;
  right: -3px;
  min-width: 14px;
  height: 14px;
  padding: 0 3px;
  border-radius: 7px;
  background: var(--accent);
  color: #fff;
  font-size: 9px;
  font-weight: 700;
  line-height: 14px;
  text-align: center;
}

.hints-pop {
  position: absolute;
  top: 76px;
  left: 8px;
  z-index: 40;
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

.hints-head {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 7px 8px;
  border-bottom: 1px solid var(--border);
  color: var(--text-dim);
  flex: none;
}

.hints-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.hints-status {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--text-dim);
}

.hints-status.ok {
  color: var(--ok);
}

.hints-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 9px 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.hints-empty {
  display: flex;
  flex-direction: column;
  gap: 7px;
  font-size: 12px;
  color: var(--text-dim);
}

.hints-summary {
  font-size: 12px;
  line-height: 1.45;
  color: var(--text);
}

.hints-param {
  font-size: 11.5px;
  color: var(--text-dim);
}

.hints-notes {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.hints-note {
  font-size: 11.5px;
  line-height: 1.4;
  color: var(--text-dim);
}

.hints-error {
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--warn);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 11.5px;
  line-height: 1.4;
}

.hints-section {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.hints-section-title {
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--text-dim);
}

.hints-bp {
  font-size: 11.5px;
  color: var(--text-dim);
}

.hint-panel {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 7px 8px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
}

.hint-panel-head {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.hint-panel-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hint-panel-how {
  font-size: 11.5px;
  line-height: 1.4;
  color: var(--text-dim);
}
</style>
