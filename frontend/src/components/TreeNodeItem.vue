<script setup lang="ts">
import { computed, ref } from "vue";
import Icon from "./Icon.vue";
import type { TreeNode } from "../types";
import { state, selectById, treeMove, toggleHidden } from "../store";

const props = defineProps<{
  node: TreeNode;
  depth: number;
  filterIds?: Set<string> | null;
  matchIds?: Set<string> | null;
  filterActive?: boolean;
}>();

const emit = defineEmits<{
  (e: "menu", ev: MouseEvent, node: TreeNode): void;
}>();

const open = ref(props.depth < 3);

const parts = computed(() => {
  const l = props.node.label || props.node.tag || "";
  const m = l.match(/^([a-zA-Z0-9-]+)(.*)$/);
  return m ? { tag: m[1], rest: m[2] } : { tag: l, rest: "" };
});

const dropClass = computed(() => {
  if (state.treeDropId !== props.node.id) return "";
  return "drop-" + (state.treeDropPos || "append");
});

const isPrimary = computed(() => state.selectedId === props.node.id);
const isMulti = computed(
  () => !isPrimary.value && state.multiIds.includes(props.node.id),
);
const isMatch = computed(
  () =>
    !!props.filterActive &&
    !!props.matchIds &&
    props.matchIds.has(props.node.id),
);
const showChildren = computed(() => {
  if (!props.node.children || !props.node.children.length) return false;
  if (props.filterActive) return true;
  return open.value;
});

function onDragStart(e: DragEvent) {
  state.treeDragId = props.node.id;
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", props.node.id);
  }
}

function onDragOver(e: DragEvent) {
  if (!state.treeDragId || state.treeDragId === props.node.id) return;
  e.preventDefault();
  if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
  const rel = rect.height > 0 ? (e.clientY - rect.top) / rect.height : 0.5;
  const pos: "before" | "after" | "append" =
    rel < 0.25 ? "before" : rel > 0.75 ? "after" : "append";
  state.treeDropId = props.node.id;
  state.treeDropPos = pos;
}

function onDragLeave(e: DragEvent) {
  const cur = e.currentTarget as HTMLElement;
  const related = e.relatedTarget as Node | null;
  if (related && cur.contains(related)) return;
  if (state.treeDropId === props.node.id) {
    state.treeDropId = "";
    state.treeDropPos = "";
  }
}

function onDragEnd() {
  state.treeDragId = "";
  state.treeDropId = "";
  state.treeDropPos = "";
}

function onDrop(e: DragEvent) {
  e.preventDefault();
  const id = state.treeDragId;
  const targetId = props.node.id;
  const position = state.treeDropPos || "append";
  onDragEnd();
  if (id && id !== targetId) void treeMove(id, targetId, position);
}

function onClick(e: MouseEvent) {
  selectById(props.node.id, e.ctrlKey || e.metaKey || e.shiftKey, true);
}

function onEye(e: MouseEvent) {
  e.stopPropagation();
  void toggleHidden(props.node.id, !props.node.hidden);
}

function onContext(e: MouseEvent) {
  e.preventDefault();
  e.stopPropagation();
  emit("menu", e, props.node);
}
</script>

<template>
  <div class="tn">
    <div
      class="tn-row"
      :class="[
        {
          selected: isPrimary,
          multi: isMulti,
          hidden: !!node.hidden,
          match: isMatch,
        },
        dropClass,
      ]"
      :style="{ paddingLeft: 6 + depth * 12 + 'px' }"
      draggable="true"
      :title="
        node.hidden
          ? node.label + ' — скрыт (нажмите на глаз, чтобы показать)'
          : node.label
      "
      @click="onClick"
      @contextmenu="onContext"
      @dragstart="onDragStart"
      @dragover="onDragOver"
      @dragleave="onDragLeave"
      @drop="onDrop"
      @dragend="onDragEnd"
    >
      <button
        v-if="node.children && node.children.length"
        class="tn-toggle"
        :class="{ open: showChildren }"
        title="Свернуть / развернуть"
        @click.stop="open = !open"
      >
        <Icon name="chevron" :size="10" />
      </button>
      <span v-else class="tn-toggle-spacer"></span>
      <span class="tn-label mono">
        <span class="tn-tag">{{ parts.tag }}</span
        ><span class="tn-rest">{{ parts.rest }}</span>
      </span>
      <span v-if="node.text" class="tn-text">{{ node.text }}</span>
      <button
        class="tn-eye"
        :class="{ pinned: !!node.hidden }"
        :title="node.hidden ? 'Показать элемент' : 'Скрыть элемент (hidden)'"
        @click="onEye"
      >
        <Icon :name="node.hidden ? 'eyeOff' : 'eye'" :size="12" />
      </button>
    </div>
    <div v-if="showChildren" class="tn-children">
      <TreeNodeItem
        v-for="ch in node.children"
        :key="ch.id"
        :node="ch"
        :depth="depth + 1"
        :filter-ids="filterIds"
        :match-ids="matchIds"
        :filter-active="filterActive"
        @menu="(ev, n) => emit('menu', ev, n)"
      />
    </div>
  </div>
</template>

<style scoped>
.tn-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 3px;
  height: 22px;
  padding-right: 3px;
  border-radius: 4px;
  cursor: pointer;
  user-select: none;
  white-space: nowrap;
  overflow: hidden;
}

.tn-row:hover {
  background: var(--bg-hover);
}

.tn-row.selected {
  background: var(--accent-soft);
  box-shadow: inset 2px 0 0 var(--accent);
}

.tn-row.multi {
  background: rgba(96, 165, 250, 0.12);
  box-shadow: inset 2px 0 0 #60a5fa;
}

.tn-row.match {
  background: rgba(226, 185, 59, 0.12);
}

.tn-row.match.selected {
  background: var(--accent-soft);
}

.tn-row.hidden .tn-label,
.tn-row.hidden .tn-text {
  opacity: 0.45;
}

.tn-row.drop-before::before,
.tn-row.drop-after::after {
  content: "";
  position: absolute;
  left: 4px;
  right: 4px;
  height: 2px;
  background: var(--warn);
  border-radius: 1px;
  pointer-events: none;
}

.tn-row.drop-before::before {
  top: 0;
}

.tn-row.drop-after::after {
  bottom: 0;
}

.tn-row.drop-append {
  background: var(--warn-soft);
  box-shadow: inset 0 0 0 1px var(--warn);
}

.tn-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 14px;
  height: 14px;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--text-faint);
  flex: none;
  border-radius: 3px;
}

.tn-toggle:hover {
  color: var(--text);
  background: var(--border);
}

.tn-toggle .icon {
  transition: transform 0.12s;
}

.tn-toggle.open .icon {
  transform: rotate(90deg);
}

.tn-toggle-spacer {
  width: 14px;
  flex: none;
}

.tn-label {
  font-size: 11.5px;
  flex: none;
}

.tn-tag {
  color: var(--accent);
}

.tn-rest {
  color: var(--text-dim);
}

.tn-text {
  color: var(--text-faint);
  font-size: 11px;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
  flex: 1;
}

.tn-eye {
  margin-left: auto;
  flex: none;
  width: 20px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-faint);
  opacity: 0;
  padding: 0;
}

.tn-row:hover .tn-eye,
.tn-eye:focus,
.tn-eye.pinned {
  opacity: 1;
}

.tn-eye:hover {
  color: var(--accent);
  background: var(--bg-elevated);
}

.tn-eye.pinned {
  color: var(--warn);
}
</style>
