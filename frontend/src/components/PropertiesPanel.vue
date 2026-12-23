<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import ColorPicker from "./ColorPicker.vue";
import LengthInput from "./LengthInput.vue";
import BoxModelEditor from "./BoxModelEditor.vue";
import {
  state,
  selectById,
  setText,
  setAttr,
  removeAttr,
  setStyle,
  applyInlineStyle,
  addClass,
  removeClass,
  removeSelected,
  fileFromId,
  parseInlineStyle,
  applyEdit,
  pushToast,
  requestFromPreview,
} from "../store";

type Kind = "select" | "color" | "length" | "number" | "opacity" | "text";

interface PropDef {
  prop: string;
  kind: Kind;
  tip: string;
  options?: string[];
  units?: string[];
  keywords?: string[];
  min?: number;
  max?: number;
  step?: number;
  suggestions?: string[];
}

interface GroupDef {
  id: string;
  title: string;
  icon: string;
  tip?: string;
  boxModel?: boolean;
  props: PropDef[];
}

const SIZE_KEYWORDS = [
  "auto",
  "fit-content",
  "min-content",
  "max-content",
  "inherit",
  "initial",
  "unset",
];
const PLAIN_KEYWORDS = ["inherit", "initial", "unset"];

const STYLE_GROUPS: GroupDef[] = [
  {
    id: "layout",
    title: "Раскладка",
    icon: "blocks",
    tip: "Как элемент участвует в потоке и как располагаются его дети (flex/grid).",
    props: [
      {
        prop: "display",
        kind: "select",
        options: [
          "block",
          "inline",
          "inline-block",
          "flex",
          "inline-flex",
          "grid",
          "inline-grid",
          "none",
          "contents",
        ],
        tip: "Тип отображения. flex — гибкая раскладка в строку/колонку, grid — сетка, none — скрыть элемент.",
      },
      {
        prop: "position",
        kind: "select",
        options: ["static", "relative", "absolute", "fixed", "sticky"],
        tip: "Позиционирование. relative — сдвиг от своего места, absolute — относительно ближайшего позиционированного родителя, fixed — относительно окна.",
      },
      {
        prop: "z-index",
        kind: "text",
        suggestions: ["0", "1", "10", "100", "auto"],
        tip: "Порядок наложения по оси Z: больше число — элемент выше. Работает у позиционированных элементов (position не static).",
      },
      {
        prop: "flex-direction",
        kind: "select",
        options: ["row", "row-reverse", "column", "column-reverse"],
        tip: "Направление главной оси flex-контейнера: row — в строку, column — в столбец.",
      },
      {
        prop: "flex-wrap",
        kind: "select",
        options: ["nowrap", "wrap", "wrap-reverse"],
        tip: "Перенос flex-элементов на новую строку, если не хватает места.",
      },
      {
        prop: "align-items",
        kind: "select",
        options: ["stretch", "flex-start", "center", "flex-end", "baseline"],
        tip: "Выравнивание детей по поперечной оси (для row — по вертикали).",
      },
      {
        prop: "justify-content",
        kind: "select",
        options: [
          "flex-start",
          "center",
          "flex-end",
          "space-between",
          "space-around",
          "space-evenly",
        ],
        tip: "Выравнивание детей по главной оси (для row — по горизонтали).",
      },
      {
        prop: "gap",
        kind: "length",
        units: ["px", "%", "rem", "em"],
        keywords: ["normal", ...PLAIN_KEYWORDS],
        tip: "Расстояние между дочерними элементами во flex/grid-контейнере.",
      },
    ],
  },
  {
    id: "spacing",
    title: "Отступы",
    icon: "sliders",
    tip: "Визуальный редактор отступов: margin — снаружи, padding — внутри.",
    boxModel: true,
    props: [],
  },
  {
    id: "sizes",
    title: "Размеры",
    icon: "windows",
    tip: "Ширина и высота элемента. Можно выбрать единицы (px, %, rem, vw/vh…) или ключевое слово auto / fit-content.",
    props: [
      {
        prop: "width",
        kind: "length",
        keywords: SIZE_KEYWORDS,
        tip: "Ширина. auto — по содержимому/родителю, 100% — вся ширина родителя, fit-content — по содержимому.",
      },
      {
        prop: "height",
        kind: "length",
        keywords: SIZE_KEYWORDS,
        tip: "Высота. auto — по содержимому, 100% — вся высота родителя (если она задана).",
      },
      {
        prop: "min-width",
        kind: "length",
        keywords: SIZE_KEYWORDS,
        tip: "Минимальная ширина элемента.",
      },
      {
        prop: "min-height",
        kind: "length",
        keywords: SIZE_KEYWORDS,
        tip: "Минимальная высота элемента.",
      },
      {
        prop: "max-width",
        kind: "length",
        keywords: [...SIZE_KEYWORDS, "none"],
        tip: "Максимальная ширина. Полезно для адаптивности: например, max-width: 100%.",
      },
      {
        prop: "max-height",
        kind: "length",
        keywords: [...SIZE_KEYWORDS, "none"],
        tip: "Максимальная высота элемента.",
      },
    ],
  },
  {
    id: "text",
    title: "Текст",
    icon: "zap",
    tip: "Шрифт, цвет и оформление текста внутри элемента.",
    props: [
      {
        prop: "color",
        kind: "color",
        tip: "Цвет текста. Можно выбрать из палитры, взять пипеткой или ввести hex/rgb вручную.",
      },
      {
        prop: "font-size",
        kind: "length",
        units: ["px", "rem", "em", "%", "vw", "vh", "pt"],
        keywords: ["smaller", "larger", ...PLAIN_KEYWORDS],
        tip: "Размер шрифта. rem/em — относительно базового/родительского размера.",
      },
      {
        prop: "font-weight",
        kind: "select",
        options: [
          "100",
          "200",
          "300",
          "400",
          "500",
          "600",
          "700",
          "800",
          "900",
          "normal",
          "bold",
          "lighter",
          "bolder",
        ],
        tip: "Насыщенность шрифта: 400 — обычный, 700 — жирный.",
      },
      {
        prop: "line-height",
        kind: "text",
        suggestions: ["1", "1.2", "1.4", "1.5", "1.6", "normal"],
        tip: "Межстрочный интервал: число (1.5) — множитель, или значение с единицами (24px).",
      },
      {
        prop: "text-align",
        kind: "select",
        options: ["left", "center", "right", "justify", "start", "end"],
        tip: "Горизонтальное выравнивание текста внутри блока.",
      },
      {
        prop: "text-decoration",
        kind: "select",
        options: ["none", "underline", "line-through", "overline"],
        tip: "Подчёркивание / зачёркивание текста.",
      },
      {
        prop: "text-transform",
        kind: "select",
        options: ["none", "uppercase", "lowercase", "capitalize"],
        tip: "Преобразование регистра текста.",
      },
      {
        prop: "letter-spacing",
        kind: "length",
        units: ["px", "em", "rem"],
        keywords: ["normal", ...PLAIN_KEYWORDS],
        tip: "Расстояние между буквами.",
      },
    ],
  },
  {
    id: "decor",
    title: "Оформление",
    icon: "palette",
    tip: "Фон, рамки, скругления, тени и прозрачность.",
    props: [
      {
        prop: "background-color",
        kind: "color",
        tip: "Цвет фона элемента. Для градиента используйте inline style / background-image.",
      },
      {
        prop: "border-radius",
        kind: "length",
        units: ["px", "%", "rem", "em"],
        keywords: PLAIN_KEYWORDS,
        tip: "Скругление углов. 999px или 50% — круглая форма для кнопок и аватаров.",
      },
      {
        prop: "border",
        kind: "text",
        suggestions: [
          "1px solid #d1d5db",
          "1px solid currentColor",
          "2px dashed #4c8dff",
          "none",
        ],
        tip: "Рамка: толщина стиль цвет. Например: 1px solid #4c8dff.",
      },
      {
        prop: "box-shadow",
        kind: "text",
        suggestions: [
          "0 1px 2px rgba(0,0,0,.2)",
          "0 4px 12px rgba(0,0,0,.25)",
          "0 0 0 3px rgba(76,141,255,.35)",
          "none",
        ],
        tip: "Тень элемента: смещение-X смещение-Y размытие цвет.",
      },
      {
        prop: "opacity",
        kind: "opacity",
        min: 0,
        max: 1,
        step: 0.05,
        tip: "Прозрачность элемента целиком: 1 — непрозрачный, 0 — полностью прозрачный.",
      },
      {
        prop: "overflow",
        kind: "select",
        options: ["visible", "hidden", "auto", "scroll", "clip"],
        tip: "Что делать с содержимым, выходящим за границы: hidden — обрезать, auto — прокрутка при необходимости.",
      },
      {
        prop: "cursor",
        kind: "select",
        options: [
          "default",
          "pointer",
          "text",
          "move",
          "not-allowed",
          "grab",
          "grabbing",
          "wait",
          "help",
          "zoom-in",
        ],
        tip: "Курсор при наведении на элемент. pointer — «рука» для кликабельных элементов.",
      },
    ],
  },
];

