<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import { state, loadGoOutline, openGoFile, runGoAction } from "../store";

const filter = ref("");
const collapsed = ref<Record<string, boolean>>({});
const isWails = computed(() => !!state.project?.wailsVersion);

const packages = computed(() => {
  const q = filter.value.trim().toLowerCase();
  const list = state.goPackages || [];
  if (!q) return list;
  return list
    .map((pkg) => {
      const files = pkg.files
        .map((f) => {
          if (
            f.path.toLowerCase().includes(q) ||
            (f.package || "").toLowerCase().includes(q)
          ) {
            return f;
          }
          const syms = (f.symbols || []).filter(
            (s) =>
              (s.name || "").toLowerCase().includes(q) ||
              (s.signature || "").toLowerCase().includes(q),
          );
          return syms.length ? { ...f, symbols: syms } : null;
        })
        .filter(Boolean) as typeof pkg.files;
      return { ...pkg, files };
    })
    .filter((p) => p.files.length > 0);
});

const totalFiles = computed(() =>
  (state.goPackages || []).reduce((n, p) => n + p.files.length, 0),
);
const totalSymbols = computed(() =>
  (state.goPackages || []).reduce(
    (n, p) => n + p.files.reduce((m, f) => m + (f.symbols?.length || 0), 0),
    0,
  ),
);

function toggle(dir: string) {
  collapsed.value[dir] = !collapsed.value[dir];
}

function symLabel(kind: string): string {
  switch (kind) {
    case "func":
      return "fn";
    case "method":
      return "m";
    case "type":
      return "T";
    case "const":
      return "C";
    case "var":
      return "V";
  }
  return "?";
}

function pkgLabel(dir: string): string {
  return dir || "(корень)";
}

function openFile(path: string, line = 0) {
  void openGoFile(path, line);
}

function act(action: string) {
  void runGoAction(action);
}

onMounted(() => {
  if (!state.goPackages.length) void loadGoOutline();
});
</script>

