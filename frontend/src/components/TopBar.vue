<script setup lang="ts">
import { computed } from "vue";
import Icon from "./Icon.vue";
import {
  state,
  pickAndOpenProject,
  setTarget,
  undo,
  redo,
  toggleTheme,
  launchRealApp,
  openAndroidModal,
} from "../store";

const backendReal = computed(() => state.session?.backend === "real");

const backendLabel = computed(() => {
  if (state.previewLoading) return "запуск…";
  if (state.previewError) return "недоступен";
  if (!state.session) return "не запущен";
  return backendReal.value ? "настоящий" : "недоступен";
});

const backendTitle = computed(() => {
  if (state.session?.warning) return state.session.warning;
  if (state.previewError) return state.previewError;
  if (backendReal.value)
    return "Превью работает с настоящим Go-бэкендом (server-режим)";
  return "Go-бэкенд в превью недоступен — интерфейс работает без него";
});

function onTargetClick(t: { id: string; available: boolean; note?: string }) {
  if (!t.available) return;
  void setTarget(t.id);
}
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="brand-mark"><Icon name="layers" :size="15" /></span>
      <span class="brand-name">WailsGo Studio</span>
    </div>

    <div class="project-info" :title="state.project?.path || ''">
      <span class="project-name">{{ state.project?.name || "Проект" }}</span>
      <span class="project-path">{{ state.project?.path }}</span>
    </div>

    <button class="btn sm" :disabled="state.busy" @click="pickAndOpenProject">
      <Icon name="folder" :size="14" /> Открыть проект
    </button>

    <div class="segmented" role="group" aria-label="Цель сборки">
      <button
        v-for="t in state.project?.targets || []"
        :key="t.id"
        class="seg-btn"
        :class="{ active: state.target === t.id }"
        :disabled="!t.available"
        :title="t.available ? t.note || t.label : 'Цель недоступна в проекте'"
        @click="onTargetClick(t)"
      >
        {{ t.label }}
      </button>
    </div>

    <div class="tb-group">
      <button
        class="icon-btn"
        title="Отменить (Undo)"
        :disabled="state.undoDepth === 0"
        @click="undo"
      >
        <Icon name="undo" :size="15" />
      </button>
      <button
        class="icon-btn"
        title="Повторить (Redo)"
        :disabled="state.redoDepth === 0"
        @click="redo"
      >
        <Icon name="redo" :size="15" />
      </button>
    </div>

    <span
      class="badge ok autosave"
      title="Изменения сразу записываются в файлы проекта"
    >
      <Icon name="check" :size="11" /> Автосохранение
    </span>

    <div class="tb-spacer"></div>

    <div
      class="backend"
      :class="{
        real: backendReal && !state.previewError,
        warn: !backendReal || !!state.previewError,
      }"
      :title="backendTitle"
    >
      <span class="dot"></span>
      <span class="backend-prefix">Go-бэкенд: </span>{{ backendLabel }}
    </div>

    <button
      class="btn sm"
      title="Собрать и запустить настоящее приложение"
      @click="launchRealApp"
    >
      <Icon name="play" :size="13" /> Запустить приложение
    </button>
    <button
      class="btn sm"
      title="Собрать APK и запустить на Android"
      @click="openAndroidModal"
    >
      <Icon name="android" :size="14" /> Запустить на Android
    </button>

    <button
      class="icon-btn"
      :title="state.theme === 'dark' ? 'Светлая тема' : 'Тёмная тема'"
      @click="toggleTheme"
    >
      <Icon :name="state.theme === 'dark' ? 'sun' : 'moon'" :size="15" />
    </button>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 42px;
  padding: 0 8px;
  flex: none;
  background: var(--bg-panel);
  border-bottom: 1px solid var(--border);
  overflow: hidden;
}

.brand {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
}

.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
}

.brand-name {
  font-weight: 700;
  font-size: 13px;
  letter-spacing: -0.01em;
  white-space: nowrap;
}

.project-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
  max-width: 170px;
  padding-left: 8px;
  margin-left: 2px;
  border-left: 1px solid var(--border);
  line-height: 1.25;
}

.project-name {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.project-path {
  font-size: 10.5px;
  color: var(--text-faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.segmented {
  display: inline-flex;
  flex: none;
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

.seg-btn:hover:not(:disabled) {
  color: var(--text);
  background: var(--bg-hover);
}

.seg-btn.active {
  background: var(--accent);
  color: #fff;
}

.seg-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.tb-group {
  display: flex;
  gap: 1px;
  flex: none;
}

.autosave {
  flex: none;
}

.tb-spacer {
  flex: 1;
  min-width: 0;
}

.backend {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  white-space: nowrap;
  flex: none;
  padding: 3px 7px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
}

.backend .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
}

.backend.real {
  color: var(--ok);
  border-color: var(--ok);
  background: var(--ok-soft);
}

.backend.real .dot {
  background: var(--ok);
}

.backend.warn {
  color: var(--warn);
  border-color: var(--warn);
  background: var(--warn-soft);
}

.backend.warn .dot {
  background: var(--warn);
}

.topbar .btn.sm,
.topbar .icon-btn {
  flex: none;
}

@media (max-width: 1320px) {
  .project-path {
    display: none;
  }
  .project-info {
    max-width: 110px;
  }
}

@media (max-width: 1220px) {
  .backend-prefix {
    display: none;
  }
  .topbar {
    gap: 5px;
  }
}

@media (max-width: 1120px) {
  .autosave {
    font-size: 10.5px;
    padding: 0 5px;
  }
  .brand-name {
    font-size: 12.5px;
  }
  .project-info {
    display: none;
  }
}
</style>
