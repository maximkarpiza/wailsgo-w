<script setup lang="ts">
import { ref } from "vue";

const props = defineProps<{ text: string }>();

const open = ref(false);
const x = ref(0);
const y = ref(0);
const placement = ref<"top" | "bottom">("top");

function show(e: Event) {
  const el = e.currentTarget as HTMLElement;
  const r = el.getBoundingClientRect();
  x.value = Math.min(
    Math.max(120, r.left + r.width / 2),
    window.innerWidth - 120,
  );
  placement.value = r.top > 96 ? "top" : "bottom";
  y.value = placement.value === "top" ? r.top - 7 : r.bottom + 7;
  open.value = true;
}

function hide() {
  open.value = false;
}
</script>

<template>
  <span
    class="info-tip"
    tabindex="0"
    role="note"
    aria-label="Подсказка"
    @mouseenter="show"
    @mouseleave="hide"
    @focus="show"
    @blur="hide"
    @click.stop
    >?</span
  >
  <Teleport to="body">
    <div
      v-if="open"
      class="info-tip-bubble"
      :class="placement"
      :style="{ left: x + 'px', top: y + 'px' }"
      role="tooltip"
    >
      {{ props.text }}
    </div>
  </Teleport>
</template>

<style scoped>
.info-tip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 14px;
  height: 14px;
  flex: none;
  border-radius: 50%;
  border: 1px solid var(--border-strong);
  color: var(--text-faint);
  font-size: 9.5px;
  font-weight: 700;
  line-height: 1;
  cursor: help;
  user-select: none;
}

.info-tip:hover,
.info-tip:focus {
  color: var(--accent);
  border-color: var(--accent);
  outline: none;
}

.info-tip-bubble {
  position: fixed;
  z-index: 100000;
  transform: translate(-50%, -100%);
  max-width: 270px;
  padding: 7px 9px;
  border-radius: 7px;
  background: #0b0d11;
  color: #e6e9ee;
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow);
  font-size: 11px;
  font-weight: 400;
  line-height: 1.45;
  text-align: left;
  pointer-events: none;
  white-space: normal;
}

.info-tip-bubble.bottom {
  transform: translate(-50%, 0);
}
</style>
