<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from "vue";
import Icon from "./Icon.vue";
import GoCodeEditor from "./GoCodeEditor.vue";
import { state, closeGoEditor, saveGoEditor, formatGoEditor } from "../store";

const ed = computed(() => state.goEditor);
const dirty = computed(() => !!ed.value && ed.value.content !== ed.value.saved);

const content = computed({
  get: () => ed.value?.content || "",
  set: (v: string) => {
    if (state.goEditor) state.goEditor.content = v;
  },
});

function onSave() {
  void saveGoEditor();
}

function close() {
  if (
    dirty.value &&
    !window.confirm("Закрыть файл без сохранения изменений?")
  ) {
    return;
  }
  closeGoEditor();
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
  <div v-if="ed" class="modal-backdrop" @click.self="close">
    <div class="modal go-modal" role="dialog" aria-label="Редактор Go">
      <div class="modal-head">
        <Icon name="code" :size="16" />
        <span class="go-modal-title mono" :title="ed.path">{{ ed.path }}</span>
        <span v-if="ed.packageName" class="go-pkg mono"
          >package {{ ed.packageName }}</span
        >
        <span v-if="dirty" class="go-dirty" title="Есть несохранённые изменения"
          >● не сохранено</span
        >
        <span class="spacer"></span>
        <button
          class="btn sm"
          title="Форматировать файл через gofmt"
          :disabled="ed.loading || ed.saving || !ed.content"
          @click="formatGoEditor"
        >
          <Icon name="reset" :size="12" /> gofmt
        </button>
        <button
          class="btn sm primary"
          title="Сохранить (Ctrl+S)"
          :disabled="ed.loading || ed.saving || !dirty"
          @click="onSave"
        >
          <span v-if="ed.saving" class="spin"></span>
          <Icon v-else name="check" :size="12" /> Сохранить
        </button>
        <button class="icon-btn" title="Закрыть (Esc)" @click="close">
          <Icon name="x" :size="15" />
        </button>
      </div>

      <div class="go-modal-body">
        <div v-if="ed.loading" class="row loading-row">
          <span class="spin"></span><span>Загрузка файла…</span>
        </div>
        <div v-else-if="ed.error && !ed.content" class="note error go-load-err">
          {{ ed.error }}
        </div>
        <GoCodeEditor
          v-else
          v-model="content"
          :dark="state.theme === 'dark'"
          :focus-line="ed.focusLine"
          @save="onSave"
        />
      </div>

      <div v-if="ed.formatError || ed.error" class="note error go-modal-msg">
        {{ ed.formatError || ed.error }}
      </div>

      <div class="modal-foot go-modal-foot">
        <span class="go-modal-info"
          >{{ ed.lines }} строк · {{ ed.symbols.length }} объявлений · Go (gofmt
          при сохранении)</span
        >
        <span class="spacer"></span>
        <button class="btn sm" @click="close">Закрыть</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.go-modal {
  width: min(1180px, calc(100vw - 48px));
  height: min(86vh, 920px);
  max-height: calc(100vh - 48px);
}

.go-modal-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.go-pkg {
  flex: none;
  font-size: 10.5px;
  font-weight: 400;
  color: var(--text-faint);
}

.go-dirty {
  flex: none;
  font-size: 10.5px;
  font-weight: 400;
  color: var(--warn);
}

.go-modal-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 0;
}

.go-modal-body .loading-row {
  padding: 16px;
}

.go-load-err {
  margin: 12px 14px;
}

.go-modal-msg {
  flex: none;
  border-radius: 0;
  border-left: none;
  border-right: none;
  border-bottom: none;
  max-height: 110px;
  overflow: auto;
  white-space: pre-wrap;
}

.go-modal-foot {
  padding: 8px 14px;
}

.go-modal-info {
  font-size: 11px;
  color: var(--text-faint);
}
</style>
