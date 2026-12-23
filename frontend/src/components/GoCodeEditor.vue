<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { basicSetup } from "codemirror";
import { EditorView, keymap } from "@codemirror/view";
import { EditorState, type Extension } from "@codemirror/state";
import { indentWithTab } from "@codemirror/commands";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { go } from "@codemirror/lang-go";
import { tags } from "@lezer/highlight";

const props = defineProps<{
  modelValue: string;
  dark: boolean;
  focusLine?: number;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: string): void;
  (e: "save"): void;
}>();

const host = ref<HTMLElement | null>(null);
let view: EditorView | null = null;

const darkHighlight = HighlightStyle.define([
  { tag: [tags.keyword, tags.operatorKeyword], color: "#c792ea" },
  { tag: [tags.string, tags.regexp], color: "#c3e88d" },
  { tag: [tags.comment], color: "#7c8a9e", fontStyle: "italic" },
  { tag: [tags.number, tags.bool, tags.null], color: "#f78c6c" },
  { tag: [tags.typeName, tags.className, tags.namespace], color: "#82aaff" },
  {
    tag: [tags.function(tags.variableName), tags.definition(tags.variableName)],
    color: "#ffcb6b",
  },
  { tag: [tags.propertyName], color: "#b2ccd6" },
  { tag: [tags.operator, tags.punctuation], color: "#89ddff" },
  { tag: [tags.variableName], color: "#d6deeb" },
  { tag: [tags.meta], color: "#ffcb6b" },
]);

const lightHighlight = HighlightStyle.define([
  { tag: [tags.keyword, tags.operatorKeyword], color: "#a626a4" },
  { tag: [tags.string, tags.regexp], color: "#50a14f" },
  { tag: [tags.comment], color: "#8a8f98", fontStyle: "italic" },
  { tag: [tags.number, tags.bool, tags.null], color: "#986801" },
  { tag: [tags.typeName, tags.className, tags.namespace], color: "#4078f2" },
  {
    tag: [tags.function(tags.variableName), tags.definition(tags.variableName)],
    color: "#986801",
  },
  { tag: [tags.propertyName], color: "#383a42" },
  { tag: [tags.operator, tags.punctuation], color: "#0184bc" },
  { tag: [tags.variableName], color: "#383a42" },
  { tag: [tags.meta], color: "#986801" },
]);

const baseTheme = EditorView.theme({
  "&": {
    height: "100%",
    fontSize: "13px",
    backgroundColor: "var(--bg-panel)",
    color: "var(--text)",
  },
  ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.55" },
  ".cm-gutters": {
    backgroundColor: "var(--bg-elevated)",
    color: "var(--text-faint)",
    border: "none",
    borderRight: "1px solid var(--border)",
  },
  ".cm-activeLine": { backgroundColor: "rgba(127, 127, 127, 0.07)" },
  ".cm-activeLineGutter": {
    backgroundColor: "rgba(127, 127, 127, 0.09)",
    color: "var(--text-dim)",
  },
  "&.cm-focused": { outline: "none" },
  ".cm-content": { caretColor: "var(--accent)" },
  ".cm-selectionBackground, .cm-content ::selection": {
    backgroundColor: "rgba(76, 141, 255, 0.28) !important",
  },
  ".cm-tooltip": {
    backgroundColor: "var(--bg-elevated)",
    border: "1px solid var(--border-strong)",
    color: "var(--text)",
  },
  ".cm-panels": { backgroundColor: "var(--bg-elevated)", color: "var(--text)" },
});

function buildExtensions(): Extension[] {
  return [
    basicSetup,
    go(),
    baseTheme,
    syntaxHighlighting(props.dark ? darkHighlight : lightHighlight),
    keymap.of([
      {
        key: "Mod-s",
        preventDefault: true,
        run: () => {
          emit("save");
          return true;
        },
      },
      indentWithTab,
    ]),
    EditorView.updateListener.of((u) => {
      if (u.docChanged) emit("update:modelValue", u.state.doc.toString());
    }),
  ];
}

function scrollToLine(line: number) {
  if (!view || !line || line < 1) return;
  const doc = view.state.doc;
  const l = Math.min(doc.lines, Math.max(1, line));
  const info = doc.line(l);
  view.dispatch({
    selection: { anchor: info.from },
    effects: EditorView.scrollIntoView(info.from, { y: "center" }),
  });
  view.focus();
}

function create() {
  if (!host.value) return;
  view = new EditorView({
    state: EditorState.create({
      doc: props.modelValue || "",
      extensions: buildExtensions(),
    }),
    parent: host.value,
  });
  if (props.focusLine) scrollToLine(props.focusLine);
}

watch(
  () => props.modelValue,
  (val) => {
    if (!view) return;
    const cur = view.state.doc.toString();
    if (val !== cur) {
      view.dispatch({ changes: { from: 0, to: cur.length, insert: val } });
    }
  },
);

watch(
  () => props.dark,
  () => {
    view?.destroy();
    view = null;
    create();
  },
);

watch(
  () => props.focusLine,
  (line) => {
    if (line) scrollToLine(line);
  },
);

onMounted(create);
onBeforeUnmount(() => {
  view?.destroy();
  view = null;
});
</script>

<template>
  <div ref="host" class="go-code-host"></div>
</template>

<style scoped>
.go-code-host {
  flex: 1;
  min-height: 0;
  height: 100%;
  overflow: hidden;
}

.go-code-host :deep(.cm-editor) {
  height: 100%;
}
</style>
