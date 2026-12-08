<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { CenterService } from "../../../bindings/github.com/Mxmilu666/LoliaShizuku/backend/services";
import { App } from "../../../bindings/github.com/Mxmilu666/LoliaShizuku/backend";

type Setting = "autoStart" | "closeToTray";
const options = [
  { key: "autoStart", title: "开机启动", description: "登录 Windows 后自动打开 LoliaShizuku。" },
  { key: "closeToTray", title: "关闭时最小化到托盘", description: "关闭窗口后保持隧道运行。可从系统托盘重新打开窗口或退出应用。" },
] as const;
const settings = ref<Awaited<ReturnType<typeof App.GetGeneralSettings>> | null>(null);
const busy = ref(false);
const error = ref("");

const enabled = ref(false);
const selected = ref<string[]>([]);
const choices = ref<{ title: string; value: string }[]>([]);
const loadingTunnels = ref(false);
const listError = ref("");
const savedMessage = ref("");
const dirty = computed(() => {
  if (!settings.value) return false;
  const saved = settings.value.startupTunnels ?? [];
  return enabled.value !== settings.value.startupTunnelsEnabled || selected.value.length !== saved.length || selected.value.some(name => !saved.includes(name));
});

async function loadTunnels() {
  loadingTunnels.value = true;
  listError.value = "";
  try {
    const items = new Map<string, string>();
    for (let page = 1; ; page++) {
      const result = await CenterService.GetUserTunnels(page, 100);
      if (!result) throw new Error("未收到隧道列表");
      for (const tunnel of result.list ?? []) {
        items.set(tunnel.name, tunnel.remark ? `${tunnel.remark}（${tunnel.name}）` : tunnel.name);
      }
      if (page >= result.total_page || !result.list?.length) break;
    }
    choices.value = Array.from(items, ([value, title]) => ({ value, title }));
  } catch (cause) {
    listError.value = `读取隧道列表失败：${String(cause)}`;
  } finally {
    loadingTunnels.value = false;
  }
}

async function saveTunnels() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  savedMessage.value = "";
  try {
    settings.value = await App.SetStartupTunnels(enabled.value, selected.value);
    enabled.value = settings.value.startupTunnelsEnabled;
    selected.value = [...(settings.value.startupTunnels ?? [])];
    savedMessage.value = "已保存";
  } catch (cause) {
    error.value = `保存自动启动隧道失败：${String(cause)}`;
  } finally {
    busy.value = false;
  }
}

async function load() {
  busy.value = true;
  error.value = "";
  try {
    settings.value = await App.GetGeneralSettings();
    enabled.value = settings.value.startupTunnelsEnabled;
    selected.value = [...(settings.value.startupTunnels ?? [])];
  } catch (cause) {
    error.value = `读取通用设置失败：${String(cause)}`;
  } finally {
    busy.value = false;
  }
}

async function change(key: Setting, enabled: boolean | null) {
  if (busy.value || enabled === null) return;
  busy.value = true;
  error.value = "";
  try {
    settings.value = await App.SetGeneralSetting(key, enabled);
  } catch (cause) {
    error.value = `更新通用设置失败：${String(cause)}`;
  } finally {
    busy.value = false;
  }
}

watch(enabled, value => {
  if (value && !loadingTunnels.value) void loadTunnels();
});
onMounted(load);
</script>

<template>
  <section class="md-card-outlined">
    <div v-for="(option, index) in options" :key="option.key">
      <v-divider v-if="index" class="my-3" />
      <div class="d-flex align-center ga-4">
        <div class="flex-grow-1">
          <label :for="option.key" class="text-body-large">{{ option.title }}</label>
          <p :id="`hint-${option.key}`" class="text-body-medium md-on-surface-variant">{{ option.description }}</p>
        </div>
        <v-switch
          :id="option.key"
          :model-value="settings?.[option.key] ?? false"
          :aria-describedby="`hint-${option.key}`"
          :disabled="busy || !settings"
          class="flex-grow-0"
          color="primary"
          inset
          hide-details
          @update:model-value="change(option.key, $event)"
        />
      </div>
    </div>
  </section>
  <section class="md-card-outlined d-flex flex-column ga-3">
    <div class="d-flex align-center ga-4">
      <div class="flex-grow-1">
        <label for="startupTunnels" class="text-body-large">启动时自动开启隧道</label>
        <p class="text-body-medium md-on-surface-variant">下次打开应用时，自动运行所选隧道。</p>
      </div>
      <v-switch id="startupTunnels" v-model="enabled" :disabled="busy || !settings" class="flex-grow-0" color="primary" inset hide-details />
    </div>
    <template v-if="enabled">
      <v-select v-model="selected" :items="choices" label="选择隧道（可多选）" multiple chips closable-chips
        :loading="loadingTunnels" :disabled="busy || loadingTunnels || !!listError" hide-details
        no-data-text="暂无可选隧道，请先在隧道页创建" />
      <v-alert v-if="listError" type="error" variant="tonal">
        {{ listError }} <v-btn variant="text" :disabled="loadingTunnels" @click="loadTunnels">重试</v-btn>
      </v-alert>
    </template>
    <div class="d-flex align-center ga-3">
      <v-btn color="primary" variant="tonal" :disabled="busy || !dirty || (enabled && (!selected.length || loadingTunnels || !!listError))" @click="saveTunnels">保存</v-btn>
      <span v-if="savedMessage && !dirty" role="status" class="text-body-small md-on-surface-variant">{{ savedMessage }}</span>
    </div>
    <v-alert v-if="error" type="error" variant="tonal" class="mt-4">
      {{ error }}
      <v-btn variant="text" :disabled="busy" @click="load">重新读取</v-btn>
    </v-alert>
  </section>
</template>
