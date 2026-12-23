<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import Icon from "./Icon.vue";
import { state, runIssues, selectById, setMode } from "../store";

const collapsed = ref<Record<string, boolean>>({});

const total = computed(() =>
  state.issues.reduce((n, g) => n + (g.items?.length || 0), 0),
);

function close() {
  state.issuesOpen = false;
}

function toggle(id: string) {
  collapsed.value[id] = !collapsed.value[id];
}

function go(item: { id: string }) {
  if (!item.id) return;
  setMode("select");
  selectById(item.id);
  close();
}

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.stopPropagation();
    close();
  }
}

onMounted(() => window.addEventListener("keydown", onKey, true));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey, true));
</script>

<template>
  <div class="modal-backdrop" @click.self="close">
    <div class="modal issues-modal" role="dialog" aria-label="Проверка">
      <div class="modal-head">
        <Icon name="check" :size="16" />
        <span>Проверка экрана</span>
        <span v-if="total" class="iss-total">{{ total }}</span>
        <span class="spacer"></span>
        <button
          class="btn sm"
          title="Запустить проверку ещё раз"
          @click="runIssues"
        >
          <Icon name="refresh" :size="12" /> Проверить снова
        </button>
        <button class="icon-btn" title="Закрыть" @click="close">
          <Icon name="x" :size="15" />
        </button>
      </div>
      <div class="modal-body iss-body">
        <div v-if="state.issuesLoading" class="row loading-row">
          <span class="spin"></span><span>Анализ текущего экрана…</span>
        </div>
        <template v-else>
          <div v-if="!state.issues.length" class="iss-ok">
            <div class="iss-ok-ico"><Icon name="check" :size="22" /></div>
            <div class="iss-ok-title">Проблем не найдено</div>
            <div class="iss-ok-text">
              Дубли id, alt у картинок, подписи полей, пустые ссылки,
              inline-стили и скрытые элементы — всё в порядке.
            </div>
          </div>
          <div v-else class="iss-list">
            <div v-for="g in state.issues" :key="g.id" class="iss-group">
              <button class="iss-head" @click="toggle(g.id)">
                <Icon
                  name="chevron"
                  :size="12"
                  class="iss-chev"
                  :class="{ open: !collapsed[g.id] }"
                />
                <span class="iss-dot" :class="g.severity"></span>
                <span class="iss-title">{{ g.title }}</span>
                <span class="iss-count">{{ g.items.length }}</span>
                <span class="spacer"></span>
                <span class="iss-sev">{{
                  g.severity === "error"
                    ? "ошибка"
                    : g.severity === "warn"
                      ? "предупреждение"
                      : "заметка"
                }}</span>
              </button>
              <div v-if="!collapsed[g.id]" class="iss-body-group">
                <div class="iss-desc">{{ g.description }}</div>
                <div class="iss-items">
                  <button
                    v-for="(it, i) in g.items"
                    :key="g.id + i"
                    class="iss-item"
                    :class="{ clickable: !!it.id }"
                    :title="it.id ? 'Выбрать элемент в превью' : ''"
                    @click="go(it)"
                  >
                    <span class="iss-item-label mono">{{ it.label }}</span>
                    <span class="iss-item-text">{{ it.text }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.issues-modal {
  width: min(620px, calc(100vw - 32px));
}

.iss-total {
  font-size: 10.5px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 9px;
  background: var(--warn-soft);
  color: var(--warn);
}

.iss-body {
  padding: 10px 14px 14px;
  max-height: min(74vh, 640px);
  overflow: auto;
}

.iss-ok {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 22px 10px;
  text-align: center;
}

.iss-ok-ico {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--ok);
  background: var(--ok-soft);
}

.iss-ok-title {
  font-size: 13px;
  font-weight: 600;
}

.iss-ok-text {
  font-size: 11.5px;
  color: var(--text-faint);
  max-width: 380px;
  line-height: 1.5;
}

.iss-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.iss-group {
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
  overflow: hidden;
}

.iss-head {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border: none;
  background: transparent;
  color: var(--text);
  font-size: 12px;
  font-weight: 600;
  text-align: left;
}

.iss-head:hover {
  background: var(--bg-hover);
}

.iss-chev {
  transition: transform 0.12s ease;
  color: var(--text-faint);
}

.iss-chev.open {
  transform: rotate(90deg);
}

.iss-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
}

.iss-dot.error {
  background: var(--danger);
}

.iss-dot.warn {
  background: var(--warn);
}

.iss-dot.info {
  background: var(--accent);
}

.iss-count {
  font-size: 10px;
  padding: 0 5px;
  border-radius: 8px;
  background: var(--bg-hover);
  color: var(--text-dim);
}

.iss-sev {
  font-size: 10px;
  color: var(--text-faint);
  font-weight: 400;
}

.iss-body-group {
  padding: 4px 8px 8px;
  border-top: 1px solid var(--border);
  background: var(--bg-panel);
}

.iss-desc {
  font-size: 11px;
  color: var(--text-dim);
  line-height: 1.45;
  margin-bottom: 5px;
}

.iss-items {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.iss-item {
  display: flex;
  align-items: baseline;
  gap: 8px;
  width: 100%;
  padding: 3px 5px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-dim);
  text-align: left;
  font-size: 11px;
  cursor: default;
}

.iss-item.clickable {
  cursor: pointer;
}

.iss-item.clickable:hover {
  background: var(--accent-soft);
  color: var(--text);
}

.iss-item-label {
  flex: none;
  color: var(--accent);
  font-size: 10.5px;
}

.iss-item-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-faint);
}
</style>