<template>
  <div class="side-panel go-panel">
    <div class="go-head">
      <Icon name="code" :size="14" class="go-head-ico" />
      <span class="go-title">Go</span>
      <InfoTip
        text="Go-бэкенд проекта: пакеты, файлы и объявления (go/parser). Клик по файлу или символу открывает редактор с подсветкой и gofmt. «Wails build» собирает проект через wails3 build (фронтенд, биндинги, Go, exe), «go build» — быстрая проверка компиляции Go-пакетов; также доступны go vet, go test, go fmt, go mod tidy и генерация Wails-биндингов. Вывод — в панели «Логи»."
      />
      <span class="spacer"></span>
      <button
        class="icon-btn"
        title="Обновить структуру Go"
        :disabled="state.goLoading"
        @click="loadGoOutline()"
      >
        <span v-if="state.goLoading" class="spin"></span>
        <Icon v-else name="refresh" :size="13" />
      </button>
    </div>

    <div class="go-actions">
      <button
        class="btn sm"
        :title="
          isWails
            ? 'Полная сборка Wails-проекта: wails3 build (фронтенд + биндинги + Go + exe)'
            : 'go build по пакетам проекта'
        "
        @click="act('build')"
      >
        <Icon name="cpu" :size="12" /> {{ isWails ? "Wails build" : "Сборка" }}
      </button>
      <button
        class="btn sm"
        title="Быстрая проверка компиляции Go: go build по пакетам проекта (без build/)"
        @click="act('go-build')"
      >
        <Icon name="code" :size="12" /> go build
      </button>
      <button
        class="btn sm"
        title="go vet по пакетам проекта"
        @click="act('vet')"
      >
        <Icon name="check" :size="12" /> Vet
      </button>
      <button
        class="btn sm"
        title="go test по пакетам проекта"
        @click="act('test')"
      >
        <Icon name="play" :size="12" /> Тесты
      </button>
      <button class="btn sm" title="go fmt ./..." @click="act('fmt')">
        <Icon name="reset" :size="12" /> gofmt
      </button>
      <button
        class="btn sm"
        title="Сгенерировать Wails-биндинги (wails3 generate bindings с флагами проекта, напр. -ts -i)"
        @click="act('bindings')"
      >
        <Icon name="zap" :size="12" /> Биндинги
      </button>
      <button class="btn sm" title="go mod tidy" @click="act('tidy')">
        <Icon name="archive" :size="12" /> tidy
      </button>
    </div>

    <div class="go-filter">
      <Icon name="search" :size="12" class="go-filter-ico" />
      <input
        v-model="filter"
        class="input go-filter-input"
        placeholder="Поиск по файлам и символам…"
        spellcheck="false"
      />
    </div>

    <div class="go-stats">
      {{ totalFiles }} файлов · {{ totalSymbols }} объявлений
    </div>

    <div class="go-list">
      <div
        v-if="state.goLoading && !state.goPackages.length"
        class="row loading-row go-loading"
      >
        <span class="spin"></span><span>Разбор Go-пакетов…</span>
      </div>
      <div v-else-if="!packages.length" class="hint go-empty">
        {{ filter ? "Ничего не найдено" : "Go-файлы не найдены" }}
      </div>
      <div v-for="pkg in packages" :key="pkg.dir" class="go-pkg">
        <button class="go-pkg-head" @click="toggle(pkg.dir)">
          <Icon
            name="chevron"
            :size="11"
            class="go-chev"
            :class="{ open: !collapsed[pkg.dir] }"
          />
          <span class="go-pkg-dir mono">{{ pkgLabel(pkg.dir) }}</span>
          <span v-if="pkg.name" class="go-pkg-name mono"
            >package {{ pkg.name }}</span
          >
          <span class="go-pkg-count">{{ pkg.files.length }}</span>
        </button>
        <div v-show="!collapsed[pkg.dir]" class="go-files">
          <div v-for="f in pkg.files" :key="f.path" class="go-file">
            <button
              class="go-file-head"
              :title="f.path"
              @click="openFile(f.path)"
            >
              <Icon name="code" :size="11" class="go-file-ico" />
              <span class="go-file-name mono">{{
                f.path.split("/").pop()
              }}</span>
              <span v-if="f.test" class="go-test-tag">test</span>
              <span class="spacer"></span>
              <span class="go-file-lines">{{ f.lines }}</span>
            </button>
            <div v-if="f.symbols?.length" class="go-syms">
              <button
                v-for="s in f.symbols"
                :key="s.line + ':' + s.name"
                class="go-sym"
                :title="(s.signature || s.name) + ' — строка ' + s.line"
                @click="openFile(f.path, s.line)"
              >
                <span class="go-sym-kind" :class="s.kind">{{
                  symLabel(s.kind)
                }}</span>
                <span class="go-sym-name mono"
                  >{{ s.receiver ? s.receiver + "." : "" }}{{ s.name }}</span
                >
                <span class="go-sym-line mono">{{ s.line }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.go-panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.go-head {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 8px 9px 4px;
}

.go-head-ico {
  color: var(--accent);
}

.go-title {
  font-size: 11.5px;
  font-weight: 600;
}

.go-actions {
  flex: none;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 2px 9px 6px;
}

.go-actions .btn {
  height: 24px;
  padding: 0 6px;
  font-size: 10.5px;
  gap: 3px;
}

.go-filter {
  flex: none;
  position: relative;
  padding: 0 9px 5px;
}

.go-filter-ico {
  position: absolute;
  left: 16px;
  top: 8px;
  color: var(--text-faint);
  pointer-events: none;
}

.go-filter-input {
  width: 100%;
  height: 26px;
  font-size: 11px;
  padding-left: 25px;
}

.go-stats {
  flex: none;
  padding: 0 10px 5px;
  font-size: 10px;
  color: var(--text-faint);
  border-bottom: 1px solid var(--border);
}

.go-list {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 4px 4px 8px;
}

.go-loading {
  padding: 10px;
  font-size: 11px;
  color: var(--text-dim);
}

.go-empty {
  padding: 10px;
}

.go-pkg {
  margin-bottom: 3px;
}

.go-pkg-head {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
  padding: 4px 5px;
  border: none;
  border-radius: 5px;
  background: transparent;
  color: var(--text);
  text-align: left;
  font-size: 11.5px;
}

.go-pkg-head:hover {
  background: var(--bg-hover);
}

.go-chev {
  flex: none;
  color: var(--text-faint);
  transition: transform 0.12s ease;
}

.go-chev.open {
  transform: rotate(90deg);
}

.go-pkg-dir {
  font-size: 11px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.go-pkg-name {
  font-size: 9.5px;
  color: var(--text-faint);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.go-pkg-count {
  margin-left: auto;
  flex: none;
  font-size: 9.5px;
  color: var(--text-faint);
  padding: 0 4px;
  border-radius: 7px;
  background: var(--bg-elevated);
}

.go-files {
  padding-left: 10px;
}

.go-file {
  margin-bottom: 2px;
}

.go-file-head {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 100%;
  padding: 3px 5px;
  border: none;
  border-radius: 5px;
  background: transparent;
  color: var(--text-dim);
  text-align: left;
}

.go-file-head:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.go-file-ico {
  flex: none;
  color: var(--accent);
}

.go-file-name {
  font-size: 11px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.go-test-tag {
  flex: none;
  font-size: 8.5px;
  padding: 0 4px;
  border-radius: 4px;
  border: 1px solid var(--border-strong);
  color: var(--text-faint);
}

.go-file-lines {
  flex: none;
  font-size: 9.5px;
  color: var(--text-faint);
}

.go-syms {
  padding-left: 14px;
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin-bottom: 3px;
}

.go-sym {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 100%;
  padding: 1px 4px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-dim);
  text-align: left;
}

.go-sym:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.go-sym-kind {
  flex: none;
  width: 20px;
  text-align: center;
  font-family: var(--mono);
  font-size: 8.5px;
  line-height: 14px;
  border-radius: 3px;
  background: var(--bg-elevated);
  color: var(--text-faint);
  border: 1px solid var(--border);
}

.go-sym-kind.func,
.go-sym-kind.method {
  color: #ffcb6b;
  border-color: rgba(255, 203, 107, 0.35);
}

.go-sym-kind.type {
  color: #82aaff;
  border-color: rgba(130, 170, 255, 0.35);
}

.go-sym-kind.const,
.go-sym-kind.var {
  color: #c3e88d;
  border-color: rgba(195, 232, 141, 0.35);
}

.go-sym-name {
  font-size: 10.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.go-sym-line {
  margin-left: auto;
  flex: none;
  font-size: 9px;
  color: var(--text-faint);
}
</style>
