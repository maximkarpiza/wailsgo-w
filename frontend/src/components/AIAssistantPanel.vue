<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from "vue";
import Icon from "./Icon.vue";
import InfoTip from "./InfoTip.vue";
import {
  state,
  AI_SKILLS,
  loadAIConfig,
  saveAIConfig,
  fetchAIModels,
  sendAIChat,
  stopAIChat,
  clearAIChat,
  copyText,
  aiAuthReady,
  aiOAuthConnected,
  startBrowserLogin,
  cancelBrowserLogin,
  disconnectBrowserLogin,
  openExternalURL,
  selectAIChat,
  newAIChat,
  deleteAIChat,
} from "../store";

const PROVIDERS = [
  {
    id: "opencode-go",
    label: "OpenCode Go",
    baseUrl: "https://opencode.ai/inference/go/v1",
    hint: "Подписка OpenCode Go. Войдите через браузер — как в OpenCode: откроется страница входа OpenCode Console с кодом подтверждения. API-ключ можно указать вручную как запасной вариант.",
    modelHint: "напр. kimi-k3, gpt-5.6-luna, deepseek-v4.1-flash",
  },
  {
    id: "openai",
    label: "OpenAI",
    baseUrl: "https://api.openai.com/v1",
    hint: "Официальный OpenAI API (chat/completions). Ключ — на platform.openai.com → API keys.",
    modelHint: "напр. gpt-4o-mini, gpt-4.1",
  },
  {
    id: "custom",
    label: "Свой OpenAI-совместимый",
    baseUrl: "",
    hint: "Любой сервер с OpenAI-совместимым /chat/completions и /models: OpenRouter, LM Studio, Ollama, vLLM и т.п. Укажите Base URL, ключ и модель.",
    modelHint: "id модели на вашем сервере",
  },
];

const form = reactive({
  provider: "opencode-go",
  baseUrl: "https://opencode.ai/inference/go/v1",
  apiKey: "",
  model: "",
  customPrompt: "",
  reasoningEffort: "high",
  analyzeOnOpen: "ask",
  authMode: "key" as "oauth" | "key",
});

const showKey = ref(false);
const manualKey = ref(false);
const draft = ref("");
const messagesEl = ref<HTMLElement | null>(null);
const inputEl = ref<HTMLTextAreaElement | null>(null);

const providerInfo = computed(
  () => PROVIDERS.find((p) => p.id === form.provider) || PROVIDERS[0],
);

const isGo = computed(() => form.provider === "opencode-go");
const oauthConnected = computed(() => aiOAuthConnected(state.aiConfig));
const oauthAvailable = computed(() => !!state.aiConfig?.oauth?.accessToken);
const oauth = computed(() => state.aiConfig?.oauth || null);
const configured = computed(
  () => aiAuthReady(state.aiConfig) && !!state.aiConfig?.model,
);

const activeSkill = computed(
  () => AI_SKILLS.find((s) => s.id === state.aiSkill) || AI_SKILLS[0],
);

const QUICK: Record<string, string[]> = {
  designer: [
    "Улучши внешний вид выделенного элемента: предложи более современный и аккуратный вариант.",
    "Предложи 3 варианта оформления выделенного элемента на выбор.",
  ],
  review: [
    "Сделай ревью выделенного элемента и предложи исправления по приоритету.",
  ],
  a11y: ["Проверь выделенный элемент на доступность и исправь проблемы."],
  responsive: ["Сделай выделенный элемент адаптивным для Windows и Android."],
  color: ["Предложи палитру и типографику для выделенного элемента."],
  motion: ["Добавь уместные анимации и переходы для выделенного элемента."],
  copy: ["Улучши тексты вокруг выделенного элемента."],
  "go-dev": [
    "Проверь Go-бэкенд: go vet и go test, исправь ошибки.",
    "Добавь метод в Go-сервис и обнови биндинги.",
  ],
  "go-review": ["Сделай ревью Go-бэкенда и исправь найденные проблемы."],
  "go-test": ["Напиши Go-тесты для сервисов и запусти go test."],
  "go-wails": [
    "Добавь новый Go-сервис Wails, зарегистрируй его и обнови биндинги.",
  ],
};

