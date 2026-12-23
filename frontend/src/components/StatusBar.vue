<script setup lang="ts">
import { computed } from "vue";
import Icon from "./Icon.vue";
import { state, runIssues, loadBackups } from "../store";

const project = computed(() => state.project);
const sel = computed(() => state.selected);

const targetLabel = computed(() => {
  const t = project.value?.targets.find((x) => x.id === state.target);
  return t?.label || state.target;
});

const sizeText = computed(() => `${state.viewportW}×${state.viewportH}`);
</script>

<template>
  <footer class="statusbar">
    <span class="status-text" :title="state.lastStatus">{{
      state.lastStatus
    }}</span>

    <span class="sb-sep"></span>
    <span
      class="sb-item autosave-item"
      title="Изменения сразу записываются в файлы"
    >
      <Icon name="check" :size="12" /> Автосохранение включено
    </span>

    <span class="sb-sep"></span>
    <span v-if="sel" class="sb-item mono sb-sel" :title="sel.id">
      {{ sel.tag }} · {{ sel.id }}
    </span>
    <span v-else class="sb-item dim">Элемент не выбран</span>

    <span class="spacer"></span>

    <button
      class="btn sm ghost"
      title="Проверка экрана: дубли id, alt, подписи, ссылки, inline-стили…"
      @click="runIssues"
    >
      <Icon name="check" :size="12" /> Проверка
    </button>
    <button
      class="btn sm ghost"
      title="Бэкапы проекта (автоснимки каждые 3 минуты)"
      @click="loadBackups"
    >
      <Icon name="archive" :size="12" /> Бэкапы
    </button>
    <button
      class="btn sm ghost"
      title="Горячие клавиши и приёмы (?)"
      @click="state.shortcutsOpen = true"
    >
      ?
    </button>

    <span class="sb-sep"></span>
    <span v-if="state.activeJobs.length" class="sb-jobs">
      <span
        v-for="j in state.activeJobs"
        :key="j.id"
        class="job-pill"
        :title="'Задача ' + j.id"
      >
        <span class="spin"></span>
        <span class="mono">{{ j.kind }}</span>
      </span>
      <button
        class="btn sm"
        title="Открыть логи задач"
        @click="state.jobsOpen = true"
      >
        <Icon name="terminal" :size="13" /> Логи
      </button>
    </span>
    <button
      v-else
      class="btn sm ghost"
      title="Логи фоновых задач"
      @click="state.jobsOpen = true"
    >
      <Icon name="terminal" :size="13" /> Логи
    </button>

    <span class="sb-sep"></span>
    <span class="sb-item">
      <Icon
        :name="state.target === 'android' ? 'android' : 'desktop'"
        :size="13"
      />
      {{ targetLabel }} · <span class="mono">{{ sizeText }}</span>
    </span>

    <span class="sb-sep"></span>
    <span class="sb-item mono" title="Версия Wails в проекте">
      Wails {{ project?.wailsVersion || "—" }}
    </span>
  </footer>
</template>

<style scoped>
.statusbar {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 26px;
  padding: 0 9px;
  flex: none;
  background: var(--bg-panel);
  border-top: 1px solid var(--border);
  font-size: 11.5px;
  color: var(--text-dim);
  overflow: hidden;
  white-space: nowrap;
}

.status-text {
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 60px;
  max-width: 300px;
  color: var(--text);
}

.sb-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
}

.sb-sel {
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 280px;
  min-width: 0;
}

.dim {
  color: var(--text-faint);
}

.sb-sep {
  width: 1px;
  height: 13px;
  background: var(--border);
  flex: none;
}

.autosave-item {
  color: var(--ok);
}

.sb-jobs {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: none;
}

.job-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 7px;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--bg-elevated);
  color: var(--text);
  font-size: 11px;
}

.statusbar .btn.sm {
  height: 20px;
  padding: 0 6px;
  font-size: 11px;
}

@media (max-width: 1180px) {
  .sb-sel {
    max-width: 150px;
  }
  .status-text {
    max-width: 180px;
  }
}
</style>
