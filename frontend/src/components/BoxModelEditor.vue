<script setup lang="ts">
const props = defineProps<{
  box: "margin" | "padding";
  styles: Record<string, string>;
  inline: Record<string, string>;
  tag: string;
  rectText?: string;
}>();

const emit = defineEmits<{ (e: "set", prop: string, value: string): void }>();

type Side = "top" | "right" | "bottom" | "left";
const SIDES: Side[] = ["top", "right", "bottom", "left"];
const SIDE_LABEL: Record<Side, string> = {
  top: "сверху",
  right: "справа",
  bottom: "снизу",
  left: "слева",
};

function key(side: Side): string {
  return `${props.box}-${side}`;
}

function computedKey(side: Side): string {
  return props.box + side.charAt(0).toUpperCase() + side.slice(1);
}

function inlineVal(side: Side): string {
  return props.inline[key(side)] ?? "";
}

function placeholder(side: Side): string {
  const v = (props.styles[computedKey(side)] || "").trim();
  if (!v) return "0";
  const m = /^(-?\d+(?:\.\d+)?)px$/.exec(v);
  if (m) return m[1];
  return v.length > 6 ? v.slice(0, 6) : v;
}

function computedFull(side: Side): string {
  return (props.styles[computedKey(side)] || "0px").trim();
}
</script>

<template>
  <div class="bm-diagram" :class="props.box">
    <template v-for="side in SIDES" :key="side">
      <input
        class="bm-input mono"
        :class="'bm-' + side"
        :value="inlineVal(side)"
        :placeholder="placeholder(side)"
        :title="`${props.box}-${side} (${SIDE_LABEL[side]}). Сейчас: ${computedFull(side)}. Пусто — не задано inline`"
        @change="
          emit(
            'set',
            key(side),
            ($event.target as HTMLInputElement).value.trim(),
          )
        "
        @keydown.stop
      />
    </template>
    <div
      class="bm-center"
      :title="
        props.box === 'margin'
          ? 'Внешний отступ элемента от соседей'
          : 'Внутренний отступ от границы до содержимого'
      "
    >
      <span class="bm-center-label">{{
        props.box === "margin" ? "снаружи" : "внутри"
      }}</span>
      <span class="bm-center-tag mono">&lt;{{ props.tag }}&gt;</span>
      <span v-if="props.rectText" class="bm-center-size mono">{{
        props.rectText
      }}</span>
    </div>
  </div>
</template>

<style scoped>
.bm-diagram {
  display: grid;
  grid-template-columns: 58px 1fr 58px;
  grid-template-rows: 28px auto 28px;
  grid-template-areas:
    ". t ."
    "l mid r"
    ". b .";
  gap: 3px;
  padding: 5px;
  border-radius: 7px;
  border: 1px solid transparent;
}

.bm-diagram.margin {
  background: rgba(226, 185, 59, 0.1);
  border-color: rgba(226, 185, 59, 0.28);
}

.bm-diagram.padding {
  background: rgba(63, 191, 127, 0.1);
  border-color: rgba(63, 191, 127, 0.28);
}

.bm-input {
  width: 100%;
  height: 24px;
  min-width: 0;
  padding: 0 2px;
  text-align: center;
  font-size: 10.5px;
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--bg-elevated);
  color: var(--text);
  outline: none;
}

.bm-input:hover,
.bm-input:focus {
  border-color: var(--accent);
}

.bm-input::placeholder {
  color: var(--text-faint);
}

.bm-t {
  grid-area: t;
}

.bm-r {
  grid-area: r;
}

.bm-b {
  grid-area: b;
}

.bm-l {
  grid-area: l;
}

.bm-center {
  grid-area: mid;
  min-width: 0;
  min-height: 44px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1px;
  padding: 3px 4px;
  border-radius: 5px;
  background: var(--bg-elevated);
  border: 1px dashed var(--border-strong);
  overflow: hidden;
}

.bm-center-label {
  font-size: 9px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-faint);
  white-space: nowrap;
}

.bm-center-tag {
  font-size: 10.5px;
  color: var(--accent);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bm-center-size {
  font-size: 9px;
  color: var(--text-faint);
  white-space: nowrap;
}
</style>