function syncForm() {
  const c = state.aiConfig;
  if (!c) return;
  form.provider = c.provider || "opencode-go";
  form.baseUrl = c.baseUrl || providerInfo.value.baseUrl;
  form.apiKey = c.apiKey || "";
  form.model = c.model || "";
  form.customPrompt = c.customPrompt || "";
  form.reasoningEffort =
    c.reasoningEffort || (c.provider === "opencode-go" ? "high" : "auto");
  form.analyzeOnOpen = c.analyzeOnOpen || "ask";
  form.authMode =
    c.provider === "opencode-go" &&
    c.authMode === "oauth" &&
    !!c.oauth?.accessToken
      ? "oauth"
      : "key";
  if (form.authMode === "oauth") manualKey.value = false;
}

watch(() => state.aiConfig, syncForm, { immediate: true, deep: true });

function onProviderChange() {
  const info = providerInfo.value;
  form.baseUrl = info.baseUrl;
  form.reasoningEffort = info.id === "opencode-go" ? "high" : "auto";
  manualKey.value = false;
  form.authMode =
    form.provider === "opencode-go" && oauthAvailable.value ? "oauth" : "key";
}

function useManualKey() {
  manualKey.value = true;
  form.authMode = "key";
}

function backToBrowser() {
  manualKey.value = false;
  form.authMode = oauthAvailable.value ? "oauth" : "key";
}

function onKeyInput() {
  form.authMode = "key";
}

async function save() {
  if (!form.baseUrl.trim() && form.provider !== "custom")
    form.baseUrl = providerInfo.value.baseUrl;
  const go = form.provider === "opencode-go";
  const mode: "oauth" | "key" =
    go && form.authMode === "oauth" && oauthAvailable.value ? "oauth" : "key";
  await saveAIConfig({
    provider: form.provider,
    baseUrl: form.baseUrl.trim(),
    apiKey: mode === "oauth" ? "" : form.apiKey.trim(),
    model: form.model.trim(),
    customPrompt: form.customPrompt.trim(),
    reasoningEffort: form.reasoningEffort,
    analyzeOnOpen: form.analyzeOnOpen,
    authMode: mode,
  });
  state.aiSettingsOpen = false;
}

async function loadModels() {
  await fetchAIModels({
    provider: form.provider,
    baseUrl: form.baseUrl.trim(),
    apiKey: form.authMode === "oauth" ? "" : form.apiKey.trim(),
    model: form.model,
    customPrompt: form.customPrompt,
  });
}

async function send() {
  const t = draft.value.trim();
  if (!t || state.aiStreaming) return;
  draft.value = "";
  await sendAIChat(t);
  scrollToBottom();
}

async function quick(text: string) {
  if (state.aiStreaming) return;
  await sendAIChat(text);
  scrollToBottom();
}

function onInputKey(e: KeyboardEvent) {
  if (e.key === "Enter" && !e.shiftKey) {
    e.preventDefault();
    void send();
  }
}

function scrollToBottom() {
  void nextTick(() => {
    const el = messagesEl.value;
    if (el) el.scrollTop = el.scrollHeight;
  });
}

watch(
  () => [
    state.aiMessages.length,
    state.aiMessages[state.aiMessages.length - 1]?.content,
    state.aiSteps.length,
    state.aiSteps[state.aiSteps.length - 1]?.text,
    state.aiSteps[state.aiSteps.length - 1]?.tool?.state,
  ],
  () => scrollToBottom(),
);

interface Part {
  type: "text" | "code";
  lang?: string;
  text: string;
}

function renderParts(content: string): Part[] {
  const out: Part[] = [];
  const re = /```([\w+-]*)\n?([\s\S]*?)```/g;
  let last = 0;
  let m: RegExpExecArray | null;
  while ((m = re.exec(content))) {
    if (m.index > last)
      out.push({ type: "text", text: content.slice(last, m.index) });
    out.push({ type: "code", lang: m[1] || "", text: m[2].replace(/\n$/, "") });
    last = m.index + m[0].length;
  }
  if (last < content.length)
    out.push({ type: "text", text: content.slice(last) });
  if (!out.length) out.push({ type: "text", text: content });
  return out;
}

function useSkill(id: string) {
  state.aiSkill = id;
}

function onChatSelect(e: Event) {
  const id = (e.target as HTMLSelectElement).value;
  selectAIChat(id);
  scrollToBottom();
}

function onNewChat() {
  newAIChat();
  scrollToBottom();
}

function onDeleteChat() {
  const chat = state.aiChats.find((c) => c.id === state.aiChatId);
  if (!chat || state.aiChats.length <= 1) return;
  if (chat.messages.length && !window.confirm(`Удалить чат «${chat.title}»?`)) {
    return;
  }
  void deleteAIChat(chat.id);
}