const COMPUTED_KEYS: Record<string, string> = {
  "background-color": "backgroundColor",
  "font-size": "fontSize",
  "font-weight": "fontWeight",
  "text-align": "textAlign",
  "border-radius": "borderRadius",
  "flex-direction": "flexDirection",
  "align-items": "alignItems",
  "justify-content": "justifyContent",
  "flex-wrap": "flexWrap",
  "min-width": "minWidth",
  "min-height": "minHeight",
  "max-width": "maxWidth",
  "max-height": "maxHeight",
  "letter-spacing": "letterSpacing",
  "text-decoration": "textDecoration",
  "text-transform": "textTransform",
  "box-shadow": "boxShadow",
  "z-index": "zIndex",
  "line-height": "lineHeight",
};

const ATTR_SUGGESTIONS = [
  "id",
  "title",
  "class",
  "style",
  "href",
  "src",
  "alt",
  "type",
  "name",
  "value",
  "placeholder",
  "disabled",
  "checked",
  "readonly",
  "required",
  "target",
  "rel",
  "aria-label",
  "role",
  "data-testid",
];

const ATTR_HINTS: Record<string, string> = {
  id: "Уникальный идентификатор элемента на странице (document.getElementById).",
  title: "Всплывающая подсказка при наведении мыши.",
  href: "Адрес ссылки для <a>.",
  src: "Источник изображения/скрипта.",
  alt: "Альтернативный текст картинки (для доступности).",
  placeholder: "Подсказка внутри пустого поля ввода.",
  type: "Тип элемента: для <input> — text, email, number, checkbox…; для <button> — button, submit.",
  disabled: "Отключает элемент (кнопка/поле становятся недоступны).",
  "aria-label": "Текст для скринридеров, если у элемента нет видимой подписи.",
  role: "ARIA-роль элемента (button, dialog, navigation…).",
  class: "CSS-классы элемента (удобнее редактировать в блоке «Классы»).",
};

const CLASS_SUGGESTIONS = [
  "flex",
  "grid",
  "hidden",
  "block",
  "inline-flex",
  "items-center",
  "justify-center",
  "justify-between",
  "gap-2",
  "gap-4",
  "p-2",
  "p-4",
  "m-2",
  "w-full",
  "h-full",
  "text-sm",
  "text-lg",
  "font-bold",
  "rounded",
  "border",
  "shadow",
  "btn",
  "btn-primary",
  "card",
  "container",
  "row",
  "col",
  "active",
];

const sel = computed(() => state.selected);
const selFile = computed(() => (sel.value ? fileFromId(sel.value.id) : ""));

// ---- style target (inline vs CSS rule) ----

type StyleTarget = "inline" | "css";
interface RuleInfo {
  selector: string;
  media: string;
  props: { name: string; value: string }[];
}

const styleTarget = ref<StyleTarget>("inline");
const cssFile = ref("");
const cssSelector = ref("");
const matchingRules = ref<RuleInfo[]>([]);
const rulesLoading = ref(false);

const stylesheets = computed(() => state.project?.stylesheets || []);

function suggestSelector(): string {
  const el = sel.value;
  if (!el) return "";
  if (el.attrs?.id) return "#" + el.attrs.id;
  if (el.classes?.length) return "." + el.classes[0];
  return el.tag || "";
}

function pickDefaultCssFile() {
  const list = stylesheets.value;
  if (!list.length) {
    cssFile.value = "";
    return;
  }
  if (cssFile.value && list.some((s) => s.file === cssFile.value)) return;
  const preferred =
    list.find((s) => /(^|\/)(style|styles|main|app)\.css$/i.test(s.file)) ||
    list[0];
  cssFile.value = preferred.file;
}

watch(stylesheets, () => pickDefaultCssFile(), { immediate: true });

async function loadRules() {
  const el = sel.value;
  if (!el) {
    matchingRules.value = [];
    return;
  }
  rulesLoading.value = true;
  try {
    const rules = await requestFromPreview<RuleInfo[]>(
      "getMatchingRules",
      { id: el.id },
      2500,
    );
    matchingRules.value = Array.isArray(rules) ? rules : [];
  } catch {
    matchingRules.value = [];
  } finally {
    rulesLoading.value = false;
  }
}

