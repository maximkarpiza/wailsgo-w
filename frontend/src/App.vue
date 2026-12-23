<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { state, initStudio } from "./store";
import Icon from "./components/Icon.vue";
import WelcomeScreen from "./components/WelcomeScreen.vue";
import TopBar from "./components/TopBar.vue";
import LayersPanel from "./components/LayersPanel.vue";
import ScreensPanel from "./components/ScreensPanel.vue";
import ComponentsPanel from "./components/ComponentsPanel.vue";
import WindowsPanel from "./components/WindowsPanel.vue";
import PreviewStage from "./components/PreviewStage.vue";
import PropertiesPanel from "./components/PropertiesPanel.vue";
import EventsPanel from "./components/EventsPanel.vue";
import AnimationsPanel from "./components/AnimationsPanel.vue";
import ThemePanel from "./components/ThemePanel.vue";
import AIAssistantPanel from "./components/AIAssistantPanel.vue";
import GoPanel from "./components/GoPanel.vue";
import GoEditorModal from "./components/GoEditorModal.vue";
import CommandPalette from "./components/CommandPalette.vue";
import ShortcutsModal from "./components/ShortcutsModal.vue";
import BackupsModal from "./components/BackupsModal.vue";
import IssuesModal from "./components/IssuesModal.vue";
import DisplayPromptModal from "./components/DisplayPromptModal.vue";
import StatusBar from "./components/StatusBar.vue";
import JobsDrawer from "./components/JobsDrawer.vue";
import Toasts from "./components/Toasts.vue";
import AndroidModal from "./components/AndroidModal.vue";

const LEFT_DEFAULT = 280;
const RIGHT_DEFAULT = 320;
const LEFT_MIN = 190;
const LEFT_MAX = 620;
const RIGHT_MIN = 220;
const RIGHT_MAX = 760;
const CENTER_MIN = 360;

function loadPanelWidth(
  key: string,
  def: number,
  min: number,
  max: number,
): number {
  try {
    const v = Number(localStorage.getItem(key));
    if (Number.isFinite(v) && v >= min && v <= max) return Math.round(v);
  } catch {
    /* ignore */
  }
  return def;
}

const leftWidth = ref(
  loadPanelWidth("studio.leftWidth", LEFT_DEFAULT, LEFT_MIN, LEFT_MAX),
);
const rightWidth = ref(
  loadPanelWidth("studio.rightWidth", RIGHT_DEFAULT, RIGHT_MIN, RIGHT_MAX),
);
const dragSide = ref<"left" | "right" | null>(null);
let dragStartX = 0;
let dragStartW = 0;

function maxPanelWidth(side: "left" | "right"): number {
  const total = window.innerWidth || 1280;
  if (side === "left") {
    return Math.max(
      LEFT_MIN,
      Math.min(LEFT_MAX, total - rightWidth.value - CENTER_MIN),
    );
  }
  return Math.max(
    RIGHT_MIN,
    Math.min(RIGHT_MAX, total - leftWidth.value - CENTER_MIN),
  );
}

function clampPanels() {
  leftWidth.value = Math.min(
    maxPanelWidth("left"),
    Math.max(LEFT_MIN, leftWidth.value),
  );
  rightWidth.value = Math.min(
    maxPanelWidth("right"),
    Math.max(RIGHT_MIN, rightWidth.value),
  );
}

function savePanelWidths() {
  try {
    localStorage.setItem("studio.leftWidth", String(leftWidth.value));
    localStorage.setItem("studio.rightWidth", String(rightWidth.value));
  } catch {
    /* ignore */
  }
}

function startResize(side: "left" | "right", e: MouseEvent) {
  if (e.button !== 0) return;
  e.preventDefault();
  dragSide.value = side;
  dragStartX = e.clientX;
  dragStartW = side === "left" ? leftWidth.value : rightWidth.value;
  document.body.style.userSelect = "none";
  document.body.style.cursor = "col-resize";
  window.addEventListener("mousemove", onResizeMove);
  window.addEventListener("mouseup", stopResize);
}

function onResizeMove(e: MouseEvent) {
  const side = dragSide.value;
  if (!side) return;
  const dx = e.clientX - dragStartX;
  if (side === "left") {
    const w = Math.min(
      maxPanelWidth("left"),
      Math.max(LEFT_MIN, dragStartW + dx),
    );
    leftWidth.value = Math.round(w);
  } else {
    const w = Math.min(
      maxPanelWidth("right"),
      Math.max(RIGHT_MIN, dragStartW - dx),
    );
    rightWidth.value = Math.round(w);
  }
}

function stopResize() {
  if (!dragSide.value) return;
  dragSide.value = null;
  document.body.style.userSelect = "";
  document.body.style.cursor = "";
  window.removeEventListener("mousemove", onResizeMove);
  window.removeEventListener("mouseup", stopResize);
  savePanelWidths();
}

function resetPanelWidth(side: "left" | "right") {
  if (side === "left") leftWidth.value = LEFT_DEFAULT;
  else rightWidth.value = RIGHT_DEFAULT;
  savePanelWidths();
}

onMounted(() => {
  initStudio();
  clampPanels();
  window.addEventListener("resize", clampPanels);
});

onBeforeUnmount(() => {
  window.removeEventListener("resize", clampPanels);
  stopResize();
});
</script>

