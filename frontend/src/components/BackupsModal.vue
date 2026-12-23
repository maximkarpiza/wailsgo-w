<script setup lang="ts">
import { onBeforeUnmount, onMounted } from "vue";
import Icon from "./Icon.vue";
import { state, loadBackups, backupNow, restoreBackup } from "../store";

function close() {
  state.backupsOpen = false;
}

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.stopPropagation();
    close();
  }
}

onMounted(() => {
  window.addEventListener("keydown", onKey, true);
  void loadBackups();
});
onBeforeUnmount(() => window.removeEventListener("keydown", onKey, true));
</script>

<template>
  <div class="modal-backdrop" @click.self="close">
    <div class="modal backups-modal" role="dialog" aria-label="Бэкапы">
      <div class="modal-head">
        <Icon name="archive" :size="16" />
        <span>Бэкапы проекта</span>
        <span class="spacer"></span>
        <button class="icon-btn" title="Закрыть" @click="close">
          <Icon name="x" :size="15" />
        </button>
      </div>
      <div class="modal-body bk-body">
        <div class="bk-note">
          Снимки исходников создаются автоматически каждые 3 минуты, если файлы
          изменились (и вручную кнопкой ниже). Хранятся последние 15 снимков.
          Восстановление можно отменить через <b>Ctrl+Z</b>.
        </div>
        <div class="row bk-actions">
          <button
            class="btn sm primary"
            title="Создать снимок сейчас"
            @click="backupNow"
          >
            <Icon name="plus" :size="12" /> Создать бэкап сейчас
          </button>
          <span class="spacer"></span>
          <button class="btn sm" title="Обновить список" @click="loadBackups">
            <Icon name="refresh" :size="12" /> Обновить
          </button>
        </div>

        <div v-if="state.backupsLoading" class="row loading-row">
          <span class="spin"></span><span>Загрузка…</span>
        </div>
        <div v-else-if="!state.backups.length" class="bk-empty">
          Бэкапов пока нет — они появятся после первого изменения файлов или по
          кнопке.
        </div>
        <div v-else class="bk-list">
          <div v-for="b in state.backups" :key="b.id" class="bk-item">
            <div class="bk-main">
              <div class="bk-time mono">{{ b.time }}</div>
              <div class="bk-meta">
                <span>{{ b.files }} файлов</span>
                <span class="bk-id mono" :title="b.path">{{ b.id }}</span>
              </div>
            </div>
            <button
              class="btn sm"
              :title="'Восстановить файлы из снимка ' + b.time"
              @click="restoreBackup(b.id)"
            >
              <Icon name="reset" :size="12" /> Восстановить
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.backups-modal {
  width: min(560px, calc(100vw - 32px));
}

.bk-body {
  padding: 10px 14px 14px;
  max-height: min(72vh, 620px);
  overflow: auto;
}

.bk-note {
  font-size: 11.5px;
  color: var(--text-dim);
  line-height: 1.5;
  padding: 7px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  margin-bottom: 8px;
}

.bk-note b {
  color: var(--text);
}

.bk-actions {
  margin-bottom: 8px;
}

.bk-empty {
  font-size: 12px;
  color: var(--text-faint);
  padding: 14px 4px;
  text-align: center;
}

.bk-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.bk-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
}

.bk-main {
  flex: 1;
  min-width: 0;
}

.bk-time {
  font-size: 12px;
  color: var(--text);
}

.bk-meta {
  display: flex;
  gap: 8px;
  font-size: 10.5px;
  color: var(--text-faint);
  margin-top: 2px;
}

.bk-id {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
