<script setup lang="ts">
import { ref } from "vue";
import Icon from "./Icon.vue";
import { state, acceptDisplayPrompt, declineDisplayPrompt } from "../store";

const neverAsk = ref(false);

function decline() {
  void declineDisplayPrompt(neverAsk.value);
}

function accept() {
  void acceptDisplayPrompt();
}
</script>

<template>
  <div
    v-if="state.displayPromptOpen"
    class="modal-backdrop"
    @click.self="decline"
  >
    <div class="modal display-prompt">
      <div class="modal-head">
        <Icon name="lightbulb" :size="15" /> Разобрать проект с ИИ?
      </div>
      <div class="modal-body">
        <p class="dp-text">
          Агент изучит проект и поможет студии правильно его показать: реальный
          размер окна, брейкпоинты и скрытые панели (карты, диалоги) — и как их
          открыть. Для этого код проекта отправляется выбранному ИИ-провайдеру.
        </p>
        <p class="dp-note">
          Если ИИ не подключён или не ответит, студия откроет проект сама.
          Запустить разбор позже можно из подсказок в панели превью.
        </p>
        <label class="dp-check">
          <input v-model="neverAsk" type="checkbox" />
          <span>Больше не предлагать при открытии</span>
        </label>
      </div>
      <div class="modal-foot">
        <button class="btn ghost" @click="decline">Не сейчас</button>
        <button class="btn primary" @click="accept">Разобрать с ИИ</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.display-prompt {
  width: min(480px, calc(100vw - 32px));
}

.dp-text {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--text);
}

.dp-note {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  color: var(--text-dim);
}

.dp-check {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: var(--text-dim);
  cursor: pointer;
}
</style>