watch(
  () => sel.value?.id,
  () => {
    cssSelector.value = suggestSelector();
    void loadRules();
  },
  { immediate: true },
);

function useRule(r: RuleInfo) {
  styleTarget.value = "css";
  cssSelector.value = r.selector;
  pickDefaultCssFile();
  state.lastStatus = "Селектор для CSS-правила: " + r.selector;
}

function cssRuleHas(prop: string): boolean {
  const selTrim = cssSelector.value.trim();
  if (!selTrim) return false;
  return matchingRules.value.some(
    (r) =>
      r.selector.trim() === selTrim && r.props.some((p) => p.name === prop),
  );
}

async function applyCssStyle(prop: string, value: string) {
  const el = sel.value;
  if (!el) return;
  const file = cssFile.value;
  const selector = cssSelector.value.trim();
  if (!file || !selector) {
    pushToast("warning", "Укажите CSS-файл и селектор для CSS-правила");
    return;
  }
  const v = (value || "").trim();
  const simpleClass = /^\.([A-Za-z_][\w-]*)$/.exec(selector);
  const simpleId = /^#([A-Za-z_][\w-]*)$/.exec(selector);
  if (simpleClass && !(el.classes || []).includes(simpleClass[1])) {
    await applyEdit(
      {
        op: "setAttr",
        file: fileFromId(el.id),
        id: el.id,
        name: "class",
        value: [...(el.classes || []), simpleClass[1]].join(" "),
      },
      { live: true },
    );
  } else if (simpleId && el.attrs?.id !== simpleId[1]) {
    await applyEdit(
      {
        op: "setAttr",
        file: fileFromId(el.id),
        id: el.id,
        name: "id",
        value: simpleId[1],
      },
      { live: true },
    );
  }
  const ok = await applyEdit(
    { op: "setStyle", file, selector, name: prop, value: v },
    { live: false },
  );
  if (ok) {
    state.lastStatus = `CSS: ${selector} { ${prop}${v ? ": " + v : ""} }`;
    window.setTimeout(() => void loadRules(), 500);
  }
}

const textValue = ref("");
const inlineValue = ref("");
const inlineFocused = ref(false);
let inlineTimer: number | undefined;
let lastSyncedId = "";
const attrEdit = reactive<Record<string, string>>({});
const styleInputs = reactive<Record<string, string>>({});
const newAttrName = ref("");
const newAttrValue = ref("");
const newClass = ref("");
const newAttrValueEl = ref<HTMLInputElement | null>(null);

const GROUP_KEY = "wailsgo-style-groups";
const HINTS_KEY = "wailsgo-hints-closed";

const groupsOpen = reactive<Record<string, boolean>>(loadGroups());
const hintsClosed = ref(loadHintsClosed());

function loadGroups(): Record<string, boolean> {
  const defaults: Record<string, boolean> = {};
  for (const g of STYLE_GROUPS) defaults[g.id] = true;
  try {
    const raw = localStorage.getItem(GROUP_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      for (const g of STYLE_GROUPS) {
        if (typeof parsed?.[g.id] === "boolean") defaults[g.id] = parsed[g.id];
      }
    }
  } catch {
    /* ignore */
  }
  return defaults;
}

function loadHintsClosed(): boolean {
  try {
    return localStorage.getItem(HINTS_KEY) === "1";
  } catch {
    return false;
  }
}

function toggleGroup(id: string) {
  groupsOpen[id] = !groupsOpen[id];
  try {
    localStorage.setItem(GROUP_KEY, JSON.stringify({ ...groupsOpen }));
  } catch {
    /* ignore */
  }
}

function closeHints() {
  hintsClosed.value = true;
  try {
    localStorage.setItem(HINTS_KEY, "1");
  } catch {
    /* ignore */
  }
}

const attrNames = computed(() =>
  Object.keys(attrEdit).filter((k) => k !== "data-studio-id"),
);

const quickAttrs = computed(() =>
  ATTR_SUGGESTIONS.filter(
    (a) => !(a in attrEdit) && a !== "class" && a !== "style",
  ).slice(0, 9),
);

const rectText = computed(() => {
  const r = sel.value?.rect;
  if (!r) return "";
  const f = (n: number) => Math.round(n);
  return `${f(r.width)}×${f(r.height)} @ ${f(r.x)},${f(r.y)}`;
});

function syncFromSelected() {
  const el = sel.value;
  const sameEl = !!el && el.id === lastSyncedId;
  lastSyncedId = el?.id || "";
  textValue.value = el ? el.ownText || el.text || "" : "";
  if (!(inlineFocused.value && sameEl)) {
    inlineValue.value = el ? el.inlineStyle || "" : "";
  }
  for (const k of Object.keys(attrEdit)) delete attrEdit[k];
  if (el) {
    for (const [k, v] of Object.entries(el.attrs || {})) {
      if (k !== "data-studio-id") attrEdit[k] = v;
    }
  }
  for (const k of Object.keys(styleInputs)) delete styleInputs[k];
  const parsed = parseInlineStyle(el?.inlineStyle || "");
  for (const k of Object.keys(parsed)) styleInputs[k] = parsed[k];
}

watch(sel, () => syncFromSelected(), { immediate: true });

function computedStyle(prop: string): string {
  const s = (sel.value?.styles || {}) as Record<string, string>;
  if (prop === "border") {
    const w = s.borderTopWidth;
    if (!w) return "";
    return `${w} ${s.borderTopStyle || ""} ${s.borderTopColor || ""}`.trim();
  }
  const key = COMPUTED_KEYS[prop] || prop;
  return s[key] || "";
}

function computedShort(prop: string): string {
  const v = computedStyle(prop).trim();
  if (!v) return "";
  return v.length > 14 ? v.slice(0, 14) + "…" : v;
}

function hasInline(prop: string): boolean {
  return (
    Object.prototype.hasOwnProperty.call(styleInputs, prop) &&
    styleInputs[prop] !== ""
  );
}

function selectOptions(prop: string, def: PropDef): string[] {
  const opts = [...(def.options || [])];
  const cur = styleInputs[prop];
  if (cur && !opts.includes(cur)) opts.unshift(cur);
  return opts;
}

function inlineCount(group: GroupDef): number {
  if (group.boxModel) {
    return Object.keys(styleInputs).filter((k) =>
      /^(margin|padding)-(top|right|bottom|left)$/.test(k),
    ).length;
  }
  return group.props.filter((p) => hasInline(p.prop)).length;
}

