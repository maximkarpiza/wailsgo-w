import { reactive } from "vue";
import { Events } from "@wailsio/runtime";
import { StudioService } from "../bindings/wailsgo";
import type {
  AIChatMessage,
  AIConfig,
  AIEvent,
  AILoginEvent,
  AILoginStart,
  AIModel,
  AndroidEnv,
  BackupInfo,
  BindingMethod,
  CssVarInfo,
  DisplayPanel,
  DisplayProfile,
  DisplayProfileEvent,
  DisplayStep,
  EditRequest,
  EditResponse,
  ElementInfo,
  GoFileContent,
  GoPackageInfo,
  GoSymbol,
  IssueGroup,
  JobEvent,
  JobStart,
  LibraryInstallResult,
  PreviewCommandEvent,
  ProjectInfo,
  RestoreResult,
  Session,
  TreeNode,
  UndoResult,
  WindowInfo,
} from "./types";

export type ToastKind = "success" | "error" | "warning" | "info";

export interface Toast {
  id: number;
  kind: ToastKind;
  text: string;
}

export interface JobLine {
  jobId: string;
  kind: string;
  line: string;
  done?: boolean;
  ok?: boolean;
}

export interface ActiveJob {
  id: string;
  kind: string;
}

export interface DevicePreset {
  id: string;
  label: string;
  w: number;
  h: number;
}

export const ANDROID_PRESETS: DevicePreset[] = [
  { id: "pixel8", label: "Pixel 8", w: 412, h: 915 },
  { id: "pixel7a", label: "Pixel 7a", w: 412, h: 915 },
  { id: "s23", label: "Samsung S23", w: 360, h: 780 },
  { id: "pixel-tablet", label: "Pixel Tablet", w: 1280, h: 800 },
  { id: "custom", label: "Свой размер", w: 412, h: 915 },
];

export const WINDOWS_PRESETS: DevicePreset[] = [
  { id: "window", label: "По размеру окна", w: 1024, h: 768 },
  { id: "1024x768", label: "1024×768", w: 1024, h: 768 },
  { id: "1280x800", label: "1280×800", w: 1280, h: 800 },
  { id: "1440x900", label: "1440×900", w: 1440, h: 900 },
  { id: "1920x1080", label: "1920×1080", w: 1920, h: 1080 },
  { id: "custom", label: "Свой размер", w: 1280, h: 800 },
];

export const state = reactive({
  project: null as ProjectInfo | null,
  theme: "dark" as "dark" | "light",
  target: "windows",
  windowName: "",
  session: null as Session | null,
  previewLoading: false,
  previewError: "",
  previewLogs: [] as string[],
  tree: null as TreeNode | null,
  selected: null as ElementInfo | null,
  selectedId: "",
  mode: "select" as "select" | "interact",
  leftTab: "layers" as "layers" | "components" | "windows" | "screens" | "go",
  rightTab: "props" as "props" | "events" | "animations" | "theme" | "ai",
  currentRoute: "",
  multiIds: [] as string[],
  showBoxModel: true,
  paletteOpen: false,
  shortcutsOpen: false,
  backupsOpen: false,
  issuesOpen: false,
  issues: [] as IssueGroup[],
  issuesLoading: false,
  backups: [] as BackupInfo[],
  backupsLoading: false,
  aiConfig: null as AIConfig | null,
  aiModels: [] as AIModel[],
  aiMessages: [] as AIMessage[],
  aiTools: [] as AITool[],
  aiSteps: [] as AIStep[],
  aiChats: [] as AIChatSession[],
  aiChatId: "",
  aiStreaming: false,
  aiRequestId: "",
  aiSessionId: "",
  aiSkill: "designer",
  aiUseContext: true,
  aiSettingsOpen: false,
  aiModelsLoading: false,
  aiLogin: null as {
    id: string;
    url: string;
    userCode: string;
    expiresIn: number;
    state: "waiting" | "error";
    error?: string;
  } | null,
  aiLoginStarting: false,
  goPackages: [] as GoPackageInfo[],
  goLoading: false,
  goEditor: null as GoEditorState | null,
  displayProfile: null as DisplayProfile | null,
  displayStatus: "idle" as
    "idle" | "asking" | "running" | "done" | "error" | "skipped",
  displayError: "",
  displayPromptOpen: false,
  previewHintsOpen: false,
  zoomFitTick: 0,
  selectionSeq: 0,
  toasts: [] as Toast[],
  lastStatus: "Готово",
  undoDepth: 0,
  redoDepth: 0,
  jobsOpen: false,
  jobLines: [] as JobLine[],
  activeJobs: [] as ActiveJob[],
  reloadCounter: 0,
  zoom: 100,
  showFrame: true,
  androidModal: false,
  androidEnv: null as AndroidEnv | null,
  androidEnvLoading: false,
  viewportW: 1024,
  viewportH: 768,
  deviceId: "window",
  orientation: "portrait" as "portrait" | "landscape",
  busy: false,
  treeDragId: "",
  treeDropId: "",
  treeDropPos: "" as "" | "before" | "after" | "append",
});

// ---- helpers ----

export function errText(e: any): string {
  if (!e) return "неизвестная ошибка";
  if (typeof e === "string") return e;
  return e.message || String(e);
}

