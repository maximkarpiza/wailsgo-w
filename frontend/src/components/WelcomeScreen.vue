<script setup lang="ts">
import Icon from "./Icon.vue";
import { state, pickAndOpenProject } from "../store";

const features = [
  {
    icon: "windows",
    title: "Все окна и размеры",
    text: "Список окон из Go-кода, пресеты размеров и правка Title, Width, Height, URL и других опций окна.",
  },
  {
    icon: "cpu",
    title: "Windows и Android",
    text: "Превью под десктоп и мобильный таргет, запуск настоящего приложения и сборка APK на устройство или эмулятор.",
  },
  {
    icon: "zap",
    title: "Живое превью с Go-бэкендом",
    text: "Клики по элементам прямо в превью, инспектор DOM и правки, которые сразу пишутся в исходники.",
  },
  {
    icon: "blocks",
    title: "Готовые компоненты",
    text: "Каталог примитивов, Bootstrap 5.3, Web Awesome Core и daisyUI — вставка в один клик.",
  },
];
</script>

<template>
  <div class="welcome">
    <div class="welcome-inner">
      <div class="hero">
        <div class="hero-mark"><Icon name="layers" :size="26" /></div>
        <h1>WailsGo Studio</h1>
        <p class="subtitle">Визуальный редактор интерфейсов Wails-проектов</p>
        <button
          class="btn primary big"
          :disabled="state.busy"
          @click="pickAndOpenProject"
        >
          <Icon name="folder" :size="16" />
          {{ state.busy ? "Открытие…" : "Открыть проект" }}
        </button>
      </div>
      <div class="features">
        <div v-for="f in features" :key="f.title" class="feature">
          <div class="feature-icon"><Icon :name="f.icon" :size="17" /></div>
          <div class="feature-body">
            <div class="feature-title">{{ f.title }}</div>
            <div class="feature-text">{{ f.text }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.welcome {
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px 24px;
  background:
    radial-gradient(
      900px 420px at 50% -10%,
      rgba(76, 141, 255, 0.1),
      transparent 70%
    ),
    var(--bg);
}

.welcome-inner {
  width: min(860px, 100%);
}

.hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  margin-bottom: 36px;
}

.hero-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  border-radius: 13px;
  border: 1px solid var(--border-strong);
  background: var(--bg-elevated);
  color: var(--accent);
  margin-bottom: 14px;
}

.hero h1 {
  margin: 0;
  font-size: 34px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.subtitle {
  margin: 8px 0 22px;
  color: var(--text-dim);
  font-size: 14.5px;
}

.btn.big {
  height: 36px;
  padding: 0 18px;
  font-size: 13.5px;
  border-radius: 8px;
}

.features {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.feature {
  display: flex;
  gap: 11px;
  padding: 12px 13px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--bg-panel);
}

.feature-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  flex: none;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent);
}

.feature-title {
  font-weight: 600;
  font-size: 13px;
  margin-bottom: 3px;
}

.feature-text {
  color: var(--text-dim);
  font-size: 12px;
  line-height: 1.45;
}

@media (max-width: 720px) {
  .features {
    grid-template-columns: 1fr;
  }
}
</style>