const parsedInlineCount = computed(
  () => Object.keys(parseInlineStyle(inlineValue.value)).length,
);

const opacityValue = computed(() => {
  const raw = styleInputs.opacity ?? computedStyle("opacity") ?? "1";
  const n = Number.parseFloat(raw);
  if (!Number.isFinite(n)) return 1;
  return Math.max(0, Math.min(1, n));
});

async function applyText() {
  const el = sel.value;
  if (!el || el.hasElementChildren) return;
  await setText(textValue.value);
}

function onTextKey(e: KeyboardEvent) {
  if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
    e.preventDefault();
    void applyText();
  }
}

async function onAttrChange(name: string, e: Event) {
  const v = (e.target as HTMLInputElement).value;
  const orig = sel.value?.attrs?.[name] ?? "";
  if (v === orig) return;
  attrEdit[name] = v;
  await setAttr(name, v);
}

async function onRemoveAttr(name: string) {
  await removeAttr(name);
}

async function onAddAttr() {
  const name = newAttrName.value.trim();
  if (!name) return;
  await setAttr(name, newAttrValue.value);
  newAttrName.value = "";
  newAttrValue.value = "";
}

async function addQuickAttr(name: string) {
  newAttrName.value = name;
  await nextTick();
  newAttrValueEl.value?.focus();
}

async function onAddClass() {
  const c = newClass.value.trim();
  if (!c) return;
  await addClass(c);
  newClass.value = "";
}

async function onStyleChange(prop: string, value: string) {
  const v = (value || "").trim();
  if (styleTarget.value === "css") {
    await applyCssStyle(prop, v);
    return;
  }
  if (v) styleInputs[prop] = v;
  else delete styleInputs[prop];
  await setStyle(prop, v);
}

function onSelectChange(prop: string, e: Event) {
  const v = (e.target as HTMLSelectElement).value;
  void onStyleChange(prop, v);
}

function onInputChange(prop: string, e: Event) {
  const v = (e.target as HTMLInputElement).value.trim();
  void onStyleChange(prop, v);
}

function onBoxSet(prop: string, value: string) {
  void onStyleChange(prop, value);
}

const BOX_SIDES = ["top", "right", "bottom", "left"] as const;

function boxHasInline(box: "margin" | "padding"): boolean {
  return BOX_SIDES.some((s) => hasInline(`${box}-${s}`));
}

function boxSummary(box: "margin" | "padding"): string {
  const s = (sel.value?.styles || {}) as Record<string, string>;
  const t = (s[box + "Top"] || "0px").trim();
  const r = (s[box + "Right"] || "0px").trim();
  const b = (s[box + "Bottom"] || "0px").trim();
  const l = (s[box + "Left"] || "0px").trim();
  if (t === r && r === b && b === l) return t;
  return `${t} ${r} ${b} ${l}`;
}

function resetBox(box: "margin" | "padding") {
  for (const side of BOX_SIDES) {
    const prop = `${box}-${side}`;
    if (hasInline(prop)) void onStyleChange(prop, "");
  }
}

function onOpacityRange(e: Event) {
  const v = Number((e.target as HTMLInputElement).value);
  const s = Number.isFinite(v) ? String(Math.round(v * 100) / 100) : "1";
  void onStyleChange("opacity", s);
}

function onOpacityText(e: Event) {
  const v = (e.target as HTMLInputElement).value.trim();
  void onStyleChange("opacity", v);
}

function resetProp(prop: string) {
  void onStyleChange(prop, "");
}

function propResetVisible(prop: string): boolean {
  if (styleTarget.value === "css") return cssRuleHas(prop);
  return hasInline(prop);
}

function propResetTitle(prop: string): string {
  return styleTarget.value === "css"
    ? "Удалить свойство " + prop + " из CSS-правила"
    : "Сбросить inline-свойство " + prop;
}

async function applyInline() {
  if (!inlineLooksComplete(inlineValue.value)) return;
  await applyInlineStyle(inlineValue.value);
}

