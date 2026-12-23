<script setup lang="ts">
import { computed } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import ColorPicker from "./ColorPicker.vue";
import { state, applyEdit, rescanProject, pushToast } from "../store";

const vars = computed(() => state.project?.cssVars || []);

function isColor(v: string): boolean {
  const s = (v || "").trim().toLowerCase();
  return (
    /^#([0-9a-f]{3,8})$/.test(s) || s.startsWith("rgb") || s.startsWith("hsl")
  );
}

async function setVar(name: string, file: string, value: string) {
  const v = value.trim();
  if (!v) return;
  const item = vars.value.find((x) => x.name === name);
  if (item) item.value = v;
  const ok = await applyEdit(
    { op: "setCssVar", file, name, value: v },
    { live: false },
  );
  if (!ok) pushToast("error", "Не удалось изменить переменную " + name);
}
</script>

<template>
  <div class="side-panel">
    <div class="panel-scroll theme-panel">
      <div class="theme-head">
        <span class="theme-title">Тема проекта</span>
        <InfoTip
          text="CSS-переменные (--name: value) из CSS-файлов проекта. Меняйте значения здесь — они запишутся в исходник, и превью обновится. Цветовые переменные можно менять палитрой."
        />
        <span class="spacer"></span>
        <button
          class="icon-btn"
          title="Пересканировать проект и обновить список переменных"
          @click="rescanProject"
        >
          <Icon name="refresh" :size="13" />
        </button>
      </div>

      <div v-if="!vars.length" class="theme-empty">
        <div class="te-ico"><Icon name="palette" :size="20" /></div>
        <div class="te-title">CSS-переменные не найдены</div>
        <div class="te-text">
          Добавьте в CSS проекта блок
          <span class="mono">:root { --color-accent: #4c8dff; }</span> — и он
          появится здесь для быстрого редактирования.
        </div>
      </div>

      <div v-else class="var-list">
        <div v-for="v in vars" :key="v.name" class="var-row">
          <div class="var-top">
            <span class="var-name mono" :title="v.name + ' — ' + v.file">{{
              v.name
            }}</span>
            <span class="var-file mono" :title="v.file">{{ v.file }}</span>
          </div>
          <div class="var-control">
            <ColorPicker
              v-if="isColor(v.value)"
              :model-value="v.value"
              :fallback="v.value"
              :title="v.name"
              @update:model-value="(val) => setVar(v.name, v.file, val)"
            />
            <input
              v-else
              class="input mono var-text"
              :value="v.value"
              :title="'Значение ' + v.name"
              spellcheck="false"
              @change="
                setVar(
                  v.name,
                  v.file,
                  ($event.target as HTMLInputElement).value,
                )
              "
              @keydown.enter="($event.target as HTMLInputElement).blur()"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.theme-panel {
  padding: 8px 9px;
}

.theme-head {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 8px;
}

.theme-title {
  font-size: 11.5px;
  font-weight: 600;
}

.theme-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 20px 12px;
  text-align: center;
  border: 1px dashed var(--border-strong);
  border-radius: 8px;
  background: var(--bg-elevated);
}

.te-ico {
  color: var(--text-faint);
}

.te-title {
  font-size: 12px;
  font-weight: 600;
}

.te-text {
  font-size: 11px;
  color: var(--text-faint);
  line-height: 1.5;
}

.var-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.var-row {
  padding: 5px 6px 6px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
}

.var-top {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-bottom: 3px;
}

.var-name {
  font-size: 11px;
  color: var(--accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.var-file {
  margin-left: auto;
  font-size: 9px;
  color: var(--text-faint);
  flex: none;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.var-control {
  display: flex;
}

.var-text {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11px;
}
</style>
