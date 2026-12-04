<template>
  <div
    v-if="variant === 'menu'"
    class="theme-flyout-host"
    @pointerenter="cancelClose"
    @pointerleave="hideSoon"
  >
    <button
      type="button"
      class="theme-flyout-trigger"
      :class="{ 'is-open': open }"
      aria-haspopup="menu"
      :aria-expanded="open"
      aria-label="主题模式"
      @click="open = !open"
    >
      <ThemeIcon :mode="mode" />
      <span>{{ currentMenuLabel }}</span>
    </button>
    <div v-show="open" class="theme-flyout" role="menu" aria-label="主题模式">
      <button
        v-for="item in menuModes"
        :key="item.value"
        type="button"
        class="theme-flyout-item"
        :class="{ 'is-current': mode === item.value }"
        role="menuitemradio"
        :aria-checked="mode === item.value"
        @click="choose(item.value)"
      >
        <ThemeIcon :mode="item.value" />
        <span>{{ item.label }}</span>
      </button>
    </div>
  </div>

  <div v-else class="theme-switch" role="group" aria-label="主题模式">
    <el-segmented v-model="mode" :options="options">
      <template #default="{ item }">
        <span class="theme-option" :title="item.label">
          <el-icon :size="16"><component :is="item.icon" /></el-icon>
          <span class="theme-label">{{ item.label }}</span>
        </span>
      </template>
    </el-segmented>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { Monitor, Moon, Sunny } from '@element-plus/icons-vue'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import ThemeIcon from './ThemeIcon.vue'

withDefaults(defineProps<{
  variant?: 'segmented' | 'menu'
}>(), {
  variant: 'segmented',
})

const theme = useThemeStore()
const open = ref(false)
let closeTimer = 0

const options = [
  { label: '浅色', value: 'light' as const, icon: Sunny },
  { label: '深色', value: 'dark' as const, icon: Moon },
  { label: '跟随系统', value: 'system' as const, icon: Monitor },
]

const menuModes: { value: ThemeMode; label: string }[] = [
  { value: 'dark', label: '深色主题' },
  { value: 'light', label: '浅色主题' },
  { value: 'system', label: '跟随系统' },
]

const mode = computed<ThemeMode>({
  get: () => theme.mode,
  set: (value) => theme.setMode(value),
})

const currentMenuLabel = computed(() => menuModes.find((item) => item.value === mode.value)?.label ?? '跟随系统')

function cancelClose() {
  window.clearTimeout(closeTimer)
}

function hideSoon(event: PointerEvent) {
  if (event.pointerType && event.pointerType !== 'mouse') return
  if (!open.value) return
  cancelClose()
  closeTimer = window.setTimeout(() => {
    open.value = false
  }, 300)
}

function choose(value: ThemeMode) {
  theme.setMode(value)
  open.value = false
}

onBeforeUnmount(cancelClose)
</script>

<style scoped>
.theme-switch {
  display: inline-flex;
  align-items: center;
}

.theme-switch :deep(.el-segmented) {
  --el-border-radius-base: 8px;
  background: color-mix(in srgb, var(--app-accent) 8%, var(--app-header-bg));
}

.theme-switch :deep(.el-segmented__item) {
  min-height: 40px;
}

.theme-option {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  line-height: 1;
}

.theme-flyout-host {
  position: relative;
}

.theme-flyout-trigger,
.theme-flyout-item {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 36px;
  padding: 0 8px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--app-text);
  font: inherit;
  font-size: 14px;
  line-height: 24px;
  text-align: left;
  cursor: pointer;
}

.theme-flyout-trigger:hover,
.theme-flyout-trigger.is-open,
.theme-flyout-item:hover,
.theme-flyout-item.is-current {
  background: var(--app-nav-active);
}

.theme-flyout-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.theme-flyout {
  position: absolute;
  left: calc(100% + 10px);
  top: 0;
  z-index: 2;
  width: 170px;
  padding: 4px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  border: 1px solid var(--app-line);
  border-radius: 12px;
  background: var(--app-panel);
  box-shadow: var(--app-menu-shadow);
}

.theme-flyout::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: -10px;
  width: 10px;
}

.theme-flyout-item {
  height: 32px;
  padding: 0 11px;
}

@media (max-width: 520px) {
  .theme-label {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  .theme-switch :deep(.el-segmented__item) {
    min-width: 40px;
    padding: 0 10px;
  }
}
</style>