function inlineLooksComplete(text: string): boolean {
  const s = text.trim();
  if (!s) return true;
  if ((s.match(/\(/g) || []).length !== (s.match(/\)/g) || []).length)
    return false;
  if ((s.match(/"/g) || []).length % 2 !== 0) return false;
  for (const part of s.split(";")) {
    const p = part.trim();
    if (!p) continue;
    const idx = p.indexOf(":");
    if (idx <= 0) return false;
    if (!p.slice(0, idx).trim() || !p.slice(idx + 1).trim()) return false;
  }
  return true;
}

function onInlineFocus() {
  inlineFocused.value = true;
}

function onInlineInput() {
  if (inlineTimer !== undefined) window.clearTimeout(inlineTimer);
  inlineTimer = window.setTimeout(() => {
    inlineTimer = undefined;
    void applyInline();
  }, 650);
}

function onInlineBlur() {
  if (inlineTimer !== undefined) {
    window.clearTimeout(inlineTimer);
    inlineTimer = undefined;
  }
  inlineFocused.value = false;
  void applyInline();
}

async function clearInline() {
  if (inlineTimer !== undefined) {
    window.clearTimeout(inlineTimer);
    inlineTimer = undefined;
  }
  await applyInlineStyle("");
  inlineValue.value = "";
}

async function onDelete() {
  await removeSelected();
}

function blurTarget(e: Event) {
  (e.target as HTMLElement).blur();
}

function attrTitle(name: string): string {
  const hint = ATTR_HINTS[name];
  return hint ? `${name} — ${hint}` : name;
}
</script>

<template>
  <div class="side-panel">
    <div v-if="!sel" class="empty-hint props-empty">
      <Icon name="sliders" :size="20" />
      <div>Выберите элемент в превью или в дереве слоёв</div>
      <div class="empty-sub">
        Подсказка: включите режим «Выбор» на панели превью и кликните по
        элементу.
      </div>
    </div>

    <div v-else class="panel-scroll">
      <div v-if="!hintsClosed" class="hint-card">
        <Icon name="lightbulb" :size="13" class="hint-ico" />
        <div class="hint-text">
          Тяните элемент в превью или в дереве слоёв, чтобы переместить.
          Изменения сохраняются сразу: <b>Ctrl+Z</b> — отменить, <b>Ctrl+Y</b> —
          повторить.
        </div>
        <button class="hint-close" title="Скрыть подсказку" @click="closeHints">
          <Icon name="x" :size="11" />
        </button>
      </div>

      <div class="el-head">
        <div class="el-title">
          <span class="el-tag mono">&lt;{{ sel.tag }}&gt;</span>
          <span class="spacer"></span>
          <span
            class="el-rect mono"
            title="Размер и позиция элемента в превью"
            >{{ rectText }}</span
          >
        </div>
        <div class="el-id mono" :title="sel.id">{{ sel.id }}</div>
        <div class="el-file mono" :title="selFile">{{ selFile }}</div>
        <div v-if="state.multiIds.length > 1" class="multi-badge">
          Выбрано {{ state.multiIds.length }} элементов — стили, атрибуты и
          действия применятся ко всем
        </div>
        <div class="crumbs">
          <template v-for="(p, i) in sel.path" :key="p.id + i">
            <span v-if="i > 0" class="crumb-sep">›</span>
            <button
              class="crumb mono"
              :class="{ current: p.id === sel.id }"
              :title="'Выбрать родителя: ' + p.id"
              @click="selectById(p.id)"
            >
              {{ p.tag }}
            </button>
          </template>
        </div>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Текст</span>
          <InfoTip
            text="Текст элемента записывается прямо в исходник. Если внутри есть дочерние элементы, текстом управлять нельзя — выберите дочерний элемент. Ctrl+Enter — быстро применить."
          />
        </div>
        <textarea
          v-model="textValue"
          class="textarea"
          rows="3"
          :disabled="sel.hasElementChildren"
          placeholder="Текст элемента"
          @keydown="onTextKey"
        ></textarea>
        <div v-if="sel.hasElementChildren" class="hint">
          У элемента есть дочерние элементы ({{ sel.childCount }}) —
          редактирование текста недоступно, выберите элемент без вложенных
          тегов.
        </div>
        <div class="row block-actions">
          <span class="shortcut-hint" title="Ctrl+Enter в поле текста"
            >Ctrl+Enter</span
          >
          <span class="spacer"></span>
          <button
            class="btn sm primary"
            :disabled="sel.hasElementChildren"
            title="Записать текст в исходник (Ctrl+Enter)"
            @click="applyText"
          >
            Применить
          </button>
        </div>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Атрибуты</span>
          <span class="count">{{ attrNames.length }}</span>
          <InfoTip
            text="HTML-атрибуты элемента: id, title, placeholder, href и т.д. Изменения сразу пишутся в исходник. Служебный data-studio-id скрыт."
          />
        </div>
        <div v-for="name in attrNames" :key="name" class="attr-row">
          <span class="attr-name mono" :title="attrTitle(name)">{{
            name
          }}</span>
          <input
            class="input attr-val"
            :value="attrEdit[name]"
            :title="attrEdit[name]"
            @change="onAttrChange(name, $event)"
            @keydown.enter="blurTarget"
          />
          <button
            class="icon-btn sm-x"
            :title="'Удалить атрибут ' + name"
            @click="onRemoveAttr(name)"
          >
            <Icon name="x" :size="12" />
          </button>
        </div>
        <div v-if="quickAttrs.length" class="quick-attrs">
          <span class="quick-label">Добавить:</span>
          <button
            v-for="a in quickAttrs"
            :key="a"
            class="quick-chip mono"
            :title="'Быстро добавить атрибут ' + a"
            @click="addQuickAttr(a)"
          >
            + {{ a }}
          </button>
        </div>
        <div class="attr-add">
          <input
            v-model="newAttrName"
            class="input attr-add-name"
            placeholder="name"
            list="studio-attr-names"
            title="Имя атрибута"
            @keydown.enter="onAddAttr"
          />
          <input
            ref="newAttrValueEl"
            v-model="newAttrValue"
            class="input attr-add-val"
            placeholder="value"
            title="Значение атрибута"
            @keydown.enter="onAddAttr"
          />
          <button class="btn sm" title="Добавить атрибут" @click="onAddAttr">
            <Icon name="plus" :size="12" />
          </button>
        </div>
        <datalist id="studio-attr-names">
          <option v-for="a in ATTR_SUGGESTIONS" :key="a" :value="a"></option>
        </datalist>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Классы</span>
          <span class="count">{{ sel.classes.length }}</span>
          <InfoTip
            text="CSS-классы элемента (атрибут class). Клик по × убирает класс, Enter в поле — добавляет. Подсказки в списке — частые utility-классы."
          />
        </div>
        <div class="chips">
          <span
            v-for="c in sel.classes"
            :key="c"
            class="chip class-chip"
            :title="'Класс ' + c"
          >
            <span class="mono">{{ c }}</span>
            <button
              class="chip-x"
              :title="'Убрать класс ' + c"
              @click="removeClass(c)"
            >
              ×
            </button>
          </span>
          <span v-if="!sel.classes.length" class="hint">Классов нет</span>
        </div>
        <div class="row class-add">
          <input
            v-model="newClass"
            class="input"
            placeholder="новый-класс"
            list="studio-class-list"
            title="Имя класса; Enter — добавить"
            @keydown.enter="onAddClass"
          />
          <button class="btn sm" title="Добавить класс" @click="onAddClass">
            <Icon name="plus" :size="12" /> Добавить
          </button>
        </div>
        <datalist id="studio-class-list">
          <option v-for="c in CLASS_SUGGESTIONS" :key="c" :value="c"></option>
        </datalist>
      </div>

      <div class="section">
        <div class="section-title">
          <span>Стили</span>
          <InfoTip
            text="Куда записывать свойства из панели: inline — в атрибут style элемента, CSS-правило — в правило выбранного CSS-файла проекта (селектор можно выбрать или подставить из списка влияющих правил). Серое значение в поле — вычисленное сейчас; кнопка × сбрасывает свойство (inline или из CSS-правила)."
          />
        </div>

        <div class="style-target">
          <div class="st-row">
            <span class="st-label">Цель</span>
            <div class="segmented st-seg">
              <button
                class="seg-btn"
                :class="{ active: styleTarget === 'inline' }"
                title="Писать свойства в inline-атрибут style элемента"
                @click="styleTarget = 'inline'"
              >
                inline
              </button>
              <button
                class="seg-btn"
                :class="{ active: styleTarget === 'css' }"
                title="Писать свойства в CSS-правило в CSS-файле проекта"
                @click="styleTarget = 'css'"
              >
                CSS-правило
              </button>
            </div>
            <InfoTip
              text="Style Target Editor: inline — как раньше; CSS-правило — редактор создаст/обновит правило с указанным селектором в выбранном CSS-файле. Если селектор — простой класс или id, которого у элемента ещё нет, он будет добавлен автоматически."
            />
          </div>
          <template v-if="styleTarget === 'css'">
            <div class="st-row">
              <span class="st-label">Файл</span>
              <select
                v-model="cssFile"
                class="select st-select"
                title="CSS-файл проекта"
              >
                <option v-for="s in stylesheets" :key="s.file" :value="s.file">
                  {{ s.file }}
                </option>
              </select>
            </div>
            <div class="st-row">
              <span class="st-label">Селектор</span>
              <input
                v-model="cssSelector"
                class="input mono st-input"
                placeholder=".card или #hero или тег"
                title="CSS-селектор правила: .btn, #hero, .card .title и т.п."
                spellcheck="false"
                @keydown.enter="($event.target as HTMLInputElement).blur()"
              />
            </div>
            <div v-if="!stylesheets.length" class="hint">
              В проекте не найдено CSS-файлов — CSS-цель недоступна.
            </div>
            <div v-else class="hint">
              Свойства из панели ниже пишутся в правило
              <span class="mono">{{ cssSelector.trim() || "…" }}</span> файла
              <span class="mono">{{ cssFile }}</span
              >. × у свойства удаляет его из правила.
            </div>
          </template>
        </div>

        <div v-for="group in STYLE_GROUPS" :key="group.id" class="style-group">
          <button
            class="group-head"
            :class="{ open: groupsOpen[group.id] }"
            :title="group.tip"
            @click="toggleGroup(group.id)"
          >
            <Icon name="chevron" :size="12" class="group-chev" />
            <Icon :name="group.icon" :size="13" class="group-ico" />
            <span class="group-title">{{ group.title }}</span>
            <span
              v-if="inlineCount(group)"
              class="group-badge"
              title="Сколько свойств задано inline"
            >
              {{ inlineCount(group) }}
            </span>
            <span class="spacer"></span>
          </button>

          <div v-if="groupsOpen[group.id]" class="group-body">
            <div v-if="group.boxModel" class="box-model-wrap">
              <div class="bm-section">
                <div class="bm-section-head">
                  <span class="bm-dot margin"></span>
                  <span class="bm-section-title mono">margin</span>
                  <InfoTip
                    text="Внешние отступы — расстояние от элемента до соседей (жёлтая зона). Поля: сверху, справа, снизу, слева. Значения как в CSS: 8px, 1rem, auto; пустое поле — свойство не задано inline."
                  />
                  <span class="spacer"></span>
                  <span
                    class="bm-computed mono"
                    :title="'Сейчас (вычислено): ' + boxSummary('margin')"
                    >{{ boxSummary("margin") }}</span
                  >
                  <button
                    class="style-reset bm-reset"
                    :class="{ visible: boxHasInline('margin') }"
                    :disabled="!boxHasInline('margin')"
                    title="Сбросить inline-отступы margin"
                    @click="resetBox('margin')"
                  >
                    <Icon name="x" :size="10" />
                  </button>
                </div>
                <BoxModelEditor
                  box="margin"
                  :styles="sel.styles || {}"
                  :inline="styleInputs"
                  :tag="sel.tag"
                  :rect-text="rectText"
                  @set="onBoxSet"
                />
              </div>

              <div class="bm-section">
                <div class="bm-section-head">
                  <span class="bm-dot padding"></span>
                  <span class="bm-section-title mono">padding</span>
                  <InfoTip
                    text="Внутренние отступы — расстояние от границы элемента до его содержимого (зелёная зона). Поля: сверху, справа, снизу, слева. Значения как в CSS: 8px, 1rem; пустое поле — свойство не задано inline."
                  />
                  <span class="spacer"></span>
                  <span
                    class="bm-computed mono"
                    :title="'Сейчас (вычислено): ' + boxSummary('padding')"
                    >{{ boxSummary("padding") }}</span
                  >
                  <button
                    class="style-reset bm-reset"
                    :class="{ visible: boxHasInline('padding') }"
                    :disabled="!boxHasInline('padding')"
                    title="Сбросить inline-отступы padding"
                    @click="resetBox('padding')"
                  >
                    <Icon name="x" :size="10" />
                  </button>
                </div>
                <BoxModelEditor
                  box="padding"
                  :styles="sel.styles || {}"
                  :inline="styleInputs"
                  :tag="sel.tag"
                  :rect-text="rectText"
                  @set="onBoxSet"
                />
              </div>

              <div class="hint">
                Пустое поле — свойство не задано inline (серое значение —
                вычисленное). Enter или уход из поля — применить; × в заголовке
                сбрасывает все 4 стороны.
              </div>
            </div>

            <div v-for="def in group.props" :key="def.prop" class="style-row">
              <span class="style-label mono" :title="def.prop">{{
                def.prop
              }}</span>
              <InfoTip :text="def.tip" />

              <select
                v-if="def.kind === 'select'"
                class="input style-select"
                :value="styleInputs[def.prop] ?? ''"
                :title="
                  'Сейчас (вычислено): ' +
                  (computedStyle(def.prop) || '—') +
                  '. Пустой пункт — сбросить inline-значение'
                "
                @change="onSelectChange(def.prop, $event)"
              >
                <option value="">
                  — {{ computedShort(def.prop) || "по умолчанию" }}
                </option>
                <option
                  v-for="o in selectOptions(def.prop, def)"
                  :key="o"
                  :value="o"
                >
                  {{ o }}
                </option>
              </select>

              <ColorPicker
                v-else-if="def.kind === 'color'"
                :model-value="styleInputs[def.prop] ?? ''"
                :fallback="computedStyle(def.prop)"
                :placeholder="computedShort(def.prop) || 'напр. #4c8dff'"
                :title="def.prop"
                :css-vars="state.project?.cssVars || []"
                @update:model-value="(v) => onStyleChange(def.prop, v)"
              />

              <LengthInput
                v-else-if="def.kind === 'length'"
                :model-value="styleInputs[def.prop] ?? ''"
                :placeholder="computedStyle(def.prop)"
                :units="def.units"
                :keywords="def.keywords"
                :min="def.min"
                :max="def.max"
                :step="def.step"
                :title="def.prop"
                @change="(v) => onStyleChange(def.prop, v)"
              />

              <div v-else-if="def.kind === 'opacity'" class="opacity-control">
                <input
                  class="opacity-range"
                  type="range"
                  min="0"
                  max="1"
                  step="0.05"
                  :value="opacityValue"
                  title="Потяните ползунок, чтобы изменить прозрачность"
                  @input="onOpacityRange"
                />
                <input
                  class="input opacity-num mono"
                  :value="styleInputs.opacity ?? ''"
                  :placeholder="computedShort('opacity') || '1'"
                  title="Прозрачность от 0 до 1"
                  @change="onOpacityText"
                  @keydown.enter="blurTarget"
                />
              </div>

              <input
                v-else-if="def.kind === 'number'"
                class="input style-input mono"
                type="number"
                :value="styleInputs[def.prop] ?? ''"
                :placeholder="computedShort(def.prop)"
                :min="def.min"
                :max="def.max"
                :step="def.step ?? 'any'"
                :title="'Сейчас: ' + (computedStyle(def.prop) || '—')"
                @change="onInputChange(def.prop, $event)"
                @keydown.enter="blurTarget"
              />

              <template v-else>
                <input
                  class="input style-input mono"
                  :value="styleInputs[def.prop] ?? ''"
                  :placeholder="computedShort(def.prop)"
                  :list="'studio-list-' + def.prop"
                  :title="
                    'Сейчас: ' +
                    (computedStyle(def.prop) || '—') +
                    (def.suggestions ? ' · выберите из подсказок' : '')
                  "
                  spellcheck="false"
                  @change="onInputChange(def.prop, $event)"
                  @keydown.enter="blurTarget"
                />
                <datalist
                  v-if="def.suggestions"
                  :id="'studio-list-' + def.prop"
                >
                  <option
                    v-for="s in def.suggestions"
                    :key="s"
                    :value="s"
                  ></option>
                </datalist>
              </template>

              <button
                class="style-reset"
                :class="{ visible: propResetVisible(def.prop) }"
                :disabled="!propResetVisible(def.prop)"
                :title="propResetTitle(def.prop)"
                @click="resetProp(def.prop)"
              >
                <Icon name="x" :size="10" />
              </button>
            </div>
          </div>
        </div>

        <div class="rules-block">
          <div class="rules-head">
            <span class="rules-title">Влияющие CSS-правила</span>
            <InfoTip
              text="Правила из CSS-файлов и подключённых стилей, которые сейчас применяются к выделенному элементу (по данным браузера). Клик по правилу подставит его селектор в цель «CSS-правило» — можно сразу редактировать свойства ниже."
            />
            <span class="spacer"></span>
            <span v-if="matchingRules.length" class="count">{{
              matchingRules.length
            }}</span>
            <button
              class="icon-btn sm-mini"
              title="Обновить список правил"
              @click="loadRules"
            >
              <Icon name="refresh" :size="12" />
            </button>
          </div>
          <div v-if="rulesLoading" class="hint">Загрузка правил…</div>
          <div v-else-if="!matchingRules.length" class="hint">
            Подходящих CSS-правил не найдено (только вычисленные стили
            браузера).
          </div>
          <div v-else class="rules-list">
            <button
              v-for="(r, i) in matchingRules"
              :key="i"
              class="rule-item"
              :class="{
                current:
                  styleTarget === 'css' &&
                  cssSelector.trim() === r.selector.trim(),
              }"
              :title="'Подставить селектор ' + r.selector"
              @click="useRule(r)"
            >
              <div class="rule-sel mono">
                {{ r.selector }}
                <span v-if="r.media" class="rule-media">{{ r.media }}</span>
              </div>
              <div class="rule-props mono">
                {{
                  r.props
                    .slice(0, 8)
                    .map((p) => p.name + ": " + p.value)
                    .join("; ")
                }}
              </div>
            </button>
          </div>
        </div>

        <div class="inline-head">
          <span>inline style</span>
          <InfoTip
            text="Весь атрибут style элемента целиком. Формат: свойство: значение; через точку с запятой. Изменения применяются автоматически по мере ввода (пауза ~0,6 с) или при уходе из поля; незавершённые записи не отправляются. Кнопка «Очистить» убирает все inline-стили."
          />
          <span class="spacer"></span>
          <span
            class="auto-apply-hint"
            title="Изменения применяются автоматически"
            >авто</span
          >
          <span
            v-if="parsedInlineCount"
            class="count"
            title="Распознано свойств"
            >{{ parsedInlineCount }}</span
          >
        </div>
        <textarea
          v-model="inlineValue"
          class="textarea mono"
          rows="3"
          placeholder="color: #fff; padding: 8px;"
          spellcheck="false"
          @focus="onInlineFocus"
          @input="onInlineInput"
          @blur="onInlineBlur"
        ></textarea>
        <div class="row block-actions">
          <button
            class="btn sm"
            title="Убрать все inline-стили элемента (вернуть стили из CSS-файлов)"
            :disabled="!sel.inlineStyle"
            @click="clearInline"
          >
            Очистить
          </button>
          <span class="spacer"></span>
          <span class="hint inline-auto-note">Применяется автоматически</span>
        </div>
      </div>

      <div class="section">
        <div class="row">
          <button
            class="btn sm danger"
            title="Удалить элемент из исходника (можно отменить: Ctrl+Z)"
            @click="onDelete"
          >
            <Icon name="trash" :size="13" /> Удалить элемент
          </button>
          <span class="spacer"></span>
          <span class="shortcut-hint">Ctrl+Z — отмена</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.props-empty {
  padding: 34px 18px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  text-align: center;
}

.empty-sub {
  font-size: 11px;
  color: var(--text-faint);
  line-height: 1.45;
  max-width: 230px;
}

.hint-card {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 6px 7px;
  margin: -2px 0 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: linear-gradient(
    180deg,
    rgba(76, 141, 255, 0.09),
    rgba(76, 141, 255, 0.03)
  );
  font-size: 10.5px;
  line-height: 1.45;
  color: var(--text-dim);
}

.hint-ico {
  color: var(--accent);
  margin-top: 1px;
}

.hint-text {
  flex: 1;
  min-width: 0;
}

.hint-text b {
  color: var(--text);
  font-weight: 600;
}

.hint-close {
  flex: none;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-faint);
  border-radius: 4px;
  padding: 0;
}

.hint-close:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.el-head {
  padding: 8px 9px;
  margin: -8px -9px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
}

.el-title {
  display: flex;
  align-items: center;
  gap: 6px;
}

.el-tag {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent);
}