onMounted(async () => {
  if (!state.aiConfig) await loadAIConfig();
  syncForm();
  if (!configured.value) state.aiSettingsOpen = true;
  scrollToBottom();
});
</script>

<template>
  <div class="side-panel ai-panel">
    <div class="ai-head">
      <Icon name="lightbulb" :size="14" class="ai-head-ico" />
      <span class="ai-title">ИИ-ассистент</span>
      <InfoTip
        text="ИИ помогает улучшать интерфейс: видит выделенный элемент (HTML, стили, правила CSS), стек проекта, экран и окно. Поддерживаются OpenCode Go (подписка — вход через браузер, как в OpenCode) и любой OpenAI-совместимый сервер. Данные входа хранятся локально в %APPDATA%\\WailsGoStudio\\ai.json."
      />
      <span class="spacer"></span>
      <button
        class="icon-btn"
        :class="{ active: state.aiSettingsOpen }"
        title="Настройки ИИ (провайдер, ключ, модель)"
        @click="state.aiSettingsOpen = !state.aiSettingsOpen"
      >
        <Icon name="sliders" :size="13" />
      </button>
      <button
        class="icon-btn"
        title="Очистить чат"
        :disabled="!state.aiMessages.length"
        @click="clearAIChat"
      >
        <Icon name="trash" :size="13" />
      </button>
    </div>

    <div class="ai-status">
      <span class="ai-dot" :class="{ ok: configured }"></span>
      <template v-if="configured">
        <span class="ai-prov mono">{{ state.aiConfig?.provider }}</span>
        <span class="ai-model mono" :title="state.aiConfig?.model">{{
          state.aiConfig?.model
        }}</span>
      </template>
      <template v-else-if="aiAuthReady(state.aiConfig)">
        <span class="ai-notcfg ok">Вход выполнен — выберите модель</span>
      </template>
      <template v-else>
        <span class="ai-notcfg"
          >Не настроен — войдите или укажите ключ и модель</span
        >
      </template>
      <span class="spacer"></span>
      <button
        class="ai-link"
        @click="state.aiSettingsOpen = !state.aiSettingsOpen"
      >
        {{ state.aiSettingsOpen ? "Скрыть настройки" : "Настроить" }}
      </button>
    </div>

    <div class="ai-chats">
      <select
        class="select ai-chat-select"
        :value="state.aiChatId"
        title="Выбрать чат"
        @change="onChatSelect"
      >
        <option v-for="c in state.aiChats" :key="c.id" :value="c.id">
          {{ c.streaming ? "● " : "" }}{{ c.title }}
        </option>
      </select>
      <button class="icon-btn" title="Новый чат" @click="onNewChat">
        <Icon name="plus" :size="13" />
      </button>
      <button
        class="icon-btn"
        title="Удалить текущий чат"
        :disabled="state.aiChats.length <= 1"
        @click="onDeleteChat"
      >
        <Icon name="trash" :size="13" />
      </button>
    </div>

    <div v-if="state.aiSettingsOpen" class="ai-settings">
      <div class="ai-field">
        <label class="ai-label">Провайдер</label>
        <select
          v-model="form.provider"
          class="select"
          @change="onProviderChange"
        >
          <option v-for="p in PROVIDERS" :key="p.id" :value="p.id">
            {{ p.label }}
          </option>
        </select>
        <div class="hint">{{ providerInfo.hint }}</div>
      </div>
      <div v-if="isGo" class="ai-login-box">
        <template v-if="oauthAvailable && form.authMode === 'oauth'">
          <div class="ai-account">
            <div class="ai-account-ico"><Icon name="check" :size="13" /></div>
            <div class="ai-account-info">
              <div class="ai-account-title">Вход через браузер выполнен</div>
              <div class="ai-account-sub">
                {{ oauth?.email || "OpenCode аккаунт"
                }}<template v-if="oauth?.orgName">
                  · {{ oauth.orgName }}</template
                >
              </div>
            </div>
          </div>
          <div class="row ai-account-actions">
            <button
              class="btn sm"
              title="Войти заново (откроется браузер)"
              @click="startBrowserLogin"
            >
              <Icon name="external" :size="12" /> Войти заново
            </button>
            <button
              class="btn sm"
              title="Закрыть сессию OpenCode"
              @click="disconnectBrowserLogin"
            >
              Выйти
            </button>
            <span class="spacer"></span>
            <button class="ai-link" @click="useManualKey">
              API-ключ вручную
            </button>
          </div>
        </template>
        <template v-else>
          <div
            v-if="state.aiLogin"
            class="ai-login-wait"
            :class="{ error: state.aiLogin.state === 'error' }"
          >
            <template v-if="state.aiLogin.state === 'waiting'">
              <div class="ai-login-row">
                <span class="spin"></span>
                <span>Ожидание входа в браузере…</span>
              </div>
              <div class="ai-login-code-row">
                <span class="ai-login-code-label">Код подтверждения</span>
                <span class="ai-login-code mono">{{
                  state.aiLogin.userCode
                }}</span>
                <button
                  class="icon-btn"
                  title="Скопировать код"
                  @click="copyText(state.aiLogin.userCode, 'Код скопирован')"
                >
                  <Icon name="copy" :size="12" />
                </button>
              </div>
              <div class="hint">
                Введите код на открывшейся странице OpenCode. Если браузер не
                открылся — нажмите «Открыть браузер».
              </div>
              <div class="row ai-login-actions">
                <button
                  class="btn sm"
                  title="Открыть страницу входа в браузере"
                  @click="openExternalURL(state.aiLogin.url)"
                >
                  <Icon name="external" :size="12" /> Открыть браузер
                </button>
                <span class="spacer"></span>
                <button class="btn sm" @click="cancelBrowserLogin">
                  Отмена
                </button>
              </div>
            </template>
            <template v-else>
              <div class="ai-login-error">
                {{ state.aiLogin.error || "Не удалось войти" }}
              </div>
              <div class="row ai-login-actions">
                <button
                  class="btn sm primary"
                  :disabled="state.aiLoginStarting"
                  @click="startBrowserLogin"
                >
                  <span v-if="state.aiLoginStarting" class="spin"></span>
                  <Icon v-else name="refresh" :size="12" /> Повторить
                </button>
                <span class="spacer"></span>
                <button class="btn sm" @click="cancelBrowserLogin">
                  Закрыть
                </button>
              </div>
            </template>
          </div>
          <template v-else>
            <button
              class="btn sm primary ai-login-btn"
              :disabled="state.aiLoginStarting"
              title="Открыть страницу входа OpenCode в браузере"
              @click="startBrowserLogin"
            >
              <span v-if="state.aiLoginStarting" class="spin"></span>
              <Icon v-else name="external" :size="12" />
              Войти через браузер
            </button>
            <div class="hint">
              Откроется OpenCode Console — подтвердите вход кодом. Сессия
              подписки Go сохранится в приложении и будет обновляться сама.
            </div>
          </template>

          <div v-if="manualKey" class="ai-field ai-key-manual">
            <label class="ai-label">API-ключ (вручную)</label>
            <div class="ai-key-row">
              <input
                v-model="form.apiKey"
                class="input mono"
                :type="showKey ? 'text' : 'password'"
                placeholder="sk-… / ключ OpenCode"
                spellcheck="false"
                autocomplete="off"
                @input="onKeyInput"
              />
              <button
                class="icon-btn"
                :title="showKey ? 'Скрыть ключ' : 'Показать ключ'"
                @click="showKey = !showKey"
              >
                <Icon :name="showKey ? 'eyeOff' : 'eye'" :size="13" />
              </button>
            </div>
            <div class="ai-manual-link">
              <button class="ai-link" @click="backToBrowser">
                ← Вернуться ко входу через браузер
              </button>
            </div>
          </div>
          <div v-else class="ai-manual-link">
            <button class="ai-link" @click="useManualKey">
              Указать API-ключ вручную
            </button>
          </div>
        </template>
      </div>
      <template v-else>
        <div class="ai-field">
          <label class="ai-label">Base URL</label>
          <input
            v-model="form.baseUrl"
            class="input mono"
            :placeholder="providerInfo.baseUrl || 'https://api.example.com/v1'"
            spellcheck="false"
            title="Базовый URL OpenAI-совместимого API (без /chat/completions)"
          />
        </div>
        <div class="ai-field">
          <label class="ai-label">API-ключ</label>
          <div class="ai-key-row">
            <input
              v-model="form.apiKey"
              class="input mono"
              :type="showKey ? 'text' : 'password'"
              placeholder="sk-… / ключ OpenCode"
              spellcheck="false"
              autocomplete="off"
            />
            <button
              class="icon-btn"
              :title="showKey ? 'Скрыть ключ' : 'Показать ключ'"
              @click="showKey = !showKey"
            >
              <Icon :name="showKey ? 'eyeOff' : 'eye'" :size="13" />
            </button>
          </div>
        </div>
      </template>
      <div class="ai-field">
        <label class="ai-label">Модель</label>
        <div class="ai-model-row">
          <input
            v-model="form.model"
            class="input mono"
            :placeholder="providerInfo.modelHint"
            list="ai-models-list"
            spellcheck="false"
          />
          <button
            class="btn sm"
            :disabled="state.aiModelsLoading"
            title="Загрузить список моделей с сервера (GET /models)"
            @click="loadModels"
          >
            <span v-if="state.aiModelsLoading" class="spin"></span>
            <Icon v-else name="refresh" :size="12" />
            Модели
          </button>
        </div>
        <datalist id="ai-models-list">
          <option
            v-for="m in state.aiModels"
            :key="m.id"
            :value="m.id"
          ></option>
        </datalist>
        <div v-if="state.aiModels.length" class="hint">
          Доступно моделей: {{ state.aiModels.length }} — начните вводить имя
          для подсказки.
        </div>
      </div>
      <div class="ai-field">
        <label class="ai-label">Глубина размышлений</label>
        <select
          v-model="form.reasoningEffort"
          class="select"
          title="reasoning_effort: чем выше, тем тщательнее модель обдумывает шаги (медленнее и дороже)"
        >
          <option value="high">Высокая — думает тщательнее</option>
          <option value="medium">Средняя</option>
          <option value="low">Низкая — быстрее</option>
          <option value="auto">Авто (не передавать)</option>
        </select>
        <div class="hint">
          Передаётся модели как reasoning_effort; если модель не поддерживает —
          запрос автоматически повторится без него.
        </div>
      </div>
      <div class="ai-field">
        <label class="ai-label">ИИ-разбор проекта при открытии</label>
        <select
          v-model="form.analyzeOnOpen"
          class="select"
          title="Агент изучит проект и подскажет студии размер окна, брейкпоинты и скрытые панели (карты, диалоги) и как их открыть"
        >
          <option value="ask">Спрашивать каждый раз</option>
          <option value="always">Разбирать всегда (в фоне)</option>
          <option value="never">Не разбирать</option>
        </select>
        <div class="hint">
          Если ИИ не подключён или не ответил, студия откроет проект сама.
          Результат кэшируется по отпечатку файлов проекта.
        </div>
      </div>
      <div class="ai-field">
        <label class="ai-label">Свой промпт (необязательно)</label>
        <textarea
          v-model="form.customPrompt"
          class="textarea"
          rows="2"
          placeholder="Например: пиши кратко, используй Tailwind, стиль минимализм…"
        ></textarea>
      </div>
      <div class="row ai-settings-actions">
        <button
          class="btn sm primary"
          title="Сохранить настройки"
          @click="save"
        >
          <Icon name="check" :size="12" /> Сохранить
        </button>
        <span class="spacer"></span>
        <button
          class="btn sm"
          title="Закрыть настройки"
          @click="state.aiSettingsOpen = false"
        >
          Закрыть
        </button>
      </div>
    </div>

    <div class="ai-skills">
      <button
        v-for="s in AI_SKILLS"
        :key="s.id"
        class="ai-skill"
        :class="{ active: state.aiSkill === s.id }"
        :title="s.title"
        @click="useSkill(s.id)"
      >
        {{ s.label }}
      </button>
    </div>

    <div class="ai-context" :class="{ off: !state.selected }">
      <label
        class="ai-ctx-check"
        :title="
          state.selected
            ? 'ИИ получит HTML, стили и CSS-правила выделенного элемента'
            : 'Выберите элемент в превью или дереве'
        "
      >
        <input
          v-model="state.aiUseContext"
          type="checkbox"
          :disabled="!state.selected"
        />
        <span>Контекст выделенного:</span>
      </label>
      <span v-if="state.selected" class="ai-ctx-el mono"
        >&lt;{{ state.selected.tag }}&gt; {{ state.selected.id }}</span
      >
      <span v-else class="ai-ctx-none">элемент не выбран</span>
    </div>

    <div ref="messagesEl" class="ai-messages">
      <div v-if="!state.aiMessages.length" class="ai-welcome">
        <div class="ai-welcome-ico"><Icon name="lightbulb" :size="20" /></div>
        <div class="ai-welcome-title">{{ activeSkill.title }}</div>
        <div class="ai-welcome-text">
          Выберите элемент в превью и попросите ИИ изменить интерфейс — он видит
          разметку, стили, CSS-правила и стек проекта, умеет читать и править
          файлы и применяет правки сразу.
        </div>
        <div class="ai-quick">
          <button
            v-for="q in QUICK[state.aiSkill] || []"
            :key="q"
            class="ai-quick-btn"
            :disabled="state.aiStreaming || !configured"
            @click="quick(q)"
          >
            {{ q }}
          </button>
        </div>
      </div>
      <div
        v-for="(m, i) in state.aiMessages"
        :key="i"
        class="ai-msg"
        :class="[m.role, { error: m.error }]"
      >
        <div class="ai-msg-role">
          {{ m.role === "user" ? "Вы" : "ИИ" }}
          <span
            v-if="
              m.role === 'assistant' &&
              !m.error &&
              state.aiStreaming &&
              i === state.aiMessages.length - 1
            "
            class="ai-typing"
            >…</span
          >
          <button
            v-if="m.role === 'assistant' && m.content"
            class="ai-msg-copy"
            title="Скопировать ответ"
            @click="copyText(m.content, 'Ответ скопирован')"
          >
            <Icon name="copy" :size="11" />
          </button>
        </div>
        <div
          v-if="
            m.role === 'assistant' &&
            i === state.aiMessages.length - 1 &&
            state.aiSteps.length
          "
          class="ai-steps"
        >
          <template v-for="(st, si) in state.aiSteps" :key="si">
            <div v-if="st.kind === 'text'" class="ai-step-text">
              <template v-for="(p, pi) in renderParts(st.text || '')" :key="pi">
                <pre
                  v-if="p.type === 'code'"
                  class="ai-code mono"
                ><code>{{ p.text }}</code></pre>
                <div v-else class="ai-text">{{ p.text }}</div>
              </template>
            </div>
            <div v-else-if="st.tool" class="ai-tool" :class="st.tool.state">
              <span class="ai-tool-ico">
                <span v-if="st.tool.state === 'running'" class="spin"></span>
                <Icon
                  v-else
                  :name="st.tool.state === 'done' ? 'check' : 'x'"
                  :size="11"
                />
              </span>
              <span class="ai-tool-name mono">{{ st.tool.name }}</span>
              <span
                class="ai-tool-sum mono"
                :title="st.tool.error || st.tool.summary"
                >{{ st.tool.error || st.tool.summary }}</span
              >
            </div>
          </template>
        </div>
        <template v-for="(p, pi) in renderParts(m.content)" :key="pi">
          <pre
            v-if="p.type === 'code'"
            class="ai-code mono"
          ><div v-if="p.lang" class="ai-code-lang">{{ p.lang }}</div><code>{{ p.text }}</code></pre>
          <div v-else class="ai-text">{{ p.text }}</div>
        </template>
        <div
          v-if="
            m.role === 'assistant' &&
            !m.content &&
            state.aiStreaming &&
            i === state.aiMessages.length - 1 &&
            !state.aiSteps.length
          "
          class="ai-thinking"
        >
          <span class="spin"></span> Думает…
        </div>
      </div>
    </div>

    <div class="ai-composer">
      <textarea
        ref="inputEl"
        v-model="draft"
        class="textarea ai-input"
        rows="2"
        :placeholder="
          configured
            ? 'Попросите ИИ изменить интерфейс… (Enter — отправить, Shift+Enter — перенос)'
            : 'Сначала настройте ИИ (ключ и модель)'
        "
        @keydown="onInputKey"
      ></textarea>
      <div class="row ai-composer-actions">
        <span class="ai-skill-hint">{{ activeSkill.title }}</span>
        <span class="spacer"></span>
        <button
          v-if="state.aiStreaming"
          class="btn sm"
          title="Остановить генерацию"
          @click="stopAIChat"
        >
          <Icon name="stop" :size="12" /> Стоп
        </button>
        <button
          v-else
          class="btn sm primary"
          :disabled="!draft.trim()"
          title="Отправить (Enter)"
          @click="send"
        >
          <Icon name="chevron" :size="12" /> Отправить
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ai-panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.ai-head {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 8px 9px 4px;
}