<template>
  <div class="app-root">
    <WelcomeScreen v-if="!state.project" />
    <template v-else>
      <TopBar />
      <div class="workspace" :class="{ resizing: !!dragSide }">
        <aside class="side left" :style="{ width: leftWidth + 'px' }">
          <div class="tabs tabs-compact">
            <button
              class="tab"
              :class="{ active: state.leftTab === 'layers' }"
              title="Дерево DOM и слои"
              @click="state.leftTab = 'layers'"
            >
              Слои
            </button>
            <button
              class="tab"
              :class="{ active: state.leftTab === 'screens' }"
              title="Экраны приложения: переключение маршрутов в превью"
              @click="state.leftTab = 'screens'"
            >
              Экраны
            </button>
            <button
              class="tab"
              :class="{ active: state.leftTab === 'components' }"
              title="Каталог компонентов"
              @click="state.leftTab = 'components'"
            >
              Каталог
            </button>
            <button
              class="tab"
              :class="{ active: state.leftTab === 'windows' }"
              title="Окна приложения"
              @click="state.leftTab = 'windows'"
            >
              Окна
            </button>
            <button
              class="tab"
              :class="{ active: state.leftTab === 'go' }"
              title="Go-бэкенд: пакеты, файлы, символы и действия"
              @click="state.leftTab = 'go'"
            >
              Go
            </button>
          </div>
          <div class="panel-host">
            <LayersPanel v-if="state.leftTab === 'layers'" />
            <ScreensPanel v-else-if="state.leftTab === 'screens'" />
            <ComponentsPanel v-else-if="state.leftTab === 'components'" />
            <WindowsPanel v-else-if="state.leftTab === 'windows'" />
            <GoPanel v-else />
          </div>
        </aside>

        <div
          class="resizer"
          :class="{ active: dragSide === 'left' }"
          title="Потяните, чтобы изменить ширину левой панели. Двойной клик — сброс"
          @mousedown="startResize('left', $event)"
          @dblclick="resetPanelWidth('left')"
        ></div>

        <main class="center">
          <PreviewStage />
        </main>

        <div
          class="resizer"
          :class="{ active: dragSide === 'right' }"
          title="Потяните, чтобы изменить ширину правой панели. Двойной клик — сброс"
          @mousedown="startResize('right', $event)"
          @dblclick="resetPanelWidth('right')"
        ></div>

        <aside class="side right" :style="{ width: rightWidth + 'px' }">
          <div class="tabs tabs-compact">
            <button
              class="tab"
              :class="{ active: state.rightTab === 'props' }"
              title="Свойства элемента"
              @click="state.rightTab = 'props'"
            >
              Свойства
            </button>
            <button
              class="tab"
              :class="{ active: state.rightTab === 'events' }"
              title="События и привязка Go-биндингов"
              @click="state.rightTab = 'events'"
            >
              События
            </button>
            <button
              class="tab"
              :class="{ active: state.rightTab === 'animations' }"
              title="Анимации: hover, загрузка, прокрутка"
              @click="state.rightTab = 'animations'"
            >
              Анимации
            </button>
            <button
              class="tab"
              :class="{ active: state.rightTab === 'theme' }"
              title="Тема проекта: CSS-переменные"
              @click="state.rightTab = 'theme'"
            >
              Тема
            </button>
            <button
              class="tab"
              :class="{ active: state.rightTab === 'ai' }"
              title="ИИ-ассистент"
              @click="state.rightTab = 'ai'"
            >
              ИИ
            </button>
          </div>
          <div class="panel-host">
            <PropertiesPanel v-if="state.rightTab === 'props'" />
            <EventsPanel v-else-if="state.rightTab === 'events'" />
            <AnimationsPanel v-else-if="state.rightTab === 'animations'" />
            <ThemePanel v-else-if="state.rightTab === 'theme'" />
            <AIAssistantPanel v-else />
          </div>
        </aside>
      </div>
      <StatusBar />
      <JobsDrawer />
      <AndroidModal v-if="state.androidModal" />
      <CommandPalette v-if="state.paletteOpen" />
      <ShortcutsModal v-if="state.shortcutsOpen" />
      <BackupsModal v-if="state.backupsOpen" />
      <IssuesModal v-if="state.issuesOpen" />
      <GoEditorModal v-if="state.goEditor" />
      <DisplayPromptModal />
    </template>
    <Toasts />
  </div>
</template>

<style scoped>
.app-root {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: var(--bg);
}

.workspace {
  flex: 1;
  min-height: 0;
  display: flex;
  overflow: hidden;
}

.side {
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--bg-panel);
  flex: none;
}

.side.left {
  width: 280px;
  border-right: 1px solid var(--border);
}

.side.right {
  width: 320px;
  border-left: 1px solid var(--border);
}

.panel-host {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.center {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

@media (max-width: 1180px) {
  .side.left {
    width: 250px;
  }
  .side.right {
    width: 286px;
  }
}

.resizer {
  flex: none;
  width: 7px;
  margin: 0 -3px;
  position: relative;
  z-index: 30;
  cursor: col-resize;
  background: transparent;
}

.resizer::after {
  content: "";
  position: absolute;
  top: 0;
  bottom: 0;
  left: 3px;
  width: 1px;
  background: transparent;
  transition:
    background 0.12s ease,
    box-shadow 0.12s ease;
}

.resizer:hover::after,
.resizer.active::after {
  background: var(--accent);
  box-shadow: 0 0 0 1px var(--accent);
}

.resizer:hover,
.resizer.active {
  background: rgba(76, 141, 255, 0.08);
}

.workspace.resizing .center {
  pointer-events: none;
}

.tabs-compact {
  gap: 1px;
  padding: 4px 4px 0;
}

.tabs-compact .tab {
  padding: 0 6px;
  font-size: 11px;
  gap: 3px;
  white-space: nowrap;
}
</style>
