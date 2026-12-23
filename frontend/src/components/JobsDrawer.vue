<script setup lang="ts">
import { nextTick, ref, watch } from "vue";
import Icon from "./Icon.vue";
import { state, clearJobLogs, stopJob } from "../store";

const logEl = ref<HTMLElement | null>(null);

async function scrollToEnd() {
  await nextTick();
  if (logEl.value) logEl.value.scrollTop = logEl.value.scrollHeight;
}

watch(() => state.jobLines.length, scrollToEnd);
watch(
  () => state.jobsOpen,
  (open) => {
    if (open) void scrollToEnd();
  },
);
</script>

<template>
  <div v-if="state.jobsOpen" class="drawer">
    <div class="drawer-head">
      <Icon name="terminal" :size="15" />
      <span class="drawer-title">Логи задач</span>
      <span class="dim">{{ state.jobLines.length }} строк</span>
      <span class="spacer"></span>
      <span v-for="j in state.activeJobs" :key="j.id" class="job-pill">
        <span class="spin"></span>
        <span class="mono">{{ j.id }}</span>
        <span class="dim">{{ j.kind }}</span>
        <button
          class="btn sm"
          :title="'Остановить задачу ' + j.id"
          @click="stopJob(j.id)"
        >
          <Icon name="stop" :size="11" /> Остановить
        </button>
      </span>
      <button
        class="btn sm"
        :disabled="!state.jobLines.length"
        @click="clearJobLogs"
      >
        Очистить
      </button>
      <button class="icon-btn" title="Закрыть" @click="state.jobsOpen = false">
        <Icon name="x" :size="15" />
      </button>
    </div>
    <div ref="logEl" class="drawer-body mono">
      <template v-if="state.jobLines.length">
        <div
          v-for="(l, i) in state.jobLines"
          :key="i"
          class="log-line"
          :class="{ err: l.done && l.ok === false }"
        >
          <span class="log-prefix">[{{ l.jobId }} {{ l.kind }}]</span>
          <span class="log-text">{{ l.line }}</span>
        </div>
      </template>
      <div v-else class="log-empty">
        Логов пока нет — запустите приложение или сборку на Android.
      </div>
    </div>
  </div>
</template>

<style scoped>
.drawer {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 26px;
  z-index: 60;
  height: min(44vh, 380px);
  display: flex;
  flex-direction: column;
  background: var(--bg-panel);
  border-top: 1px solid var(--border-strong);
  box-shadow: 0 -12px 32px rgba(0, 0, 0, 0.35);
}

.drawer-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 9px;
  flex: none;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
}

.drawer-title {
  font-weight: 600;
}

.dim {
  color: var(--text-faint);
  font-size: 11px;
}

.job-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 4px 1px 7px;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--bg-elevated);
  font-size: 11px;
}

.job-pill .btn.sm {
  height: 20px;
  font-size: 10.5px;
  padding: 0 5px;
}

.drawer-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 6px 9px;
  background: var(--bg);
  font-size: 11px;
  line-height: 1.55;
}

.log-line {
  display: flex;
  gap: 6px;
  white-space: pre-wrap;
  word-break: break-word;
}

.log-prefix {
  color: var(--text-faint);
  flex: none;
}

.log-text {
  color: var(--text);
  min-width: 0;
}

.log-line.err .log-text {
  color: var(--danger);
}

.log-empty {
  color: var(--text-faint);
  padding: 14px 4px;
  font-family: var(--sans);
  font-size: 12px;
}
</style>
