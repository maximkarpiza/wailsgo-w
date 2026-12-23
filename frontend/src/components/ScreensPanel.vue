<script setup lang="ts">
import { computed, ref } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import {
  state,
  routeMatches,
  navigateToScreen,
  setMode,
  rescanProject,
} from "../store";

const screens = computed(() => state.project?.screens || []);
const activePath = computed(
  () => screens.value.find((s) => routeMatches(s.path))?.path || "",
);
const currentOutside = computed(
  () => !!state.currentRoute && !activePath.value,
);
const custom = ref("");

function go(path: string) {
  navigateToScreen(path);
}

function goCustom() {
  const v = custom.value.trim();
  if (!v) return;
  navigateToScreen(v);
  custom.value = "";
}

function interact() {
  setMode("interact");
  state.lastStatus = "Режим «Взаимодействие»: клики уходят в приложение";
}
</script>

<template>
  <div class="side-panel">
    <div class="panel-scroll screens">
      <div class="screens-head">
        <span class="screens-title">Экраны приложения</span>
        <InfoTip
          text="Маршруты найдены в коде фронтенда (hash- или history-роутер). Клик по экрану переключает превью; после правок и HMR текущий экран сохраняется. Если экран открыт вручную (кликом по вкладкам приложения в режиме «Взаимодействие»), активный пункт обновится сам."
        />
        <span class="spacer"></span>
        <button
          class="icon-btn sm"
          title="Пересканировать проект и обновить список экранов"
          @click="rescanProject"
        >
          <Icon name="refresh" :size="13" />
        </button>
      </div>

      <div class="current-route" title="Текущий маршрут в превью">
        <span class="cr-label">Сейчас:</span>
        <span class="cr-value mono">{{ state.currentRoute || "—" }}</span>
      </div>

      <div v-if="screens.length" class="screen-list">
        <button
          v-for="s in screens"
          :key="s.path"
          class="screen-item"
          :class="{ active: activePath === s.path }"
          :title="s.label + ' — ' + s.path"
          @click="go(s.path)"
        >
          <span class="screen-dot"></span>
          <span class="screen-label">{{ s.label }}</span>
          <span class="screen-path mono">{{ s.path }}</span>
          <Icon
            v-if="activePath === s.path"
            name="check"
            :size="12"
            class="screen-check"
          />
        </button>
        <div
          v-if="currentOutside"
          class="screen-item active current-outside"
          title="Текущий экран не входит в список статических маршрутов"
        >
          <span class="screen-dot"></span>
          <span class="screen-label">Текущий экран</span>
          <span class="screen-path mono">{{ state.currentRoute }}</span>
          <Icon name="check" :size="12" class="screen-check" />
        </div>
      </div>

      <div v-else class="screens-empty">
        <div class="empty-ico"><Icon name="route" :size="20" /></div>
        <div class="empty-title">Маршруты в коде не найдены</div>
        <div class="empty-text">
          Приложение может переключать экраны внутренним состоянием или роутером
          с нестандартными путями. Откройте превью в режиме «Взаимодействие» и
          кликайте по вкладкам приложения — редактор запомнит маршрут.
        </div>
        <div class="row empty-actions">
          <button
            class="btn sm primary"
            title="Клики уходят в приложение"
            @click="interact"
          >
            <Icon name="eye" :size="13" /> Взаимодействие
          </button>
          <button
            class="btn sm"
            title="Пересканировать проект"
            @click="rescanProject"
          >
            <Icon name="refresh" :size="13" /> Обновить
          </button>
        </div>
      </div>

      <div class="custom-route">
        <div class="custom-title">Свой маршрут</div>
        <div class="row custom-row">
          <input
            v-model="custom"
            class="input mono"
            placeholder="/title/123"
            title="Любой путь приложения, например /title/123 или /settings"
            @keydown.enter="goCustom"
          />
          <button
            class="btn sm"
            title="Перейти по маршруту в превью"
            @click="goCustom"
          >
            <Icon name="chevron" :size="12" /> Перейти
          </button>
        </div>
        <div class="hint">
          Например, <span class="mono">/title/123</span> или
          <span class="mono">/settings</span>. Подходит для экранов с
          параметрами.
        </div>
      </div>

      <div class="screens-note">
        <Icon name="lightbulb" :size="12" class="note-ico" />
        <div>
          Вкладки приложения тоже работают: включите
          <button class="link-btn" @click="interact">«Взаимодействие»</button>
          в панели превью и кликайте по навигации — маршрут подхватится
          автоматически.
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.screens {
  padding: 8px 9px;
}

.screens-head {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 7px;
}

.screens-title {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text);
}

.screens-head .icon-btn.sm {
  width: 24px;
  height: 24px;
}

.current-route {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 7px;
  margin-bottom: 7px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  font-size: 11px;
}

.cr-label {
  color: var(--text-faint);
  flex: none;
}

.cr-value {
  color: var(--accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.screen-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.screen-item {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 30px;
  padding: 0 7px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-dim);
  text-align: left;
  font-size: 12px;
}

.screen-item:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.screen-item.active {
  background: var(--accent-soft);
  border-color: rgba(76, 141, 255, 0.35);
  color: var(--text);
}

.screen-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--border-strong);
  flex: none;
}

.screen-item.active .screen-dot {
  background: var(--accent);
  box-shadow: 0 0 0 3px rgba(76, 141, 255, 0.18);
}

.screen-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
}

.screen-path {
  flex: none;
  font-size: 9.5px;
  color: var(--text-faint);
  max-width: 96px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.screen-check {
  color: var(--accent);
  flex: none;
}

.current-outside {
  cursor: default;
  margin-top: 2px;
}

.screens-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 14px 10px;
  border: 1px dashed var(--border-strong);
  border-radius: 8px;
  text-align: center;
  background: var(--bg-elevated);
}

.empty-ico {
  color: var(--text-faint);
}

.empty-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.empty-text {
  font-size: 11px;
  color: var(--text-faint);
  line-height: 1.45;
}

.empty-actions {
  margin-top: 3px;
  justify-content: center;
  gap: 5px;
}

.custom-route {
  margin-top: 12px;
  padding-top: 9px;
  border-top: 1px solid var(--border);
}

.custom-title {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-dim);
  margin-bottom: 5px;
}

.custom-row {
  gap: 4px;
}

.custom-row .input {
  flex: 1;
  min-width: 0;
  height: 26px;
  font-size: 11px;
}

.custom-row .btn {
  height: 26px;
  padding: 0 7px;
  font-size: 11px;
}

.screens-note {
  display: flex;
  gap: 6px;
  align-items: flex-start;
  margin-top: 12px;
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

.link-btn {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--accent);
  font-size: inherit;
  text-decoration: underline;
  text-underline-offset: 2px;
}

.link-btn:hover {
  color: var(--accent-hover);
}
</style>
