<script setup lang="ts">
import { onBeforeUnmount, onMounted } from "vue";
import Icon from "./Icon.vue";
import { state } from "../store";

const GROUPS = [
  {
    title: "Редактирование",
    items: [
      ["Ctrl+Z", "Отменить последнее изменение"],
      ["Ctrl+Y / Ctrl+Shift+Z", "Повторить отменённое"],
      ["Ctrl+Enter", "Применить текст в поле «Текст»"],
      [
        "Двойной клик по элементу",
        "Редактировать текст прямо в превью (Enter — сохранить, Esc — отмена)",
      ],
      [
        "Ctrl / Shift + клик",
        "Добавить элемент к выделению (несколько элементов)",
      ],
      [
        "Delete / Backspace",
        "Удалить выбранный элемент (когда фокус не в поле ввода)",
      ],
      ["Ctrl+D", "Дублировать выбранный элемент"],
    ],
  },
  {
    title: "Навигация и превью",
    items: [
      ["Ctrl+P", "Палитра команд: экраны, окна, компоненты, действия"],
      ["?", "Эта шпаргалка"],
      ["Esc", "Снять выделение / закрыть окно"],
      [
        "Выбор / Взаимодействие",
        "Переключатель на панели превью: «Выбор» — клик выбирает элемент для правки и ссылки в ИИ; «Взаимодействие» — клики и ввод уходят в приложение (открыть карту, нажать кнопку)",
      ],
      [
        "Перетаскивание элемента",
        "Переместить элемент (в превью или в дереве слоёв)",
      ],
      [
        "Ручки на рамке (→ ↓ ◢)",
        "Изменить ширину/высоту; Shift — сохранить пропорции",
      ],
      [
        "1…5 (в приложении)",
        "Переключение экранов, если приложение это поддерживает",
      ],
    ],
  },
  {
    title: "Команды в палитре (Ctrl+P)",
    items: [
      ["add div.card>h3+p", "Вставить HTML по Emmet-подобной записи"],
      ["lorem 25", "Сгенерировать текст-заполнитель (25 слов)"],
      ["Экран: …", "Перейти на экран приложения"],
      ["Вставить: …", "Вставить компонент из каталога"],
      ["Проверка", "Запустить аудит текущего экрана"],
    ],
  },
];

function close() {
  state.shortcutsOpen = false;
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
    <div
      class="modal shortcuts-modal"
      role="dialog"
      aria-label="Горячие клавиши"
    >
      <div class="modal-head">
        <Icon name="lightbulb" :size="16" />
        <span>Горячие клавиши и приёмы</span>
        <span class="spacer"></span>
        <button class="icon-btn" title="Закрыть" @click="close">
          <Icon name="x" :size="15" />
        </button>
      </div>
      <div class="modal-body sc-body">
        <div v-for="g in GROUPS" :key="g.title" class="sc-group">
          <div class="sc-title">{{ g.title }}</div>
          <div v-for="it in g.items" :key="it[0]" class="sc-row">
            <span class="sc-keys mono">{{ it[0] }}</span>
            <span class="sc-desc">{{ it[1] }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.shortcuts-modal {
  width: min(560px, calc(100vw - 32px));
}

.sc-body {
  padding: 10px 14px 14px;
  overflow: auto;
  max-height: min(72vh, 640px);
}

.sc-group {
  margin-bottom: 12px;
}

.sc-group:last-child {
  margin-bottom: 0;
}

.sc-title {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-faint);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 5px;
}

.sc-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
  padding: 3px 0;
  border-bottom: 1px dashed var(--border);
  font-size: 12px;
}

.sc-row:last-child {
  border-bottom: none;
}

.sc-keys {
  flex: none;
  width: 190px;
  font-size: 11px;
  color: var(--accent);
  padding: 1px 5px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--bg-elevated);
  white-space: normal;
  line-height: 1.5;
}

.sc-desc {
  flex: 1;
  color: var(--text-dim);
  line-height: 1.4;
}
</style>