.ai-head-ico {
  color: var(--accent);
}

.ai-title {
  font-size: 11.5px;
  font-weight: 600;
}

.ai-status {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 2px 9px 6px;
  font-size: 10.5px;
  color: var(--text-dim);
  border-bottom: 1px solid var(--border);
}

.ai-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--warn);
  flex: none;
}

.ai-dot.ok {
  background: var(--ok);
}

.ai-prov {
  font-size: 10px;
  color: var(--text-faint);
}

.ai-model {
  font-size: 10px;
  color: var(--accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 130px;
}

.ai-notcfg {
  color: var(--warn);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ai-notcfg.ok {
  color: var(--ok);
}

.ai-link {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--accent);
  font-size: 10.5px;
  text-decoration: underline;
  text-underline-offset: 2px;
  flex: none;
}

.ai-chats {
  flex: none;
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 9px 6px;
  border-bottom: 1px solid var(--border);
}

.ai-chat-select {
  flex: 1;
  min-width: 0;
  height: 25px;
  font-size: 11px;
  padding: 0 6px;
}

.ai-chats .icon-btn {
  width: 25px;
  height: 25px;
  flex: none;
}

.ai-chats .icon-btn:disabled {
  opacity: 0.4;
  cursor: default;
}

.ai-settings {
  flex: none;
  padding: 7px 9px 8px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elevated);
  max-height: 46vh;
  overflow: auto;
}