export function fileFromId(id: string): string {
  if (!id) return "";
  const i = id.search(/[:#]/);
  return i >= 0 ? id.slice(0, i) : id;
}

function tailText(s: string, max: number): string {
  const t = (s || "").trim();
  if (t.length <= max) return t;
  return "…" + t.slice(t.length - max);
}

export function activeWindow(): WindowInfo | null {
  const p = state.project;
  if (!p) return null;
  return (
    p.windows.find((w) => w.name === state.windowName) || p.windows[0] || null
  );
}

// ---- toasts ----

let toastSeq = 0;

export function pushToast(kind: ToastKind, text: string, timeout?: number) {
  const id = ++toastSeq;
  state.toasts.push({ id, kind, text });
  if (state.toasts.length > 6) state.toasts.shift();
  const ms =
    timeout ?? (kind === "error" ? 6000 : kind === "warning" ? 5500 : 4500);
  window.setTimeout(() => removeToast(id), ms);
}

export function removeToast(id: number) {
  const i = state.toasts.findIndex((t) => t.id === id);
  if (i >= 0) state.toasts.splice(i, 1);
}

// ---- theme ----

const THEME_KEY = "wailsgo-theme";
const LEGACY_THEME_KEY = "wailsstudio-theme";

function loadTheme(): "dark" | "light" {
  try {
    const v =
      localStorage.getItem(THEME_KEY) ?? localStorage.getItem(LEGACY_THEME_KEY);
    return v === "light" ? "light" : "dark";
  } catch {
    return "dark";
  }
}

export function applyTheme(t: "dark" | "light") {
  state.theme = t;
  document.documentElement.setAttribute("data-theme", t);
  try {
    localStorage.setItem(THEME_KEY, t);
  } catch {
    /* ignore */
  }
}

export function toggleTheme() {
  applyTheme(state.theme === "dark" ? "light" : "dark");
}

// ---- preview iframe ----

let previewIframe: HTMLIFrameElement | null = null;

export function registerPreviewIframe(el: HTMLIFrameElement | null) {
  previewIframe = el;
}

export function postToPreview(msg: Record<string, any>) {
  const win = previewIframe?.contentWindow;
  if (!win) return;
  try {
    win.postMessage({ source: "studio-editor", ...msg }, "*");
  } catch {
    /* ignore */
  }
}

export function setMode(mode: "select" | "interact") {
  state.mode = mode;
  postToPreview({ type: "setMode", mode });
}

export function refreshTree() {
  postToPreview({ type: "refresh" });
}

export function reloadPreview() {
  state.reloadCounter++;
}

export function clearSelectionLocal() {
  state.selected = null;
  state.selectedId = "";
  state.multiIds = [];
}

let userSelectPending = 0;

export function selectById(id: string, additive = false, fromUser = false) {
  if (!id) return;
  if (fromUser) userSelectPending = Date.now();
  if (additive) {
    const cur = state.multiIds.length
      ? [...state.multiIds]
      : state.selectedId
        ? [state.selectedId]
        : [];
    const idx = cur.indexOf(id);
    if (idx >= 0) cur.splice(idx, 1);
    else cur.push(id);
    state.multiIds = cur;
    if (cur.length) state.selectedId = cur[cur.length - 1];
    postToPreview({ type: "setSelection", ids: cur });
    return;
  }
  state.selectedId = id;
  state.multiIds = [id];
  postToPreview({ type: "selectById", id });
}

export function clearSelection() {
  clearSelectionLocal();
  postToPreview({ type: "clearSelection" });
}

// ---- viewport presets ----

export function currentPresets(): DevicePreset[] {
  return state.target === "android" ? ANDROID_PRESETS : WINDOWS_PRESETS;
}

export function resetViewport() {
  state.orientation = "portrait";
  if (state.target === "android") {
    applyPreset("pixel8");
  } else {
    state.deviceId = "window";
    const win = activeWindow();
    state.viewportW = win?.width || 1024;
    state.viewportH = win?.height || 768;
  }
}

export function applyPreset(id: string) {
  state.deviceId = id;
  if (id === "window") {
    const win = activeWindow();
    state.viewportW = win?.width || 1024;
    state.viewportH = win?.height || 768;
    return;
  }
  if (id === "custom") return;
  const p = currentPresets().find((x) => x.id === id);
  if (!p) return;
  if (state.target === "android" && state.orientation === "landscape") {
    state.viewportW = p.h;
    state.viewportH = p.w;
  } else {
    state.viewportW = p.w;
    state.viewportH = p.h;
  }
}

export function setViewportSize(w: number, h: number) {
  const nw = Math.max(200, Math.round(Number(w) || 0));
  const nh = Math.max(200, Math.round(Number(h) || 0));
  state.viewportW = nw;
  state.viewportH = nh;
  state.deviceId = "custom";
}

export function rotateViewport() {
  const w = state.viewportW;
  state.viewportW = state.viewportH;
  state.viewportH = w;
  state.orientation =
    state.orientation === "portrait" ? "landscape" : "portrait";
}

// ---- preview lifecycle ----

let previewPoll: number | undefined;
let startSeq = 0;

function stopPreviewPoll() {
  if (previewPoll !== undefined) {
    window.clearInterval(previewPoll);
    previewPoll = undefined;
  }
}

export async function startPreview() {
  if (!state.project) return;
  const seq = ++startSeq;
  stopPreviewPoll();
  state.previewLoading = true;
  state.previewError = "";
  state.previewLogs = [];
  previewPoll = window.setInterval(async () => {
    try {
      const logs = (await StudioService.GetPreviewLogs()) as string[];
      if (seq === startSeq && state.previewLoading) {
        state.previewLogs = (logs || []).slice(-120);
      }
    } catch {
      /* ignore */
    }
  }, 800);
  try {
    const req = {
      target: state.target,
      window: state.target === "windows" ? state.windowName : undefined,
    };
    const sess = (await StudioService.StartPreview(req)) as Session | null;
    if (seq !== startSeq) return;
    if (!sess) throw new Error("бэкенд не вернул сессию превью");
    state.session = sess;
    state.previewLogs = sess.logs || state.previewLogs;
    state.previewLoading = false;
    state.lastStatus = `Превью запущено: ${sess.url}`;
    state.zoomFitTick++;
  } catch (e) {
    if (seq !== startSeq) return;
    state.previewLoading = false;
    state.session = null;
    state.previewError = errText(e);
    try {
      state.previewLogs =
        ((await StudioService.GetPreviewLogs()) as string[]) || [];
    } catch {
      /* ignore */
    }
    state.lastStatus = "Ошибка запуска превью";
    pushToast("error", "Не удалось запустить превью: " + state.previewError);
  } finally {
    if (seq === startSeq) stopPreviewPoll();
  }
}

export async function setTarget(target: string) {
  if (state.target === target) return;
  const t = state.project?.targets.find((x) => x.id === target);
  if (!t || !t.available) return;
  const prev = state.target;
  state.target = target;
  state.session = null;
  state.tree = null;
  state.previewError = "";
  state.currentRoute = "";
  clearSelectionLocal();
  resetViewport();
  try {
    await StudioService.StopPreview(prev);
  } catch {
    /* ignore */
  }
  await startPreview();
}

export async function setWindow(name: string) {
  if (state.windowName === name) return;
  state.windowName = name;
  if (state.target !== "windows") return;
  state.tree = null;
  state.currentRoute = "";
  clearSelectionLocal();
  resetViewport();
  await startPreview();
}

// ---- screens / routes ----

export function routeMatches(screenPath: string, current?: string): boolean {
  const cur = (current ?? state.currentRoute ?? "").split("?")[0];
  const p = screenPath.split("?")[0];
  if (!cur) return false;
  if (p === "/") return cur === "/";
  return cur === p || cur.startsWith(p + "/");
}

function routeFromLocation(hash?: string, path?: string): string {
  const h = typeof hash === "string" ? hash : "";
  if (h && h !== "#") {
    const v = h.replace(/^#/, "");
    if (v.startsWith("/")) return v.split("?")[0];
  }
  const p = typeof path === "string" ? path : "";
  if (p && p !== "/") return p.split("?")[0];
  return "/";
}

function setRouteFromLocation(hash?: string, path?: string) {
  const r = routeFromLocation(hash, path);
  if (state.currentRoute !== r) {
    state.currentRoute = r;
    if (state.selectedId) clearSelection();
  }
}

export function navigateToScreen(screenPath: string, hashOpt?: boolean) {
  const raw = String(screenPath || "").trim();
  if (!raw) return;
  const path = raw.startsWith("/") ? raw : "/" + raw;
  const useHash = hashOpt ?? state.project?.routerMode !== "history";
  clearSelection();
  state.currentRoute = path.split("?")[0];
  postToPreview({ type: "navigate", path, hash: useHash });
  state.lastStatus = `Экран: ${path}`;
}

export async function rescanProject() {
  try {
    const info = (await StudioService.RescanProject()) as ProjectInfo | null;
    if (info) {
      state.project = info;
      pushToast(
        "success",
        `Проект обновлён: экранов найдено — ${info.screens?.length || 0}`,
      );
    }
  } catch (e) {
    pushToast("error", "Не удалось обновить проект: " + errText(e));
  }
}

// ---- preview requests (request/response over postMessage) ----

let reqSeq = 0;
const pendingRequests = new Map<
  string,
  { resolve: (v: any) => void; reject: (e: any) => void; timer: number }
>();

export function requestFromPreview<T = any>(
  type: string,
  payload: Record<string, any> = {},
  timeoutMs = 3500,
): Promise<T> {
  return new Promise((resolve, reject) => {
    const requestId = `rq${++reqSeq}`;
    const timer = window.setTimeout(() => {
      pendingRequests.delete(requestId);
      reject(new Error("Превью не ответило на запрос " + type));
    }, timeoutMs);
    pendingRequests.set(requestId, {
      resolve: (v) => resolve(v as T),
      reject,
      timer,
    });
    postToPreview({ type, requestId, ...payload });
  });
}

function handlePreviewResponse(d: any) {
  const entry = pendingRequests.get(d.requestId);
  if (!entry) return;
  window.clearTimeout(entry.timer);
  pendingRequests.delete(d.requestId);
  if (d.ok) entry.resolve(d.data);
  else entry.reject(new Error(d.error || "Ошибка превью"));
}

// ---- preview interaction (programmatic clicks / fills / snapshot) ----

export async function previewSnapshot(): Promise<any> {
  if (!state.session) throw new Error("Превью не запущено");
  return requestFromPreview<any>("previewSnapshot", {}, 8000);
}

export async function previewClick(args: {
  selector?: string;
  text?: string;
  index?: number;
}): Promise<any> {
  if (!state.session) throw new Error("Превью не запущено");
  const data = await requestFromPreview<any>("previewClick", args, 8000);
  refreshTree();
  return data;
}

export async function previewFill(args: {
  selector?: string;
  text?: string;
  value: string;
}): Promise<any> {
  if (!state.session) throw new Error("Превью не запущено");
  const data = await requestFromPreview<any>("previewFill", args, 8000);
  refreshTree();
  return data;
}

function waitMs(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

async function previewTargetAvailable(
  selector?: string,
  text?: string,
): Promise<boolean> {
  if (!selector && !text) return false;
  try {
    const res = await requestFromPreview<{ found?: boolean }>(
      "previewProbe",
      { selector: selector || undefined, text: text || undefined },
      2500,
    );
    return !!res?.found;
  } catch {
    return false;
  }
}

export async function closePreviewDialogs(): Promise<string[]> {
  if (!state.session) return [];
  try {
    const res = await requestFromPreview<{ closed?: string[] }>(
      "previewCloseDialogs",
      {},
      2500,
    );
    return Array.isArray(res?.closed) ? res.closed : [];
  } catch {
    return [];
  }
}

async function softReturnHome(): Promise<boolean> {
  await closePreviewDialogs();
  try {
    const snap = await previewSnapshot();
    const els: any[] = Array.isArray(snap?.elements) ? snap.elements : [];
    const re = /(вернуться|назад|к работе|на главную|выйти)/i;
    const btn = els.find(
      (e) =>
        e &&
        e.selector &&
        (e.tag === "button" || e.tag === "a" || e.role === "button") &&
        re.test(String(e.text || "")),
    );
    if (!btn) return false;
    await previewClick({ selector: btn.selector });
    await waitMs(250);
    return true;
  } catch {
    return false;
  }
}

function panelHintSteps(panel: DisplayPanel): DisplayStep[] {
  const steps = (panel.steps || []).filter(
    (s) => s && ((s.clickSelector || "").trim() || (s.clickText || "").trim()),
  );
  if (steps.length) return steps;
  const selector = (panel.clickSelector || "").trim();
  const text = (panel.clickText || "").trim();
  if (selector || text) {
    return [
      { clickSelector: selector || undefined, clickText: text || undefined },
    ];
  }
  return [];
}

export async function openPanelHint(panel: DisplayPanel) {
  const steps = panelHintSteps(panel);
  if (!steps.length) {
    pushToast(
      "info",
      panel.howToOpen ||
        `Панель «${panel.name}» нельзя открыть кнопкой — откройте её вручную в превью`,
      6000,
    );
    return false;
  }
  if (!state.session) {
    pushToast("warning", "Превью не запущено");
    return false;
  }
  try {
    const closed = await closePreviewDialogs();
    if (closed.length) await waitMs(150);
    let lastRes: any = null;
    const finalSel = (panel.clickSelector || "").trim();
    const finalText = (panel.clickText || "").trim();
    const directAvailable =
      finalSel || finalText
        ? await previewTargetAvailable(
            finalSel || undefined,
            finalText || undefined,
          )
        : false;
    if (directAvailable) {
      lastRes = await previewClick({
        selector: finalSel || undefined,
        text: finalText || undefined,
      });
      await waitMs(200);
    } else {
      for (let i = 0; i < steps.length; i++) {
        const st = steps[i];
        const sel = (st.clickSelector || "").trim();
        const txt = (st.clickText || "").trim();
        const label = txt || sel;
        if (st.optional) {
          const avail = await previewTargetAvailable(
            sel || undefined,
            txt || undefined,
          );
          if (!avail) continue;
        }
        try {
          lastRes = await previewClick({
            selector: sel || undefined,
            text: txt || undefined,
          });
        } catch (e) {
          if (st.optional) continue;
          let retried = false;
          if (await softReturnHome()) {
            try {
              lastRes = await previewClick({
                selector: sel || undefined,
                text: txt || undefined,
              });
              retried = true;
            } catch {
              retried = false;
            }
          }
          if (!retried) {
            throw new Error(
              `шаг ${i + 1}${label ? ` («${label}») ` : " "}: ${errText(e)}`,
            );
          }
        }
        await waitMs(260);
      }
    }
    const dialogs = Array.isArray(lastRes?.dialogs)
      ? lastRes.dialogs.length
      : 0;
    state.lastStatus = `Открыто: ${panel.name}`;
    pushToast(
      "success",
      `Открыто в превью: ${panel.name}${dialogs ? ` (открыто диалогов: ${dialogs})` : ""}`,
      3500,
    );
    return true;
  } catch (e) {
    const hint = (panel.howToOpen || "").trim();
    pushToast(
      "error",
      `Не удалось открыть «${panel.name}»: ${errText(e)}${hint ? " — " + hint.slice(0, 260) : ""}`,
      9000,
    );
    return false;
  }
}

// ---- AI display profile ----

function applyDisplayProfile(p: DisplayProfile | null, cached = false) {
  if (!p) return;
  state.displayProfile = p;
  state.displayStatus = "done";
  state.displayError = "";
  if (state.target === "windows" && p.windowWidth && p.windowHeight) {
    state.viewportW = Math.max(320, Math.min(4096, p.windowWidth));
    state.viewportH = Math.max(240, Math.min(3000, p.windowHeight));
    state.deviceId = "custom";
  }
  state.zoomFitTick++;
  const parts: string[] = [];
  if (p.windowWidth && p.windowHeight)
    parts.push(`окно ${p.windowWidth}×${p.windowHeight}`);
  if (p.panels?.length) parts.push(`подсказок: ${p.panels.length}`);
  const tail = parts.length ? parts.join(", ") : p.summary || "готов";
  state.lastStatus = `Профиль проекта: ${tail}`;
  if (!cached) {
    pushToast("success", `ИИ-профиль проекта готов: ${tail}`, 5000);
  }
}

function onDisplayProfileEvent(ev: DisplayProfileEvent | undefined) {
  if (!ev) return;
  if (ev.state === "running") {
    state.displayStatus = "running";
    state.displayError = "";
    return;
  }
  if (ev.state === "error") {
    state.displayStatus = "error";
    state.displayError = ev.error || "ошибка ИИ-разбора";
    pushToast(
      "info",
      "ИИ-разбор проекта не удался: " +
        state.displayError +
        " — используется автоопределение студии",
      6500,
    );
    return;
  }
  if (ev.state === "done" && ev.profile) {
    applyDisplayProfile(ev.profile, !!ev.cached);
  }
}

export async function prepareDisplayProfile() {
  state.displayProfile = null;
  state.displayError = "";
  state.displayPromptOpen = false;
  state.displayStatus = "idle";
  if (!state.project) return;
  try {
    const cached =
      (await StudioService.GetDisplayProfile()) as DisplayProfile | null;
    if (
      cached &&
      (cached.windowWidth ||
        cached.summary ||
        cached.startScreen ||
        cached.panels?.length)
    ) {
      applyDisplayProfile(cached, true);
      return;
    }
  } catch {
    /* ignore */
  }
  if (!state.aiConfig) {
    try {
      await loadAIConfig();
    } catch {
      /* ignore */
    }
  }
  const cfg = state.aiConfig;
  if (!cfg || !aiAuthReady(cfg) || !cfg.model || !cfg.baseUrl) {
    state.displayStatus = "skipped";
    return;
  }
  const mode = String(cfg.analyzeOnOpen || "ask").toLowerCase();
  if (mode === "never") {
    state.displayStatus = "skipped";
    return;
  }
  if (mode === "ask") {
    state.displayStatus = "asking";
    state.displayPromptOpen = true;
    return;
  }
  await startDisplayAnalysis(false);
}

export async function startDisplayAnalysis(force = false) {
  state.displayPromptOpen = false;
  if (state.displayStatus === "running") return;
  if (!state.project) return;
  state.displayStatus = "running";
  state.displayError = "";
  try {
    if (!force) {
      const cached =
        (await StudioService.GetDisplayProfile()) as DisplayProfile | null;
      if (
        cached &&
        (cached.windowWidth ||
          cached.summary ||
          cached.startScreen ||
          cached.panels?.length)
      ) {
        applyDisplayProfile(cached, true);
        return;
      }
    }
    const res = (await StudioService.AnalyzeDisplayProfile(force)) as {
      id?: string;
    } | null;
    if (!res || !res.id) {
      state.displayStatus = "error";
      state.displayError = "не удалось запустить ИИ-разбор";
    }
  } catch (e) {
    state.displayStatus = "error";
    state.displayError = errText(e);
    pushToast(
      "info",
      "ИИ-разбор проекта недоступен: " +
        state.displayError +
        " — используется автоопределение",
      6500,
    );
  }
}

export async function acceptDisplayPrompt() {
  state.displayPromptOpen = false;
  await startDisplayAnalysis(false);
}

export async function declineDisplayPrompt(neverAsk = false) {
  state.displayPromptOpen = false;
  state.displayStatus = "skipped";
  if (neverAsk && state.aiConfig) {
    try {
      const saved = (await StudioService.SaveAIConfig({
        ...state.aiConfig,
        analyzeOnOpen: "never",
      })) as AIConfig | null;
      if (saved) state.aiConfig = saved;
    } catch {
      /* ignore */
    }
  }
}

async function onPreviewCommandEvent(ev: PreviewCommandEvent | undefined) {
  if (!ev || !ev.id) return;
  const reply = (ok: boolean, data: any, error: string) => {
    const text =
      typeof data === "string"
        ? data
        : data === undefined
          ? ""
          : JSON.stringify(data);
    void StudioService.PreviewCommandResult(ev.id, ok, text, error).catch(
      () => {},
    );
  };
  if (!state.session || !previewIframe) {
    reply(
      false,
      "",
      "превью не запущено — попросите пользователя запустить превью",
    );
    return;
  }
  try {
    const args = ev.args || {};
    let data: any;
    switch (ev.type) {
      case "snapshot":
        data = await requestFromPreview("previewSnapshot", {}, 9000);
        break;
      case "click":
        data = await requestFromPreview("previewClick", args, 9000);
        refreshTree();
        break;
      case "fill":
        data = await requestFromPreview("previewFill", args, 9000);
        refreshTree();
        break;
      default:
        reply(false, "", "неизвестная команда превью: " + ev.type);
        return;
    }
    reply(true, data, "");
  } catch (e) {
    reply(false, "", errText(e));
  }
}

// ---- multi-selection helpers ----

function idNum(id: string): number {
  const m = /(\d+)$/.exec(id);
  return m ? Number(m[1]) : 0;
}

export function sortIdsDescending(ids: string[]): string[] {
  return [...ids].sort((a, b) => idNum(b) - idNum(a));
}

export function selectionIds(): string[] {
  if (state.multiIds.length > 1) return [...state.multiIds];
  const id = state.selectedId || state.selected?.id || "";
  return id ? [id] : [];
}

async function applyEditForIds(
  ids: string[],
  req: Omit<EditRequest, "file" | "id">,
  opts: { live?: boolean } = {},
): Promise<boolean> {
  const list = sortIdsDescending(ids).filter(
    (id) => id && !id.startsWith("u:"),
  );
  if (!list.length) return false;
  let allOk = true;
  for (const id of list) {
    const ok = await applyEdit(
      { ...req, file: fileFromId(id), id } as EditRequest,
      opts,
    );
    if (!ok) allOk = false;
  }
  return allOk;
}

export async function copyText(
  text: string,
  okMessage = "Скопировано в буфер обмена",
) {
  try {
    await StudioService.CopyToClipboard(text);
    pushToast("success", okMessage);
    return true;
  } catch {
    try {
      await navigator.clipboard.writeText(text);
      pushToast("success", okMessage);
      return true;
    } catch (e) {
      pushToast("error", "Не удалось скопировать: " + errText(e));
      return false;
    }
  }
}

export async function openExternalURL(url: string) {
  if (!url) return;
  try {
    await StudioService.OpenPreviewURL(url);
  } catch (e) {
    pushToast("error", "Не удалось открыть браузер: " + errText(e));
  }
}

export function previewPublicUrl(): string {
  if (!state.session) return "";
  const base = state.session.url.split("#")[0];
  const hashMode = state.project?.routerMode !== "history";
  if (hashMode && state.currentRoute && state.currentRoute !== "/") {
    return base + "#" + state.currentRoute;
  }
  return base;
}

export async function openPreviewInBrowser() {
  const url = previewPublicUrl();
  if (!url) {
    pushToast("warning", "Превью ещё не запущено");
    return;
  }
  try {
    await StudioService.OpenPreviewURL(url);
    state.lastStatus = "Превью открыто в браузере: " + url;
  } catch (e) {
    pushToast("error", "Не удалось открыть браузер: " + errText(e));
  }
}

export function copyPreviewURL() {
  const url = previewPublicUrl();
  if (!url) {
    pushToast("warning", "Превью ещё не запущено");
    return;
  }
  void copyText(url, "URL превью скопирован");
}

export function setShowBoxModel(v: boolean) {
  state.showBoxModel = v;
  postToPreview({ type: "setOverlay", showBoxModel: v });
}

export async function toggleHidden(id: string, hidden: boolean) {
  if (!id || id.startsWith("u:")) return;
  await applyEdit(
    hidden
      ? { op: "setAttr", file: fileFromId(id), id, name: "hidden", value: "" }
      : { op: "removeAttr", file: fileFromId(id), id, name: "hidden" },
  );
  if (hidden && (state.selectedId === id || state.multiIds.includes(id))) {
    clearSelectionLocal();
  }
}

export async function duplicateSelected() {
  const ids = selectionIds().filter((id) => !id.startsWith("u:"));
  if (!ids.length) {
    pushToast("warning", "Выберите элемент");
    return;
  }
  await applyEditForIds(ids, { op: "duplicateElement" });
}

export async function hideSelected() {
  const ids = selectionIds().filter((id) => !id.startsWith("u:"));
  if (!ids.length) return;
  await applyEditForIds(ids, { op: "setAttr", name: "hidden", value: "" });
  clearSelectionLocal();
}

// ---- issues (audits) ----

export async function runIssues() {
  if (!state.session) {
    pushToast("warning", "Сначала запустите превью");
    return;
  }
  state.issuesOpen = true;
  state.issuesLoading = true;
  try {
    const groups = await requestFromPreview<IssueGroup[]>(
      "runAudits",
      {},
      5000,
    );
    state.issues = Array.isArray(groups) ? groups : [];
  } catch (e) {
    state.issues = [];
    pushToast("error", "Проверка не удалась: " + errText(e));
  } finally {
    state.issuesLoading = false;
  }
}

// ---- backups ----

export async function loadBackups() {
  state.backupsOpen = true;
  state.backupsLoading = true;
  try {
    const list = (await StudioService.ListBackups()) as BackupInfo[] | null;
    state.backups = list || [];
  } catch (e) {
    state.backups = [];
    pushToast("error", "Не удалось загрузить бэкапы: " + errText(e));
  } finally {
    state.backupsLoading = false;
  }
}

export async function backupNow() {
  try {
    const res = (await StudioService.BackupNow()) as BackupInfo | null;
    if (res) {
      pushToast("success", `Бэкап создан: ${res.time} (${res.files} файлов)`);
      const list = (await StudioService.ListBackups()) as BackupInfo[] | null;
      state.backups = list || [];
    }
  } catch (e) {
    pushToast("error", "Не удалось создать бэкап: " + errText(e));
  }
}

export async function restoreBackup(id: string) {
  try {
    const res = (await StudioService.RestoreBackup(id)) as RestoreResult | null;
    if (res?.ok) {
      pushToast("success", res.message || "Файлы восстановлены");
      state.lastStatus = "Восстановлен бэкап " + id;
      state.backupsOpen = false;
      postToPreview({ type: "refresh" });
    } else {
      pushToast("error", "Не удалось восстановить бэкап");
    }
  } catch (e) {
    pushToast("error", "Ошибка восстановления: " + errText(e));
  }
}

// ---- preview protocol ----

function treeHasId(node: TreeNode | null, id: string): boolean {
  if (!node || !id) return false;
  if (node.id === id) return true;
  const children = node.children || [];
  for (const c of children) {
    if (treeHasId(c, id)) return true;
  }
  return false;
}

function dropMissingSelection() {
  const tree = state.tree;
  if (!tree) return;
  const selAlive = !!state.selectedId && treeHasId(tree, state.selectedId);
  const multiAlive = state.multiIds.filter((id) => treeHasId(tree, id));
  if (state.multiIds.length !== multiAlive.length) {
    state.multiIds = multiAlive;
  }
  if (state.selectedId && !selAlive) {
    if (multiAlive.length) {
      const nextId = multiAlive[multiAlive.length - 1];
      state.selectedId = nextId;
      postToPreview({ type: "setSelection", ids: multiAlive });
    } else {
      clearSelectionLocal();
      postToPreview({ type: "clearSelection" });
    }
  }
}

function onPreviewMessage(e: MessageEvent) {
  const d = e.data;
  if (!d || d.source !== "studio-inspector") return;
  switch (d.type) {
    case "ready": {
      state.previewLoading = false;
      setRouteFromLocation(d.hash, d.path);
      postToPreview({ type: "setMode", mode: state.mode });
      postToPreview({ type: "setOverlay", showBoxModel: state.showBoxModel });
      if (state.selectedId) {
        if (state.selectedId.startsWith("u:")) {
          clearSelectionLocal();
        } else {
          postToPreview({ type: "selectById", id: state.selectedId });
        }
      }
      postToPreview({ type: "refresh" });
      break;
    }
    case "tree": {
      state.tree = (d.tree as TreeNode) || null;
      dropMissingSelection();
      break;
    }
    case "selected": {
      const el = d.element as ElementInfo;
      if (el) {
        state.selected = el;
        state.selectedId = el.id || "";
        if (state.multiIds.length <= 1) state.multiIds = el.id ? [el.id] : [];
        const userInitiated =
          !!d.user ||
          (userSelectPending > 0 && Date.now() - userSelectPending < 3000);
        if (userInitiated) {
          userSelectPending = 0;
          state.selectionSeq++;
        }
      }
      break;
    }
    case "selectedMulti": {
      const ids = Array.isArray(d.ids)
        ? (d.ids as string[]).filter(Boolean)
        : [];
      state.multiIds = ids;
      break;
    }
    case "selectionCleared": {
      clearSelectionLocal();
      break;
    }
    case "textEdit": {
      if (d.id) {
        void applyEdit(
          {
            op: "setText",
            file: fileFromId(d.id),
            id: d.id,
            value: String(d.value ?? ""),
          },
          { live: false },
        );
      }
      break;
    }
    case "textEditBlocked": {
      pushToast(
        "info",
        "У элемента есть дочерние элементы — выберите элемент без вложенных тегов или отредактируйте текст в «Свойствах».",
      );
      break;
    }
    case "duplicateRequest": {
      const ids = Array.isArray(d.ids)
        ? (d.ids as string[])
        : d.id
          ? [d.id]
          : [];
      void applyEditForIds(ids, { op: "duplicateElement" }, { live: false });
      break;
    }
    case "hideRequest": {
      const ids = Array.isArray(d.ids)
        ? (d.ids as string[])
        : d.id
          ? [d.id]
          : [];
      const hidden = d.hidden !== false;
      void applyEditForIds(
        ids,
        hidden
          ? { op: "setAttr", name: "hidden", value: "" }
          : { op: "removeAttr", name: "hidden" },
        { live: false },
      );
      break;
    }
    case "deleteRequest": {
      const ids = Array.isArray(d.ids)
        ? (d.ids as string[])
        : d.id
          ? [d.id]
          : [];
      void applyEditForIds(ids, { op: "removeElement" }, { live: false });
      break;
    }
    case "resizeRequest": {
      if (d.id) {
        void (async () => {
          const file = fileFromId(d.id);
          await applyEdit(
            {
              op: "setStyle",
              file,
              id: d.id,
              name: "width",
              value: `${d.width}px`,
            },
            { live: false },
          );
          await applyEdit(
            {
              op: "setStyle",
              file,
              id: d.id,
              name: "height",
              value: `${d.height}px`,
            },
            { live: false },
          );
        })();
      }
      break;
    }
    case "copyText": {
      if (typeof d.text === "string") void copyText(d.text);
      break;
    }
    case "response": {
      handlePreviewResponse(d);
      break;
    }
    case "mode": {
      state.mode = d.mode === "interact" ? "interact" : "select";
      break;
    }
    case "route": {
      setRouteFromLocation(d.hash, d.path);
      break;
    }
    case "applyResult": {
      if (!d.ok) {
        pushToast(
          "warning",
          "Live-применение не удалось: " + (d.error || "неизвестная ошибка"),
        );
      }
      break;
    }
    case "moveRequest": {
      if (d.id && d.targetId) {
        void persistMove(d.id, d.targetId, d.position || "append");
      }
      break;
    }
  }
}

// ---- edits ----

let liveSeq = 0;

function liveDescriptor(
  req: EditRequest,
): { op: string; id?: string; payload: Record<string, any> } | null {
  switch (req.op) {
    case "setText":
      return { op: "setText", id: req.id, payload: { value: req.value ?? "" } };
    case "setAttr":
      return {
        op: "setAttr",
        id: req.id,
        payload: { name: req.name, value: req.value ?? "" },
      };
    case "removeAttr":
      return { op: "removeAttr", id: req.id, payload: { name: req.name } };
    case "setStyle":
      return {
        op: "setStyle",
        id: req.id,
        payload: { name: req.name, value: req.value ?? "" },
      };
    case "addElement":
      return {
        op: "addElement",
        id: req.targetId || req.id,
        payload: { html: req.html ?? "", position: req.position || "append" },
      };
    case "removeElement":
      return { op: "removeElement", id: req.id, payload: {} };
    case "moveElement":
      return {
        op: "moveElement",
        id: req.id,
        payload: { targetId: req.targetId, position: req.position || "append" },
      };
    case "duplicateElement":
      return { op: "duplicateElement", id: req.id, payload: {} };
    default:
      return null;
  }
}

export async function applyEdit(
  req: EditRequest,
  opts: { live?: boolean } = {},
): Promise<boolean> {
  if (opts.live !== false) {
    const desc = liveDescriptor(req);
    if (desc) {
      postToPreview({
        type: "apply",
        op: desc.op,
        id: desc.id,
        payload: desc.payload,
        requestId: `r${++liveSeq}`,
      });
    }
  }
  const rollbackLive =
    req.op === "addElement" ||
    req.op === "removeElement" ||
    req.op === "moveElement";
  try {
    const res = (await StudioService.ApplyEdit(req)) as EditResponse | null;
    if (!res) {
      pushToast("error", "Бэкенд не вернул ответ на изменение");
      if (rollbackLive) postToPreview({ type: "refresh" });
      return false;
    }
    if (res.ok) {
      state.undoDepth = Math.min(100, state.undoDepth + 1);
      state.redoDepth = 0;
      state.lastStatus = "Сохранено" + (res.file ? `: ${res.file}` : "");
      if (res.createdComponent) {
        pushToast("success", `Создан компонент ${res.createdComponent}`);
      }
      const tc = res.typeCheck;
      if (tc && !tc.skipped && !tc.ok) {
        pushToast(
          "warning",
          "Проверка типов нашла ошибки:\n" + tailText(tc.output, 500),
          7000,
        );
      }
      if (req.op === "removeElement") clearSelectionLocal();
      return true;
    }
    pushToast("error", res.message || "Не удалось сохранить изменение", 6500);
    if (rollbackLive) postToPreview({ type: "refresh" });
    return false;
  } catch (e) {
    pushToast("error", "Ошибка бэкенда: " + errText(e), 6500);
    if (rollbackLive) postToPreview({ type: "refresh" });
    return false;
  }
}

async function persistMove(id: string, targetId: string, position: string) {
  const file = fileFromId(id);
  if (!file) {
    pushToast("error", "Не удалось определить файл элемента");
    return;
  }
  await applyEdit(
    { op: "moveElement", file, id, targetId, position },
    { live: false },
  );
}

export async function treeMove(id: string, targetId: string, position: string) {
  if (!id || !targetId || id === targetId) return;
  const file = fileFromId(id);
  if (file !== fileFromId(targetId)) {
    pushToast("warning", "Перемещение между разными файлами не поддерживается");
    return;
  }
  if (id.startsWith("u:") || targetId.startsWith("u:")) {
    pushToast("warning", "Элемент без привязки к исходнику переместить нельзя");
    return;
  }
  await applyEdit({ op: "moveElement", file, id, targetId, position });
}

export async function setText(value: string) {
  const el = state.selected;
  if (!el) return;
  await applyEdit({ op: "setText", file: fileFromId(el.id), id: el.id, value });
}

export async function setAttr(name: string, value: string) {
  const el = state.selected;
  if (!el) return;
  if (!name) return;
  const ids = selectionIds();
  if (ids.length > 1) {
    await applyEditForIds(ids, { op: "setAttr", name, value });
    return;
  }
  await applyEdit({
    op: "setAttr",
    file: fileFromId(el.id),
    id: el.id,
    name,
    value,
  });
}

export async function removeAttr(name: string) {
  const el = state.selected;
  if (!el) return;
  if (!name) return;
  const ids = selectionIds();
  if (ids.length > 1) {
    await applyEditForIds(ids, { op: "removeAttr", name });
    return;
  }
  await applyEdit({
    op: "removeAttr",
    file: fileFromId(el.id),
    id: el.id,
    name,
  });
}

export async function setStyle(name: string, value: string) {
  const el = state.selected;
  if (!el) return;
  if (!name) return;
  const ids = selectionIds();
  if (ids.length > 1) {
    await applyEditForIds(ids, { op: "setStyle", name, value });
    return;
  }
  await applyEdit({
    op: "setStyle",
    file: fileFromId(el.id),
    id: el.id,
    name,
    value,
  });
}

export function parseInlineStyle(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const part of String(text || "").split(";")) {
    const i = part.indexOf(":");
    if (i < 0) continue;
    const k = part.slice(0, i).trim().toLowerCase();
    const v = part.slice(i + 1).trim();
    if (k && v) out[k] = v;
  }
  return out;
}

export async function applyInlineStyle(text: string) {
  const el = state.selected;
  if (!el) return;
  const prev = parseInlineStyle(el.inlineStyle);
  const next = parseInlineStyle(text);
  for (const k of Object.keys(prev)) {
    if (!(k in next)) await setStyle(k, "");
  }
  for (const k of Object.keys(next)) {
    await setStyle(k, next[k]);
  }
}

export async function addClass(cls: string) {
  const el = state.selected;
  if (!el) return;
  const name = cls.trim();
  if (!name) return;
  if (el.classes.includes(name)) {
    pushToast("info", `Класс ${name} уже есть`);
    return;
  }
  await setAttr("class", [...el.classes, name].join(" "));
}

export async function removeClass(cls: string) {
  const el = state.selected;
  if (!el) return;
  const rest = el.classes.filter((c) => c !== cls);
  if (rest.length) await setAttr("class", rest.join(" "));
  else await removeAttr("class");
}

export async function removeSelected() {
  const el = state.selected;
  if (!el) return;
  if (el.tag === "body" || el.tag === "html") {
    pushToast("warning", "Нельзя удалить корневой элемент");
    return;
  }
  const ids = selectionIds().filter((id) => !id.startsWith("u:"));
  if (!ids.length) return;
  await applyEditForIds(ids, { op: "removeElement" });
  clearSelectionLocal();
}

export async function addElement(
  html: string,
  opts: { position?: string; targetId?: string } = {},
) {
  if (!html || !html.trim()) {
    pushToast("warning", "Пустой HTML");
    return false;
  }
  const sel = state.selected;
  const targetId = opts.targetId ?? sel?.id ?? "";
  if (!targetId) {
    pushToast("warning", "Выберите элемент-контейнер");
    return false;
  }
  let position = opts.position;
  if (!position) {
    if (opts.targetId) position = "append";
    else if (sel?.isVoid) position = "after";
    else position = "append";
  }
  const file = fileFromId(targetId);
  return applyEdit({
    op: "addElement",
    file,
    id: targetId,
    targetId,
    html,
    position,
  });
}

export async function insertCatalogItem(item: {
  library: string;
  html: string;
  name: string;
}) {
  if (item.library !== "primitive") {
    try {
      const res = (await StudioService.EnsureLibrary(
        item.library,
      )) as LibraryInstallResult | null;
      if (res) {
        if (!res.ok) {
          pushToast(
            "error",
            res.message || `Не удалось подключить библиотеку ${item.library}`,
            6500,
          );
          return;
        }
        if (res.added) {
          pushToast(
            "info",
            res.message || `Библиотека ${item.library} подключена`,
          );
        }
        state.lastStatus = res.message || `Библиотека ${item.library} готова`;
      }
    } catch (e) {
      pushToast("error", "Ошибка подключения библиотеки: " + errText(e), 6500);
      return;
    }
  }
  await addElement(item.html);
}

export async function createComponent(name: string) {
  const proj = state.project;
  if (!proj) return;
  const n = name.trim();
  if (!n) {
    pushToast("warning", "Укажите имя компонента");
    return;
  }
  if (proj.stack !== "vue" && proj.stack !== "react") {
    pushToast(
      "warning",
      "Создание компонентов доступно только для Vue и React",
    );
    return;
  }
  const sel = state.selected;
  const fallback = proj.stack === "react" ? "src/App.tsx" : "src/App.vue";
  const file = sel ? fileFromId(sel.id) : fallback;
  const req: EditRequest = {
    op: "createComponent",
    file,
    name: n,
    position: "append",
  };
  if (sel) req.targetId = sel.id;
  const ok = await applyEdit(req, { live: false });
  if (ok) state.lastStatus = "Компонент создан";
}

export async function bindEvent(
  event: string,
  method: BindingMethod,
  args: string,
) {
  const el = state.selected;
  if (!el) {
    pushToast("warning", "Выберите элемент");
    return;
  }
  if (!event) {
    pushToast("warning", "Выберите событие");
    return;
  }
  const call = `${method.name}(${args})`;
  await applyEdit(
    {
      op: "bindEvent",
      file: fileFromId(el.id),
      id: el.id,
      event,
      call,
      importInfo: { path: method.importPath, names: [method.name] },
    },
    { live: false },
  );
}

// ---- undo / redo ----

export async function undo() {
  try {
    const res = (await StudioService.Undo()) as UndoResult | null;
    if (res?.ok) {
      state.undoDepth = Math.max(0, state.undoDepth - 1);
      state.redoDepth++;
      state.lastStatus = "Отменено" + (res.file ? `: ${res.file}` : "");
      pushToast("success", res.message || "Отменено");
      postToPreview({ type: "refresh" });
    } else {
      pushToast("info", res?.message || "Нечего отменять");
    }
  } catch (e) {
    pushToast("error", "Не удалось отменить: " + errText(e));
  }
}

export async function redo() {
  try {
    const res = (await StudioService.Redo()) as UndoResult | null;
    if (res?.ok) {
      state.undoDepth++;
      state.redoDepth = Math.max(0, state.redoDepth - 1);
      state.lastStatus = "Повторено" + (res.file ? `: ${res.file}` : "");
      pushToast("success", res.message || "Повторено");
      postToPreview({ type: "refresh" });
    } else {
      pushToast("info", res?.message || "Нечего повторять");
    }
  } catch (e) {
    pushToast("error", "Не удалось повторить: " + errText(e));
  }
}

// ---- project ----

export async function pickAndOpenProject() {
  try {
    const path = (await StudioService.PickProjectFolder()) as string;
    if (!path) return;
    await openProject(path);
  } catch (e) {
    pushToast("error", "Не удалось выбрать папку: " + errText(e));
  }
}

export async function openProject(path: string) {
  state.busy = true;
  state.lastStatus = "Открытие проекта…";
  try {
    const info = (await StudioService.OpenProject(path)) as ProjectInfo | null;
    if (!info) {
      pushToast("error", "Бэкенд не вернул данные проекта");
      state.lastStatus = "Ошибка открытия проекта";
      return;
    }
    state.project = info;
    state.target = "windows";
    state.windowName = info.windows[0]?.name || "";
    state.session = null;
    state.tree = null;
    clearSelectionLocal();
    state.undoDepth = 0;
    state.redoDepth = 0;
    state.jobLines = [];
    state.activeJobs = [];
    state.mode = "select";
    state.previewError = "";
    state.currentRoute = "";
    state.issues = [];
    state.issuesOpen = false;
    state.backups = [];
    state.backupsOpen = false;
    state.goPackages = [];
    state.goEditor = null;
    state.paletteOpen = false;
    state.shortcutsOpen = false;
    state.displayProfile = null;
    state.displayError = "";
    state.displayPromptOpen = false;
    state.displayStatus = "idle";
    state.previewHintsOpen = false;
    resetViewport();
    state.lastStatus = `Проект открыт: ${info.name}`;
    if (info.warnings?.length) {
      pushToast("warning", "Предупреждения: " + info.warnings.join("; "), 7000);
    }
    void prepareDisplayProfile();
    await startPreview();
  } catch (e) {
    pushToast("error", "Не удалось открыть проект: " + errText(e), 7000);
    state.lastStatus = "Ошибка открытия проекта";
  } finally {
    state.busy = false;
  }
}

export async function updateWindowOptions(
  win: WindowInfo,
  values: Record<string, any>,
) {
  try {
    const oldUrl = win.url || "/";
    const info = (await StudioService.UpdateWindowOptions({
      file: win.file,
      offset: win.offset,
      values,
    })) as ProjectInfo | null;
    if (!info) {
      pushToast("error", "Бэкенд не вернул данные проекта");
      return;
    }
    state.project = info;
    if (!info.windows.some((w) => w.name === state.windowName)) {
      state.windowName = info.windows[0]?.name || "";
    }
    state.undoDepth = Math.min(100, state.undoDepth + 1);
    state.redoDepth = 0;
    state.lastStatus = "Параметры окна сохранены";
    pushToast("success", "Параметры окна сохранены");
    const newWin = activeWindow();
    if (state.deviceId === "window") {
      state.viewportW = newWin?.width || state.viewportW;
      state.viewportH = newWin?.height || state.viewportH;
    }
    if (state.target === "windows" && (newWin?.url || "/") !== oldUrl) {
      await startPreview();
    }
  } catch (e) {
    pushToast("error", "Не удалось обновить окно: " + errText(e), 6500);
  }
}

// ---- jobs ----

function ensureActiveJob(id: string, kind: string) {
  if (!state.activeJobs.some((j) => j.id === id)) {
    state.activeJobs.push({ id, kind });
  }
}

function addJobLine(ev: JobEvent) {
  let text = ev.line || "";
  if (!text && ev.done)
    text = ev.ok ? "— завершено" : `— ошибка: ${ev.error || "неизвестно"}`;
  if (!text) return;
  state.jobLines.push({
    jobId: ev.id,
    kind: ev.kind,
    line: text,
    done: ev.done,
    ok: ev.ok,
  });
  if (state.jobLines.length > 2000) {
    state.jobLines.splice(0, state.jobLines.length - 2000);
  }
}

function onJobEvent(ev: JobEvent | undefined) {
  if (!ev || !ev.id) return;
  if (ev.done) {
    state.activeJobs = state.activeJobs.filter((j) => j.id !== ev.id);
    addJobLine(ev);
    if (ev.ok) {
      pushToast("success", `Задача ${ev.id} (${ev.kind}) завершена`);
      state.lastStatus = `Задача ${ev.id} завершена`;
    } else {
      pushToast(
        "error",
        `Задача ${ev.id} (${ev.kind}) завершилась с ошибкой: ${ev.error || "без описания"}`,
        8000,
      );
      state.lastStatus = `Ошибка задачи ${ev.id}`;
    }
    return;
  }
  ensureActiveJob(ev.id, ev.kind);
  addJobLine(ev);
}

export function clearJobLogs() {
  state.jobLines = [];
}

export async function stopJob(id: string) {
  try {
    await StudioService.StopJob(id);
    state.lastStatus = `Остановка задачи ${id}…`;
    pushToast("info", `Остановка задачи ${id}`);
  } catch (e) {
    pushToast("error", "Не удалось остановить задачу: " + errText(e));
  }
}

export async function launchRealApp() {
  if (!state.project) return;
  try {
    const res = (await StudioService.LaunchRealApp()) as JobStart | null;
    if (res?.id) {
      ensureActiveJob(res.id, "app");
      state.jobsOpen = true;
      state.lastStatus = `Задача ${res.id}: сборка и запуск приложения`;
      pushToast("info", `Сборка и запуск приложения: задача ${res.id}`);
    }
  } catch (e) {
    pushToast("error", "Не удалось запустить приложение: " + errText(e), 6500);
  }
}

export async function openAndroidModal() {
  state.androidModal = true;
  state.androidEnvLoading = true;
  state.androidEnv = null;
  try {
    state.androidEnv =
      (await StudioService.AndroidEnvironment()) as AndroidEnv | null;
  } catch (e) {
    pushToast(
      "error",
      "Не удалось получить окружение Android: " + errText(e),
      6500,
    );
  } finally {
    state.androidEnvLoading = false;
  }
}

export function closeAndroidModal() {
  state.androidModal = false;
}

export async function runOnAndroid(
  device: string,
  avd: string,
  startEmulator: boolean,
) {
  try {
    const res = (await StudioService.RunOnAndroid({
      device,
      avd,
      startEmulator,
    })) as JobStart | null;
    state.androidModal = false;
    if (res?.id) {
      ensureActiveJob(res.id, "android");
      state.jobsOpen = true;
      state.lastStatus = `Задача ${res.id}: запуск на Android`;
      pushToast("info", `Запуск на Android: задача ${res.id}`);
    }
  } catch (e) {
    pushToast("error", "Не удалось запустить на Android: " + errText(e), 6500);
  }
}

// ---- AI assistant ----

export interface AITool {
  callId: string;
  name: string;
  summary?: string;
  state: string;
  error?: string;
}

export interface GoEditorState {
  path: string;
  content: string;
  saved: string;
  lines: number;
  packageName: string;
  symbols: GoSymbol[];
  formatError: string;
  loading: boolean;
  saving: boolean;
  error: string;
  focusLine: number;
}

export interface AIStep {
  kind: "text" | "tool";
  text?: string;
  tool?: AITool;
}

export interface AIChatSession {
  id: string;
  title: string;
  createdAt: number;
  updatedAt: number;
  messages: AIMessage[];
  tools: AITool[];
  steps: AIStep[];
  requestId: string;
  streaming: boolean;
}

export interface AIMessageRef {
  id: string;
  label: string;
  tag: string;
  file?: string;
  text?: string;
}

export interface AIMessage {
  role: "user" | "assistant";
  content: string;
  error?: boolean;
  refs?: AIMessageRef[];
}

export interface AISkill {
  id: string;
  label: string;
  title: string;
  prompt: string;
}

export const AI_SKILLS: AISkill[] = [
  {
    id: "designer",
    label: "Дизайнер",
    title: "UI/UX дизайнер и фронтенд-инженер",
    prompt: `Ты — senior UI/UX дизайнер и фронтенд-инженер. Даёшь конкретные, готовые к применению решения для интерфейса приложения.
Принципы дизайна: чёткая визуальная иерархия; сетка отступов 4/8px; типографическая шкала (12/13/14/16/18/20/24/32) и максимум 2-3 размера на экран; контраст текста не ниже WCAG AA (4.5:1 для обычного текста); осмысленные состояния hover/focus/active/disabled; единые скругления и тени; достаточно воздуха, не перегружай; используй существующие CSS-переменные/токены и классы проекта, не ломай его стиль; для Wails-приложений учитывай Windows и Android (тач-цели >= 44px).`,
  },
  {
    id: "review",
    label: "Ревью",
    title: "Ревью интерфейса",
    prompt: `Проведи ревью выделенного элемента и его окружения как опытный дизайнер: иерархия, выравнивание, отступы, контраст, типографика, состояния, консистентность с остальным приложением. Дай список конкретных проблем по приоритету (критично/важно/мелочи) и точные исправления (CSS-свойства, классы, разметка).`,
  },
  {
    id: "a11y",
    label: "Доступность",
    title: "Аудит доступности (a11y)",
    prompt: `Проверь выделенный элемент на доступность: контраст цветов (WCAG AA/AAA), размер и читаемость текста, alt/aria-label/роли, фокус (focus-visible), семантику тегов, размер интерактивных зон, понятность для скринридеров. Предложи конкретные исправления разметки и стилей.`,
  },
  {
    id: "responsive",
    label: "Адаптивность",
    title: "Адаптивная вёрстка (Windows + Android)",
    prompt: `Сделай выделенный элемент адаптивным: предложи flex/grid, относительные единицы (%, rem, clamp), переносы, скрытие/перестроение на узких экранах (Android-телефон ~360-412px) и широких (Windows-окно 1024-1920px). Учитывай тач-цели >= 44px и отсутствие горизонтального скролла. Дай готовые CSS/медиа-запросы.`,
  },
  {
    id: "color",
    label: "Цвет",
    title: "Цвет и типографика",
    prompt: `Предложи улучшенную цветовую схему и типографику для выделенного элемента: палитра (основной, акцент, фон, поверхности, текст, ошибки/успех/предупреждения), контраст, тёмная и светлая темы через CSS-переменные (--color-...). Дай готовые значения и CSS.`,
  },
  {
    id: "motion",
    label: "Анимации",
    title: "Анимации и микровзаимодействия",
    prompt: `Предложи уместные CSS-анимации и переходы для выделенного элемента: hover/focus/active, появление, загрузка, переключение состояний. Умеренно, 150-300мс, ease-out, с уважением prefers-reduced-motion. Дай готовый CSS (@keyframes и классы), совместимый с WebView2.`,
  },
  {
    id: "copy",
    label: "Тексты",
    title: "UX-тексты и микрокопирайтинг",
    prompt: `Улучши тексты интерфейса вокруг выделенного элемента: заголовки, подписи кнопок, подсказки, пустые состояния, сообщения об ошибках. Коротко, понятно, по-русски, в одном тоне; предложи 2-3 варианта, если это уместно.`,
  },
  {
    id: "go-dev",
    label: "Go-разработчик",
    title: "Go-разработчик (Wails-бэкенд)",
    prompt: `Ты — senior Go-разработчик, специализируешься на Wails 3 и идиоматичном Go. Пиши простой, читаемый Go: явная обработка ошибок с %w, context.Context первым параметром, без паник и глобального состояния; соблюдай gofmt, используй стандартную библиотеку; для сервисов Wails — методы с понятными именами, биндинги и события. Для правок используй инструменты (read_file/search_text/replace_in_file/create_file, go_outline, go_build, go_vet, go_test, go_fmt, go_bindings). После изменений в Go-сервисах при необходимости обновляй биндинги (go_bindings) и проверяй сборку и тесты.`,
  },
  {
    id: "go-review",
    label: "Go-ревью",
    title: "Ревью Go-кода",
    prompt: `Проведи ревью Go-кода как опытный Go-инженер: ошибки и их обёртка, ресурсы (defer Close, утечки горутин), гонки и конкурентность, работа с context и таймаутами, обработка ошибок, идиоматичность и нейминг, производительность (аллокации, строки), безопасность (SQL/пути/ввод). Сначала изучи файл через read_file или go_outline, затем перечисли проблемы по приоритету и исправь их инструментами, если пользователь просит правки.`,
  },
  {
    id: "go-test",
    label: "Go-тесты",
    title: "Тесты Go",
    prompt: `Пиши и запускай Go-тесты: table-driven тесты, t.TempDir(), httptest для HTTP, без внешних зависимостей, детерминированно. Создавай *_test.go рядом с кодом (create_file) или дополняй существующие (replace_in_file), запускай go test (инструмент go_test) и go vet, разбирай падения и доводи до зелёного.`,
  },
  {
    id: "go-wails",
    label: "Wails-биндинги",
    title: "Wails-сервисы и биндинги",
    prompt: `Ты знаешь Wails 3: сервисы (методы на структурах, регистрация application.NewService), биндинги для фронтенда (wails3 generate bindings, frontend/bindings/<module>), события app.Event.Emit/On, опции окон. Помогай добавлять и менять методы Go-сервисов и подключать их во фронтенде: правь Go и фронтенд инструментами, затем вызывай go_bindings и проверяй сборку (go_build/go_vet) и тесты (go_test).`,
  },
];

export async function loadAIConfig() {
  try {
    const cfg = (await StudioService.GetAIConfig()) as AIConfig | null;
    if (cfg) state.aiConfig = cfg;
    if (!state.aiSessionId) {
      state.aiSessionId =
        "studio-" +
        Math.random().toString(36).slice(2, 12) +
        "-" +
        Date.now().toString(36);
    }
  } catch (e) {
    pushToast("error", "Не удалось загрузить настройки ИИ: " + errText(e));
  }
}

export async function saveAIConfig(cfg: AIConfig) {
  try {
    const saved = (await StudioService.SaveAIConfig(cfg)) as AIConfig | null;
    if (saved) {
      state.aiConfig = saved;
      pushToast("success", "Настройки ИИ сохранены");
    }
  } catch (e) {
    pushToast("error", "Не удалось сохранить настройки ИИ: " + errText(e));
  }
}

export async function fetchAIModels(cfg: AIConfig) {
  state.aiModelsLoading = true;
  try {
    const list = (await StudioService.AIModels(
      cfg.provider,
      cfg.baseUrl,
      cfg.apiKey,
    )) as AIModel[] | null;
    state.aiModels = list || [];
    if (state.aiModels.length) {
      pushToast("success", `Загружено моделей: ${state.aiModels.length}`);
    } else {
      pushToast("warning", "Сервер не вернул ни одной модели");
    }
  } catch (e) {
    pushToast(
      "error",
      "Не удалось получить список моделей: " + errText(e),
      7000,
    );
  } finally {
    state.aiModelsLoading = false;
  }
}

function aiComputedSummary(styles: Record<string, string> | undefined): string {
  if (!styles) return "";
  const keys = [
    "display",
    "position",
    "width",
    "height",
    "color",
    "backgroundColor",
    "fontSize",
    "fontWeight",
    "fontFamily",
    "lineHeight",
    "textAlign",
    "marginTop",
    "marginRight",
    "marginBottom",
    "marginLeft",
    "paddingTop",
    "paddingRight",
    "paddingBottom",
    "paddingLeft",
    "borderTopWidth",
    "borderTopStyle",
    "borderTopColor",
    "borderRadius",
    "gap",
    "flexDirection",
    "flexWrap",
    "alignItems",
    "justifyContent",
    "opacity",
    "boxShadow",
    "overflow",
    "zIndex",
  ];
  const parts: string[] = [];
  for (const k of keys) {
    const v = styles[k];
    if (v && v !== "none" && v !== "normal" && v !== "0px" && v !== "auto")
      parts.push(`${k}: ${v}`);
  }
  return parts.join("; ");
}

export async function buildAIContext(): Promise<string> {
  const p = state.project;
  const el = state.selected;
  const lines: string[] = [];
  if (p) {
    lines.push(
      `Проект: ${p.name} (стек: ${p.stack}, язык: ${p.language}, Wails ${p.wailsVersion}).`,
    );
    if (p.module) lines.push(`Go-модуль: ${p.module}.`);
    if (p.goFiles?.length) {
      lines.push(
        "Go-файлы: " +
          p.goFiles.slice(0, 40).join(", ") +
          (p.goFiles.length > 40 ? ` … (всего ${p.goFiles.length})` : ""),
      );
    }
    if (p.services?.length) {
      lines.push(
        "Wails-сервисы: " +
          p.services
            .map(
              (s) =>
                `${s.name}(${(s.methods || []).map((m) => m.name).join(", ")})`,
            )
            .join("; "),
      );
    }
    lines.push(`Текущий экран/маршрут: ${state.currentRoute || "/"}.`);
    const dp = state.displayProfile;
    if (dp) {
      lines.push("Профиль отображения проекта (ИИ-разбор):");
      if (dp.summary) lines.push(`- Кратко: ${dp.summary}`);
      if (dp.windowWidth && dp.windowHeight)
        lines.push(`- Окно: ${dp.windowWidth}×${dp.windowHeight}`);
      if (dp.breakpoints?.length)
        lines.push(
          "- Брейкпоинты: " +
            dp.breakpoints
              .map(
                (b) => `≤${b.maxWidth}px${b.note ? " (" + b.note + ")" : ""}`,
              )
              .join("; "),
        );
      if (dp.panels?.length)
        lines.push(
          "- Панели и как открыть: " +
            dp.panels
              .map(
                (x) =>
                  `${x.name}${x.kind ? " [" + x.kind + "]" : ""}: ${
                    x.howToOpen || ""
                  }${x.clickText ? ` (кнопка «${x.clickText}»)` : ""}${
                    x.clickSelector ? ` (${x.clickSelector})` : ""
                  }`,
              )
              .join("; "),
        );
      if (dp.notes?.length) lines.push("- Заметки: " + dp.notes.join("; "));
    }
    const win = activeWindow();
    if (win) {
      lines.push(
        `Окно: "${win.title || win.name}" ${win.width}×${win.height}${win.frameless ? ", без рамки (frameless)" : ""}, URL ${win.url || "/"}.`,
      );
    }
    if (p.cssVars?.length) {
      lines.push(
        "CSS-переменные проекта: " +
          p.cssVars
            .slice(0, 40)
            .map((v) => `${v.name}: ${v.value}`)
            .join("; "),
      );
    }
    if (p.stylesheets?.length) {
      lines.push(
        "CSS-файлы проекта: " + p.stylesheets.map((s) => s.file).join(", "),
      );
    }
  }
  if (el) {
    lines.push("");
    lines.push("ВЫДЕЛЕННЫЙ ЭЛЕМЕНТ (то, что пользователь редактирует сейчас):");
    lines.push(`- Тег: <${el.tag}>, id: ${el.id}, файл: ${fileFromId(el.id)}`);
    const attrs = Object.entries(el.attrs || {});
    if (attrs.length)
      lines.push(
        "- Атрибуты: " + attrs.map(([k, v]) => `${k}="${v}"`).join(" "),
      );
    if (el.classes?.length) lines.push("- Классы: " + el.classes.join(" "));
    if (el.text) lines.push("- Текст: " + el.text.slice(0, 300));
    if (el.inlineStyle) lines.push("- Inline style: " + el.inlineStyle);
    const computed = aiComputedSummary(el.styles);
    if (computed) lines.push("- Вычисленные стили: " + computed);
    if (el.path?.length)
      lines.push("- Путь в DOM: " + el.path.map((x) => x.tag).join(" > "));
    lines.push(
      `- Размер в превью: ${Math.round(el.rect.width)}×${Math.round(el.rect.height)} px.`,
    );
    try {
      const html = await requestFromPreview<string>(
        "getOuterHTML",
        { id: el.id },
        1500,
      );
      if (typeof html === "string")
        lines.push(
          "- HTML фрагмент:\n```html\n" + html.slice(0, 3500) + "\n```",
        );
    } catch {
      /* ignore */
    }
    try {
      const rules = await requestFromPreview<
        {
          selector: string;
          media: string;
          props: { name: string; value: string }[];
        }[]
      >("getMatchingRules", { id: el.id }, 1800);
      if (Array.isArray(rules) && rules.length) {
        lines.push("- Применяющиеся CSS-правила:");
        for (const r of rules.slice(0, 10)) {
          lines.push(
            `  ${r.selector}${r.media ? " (" + r.media + ")" : ""} { ${r.props
              .slice(0, 12)
              .map((x) => `${x.name}: ${x.value}`)
              .join("; ")} }`,
          );
        }
      }
    } catch {
      /* ignore */
    }
  } else {
    lines.push("");
    lines.push("Выделенный элемент: не выбран.");
  }
  return lines.join("\n");
}

function buildAISystemPrompt(
  skillId: string,
  contextText: string,
  customPrompt?: string,
): string {
  const skill = AI_SKILLS.find((s) => s.id === skillId) || AI_SKILLS[0];
  const parts: string[] = [];
  parts.push(skill.prompt);
  parts.push(
    "Отвечай по-русски, кратко и по делу. У тебя есть инструменты для работы с файлами проекта: read_file, search_text (есть regex=true), list_files, replace_in_file, multi_edit (несколько точных замен в одном файле за раз), create_file, delete_file, run_command (консольные команды PowerShell: git, npm, go, wails3 и т.п. — неинтерактивно, с таймаутом; cwd по умолчанию корень проекта, 'frontend' или 'src' для фронтенда; НЕ используй его для долгоживущих dev/watch-серверов и интерактивных команд), project_info (структура проекта: окна, сервисы, экраны, CSS-переменные), fetch_url (чтение документации по URL), а для Go — go_outline, go_doc (справка `go doc`), go_build, wails_build, go_vet, go_test, go_fmt, go_bindings. " +
      "В запущенном превью тебе доступны инструменты preview_snapshot (список видимых кнопок, полей, открытых диалогов и карт), preview_click (нажать кнопку/ссылку/вкладку по видимому тексту или CSS-селектору — например, чтобы открыть карту, диалог или панель) и preview_fill (заполнить поле ввода). Используй preview_snapshot перед кликом, если не знаешь точный текст/селектор, и preview_click, когда нужно показать или проверить элемент интерфейса в работающем превью. " +
      "Пользователь может вставлять в своё сообщение ссылки на элементы (кликом по ним в превью или дереве): в тексте сообщения они заменены на подписи вида [<button#save> «Сохранить»], а ниже приложен блок «УПОМЯНУТЫЕ ЭЛЕМЕНТЫ» с их HTML, стилями, путём в DOM и CSS-правилами. Если в сообщении есть такой блок — это именно те элементы, с которыми нужно работать. " +
      "Работай вдумчиво: сначала осмысли задачу и составь краткий план (что проверить, какие файлы изучить, что изменить, как убедиться в результате), затем действуй. Не спеши и не делай поспешных выводов; если что-то не сходится — разберись до конца. " +
      "Не вызывай инструменты молча: перед каждым шагом (или группой вызовов) пиши пользователю 1–2 коротких предложения по-русски о том, что сейчас делаешь и зачем, а после результата — коротко что выяснилось и каков следующий шаг. " +
      "Когда пользователь просит что-то изменить, исправить или улучшить — реально вноси правки в файлы через инструменты, а не только описывай их: сначала прочитай нужный файл (read_file) или найди место (search_text / go_outline), затем вызови replace_in_file с точным фрагментом (old должен совпадать с файлом посимвольно, включая отступы и кавычки). " +
      "Пути указывай относительно frontend (например src/pages/Settings.tsx, src/styles.css) или корня проекта (например main.go, internal/app/services.go). Go-код можно читать, создавать и править; после изменений в Go запускай go_fmt, go_build (быстрая проверка компиляции Go), go_vet и go_test, а после изменения экспортируемых методов сервисов — go_bindings (он сам подставит флаги проекта, например -ts -i). Для полной сборки Wails-приложения (фронтенд + биндинги + Go + exe) используй wails_build (wails3 build). " +
      "Проверяй результат: перечитывай изменённые места, проверяй, что правки не сломали типы и существующие импорты; при изменении биндингов убеждайся, что фронтенд типизируется (не заменяй .ts-биндинги на .js, если проект на TypeScript). " +
      "Никогда не переноси в исходный код служебный атрибут data-studio-id — превью добавляет его автоматически. " +
      "После правок коротко отчитайся, что именно изменено (файл и суть), и не дублируй весь код без необходимости. " +
      "Если пользователь задаёт вопрос или просит совет без правок — отвечай текстом, при необходимости с фрагментами кода в блоках ```. Предпочитай CSS-правила и классы инлайн-стилям; используй существующие переменные и классы проекта. Не выдумывай несуществующие файлы без необходимости.",
  );
  if (customPrompt && customPrompt.trim()) {
    parts.push("Дополнительные пожелания пользователя: " + customPrompt.trim());
  }
  if (contextText) {
    parts.push("\nКОНТЕКСТ ПРОЕКТА И ВЫДЕЛЕНИЯ:\n" + contextText);
  }
  return parts.join("\n\n");
}

export function aiOAuthConnected(
  cfg: AIConfig | null = state.aiConfig,
): boolean {
  return !!(
    cfg &&
    cfg.provider === "opencode-go" &&
    cfg.authMode === "oauth" &&
    cfg.oauth?.accessToken
  );
}

export function aiAuthReady(cfg: AIConfig | null = state.aiConfig): boolean {
  if (!cfg) return false;
  if (aiOAuthConnected(cfg)) return true;
  return !!cfg.apiKey;
}

// ---- AI chats ----

const AI_CHATS_KEY = "wailsgo-ai-chats";

function newAIChatSession(title = "Новый чат"): AIChatSession {
  const now = Date.now();
  return {
    id:
      "chat-" +
      Math.random().toString(36).slice(2, 10) +
      "-" +
      now.toString(36),
    title,
    createdAt: now,
    updatedAt: now,
    messages: [],
    tools: [],
    steps: [],
    requestId: "",
    streaming: false,
  };
}

function activeAIChat(): AIChatSession | undefined {
  return state.aiChats.find((c) => c.id === state.aiChatId);
}

export function syncActiveAIChat() {
  const chat = activeAIChat();
  state.aiMessages = chat ? chat.messages : [];
  state.aiTools = chat ? chat.tools : [];
  state.aiSteps = chat ? chat.steps : [];
  state.aiStreaming = chat ? chat.streaming : false;
  state.aiRequestId = chat ? chat.requestId : "";
}

function persistAIChats() {
  try {
    const chats = state.aiChats.slice(0, 40).map((c) => ({
      id: c.id,
      title: c.title,
      createdAt: c.createdAt,
      updatedAt: c.updatedAt,
      messages: c.messages.slice(-300),
      steps: c.steps.slice(-200),
    }));
    localStorage.setItem(
      AI_CHATS_KEY,
      JSON.stringify({ active: state.aiChatId, chats }),
    );
  } catch {
    /* ignore */
  }
}

function loadAIChats() {
  try {
    const raw = localStorage.getItem(AI_CHATS_KEY);
    if (!raw) return;
    const parsed = JSON.parse(raw);
    if (!parsed || !Array.isArray(parsed.chats)) return;
    const loaded: AIChatSession[] = [];
    for (const c of parsed.chats) {
      if (!c || typeof c !== "object") continue;
      const messages: AIMessage[] = Array.isArray(c.messages)
        ? c.messages
            .filter(
              (m: any) =>
                m &&
                (m.role === "user" || m.role === "assistant") &&
                typeof m.content === "string",
            )
            .map((m: any) => ({
              role: m.role,
              content: m.content,
              error: m.error ? true : undefined,
              refs: Array.isArray(m.refs)
                ? m.refs
                    .filter((r: any) => r && r.id && r.label)
                    .slice(0, 30)
                    .map((r: any) => ({
                      id: String(r.id),
                      label: String(r.label),
                      tag: String(r.tag || ""),
                      file: r.file ? String(r.file) : undefined,
                      text: r.text ? String(r.text) : undefined,
                    }))
                : undefined,
            }))
        : [];
      const steps: AIStep[] = Array.isArray(c.steps)
        ? c.steps
            .filter((s: any) => s && (s.kind === "text" || s.kind === "tool"))
            .map((s: any): AIStep =>
              s.kind === "text"
                ? { kind: "text", text: String(s.text || "") }
                : {
                    kind: "tool",
                    tool: {
                      callId: String(s.tool?.callId || ""),
                      name: String(s.tool?.name || "tool"),
                      summary: String(s.tool?.summary || ""),
                      state: String(s.tool?.state || "done"),
                      error: s.tool?.error ? String(s.tool.error) : undefined,
                    },
                  },
            )
        : [];
      const tools: AITool[] = steps
        .filter((s) => s.kind === "tool" && s.tool)
        .map((s) => s.tool as AITool);
      loaded.push({
        id: String(c.id || newAIChatSession().id),
        title: String(c.title || "Новый чат"),
        createdAt: Number(c.createdAt) || Date.now(),
        updatedAt: Number(c.updatedAt) || Date.now(),
        messages,
        tools,
        steps,
        requestId: "",
        streaming: false,
      });
    }
    if (loaded.length) {
      state.aiChats = loaded;
      state.aiChatId = loaded.some((c) => c.id === parsed.active)
        ? parsed.active
        : loaded[0].id;
    }
  } catch {
    /* ignore */
  }
}

export function initAIChats() {
  loadAIChats();
  if (!state.aiChats.length) {
    const c = newAIChatSession();
    state.aiChats = [c];
    state.aiChatId = c.id;
  }
  syncActiveAIChat();
}

export function selectAIChat(id: string) {
  if (!state.aiChats.some((c) => c.id === id)) return;
  state.aiChatId = id;
  syncActiveAIChat();
  persistAIChats();
}

export function newAIChat(): string {
  const cur = activeAIChat();
  if (cur && !cur.messages.length && !cur.streaming) return cur.id;
  const c = newAIChatSession();
  state.aiChats.unshift(c);
  state.aiChatId = c.id;
  syncActiveAIChat();
  persistAIChats();
  return c.id;
}

export async function deleteAIChat(id: string) {
  const idx = state.aiChats.findIndex((c) => c.id === id);
  if (idx < 0) return;
  const chat = state.aiChats[idx];
  if (chat.streaming && chat.requestId) {
    try {
      await StudioService.AIStop(chat.requestId);
    } catch {
      /* ignore */
    }
  }
  state.aiChats.splice(idx, 1);
  if (!state.aiChats.length) {
    const c = newAIChatSession();
    state.aiChats.push(c);
    state.aiChatId = c.id;
  } else if (state.aiChatId === id) {
    state.aiChatId = state.aiChats[Math.min(idx, state.aiChats.length - 1)].id;
  }
  syncActiveAIChat();
  persistAIChats();
}

const MENTION_TOKEN_RE = /\[\[el:([^\]]+)\]\]/g;

export function extractMentionIds(content: string): string[] {
  const out: string[] = [];
  const seen = new Set<string>();
  let m: RegExpExecArray | null;
  MENTION_TOKEN_RE.lastIndex = 0;
  while ((m = MENTION_TOKEN_RE.exec(content))) {
    const id = m[1];
    if (id && !seen.has(id)) {
      seen.add(id);
      out.push(id);
    }
  }
  return out;
}

export function replaceMentionTokens(
  content: string,
  refs?: AIMessageRef[],
): string {
  const map = new Map((refs || []).map((r) => [r.id, r.label]));
  return content.replace(
    MENTION_TOKEN_RE,
    (_all, id: string) => "[" + (map.get(id) || id) + "]",
  );
}

async function describeReferencedElements(
  ids: string[],
  refs: AIMessageRef[],
  live: boolean,
): Promise<string> {
  const metaMap = new Map(refs.map((r) => [r.id, r]));
  const lines: string[] = [];
  lines.push(
    "УПОМЯНУТЫЕ ЭЛЕМЕНТЫ (пользователь явно сослался на них кликом в превью или дереве):",
  );
  const shown = ids.slice(0, 10);
  for (let i = 0; i < shown.length; i++) {
    const id = shown[i];
    const meta = metaMap.get(id);
    let el: ElementInfo | null = null;
    if (live) {
      try {
        el = await requestFromPreview<ElementInfo>(
          "getElementInfo",
          { id },
          1800,
        );
      } catch {
        el = null;
      }
    }
    const label = meta?.label || id;
    lines.push(
      `${i + 1}. ${label} (id: ${id}${meta?.file ? `, файл: ${meta.file}` : ""})`,
    );
    if (!el) {
      if (meta?.text) lines.push("   Текст: " + meta.text.slice(0, 300));
      if (!live) continue;
      if (!meta) lines.push("   (элемент сейчас недоступен в превью)");
      continue;
    }
    const attrs = Object.entries(el.attrs || {});
    if (attrs.length) {
      lines.push(
        "   Атрибуты: " + attrs.map(([k, v]) => `${k}="${v}"`).join(" "),
      );
    }
    if (el.classes?.length) lines.push("   Классы: " + el.classes.join(" "));
    if (el.text) lines.push("   Текст: " + el.text.slice(0, 300));
    if (el.inlineStyle) lines.push("   Inline style: " + el.inlineStyle);
    const computed = aiComputedSummary(el.styles);
    if (computed) lines.push("   Вычисленные стили: " + computed);
    if (el.path?.length)
      lines.push("   Путь в DOM: " + el.path.map((x) => x.tag).join(" > "));
    lines.push(
      `   Размер в превью: ${Math.round(el.rect.width)}×${Math.round(el.rect.height)} px.`,
    );
    if (!live) continue;
    try {
      const html = await requestFromPreview<string>(
        "getOuterHTML",
        { id },
        1500,
      );
      if (typeof html === "string") {
        lines.push(
          "   HTML фрагмент:\n```html\n" + html.slice(0, 3500) + "\n```",
        );
      }
    } catch {
      /* ignore */
    }
    try {
      const rules = await requestFromPreview<
        {
          selector: string;
          media: string;
          props: { name: string; value: string }[];
        }[]
      >("getMatchingRules", { id }, 1800);
      if (Array.isArray(rules) && rules.length) {
        lines.push("   Применяющиеся CSS-правила:");
        for (const r of rules.slice(0, 10)) {
          lines.push(
            `     ${r.selector}${r.media ? " (" + r.media + ")" : ""} { ${r.props
              .slice(0, 12)
              .map((x) => `${x.name}: ${x.value}`)
              .join("; ")} }`,
          );
        }
      }
    } catch {
      /* ignore */
    }
  }
  if (ids.length > shown.length) {
    lines.push(
      `…и ещё ${ids.length - shown.length} ссылок (показаны первые ${shown.length}).`,
    );
  }
  return lines.join("\n");
}

async function expandUserMessageForAI(
  m: AIMessage,
  live: boolean,
): Promise<string> {
  const ids = extractMentionIds(m.content);
  const text = replaceMentionTokens(m.content, m.refs);
  if (!ids.length) return text;
  const section = await describeReferencedElements(ids, m.refs || [], live);
  return text + "\n\n" + section;
}

export async function sendAIChat(text: string, refs: AIMessageRef[] = []) {
  const content = text.trim();
  if (!content) return;
  const chat = activeAIChat();
  if (!chat || chat.streaming) return;
  const cfg = state.aiConfig;
  if (!cfg || !aiAuthReady(cfg) || !cfg.model) {
    state.aiSettingsOpen = true;
    pushToast(
      "warning",
      "Настройте ИИ: войдите через браузер (или укажите API-ключ) и выберите модель",
    );
    return;
  }
  if (!chat.messages.length) {
    const titleText = replaceMentionTokens(content, refs);
    chat.title =
      titleText.length > 46 ? titleText.slice(0, 46) + "…" : titleText;
  }
  chat.updatedAt = Date.now();
  chat.tools = [];
  chat.steps = [];
  const messageRefs = refs.length ? refs : undefined;
  chat.messages.push({ role: "user", content, refs: messageRefs });
  syncActiveAIChat();
  let contextText = "";
  if (state.aiUseContext && state.selected) {
    try {
      contextText = await buildAIContext();
    } catch {
      contextText = "";
    }
  } else if (state.project) {
    contextText = `Проект: ${state.project.name} (стек: ${state.project.stack}). Текущий экран: ${state.currentRoute || "/"}.`;
  }
  const system = buildAISystemPrompt(
    state.aiSkill,
    contextText,
    cfg.customPrompt,
  );
  const lastUserIdx = chat.messages.length - 1;
  const history: AIChatMessage[] = [];
  for (let i = 0; i < chat.messages.length; i++) {
    const m = chat.messages[i];
    if (m.error || !m.content.trim()) continue;
    if (m.role === "user") {
      history.push({
        role: "user",
        content: await expandUserMessageForAI(m, i === lastUserIdx),
      });
    } else {
      history.push({ role: "assistant", content: m.content });
    }
  }
  const messages: AIChatMessage[] = [
    { role: "system", content: system },
    ...history,
  ];
  chat.messages.push({ role: "assistant", content: "" });
  chat.streaming = true;
  chat.updatedAt = Date.now();
  syncActiveAIChat();
  try {
    const res = (await StudioService.AIChat({
      sessionId: state.aiSessionId,
      messages,
    })) as { id: string } | null;
    chat.requestId = res?.id || "";
    if (!chat.requestId) {
      chat.streaming = false;
      const last = chat.messages[chat.messages.length - 1];
      last.error = true;
      last.content = "Не удалось запустить запрос ИИ";
    }
    syncActiveAIChat();
  } catch (e) {
    chat.streaming = false;
    const last = chat.messages[chat.messages.length - 1];
    last.error = true;
    last.content = "Ошибка ИИ: " + errText(e);
    syncActiveAIChat();
  }
  persistAIChats();
}

function onAIEvent(ev: AIEvent) {
  if (!ev || !ev.id) return;
  const chat = state.aiChats.find((c) => c.requestId === ev.id);
  if (!chat) return;
  let last = chat.messages[chat.messages.length - 1];
  if (!last || last.role !== "assistant") {
    last = { role: "assistant", content: "" };
    chat.messages.push(last);
  }
  if (ev.delta) {
    const prev = chat.steps[chat.steps.length - 1];
    if (prev && prev.kind === "text") {
      prev.text = (prev.text || "") + ev.delta;
    } else {
      chat.steps.push({ kind: "text", text: ev.delta });
    }
  }
  if (ev.tool) {
    const t = ev.tool;
    let step = chat.steps.find(
      (s) => s.kind === "tool" && s.tool?.callId === t.callId,
    );
    if (!step) {
      const tool: AITool = {
        callId: t.callId,
        name: t.name,
        summary: t.summary || "",
        state: t.state,
        error: t.error,
      };
      step = { kind: "tool", tool };
      chat.steps.push(step);
      chat.tools.push(tool);
    } else if (step.tool) {
      step.tool.name = t.name || step.tool.name;
      step.tool.summary = t.summary || step.tool.summary;
      step.tool.state = t.state || step.tool.state;
      step.tool.error = t.error || step.tool.error;
    }
  }
  if (ev.done) {
    for (const t of chat.tools) {
      if (t.state === "running") t.state = ev.error ? "error" : "done";
    }
    let finalText = "";
    for (let i = chat.steps.length - 1; i >= 0; i--) {
      const s = chat.steps[i];
      if (s.kind === "text") {
        finalText = s.text || "";
        chat.steps.splice(i, 1);
        break;
      }
    }
    chat.steps = chat.steps.filter(
      (s) => s.kind === "tool" || !!(s.text || "").trim(),
    );
    chat.streaming = false;
    chat.requestId = "";
    chat.updatedAt = Date.now();
    if (ev.error) {
      last.error = true;
      last.content =
        (finalText.trim() ? finalText + "\n\n" : "") + "Ошибка: " + ev.error;
    } else {
      last.content = finalText.trim() ? finalText : "Готово";
    }
    persistAIChats();
    if (chat.id !== state.aiChatId) {
      pushToast("info", `Чат «${chat.title}»: ответ готов`, 4500);
    }
  }
  if (chat.id === state.aiChatId) syncActiveAIChat();
}

export async function stopAIChat() {
  const chat = activeAIChat();
  if (!chat || !chat.requestId) return;
  try {
    await StudioService.AIStop(chat.requestId);
  } catch {
    /* ignore */
  }
}

export function clearAIChat() {
  const chat = activeAIChat();
  if (!chat) return;
  if (chat.streaming && chat.requestId) {
    void StudioService.AIStop(chat.requestId).catch(() => {});
  }
  chat.messages = [];
  chat.tools = [];
  chat.steps = [];
  chat.title = "Новый чат";
  chat.streaming = false;
  chat.requestId = "";
  chat.updatedAt = Date.now();
  syncActiveAIChat();
  persistAIChats();
}

async function refreshAfterAIEdit() {
  state.lastStatus = "ИИ изменил файлы проекта";
  refreshTree();
  try {
    const info = (await StudioService.RescanProject()) as ProjectInfo | null;
    if (info) state.project = info;
  } catch {
    /* ignore */
  }
  void loadGoOutline(true);
  const ed = state.goEditor;
  if (ed && !ed.loading && ed.content === ed.saved) {
    try {
      const res = (await StudioService.ReadGoFile(
        ed.path,
      )) as GoFileContent | null;
      const cur = state.goEditor;
      if (res && cur && cur.path === ed.path && cur.content === cur.saved) {
        cur.content = res.content;
        cur.saved = res.content;
        cur.lines = res.lines;
        cur.packageName = res.package || "";
        cur.symbols = res.symbols || [];
      }
    } catch {
      /* ignore */
    }
  }
}

export async function startBrowserLogin() {
  if (state.aiLoginStarting) return;
  if (state.aiLogin) await cancelBrowserLogin();
  state.aiLoginStarting = true;
  try {
    const res =
      (await StudioService.AIStartBrowserLogin()) as AILoginStart | null;
    if (!res || !res.id) {
      pushToast("error", "Не удалось начать вход через браузер");
      return;
    }
    state.aiLogin = {
      id: res.id,
      url: res.url,
      userCode: res.userCode,
      expiresIn: res.expiresIn,
      state: "waiting",
    };
  } catch (e) {
    pushToast("error", "Не удалось начать вход: " + errText(e), 7000);
  } finally {
    state.aiLoginStarting = false;
  }
}

export async function cancelBrowserLogin() {
  const cur = state.aiLogin;
  if (!cur) return;
  state.aiLogin = null;
  try {
    await StudioService.AICancelBrowserLogin(cur.id);
  } catch {
    /* ignore */
  }
}

export async function disconnectBrowserLogin() {
  if (state.aiLogin) await cancelBrowserLogin();
  try {
    const saved = (await StudioService.AILogout()) as AIConfig | null;
    if (saved) {
      state.aiConfig = saved;
      state.aiModels = [];
      pushToast("info", "Сессия OpenCode закрыта");
    }
  } catch (e) {
    pushToast("error", "Не удалось выйти: " + errText(e));
  }
}

async function refreshAIModelsAfterLogin() {
  const cfg = state.aiConfig;
  if (!cfg) return;
  state.aiModelsLoading = true;
  try {
    const list = (await StudioService.AIModels(
      cfg.provider,
      cfg.baseUrl,
      "",
    )) as AIModel[] | null;
    state.aiModels = list || [];
    if (state.aiModels.length) {
      pushToast(
        "info",
        `Доступно моделей: ${state.aiModels.length} — выберите модель в настройках`,
        5000,
      );
    }
  } catch (e) {
    pushToast(
      "warning",
      "Вход выполнен, но список моделей не загрузился: " + errText(e),
      6000,
    );
  } finally {
    state.aiModelsLoading = false;
  }
}

function onAILoginEvent(ev: AILoginEvent) {
  if (!ev || !ev.id) return;
  const cur = state.aiLogin;
  if (!cur || cur.id !== ev.id) return;
  if (ev.state === "success") {
    state.aiLogin = null;
    const who = ev.email ? " — " + ev.email : "";
    const org = ev.orgName ? " (" + ev.orgName + ")" : "";
    pushToast("success", "Вход выполнен" + who + org, 6000);
    void loadAIConfig().then(() => refreshAIModelsAfterLogin());
  } else if (ev.state === "error") {
    state.aiLogin = {
      ...cur,
      state: "error",
      error: ev.error || "ошибка входа",
    };
    pushToast("error", "Вход не выполнен: " + (ev.error || "ошибка"), 7000);
  }
}

// ---- Go support ----

export async function loadGoOutline(silent = false) {
  state.goLoading = true;
  try {
    const list = (await StudioService.GoOutline()) as GoPackageInfo[] | null;
    state.goPackages = list || [];
  } catch (e) {
    if (!silent) {
      pushToast(
        "error",
        "Не удалось получить структуру Go: " + errText(e),
        6000,
      );
    }
  } finally {
    state.goLoading = false;
  }
}

export async function openGoFile(path: string, line = 0) {
  if (!path) return;
  state.goEditor = {
    path,
    content: "",
    saved: "",
    lines: 0,
    packageName: "",
    symbols: [],
    formatError: "",
    loading: true,
    saving: false,
    error: "",
    focusLine: line,
  };
  try {
    const res = (await StudioService.ReadGoFile(path)) as GoFileContent | null;
    if (!res) throw new Error("пустой ответ");
    state.goEditor = {
      path: res.path,
      content: res.content,
      saved: res.content,
      lines: res.lines,
      packageName: res.package || "",
      symbols: res.symbols || [],
      formatError: "",
      loading: false,
      saving: false,
      error: "",
      focusLine: line,
    };
  } catch (e) {
    const cur = state.goEditor;
    if (cur && cur.path === path) {
      cur.loading = false;
      cur.error = errText(e);
    }
    pushToast("error", "Не удалось открыть " + path + ": " + errText(e), 6000);
  }
}

export function closeGoEditor() {
  state.goEditor = null;
}

export async function saveGoEditor() {
  const ed = state.goEditor;
  if (!ed || ed.loading || ed.saving) return;
  ed.saving = true;
  try {
    const res = (await StudioService.SaveGoFile(
      ed.path,
      ed.content,
    )) as GoFileContent | null;
    if (!res) throw new Error("пустой ответ");
    const cur = state.goEditor;
    if (cur && cur.path === ed.path) {
      cur.content = res.content;
      cur.saved = res.content;
      cur.lines = res.lines;
      cur.packageName = res.package || "";
      cur.symbols = res.symbols || [];
      cur.formatError = res.formatError || "";
      cur.saving = false;
      cur.error = "";
    }
    if (res.formatError) {
      pushToast(
        "warning",
        "Файл сохранён, но gofmt не применён: " + res.formatError,
        7000,
      );
    } else {
      state.lastStatus = "Сохранено: " + res.path;
      pushToast("success", "Сохранено: " + res.path);
    }
    state.undoDepth = Math.min(100, state.undoDepth + 1);
    state.redoDepth = 0;
    void loadGoOutline(true);
  } catch (e) {
    ed.saving = false;
    ed.error = errText(e);
    pushToast(
      "error",
      "Не удалось сохранить " + ed.path + ": " + errText(e),
      7000,
    );
  }
}

export async function formatGoEditor() {
  const ed = state.goEditor;
  if (!ed || ed.loading || ed.saving) return;
  ed.saving = true;
  try {
    const res = (await StudioService.GoFormatFile(
      ed.path,
    )) as GoFileContent | null;
    if (!res) throw new Error("пустой ответ");
    const cur = state.goEditor;
    if (cur && cur.path === ed.path) {
      cur.content = res.content;
      cur.saved = res.content;
      cur.lines = res.lines;
      cur.symbols = res.symbols || [];
      cur.formatError = "";
      cur.saving = false;
      cur.error = "";
    }
    state.lastStatus = "gofmt: " + res.path;
    pushToast("success", "gofmt применён: " + res.path);
    void loadGoOutline(true);
  } catch (e) {
    ed.saving = false;
    ed.error = errText(e);
    pushToast("error", "gofmt: " + errText(e), 7000);
  }
}

export async function runGoAction(action: string) {
  try {
    const res = (await StudioService.RunGoAction(action)) as {
      id: string;
    } | null;
    if (res?.id) {
      state.jobsOpen = true;
      state.lastStatus = "Запущено: " + action;
    }
  } catch (e) {
    pushToast(
      "error",
      "Не удалось запустить " + action + ": " + errText(e),
      7000,
    );
  }
}

// ---- init ----

let initialized = false;

export function initStudio() {
  if (initialized) return;
  initialized = true;
  applyTheme(loadTheme());
  window.addEventListener("message", onPreviewMessage);
  window.addEventListener("keydown", (e) => {
    const t = e.target as HTMLElement | null;
    const typing =
      !!t &&
      (t.tagName === "INPUT" ||
        t.tagName === "TEXTAREA" ||
        t.tagName === "SELECT" ||
        t.isContentEditable);
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "p") {
      e.preventDefault();
      state.paletteOpen = !state.paletteOpen;
      return;
    }
    if (!(e.ctrlKey || e.metaKey)) {
      if (!typing && e.key === "?") {
        e.preventDefault();
        state.shortcutsOpen = !state.shortcutsOpen;
      }
      return;
    }
    if (typing) return;
    const k = e.key.toLowerCase();
    if (k === "z" && !e.shiftKey) {
      e.preventDefault();
      void undo();
    } else if (k === "y" || (k === "z" && e.shiftKey)) {
      e.preventDefault();
      void redo();
    } else if (k === "d") {
      e.preventDefault();
      void duplicateSelected();
    }
  });
  window.addEventListener("keydown", (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const t = e.target as HTMLElement | null;
    if (
      t &&
      (t.tagName === "INPUT" ||
        t.tagName === "TEXTAREA" ||
        t.tagName === "SELECT" ||
        t.isContentEditable)
    )
      return;
    if (e.key === "Delete" || e.key === "Backspace") {
      if (state.selectedId && !state.paletteOpen) {
        e.preventDefault();
        void removeSelected();
      }
    }
  });
  try {
    Events.On("studio:job", (ev: any) => onJobEvent(ev?.data as JobEvent));
  } catch (e) {
    console.warn("Events.On недоступен", e);
  }
  try {
    Events.On("studio:ai", (ev: any) => onAIEvent(ev?.data as AIEvent));
  } catch (e) {
    console.warn("Events.On(studio:ai) недоступен", e);
  }
  try {
    Events.On("studio:ai-login", (ev: any) =>
      onAILoginEvent(ev?.data as AILoginEvent),
    );
  } catch (e) {
    console.warn("Events.On(studio:ai-login) недоступен", e);
  }
  try {
    Events.On("studio:ai-edit", () => void refreshAfterAIEdit());
  } catch (e) {
    console.warn("Events.On(studio:ai-edit) недоступен", e);
  }
  try {
    Events.On("studio:display-profile", (ev: any) =>
      onDisplayProfileEvent(ev?.data as DisplayProfileEvent),
    );
  } catch (e) {
    console.warn("Events.On(studio:display-profile) недоступен", e);
  }
  try {
    Events.On(
      "studio:preview-command",
      (ev: any) => void onPreviewCommandEvent(ev?.data as PreviewCommandEvent),
    );
  } catch (e) {
    console.warn("Events.On(studio:preview-command) недоступен", e);
  }
  initAIChats();
  void loadAIConfig();
  void (async () => {
    try {
      const p = (await StudioService.InitialProject()) as string;
      if (p) await openProject(p);
    } catch {
      /* ignore */
    }
  })();
}
