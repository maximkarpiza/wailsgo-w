export interface WindowField {
  name: string;
  kind: string;
  value: any;
  present: boolean;
  editable: boolean;
}

export interface WindowInfo {
  name: string;
  title: string;
  width: number;
  height: number;
  minWidth: number;
  minHeight: number;
  frameless: boolean;
  url: string;
  background: string;
  file: string;
  offset: number;
  line: number;
  fields: WindowField[];
}

export interface ServiceMethod {
  name: string;
}

export interface ServiceInfo {
  name: string;
  type: string;
  methods: ServiceMethod[];
}

export interface BindingParam {
  name: string;
  type: string;
}

export interface BindingMethod {
  name: string;
  params: BindingParam[];
  importPath: string;
  call: string;
}

export interface BindingInfo {
  service: string;
  importPath: string;
  methods: BindingMethod[];
}

export interface ScreenInfo {
  path: string;
  label: string;
}

export interface StylesheetInfo {
  file: string;
  name: string;
}

export interface CssVarInfo {
  name: string;
  value: string;
  file: string;
}

export interface IssueItem {
  id: string;
  label: string;
  text: string;
}

export interface IssueGroup {
  id: string;
  title: string;
  severity: "error" | "warn" | "info";
  description: string;
  items: IssueItem[];
}

export interface AIOAuth {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
  accountId?: string;
  email?: string;
  orgId?: string;
  orgName?: string;
  server?: string;
}

export interface AIConfig {
  provider: string;
  baseUrl: string;
  apiKey: string;
  model: string;
  customPrompt?: string;
  reasoningEffort?: string;
  analyzeOnOpen?: string;
  authMode?: "oauth" | "key" | string;
  oauth?: AIOAuth | null;
}

export interface DisplayStep {
  clickText?: string;
  clickSelector?: string;
  optional?: boolean;
}

export interface DisplayPanel {
  name: string;
  kind?: string;
  howToOpen?: string;
  clickText?: string;
  clickSelector?: string;
  steps?: DisplayStep[];
  initiallyVisible?: boolean;
}

export interface DisplayBreakpoint {
  maxWidth: number;
  note?: string;
}

export interface DisplayProfile {
  projectPath?: string;
  fingerprint?: string;
  generatedAt?: number;
  summary?: string;
  windowWidth?: number;
  windowHeight?: number;
  minWidth?: number;
  minHeight?: number;
  zoom?: number;
  fit?: boolean;
  startScreen?: string;
  breakpoints?: DisplayBreakpoint[];
  panels?: DisplayPanel[];
  notes?: string[];
}

export interface DisplayProfileStart {
  id: string;
}

export interface DisplayProfileEvent {
  id?: string;
  state: string;
  cached?: boolean;
  error?: string;
  message?: string;
  profile?: DisplayProfile | null;
}

export interface PreviewCommandEvent {
  id: string;
  type: string;
  args?: Record<string, any>;
}

export interface AILoginStart {
  id: string;
  url: string;
  userCode: string;
  expiresIn: number;
}

export interface AILoginEvent {
  id: string;
  state: string;
  error?: string;
  email?: string;
  orgName?: string;
}

export interface AIModel {
  id: string;
  ownedBy?: string;
}

export interface AIChatMessage {
  role: string;
  content: string;
}

export interface AIToolEvent {
  callId: string;
  name: string;
  summary?: string;
  state: string;
  error?: string;
}

export interface AIEvent {
  id: string;
  delta?: string;
  done: boolean;
  error?: string;
  tool?: AIToolEvent;
}

export interface AIChatStart {
  id: string;
}

export interface GoSymbol {
  kind: string;
  name: string;
  receiver?: string;
  signature?: string;
  line: number;
  endLine?: number;
  doc?: string;
  exported: boolean;
}

export interface GoFileInfo {
  path: string;
  package: string;
  imports?: string[];
  test?: boolean;
  lines: number;
  symbols: GoSymbol[];
}

export interface GoPackageInfo {
  dir: string;
  name: string;
  files: GoFileInfo[];
}

export interface GoFileContent {
  path: string;
  content: string;
  lines: number;
  package?: string;
  symbols?: GoSymbol[];
  formatError?: string;
}

export interface BackupInfo {
  id: string;
  time: string;
  files: number;
  path: string;
}

export interface RestoreResult {
  ok: boolean;
  restored: number;
  message: string;
}

export interface TargetInfo {
  id: string;
  label: string;
  available: boolean;
  entry: string;
  mobileEntry?: string;
  note?: string;
}

export interface ProjectInfo {
  path: string;
  name: string;
  description: string;
  module: string;
  wailsVersion: string;
  stack: string;
  language: string;
  frontendDir: string;
  viteConfig: string;
  packageManager: string;
  targets: TargetInfo[];
  windows: WindowInfo[];
  services: ServiceInfo[];
  bindings: BindingInfo[];
  screens: ScreenInfo[];
  routerMode: string;
  stylesheets: StylesheetInfo[];
  cssVars: CssVarInfo[];
  menuFound: boolean;
  trayFound: boolean;
  hasTailwind: boolean;
  hasImperativeDom: boolean;
  entryFiles: string[];
  goFiles: string[];
  warnings: string[];
}

export interface Session {
  id: string;
  target: string;
  url: string;
  port: number;
  vitePort: number;
  backendPort?: number;
  backend: string;
  warning?: string;
  logs: string[];
}

export interface TreeNode {
  id: string;
  tag: string;
  label: string;
  text?: string;
  hidden?: boolean;
  children: TreeNode[];
}

export interface PathNode {
  id: string;
  tag: string;
}

export interface ElementInfo {
  id: string;
  tag: string;
  attrs: Record<string, string>;
  classes: string[];
  text: string;
  ownText: string;
  inlineStyle: string;
  rect: { x: number; y: number; width: number; height: number };
  styles: Record<string, string>;
  parentId: string | null;
  path: PathNode[];
  hasElementChildren: boolean;
  childCount: number;
  hidden?: boolean;
  isVoid: boolean;
}

export interface ImportInfo {
  path: string;
  names: string[];
}

export interface EditRequest {
  op: string;
  file: string;
  id?: string;
  targetId?: string;
  name?: string;
  value?: string;
  html?: string;
  position?: string;
  event?: string;
  call?: string;
  importInfo?: ImportInfo;
  template?: string;
  selector?: string;
  selfClosing?: boolean;
}

export interface TypeCheck {
  skipped: boolean;
  ok: boolean;
  output: string;
}

export interface EditResponse {
  ok: boolean;
  file: string;
  message: string;
  typeCheck?: TypeCheck | null;
  files?: string[];
  createdComponent?: string;
}

export interface UndoResult {
  ok: boolean;
  file: string;
  message: string;
}

export interface JobStart {
  id: string;
}

export interface JobEvent {
  id: string;
  kind: string;
  line?: string;
  done: boolean;
  ok: boolean;
  error?: string;
}

export interface AndroidDevice {
  serial: string;
  state: string;
  model: string;
  isEmulator: boolean;
}

export interface AndroidEnv {
  devices: AndroidDevice[];
  avds: string[];
  adb: boolean;
  warning?: string;
}

export interface LibraryInstallResult {
  library: string;
  ok: boolean;
  message: string;
  added: boolean;
}
