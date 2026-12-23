<script setup lang="ts">
import Icon from "./Icon.vue";
import { state, removeToast, type ToastKind } from "../store";

function iconFor(kind: ToastKind): string {
  if (kind === "success") return "check";
  if (kind === "error" || kind === "warning") return "alert";
  return "terminal";
}
</script>

<template>
  <div class="toasts" aria-live="polite">
    <div
      v-for="t in state.toasts"
      :key="t.id"
      class="toast"
      :class="t.kind"
      @click="removeToast(t.id)"
    >
      <Icon :name="iconFor(t.kind)" :size="15" />
      <div class="toast-text">{{ t.text }}</div>
      <button class="toast-x" title="Скрыть" @click.stop="removeToast(t.id)">
        <Icon name="x" :size="12" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.toasts {
  position: fixed;
  right: 12px;
  bottom: 36px;
  z-index: 100;
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: min(380px, calc(100vw - 24px));
  pointer-events: none;
}

.toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 9px;
  border: 1px solid var(--border-strong);
  border-left-width: 3px;
  border-radius: 7px;
  background: var(--bg-elevated);
  box-shadow: var(--shadow);
  cursor: pointer;
  animation: toast-in 0.16s ease-out;
}

@keyframes toast-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.toast .icon {
  margin-top: 1px;
}

.toast.success {
  border-left-color: var(--ok);
  color: var(--ok);
}

.toast.error {
  border-left-color: var(--danger);
  color: var(--danger);
}

.toast.warning {
  border-left-color: var(--warn);
  color: var(--warn);
}

.toast.info {
  border-left-color: var(--accent);
  color: var(--accent);
}

.toast-text {
  flex: 1;
  min-width: 0;
  color: var(--text);
  font-size: 12px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-word;
}

.toast-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  padding: 0;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-faint);
  flex: none;
}

.toast-x:hover {
  background: var(--bg-hover);
  color: var(--text);
}
</style>