.el-rect {
  font-size: 10.5px;
  color: var(--text-faint);
}

.el-id {
  font-size: 11px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 2px;
}

.el-file {
  font-size: 10.5px;
  color: var(--text-faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.crumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
  margin-top: 5px;
}

.crumb {
  border: none;
  background: transparent;
  padding: 1px 4px;
  border-radius: 4px;
  font-size: 11px;
  color: var(--text-dim);
}

.crumb:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.crumb.current {
  color: var(--accent);
  background: var(--accent-soft);
}

.crumb-sep {
  color: var(--text-faint);
  font-size: 11px;
}

.hint {
  color: var(--text-faint);
  font-size: 11px;
  margin-top: 4px;
  line-height: 1.4;
}

.block-actions {
  margin-top: 5px;
}

.count {
  color: var(--text-faint);
  font-weight: 500;
}

.shortcut-hint {
  font-family: var(--mono);
  font-size: 9.5px;
  color: var(--text-faint);
  padding: 1px 5px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--bg-elevated);
  white-space: nowrap;
}

.attr-row {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 3px;
}

.attr-name {
  width: 92px;
  flex: none;
  font-size: 11px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  cursor: help;
  text-decoration: underline dotted var(--border-strong);
  text-underline-offset: 3px;
}

.attr-val {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11.5px;
}

