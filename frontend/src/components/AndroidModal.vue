<script setup lang="ts">
import { computed, ref, watch } from "vue";
import Icon from "./Icon.vue";
import {
  state,
  closeAndroidModal,
  runOnAndroid,
  openAndroidModal,
} from "../store";

const device = ref("");
const avd = ref("");
const startEmulator = ref(true);
const starting = ref(false);

const env = computed(() => state.androidEnv);
const devices = computed(() => env.value?.devices || []);
const avds = computed(() => env.value?.avds || []);
const adbMissing = computed(
  () => !state.androidEnvLoading && !!env.value && !env.value.adb,
);

watch(
  env,
  (e) => {
    if (!e) return;
    const ready = (e.devices || []).find((d) => d.state === "device");
    device.value = ready?.serial || "";
    avd.value = e.avds?.[0] || "";
  },
  { immediate: true },
);

async function start() {
  if (starting.value) return;
  starting.value = true;
  try {
    await runOnAndroid(device.value, avd.value, startEmulator.value);
  } finally {
    starting.value = false;
  }
}
</script>

<template>
  <div class="modal-backdrop" @click.self="closeAndroidModal">
    <div class="modal" role="dialog" aria-label="Запуск на Android">
      <div class="modal-head">
        <Icon name="android" :size="16" />
        <span>Запустить на Android</span>
        <span class="spacer"></span>
        <button class="icon-btn" title="Закрыть" @click="closeAndroidModal">
          <Icon name="x" :size="15" />
        </button>
      </div>

      <div class="modal-body">
        <div v-if="state.androidEnvLoading" class="row loading-row">
          <span class="spin"></span>
          <span>Проверка окружения Android (adb, эмуляторы)…</span>
        </div>

        <template v-else>
          <div v-if="adbMissing" class="note warn">
            adb не найден. Установите Android SDK platform-tools и добавьте adb
            в PATH (или задайте ANDROID_HOME).
          </div>
          <div v-if="env?.warning" class="note warn">{{ env.warning }}</div>

          <div class="section">
            <div class="section-title">
              <span>Устройство</span>
              <span class="count">{{ devices.length }}</span>
            </div>
            <div v-if="devices.length" class="dev-list">
              <label
                v-for="d in devices"
                :key="d.serial"
                class="dev-item"
                :class="{
                  active: device === d.serial,
                  off: d.state !== 'device',
                }"
              >
                <input
                  v-model="device"
                  type="radio"
                  name="android-device"
                  :value="d.serial"
                  :disabled="d.state !== 'device'"
                />
                <span class="dev-main">
                  <span class="dev-serial mono">{{ d.serial }}</span>
                  <span class="dev-meta">
                    {{ d.model || "устройство" }} · {{ d.state }}
                    <template v-if="d.isEmulator"> · эмулятор</template>
                  </span>
                </span>
              </label>
            </div>
            <div v-else class="note">Подключённые устройства не найдены.</div>
          </div>

          <div class="section">
            <div class="section-title">AVD для эмулятора</div>
            <select v-model="avd" class="select" :disabled="!avds.length">
              <option v-if="!avds.length" value="">AVD не найдены</option>
              <option v-for="a in avds" :key="a" :value="a">{{ a }}</option>
            </select>
          </div>

          <label class="check-row">
            <input v-model="startEmulator" type="checkbox" />
            <span>Запустить эмулятор, если нет устройства</span>
          </label>

          <div class="note">
            Сборка: <span class="mono">wails3 task android:build</span> →
            <span class="mono">android:assemble:apk</span>, затем установка и
            запуск через adb. Прогресс — в панели «Логи».
          </div>
        </template>
      </div>

      <div class="modal-foot">
        <button
          class="btn sm"
          :disabled="state.androidEnvLoading"
          @click="openAndroidModal"
        >
          <Icon name="refresh" :size="13" /> Обновить
        </button>
        <span class="spacer"></span>
        <button class="btn sm" @click="closeAndroidModal">Отмена</button>
        <button
          class="btn sm primary"
          :disabled="state.androidEnvLoading || adbMissing || starting"
          @click="start"
        >
          <span v-if="starting" class="spin"></span>
          <Icon v-else name="play" :size="13" /> Запустить
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.loading-row {
  padding: 12px 2px;
  color: var(--text-dim);
  font-size: 12px;
}

.section {
  margin-bottom: 0;
}

.count {
  color: var(--text-faint);
  font-weight: 500;
}

.dev-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dev-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-elevated);
  cursor: pointer;
}

.dev-item:hover {
  border-color: var(--border-strong);
}

.dev-item.active {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.dev-item.off {
  opacity: 0.55;
  cursor: not-allowed;
}

.dev-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.3;
}

.dev-serial {
  font-size: 12px;
  font-weight: 600;
}

.dev-meta {
  font-size: 11px;
  color: var(--text-dim);
}

.check-row {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  cursor: pointer;
}
</style>