.ai-field {
  margin-bottom: 7px;
}

.ai-label {
  display: block;
  font-size: 10.5px;
  color: var(--text-dim);
  margin-bottom: 3px;
}

.ai-field .input,
.ai-field .select,
.ai-field .textarea {
  width: 100%;
  font-size: 11px;
}

.ai-field .input,
.ai-field .select {
  height: 25px;
}

.ai-key-row,
.ai-model-row {
  display: flex;
  align-items: center;
  gap: 4px;
}

.ai-login-box {
  margin-bottom: 8px;
}

.ai-login-btn {
  width: 100%;
  height: 29px;
  justify-content: center;
  font-size: 11.5px;
  margin-bottom: 4px;
}

.ai-login-wait {
  padding: 7px 8px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-panel);
  margin-bottom: 5px;
}

.ai-login-wait.error {
  border-color: rgba(240, 97, 109, 0.45);
  background: var(--danger-soft);
}

.ai-login-row {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--text);
  margin-bottom: 6px;
}

.ai-login-code-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 5px;
}

.ai-login-code-label {
  font-size: 10px;
  color: var(--text-faint);
  flex: none;
}

.ai-login-code {
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--accent);
  padding: 2px 7px;
  border-radius: 5px;
  background: var(--accent-soft);
  border: 1px solid rgba(76, 141, 255, 0.35);
  user-select: all;
}