.sm-x {
  width: 24px;
  height: 24px;
  flex: none;
}

.sm-x:hover {
  color: var(--danger);
}

.quick-attrs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 3px;
  margin: 6px 0 2px;
}

.quick-label {
  font-size: 10px;
  color: var(--text-faint);
  margin-right: 2px;
}

.quick-chip {
  height: 20px;
  padding: 0 5px;
  border-radius: 5px;
  border: 1px dashed var(--border-strong);
  background: transparent;
  color: var(--text-dim);
  font-size: 10px;
  line-height: 1;
}

.quick-chip:hover {
  color: var(--accent);
  border-color: var(--accent);
  border-style: solid;
  background: var(--accent-soft);
}

.attr-add {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 6px;
}

.attr-add-name {
  width: 92px;
  flex: none;
}

.attr-add-val {
  flex: 1;
  min-width: 0;
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.class-chip {
  padding-right: 3px;
}

.class-add {
  margin-top: 6px;
}

.style-group {
  margin-bottom: 4px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
  overflow: hidden;
}

.group-head {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 6px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 11.5px;
  font-weight: 600;
  text-align: left;
}

.group-head:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.group-chev {
  transition: transform 0.12s ease;
  color: var(--text-faint);
}

.group-head.open .group-chev {
  transform: rotate(90deg);
}

.group-ico {
  color: var(--accent);
}

.group-title {
  white-space: nowrap;
}

.group-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 15px;
  height: 15px;
  padding: 0 4px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 9.5px;
  font-weight: 600;
}

.group-body {
  padding: 5px 6px 6px;
  border-top: 1px solid var(--border);
  background: var(--bg-panel);
}

.style-row {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 3px;
}

.style-label {
  width: 92px;
  flex: none;
  font-size: 10.5px;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.style-select,
.style-input {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11px;
  padding: 0 5px;
}

.style-select {
  padding-right: 2px;
}

.style-reset {
  width: 18px;
  height: 24px;
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-faint);
  border-radius: 4px;
  padding: 0;
  opacity: 0;
  pointer-events: none;
}

.style-reset.visible {
  opacity: 1;
  pointer-events: auto;
}

.style-reset:hover {
  color: var(--danger);
  background: var(--danger-soft);
}

.box-model-wrap {
  margin-bottom: 3px;
}

.bm-section {
  margin-bottom: 9px;
}

.bm-section:last-of-type {
  margin-bottom: 4px;
}

.bm-section-head {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 4px;
  min-height: 20px;
}

.bm-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: none;
}

.bm-dot.margin {
  background: #e2b93b;
  box-shadow: 0 0 0 3px rgba(226, 185, 59, 0.16);
}

.bm-dot.padding {
  background: #3fbf7f;
  box-shadow: 0 0 0 3px rgba(63, 191, 127, 0.16);
}

.bm-section-title {
  font-size: 11px;
  font-weight: 600;
  color: var(--text);
}

.bm-computed {
  font-size: 9.5px;
  color: var(--text-faint);
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bm-reset {
  width: 18px;
  height: 20px;
}

.opacity-control {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 5px;
}

.opacity-range {
  flex: 1;
  min-width: 0;
  height: 24px;
  accent-color: var(--accent);
  cursor: pointer;
}

.opacity-num {
  width: 52px;
  flex: none;
  height: 24px;
  font-size: 11px;
  padding: 0 4px;
  text-align: center;
}

.inline-head {
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 10px 0 4px;
  font-family: var(--mono);
  font-size: 10.5px;
  color: var(--text-faint);
}

.multi-badge {
  margin-top: 4px;
  padding: 4px 6px;
  border-radius: 5px;
  border: 1px solid rgba(96, 165, 250, 0.4);
  background: rgba(96, 165, 250, 0.1);
  color: #9cc4ff;
  font-size: 10px;
  line-height: 1.35;
}

.style-target {
  margin-bottom: 7px;
  padding: 6px 7px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
}

.st-row {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 4px;
}

.st-row:last-child {
  margin-bottom: 0;
}

.st-label {
  width: 54px;
  flex: none;
  font-size: 10.5px;
  color: var(--text-dim);
}

.st-seg {
  flex: 1;
  min-width: 0;
}

.st-seg .seg-btn {
  flex: 1;
  height: 22px;
  padding: 0 6px;
  font-size: 11px;
}

.st-select,
.st-input {
  flex: 1;
  min-width: 0;
  height: 24px;
  font-size: 11px;
  padding: 0 5px;
}

.rules-block {
  margin: 8px 0 4px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
  overflow: hidden;
}

.rules-head {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 5px 6px;
  border-bottom: 1px solid var(--border);
}

.rules-title {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-dim);
}

.sm-mini {
  width: 22px;
  height: 22px;
}

.rules-block .hint {
  padding: 6px 7px;
  margin: 0;
}

.rules-list {
  display: flex;
  flex-direction: column;
  max-height: 170px;
  overflow: auto;
  padding: 3px;
  gap: 2px;
}

.rule-item {
  display: block;
  width: 100%;
  padding: 4px 5px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  text-align: left;
  color: var(--text-dim);
}

.rule-item:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.rule-item.current {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.rule-sel {
  font-size: 10.5px;
  color: var(--accent);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.rule-media {
  color: var(--text-faint);
  font-size: 9px;
  margin-left: 4px;
}

.rule-props {
  font-size: 9.5px;
  color: var(--text-faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 1px;
}

.auto-apply-hint {
  font-family: var(--mono);
  font-size: 9px;
  padding: 0 4px;
  border-radius: 4px;
  border: 1px solid rgba(63, 191, 127, 0.35);
  color: var(--ok);
  background: var(--ok-soft);
  line-height: 15px;
}

.inline-auto-note {
  margin-top: 0;
  font-size: 10px;
}
</style>