.ai-login-actions {
  margin-top: 6px;
  gap: 5px;
}

.ai-login-error {
  font-size: 11px;
  line-height: 1.4;
  color: #ffb3b9;
  margin-bottom: 2px;
}

.ai-account {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 8px;
  border: 1px solid rgba(74, 222, 128, 0.35);
  border-radius: 7px;
  background: rgba(74, 222, 128, 0.08);
}

.ai-account-ico {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--ok);
  background: rgba(74, 222, 128, 0.14);
}

.ai-account-info {
  min-width: 0;
  flex: 1;
}

.ai-account-title {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text);
}

.ai-account-sub {
  font-size: 10.5px;
  color: var(--text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ai-account-actions {
  margin-top: 5px;
  gap: 5px;
}

.ai-account-actions .btn {
  height: 24px;
  font-size: 10.5px;
  padding: 0 7px;
}

.ai-manual-link {
  margin-top: 5px;
  text-align: right;
}

.ai-manual-link .ai-link {
  font-size: 10.5px;
}

.ai-key-manual {
  margin-top: 7px;
  padding-top: 7px;
  border-top: 1px dashed var(--border);
}

.ai-key-row .input,
.ai-model-row .input {
  flex: 1;
  min-width: 0;
}

.ai-model-row .btn {
  height: 25px;
  padding: 0 6px;
  font-size: 10.5px;
  flex: none;
}

.ai-settings-actions {
  margin-top: 2px;
}

.ai-skills {
  flex: none;
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  padding: 6px 9px 4px;
}

.ai-skill {
  height: 22px;
  padding: 0 7px;
  border-radius: 11px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-dim);
  font-size: 10.5px;
}

.ai-skill:hover {
  color: var(--text);
  border-color: var(--border-strong);
}

.ai-skill.active {
  color: var(--accent);
  border-color: var(--accent);
  background: var(--accent-soft);
}

.ai-context {
  flex: none;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 2px 9px 6px;
  font-size: 10.5px;
  color: var(--text-dim);
  border-bottom: 1px solid var(--border);
  min-width: 0;
}

.ai-context.off {
  color: var(--text-faint);
}

.ai-ctx-check {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  cursor: pointer;
}

.ai-ctx-el {
  font-size: 9.5px;
  color: var(--accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.ai-ctx-none {
  font-size: 10px;
  color: var(--text-faint);
}

.ai-messages {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 8px 9px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.ai-welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-align: center;
  padding: 14px 6px;
}

.ai-welcome-ico {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--accent);
  background: var(--accent-soft);
}

.ai-welcome-title {
  font-size: 12px;
  font-weight: 600;
}

.ai-welcome-text {
  font-size: 11px;
  color: var(--text-faint);
  line-height: 1.5;
}

.ai-quick {
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
  margin-top: 4px;
}

.ai-quick-btn {
  text-align: left;
  padding: 5px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-dim);
  font-size: 11px;
  line-height: 1.35;
}

.ai-quick-btn:hover:not(:disabled) {
  color: var(--text);
  border-color: var(--accent);
  background: var(--accent-soft);
}

.ai-quick-btn:disabled {
  opacity: 0.5;
  cursor: default;
}

.ai-msg {
  padding: 6px 8px;
  border-radius: 7px;
  font-size: 11.5px;
  line-height: 1.5;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  word-break: break-word;
}

.ai-msg.user {
  background: var(--accent-soft);
  border-color: rgba(76, 141, 255, 0.35);
  align-self: flex-end;
  max-width: 94%;
}

.ai-msg.error {
  border-color: rgba(240, 97, 109, 0.4);
  background: var(--danger-soft);
}

.ai-msg-role {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 9.5px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-faint);
  margin-bottom: 2px;
}

.ai-msg-copy {
  margin-left: auto;
  border: none;
  background: transparent;
  color: var(--text-faint);
  padding: 0;
  width: 18px;
  height: 16px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 3px;
}

.ai-msg-copy:hover {
  color: var(--text);
  background: var(--bg-hover);
}

.ai-text {
  white-space: pre-wrap;
  color: var(--text);
}

.ai-code {
  position: relative;
  margin: 5px 0;
  padding: 7px 7px 5px;
  border-radius: 6px;
  background: #0b0d11;
  border: 1px solid var(--border);
  color: #dbe4f0;
  font-size: 10.5px;
  line-height: 1.45;
  overflow: auto;
  white-space: pre;
}

.ai-code-lang {
  font-size: 9px;
  color: var(--text-faint);
  margin-bottom: 3px;
  text-transform: uppercase;
}

.ai-thinking {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--text-faint);
  font-size: 11px;
}

.ai-steps {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding-bottom: 6px;
  margin-bottom: 6px;
  border-bottom: 1px dashed var(--border);
}

.ai-step-text {
  font-size: 11px;
  line-height: 1.5;
  color: var(--text-dim);
}

.ai-step-text .ai-text {
  color: var(--text-dim);
}

.ai-tools {
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--bg-elevated);
  padding: 5px 6px;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.ai-tools-title {
  font-size: 9.5px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-faint);
  padding: 0 2px 1px;
}

.ai-tool {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 10px;
  color: var(--text-dim);
  min-width: 0;
  padding: 1px 2px;
  border-radius: 4px;
}

.ai-tool.running {
  color: var(--accent);
}

.ai-tool.error {
  color: #ffb3b9;
}

.ai-tool-ico {
  flex: none;
  width: 14px;
  height: 14px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--ok);
}

.ai-tool.running .ai-tool-ico {
  color: var(--accent);
}

.ai-tool.error .ai-tool-ico {
  color: #f0616d;
}

.ai-tool-name {
  flex: none;
  font-size: 9.5px;
  color: inherit;
}

.ai-tool-sum {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-faint);
  font-size: 9.5px;
}

.ai-tool.error .ai-tool-sum {
  color: #ffb3b9;
}

.ai-composer {
  flex: none;
  border-top: 1px solid var(--border);
  padding: 6px 9px 8px;
  background: var(--bg-panel);
}

.ai-input {
  width: 100%;
  min-height: 44px;
  max-height: 120px;
  font-size: 11.5px;
  resize: vertical;
}

.ai-composer-actions {
  margin-top: 4px;
  gap: 5px;
}

.ai-skill-hint {
  font-size: 10px;
  color: var(--text-faint);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
