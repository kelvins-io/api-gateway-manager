<template>
  <el-container class="layout">
    <el-aside width="240px" class="aside">
      <div class="brand">API Gateway Manager</div>
      <el-menu
        :key="menuKey"
        :default-active="active"
        router
        background-color="transparent"
        :text-color="menuTextColor"
        :active-text-color="menuActiveColor"
      >
        <el-menu-item index="/spaces">
          <el-icon><OfficeBuilding /></el-icon>
          <span>空间管理</span>
        </el-menu-item>
        <el-menu-item index="/market">
          <el-icon><Shop /></el-icon>
          <span>API 市场</span>
        </el-menu-item>
        <el-menu-item v-if="isSystemAdmin" index="/gateways">
          <el-icon><Connection /></el-icon>
          <span>网关管理</span>
        </el-menu-item>
      </el-menu>
      <div class="side-account">
        <el-popover
          v-model:visible="accountOpen"
          placement="top-start"
          trigger="click"
          :width="216"
          :show-arrow="false"
          :offset="8"
          popper-class="side-account-popper"
        >
          <div class="side-account-menu">
            <div class="side-account-head">
              <div class="side-account-title">{{ user?.username }}</div>
              <div v-if="roleLabel" class="side-account-sub">{{ roleLabel }}</div>
            </div>
            <div class="side-account-block">
              <ThemeSwitch v-if="accountOpen" variant="menu" />
            </div>
            <button type="button" class="side-account-logout" @click="onLogout">退出登录</button>
          </div>
          <template #reference>
            <button type="button" class="side-account-trigger" :aria-expanded="accountOpen" aria-label="账号">
              <span class="side-account-avatar" aria-hidden="true">{{ avatarText }}</span>
              <span class="side-account-name">{{ user?.username }}</span>
            </button>
          </template>
        </el-popover>
      </div>
    </el-aside>
    <el-container class="content">
      <el-header class="header">
        <div class="header-title">{{ title }}</div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useRoute, useRouter } from 'vue-router'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'

const store = useUserStore()
const theme = useThemeStore()
const { user, isSystemAdmin } = storeToRefs(store)
const route = useRoute()
const router = useRouter()
const accountOpen = ref(false)

const menuKey = computed(() => `menu-${user.value?.role || 'none'}-${isSystemAdmin.value}-${theme.resolved}`)
const menuTextColor = computed(() => (theme.resolved === 'dark' ? '#c5cedb' : '#3b4a63'))
const menuActiveColor = computed(() => (theme.resolved === 'dark' ? '#8eb0ff' : '#3b6dff'))

const active = computed(() => {
  if (route.path.startsWith('/gateways')) return '/gateways'
  if (route.path.startsWith('/market')) return '/market'
  if (route.path.startsWith('/spaces') || route.path.startsWith('/groups') || route.path.startsWith('/upstreams') || route.path.startsWith('/consumers') || route.path.startsWith('/plugins')) return '/spaces'
  return route.path
})

const title = computed(() => {
  if (route.name === 'gateways') return '网关管理'
  if (route.name === 'market') return 'API 市场'
  if (route.name === 'groups') return 'API 分组'
  if (route.name === 'apis') return 'API 管理'
  if (route.name === 'upstreams') return 'Upstream'
  if (route.name === 'consumers') return 'Consumers'
  if (route.name === 'plugins') return 'Plugins'
  if (route.name === 'space-members') return '空间成员'
  return '空间管理'
})

const roleLabel = computed(() => {
  const map: Record<string, string> = {
    system_admin: '系统管理员',
    space_admin: '空间管理员',
    member: '成员',
  }
  return map[user.value?.role || ''] || user.value?.role || ''
})

const avatarText = computed(() => [...(user.value?.username || '?')][0])

watch(() => route.path, () => {
  accountOpen.value = false
})

onMounted(async () => {
  try {
    await store.fetchMe()
    await store.loadSpaces()
  } catch {
    // interceptor handles 401
  }
})

function onLogout() {
  store.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout {
  height: 100vh;
  overflow: hidden;
  background: transparent;
}
.aside {
  background: var(--app-sidebar);
  color: var(--app-sidebar-text);
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  border-right: 1px solid var(--app-sidebar-border);
}
.brand {
  padding: 20px 16px;
  font-weight: 700;
  font-size: 15px;
  line-height: 1.4;
  color: var(--app-sidebar-heading);
  border-bottom: 1px solid var(--app-sidebar-border);
}
.side-account {
  flex-shrink: 0;
  margin-top: auto;
  padding: 8px 16px 20px;
  border-top: 1px solid var(--app-sidebar-border);
}
.side-account :deep(.el-tooltip__trigger) {
  display: flex;
  width: 100%;
}
.side-account-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 36px;
  margin-top: 8px;
  padding: 0 8px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--app-text);
  font: inherit;
  font-size: 14px;
  text-align: left;
  cursor: pointer;
}
.side-account-trigger:hover,
.side-account-trigger[aria-expanded='true'] {
  background: var(--app-nav-active);
}
.side-account-avatar {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: var(--app-accent);
  color: #fff;
  font-size: 12px;
  line-height: 22px;
  text-align: center;
  flex-shrink: 0;
}
.side-account-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.side-account-head {
  padding: 2px 4px 10px;
}
.side-account-title {
  font-size: 14px;
  font-weight: 650;
  color: var(--app-text);
}
.side-account-sub {
  margin-top: 2px;
  color: var(--app-muted);
  font-size: 12px;
}
.side-account-block {
  padding: 10px 4px;
  border-top: 1px solid var(--app-line);
}
.side-account-logout {
  display: block;
  width: 100%;
  margin-top: 4px;
  padding: 8px;
  border: 0;
  border-top: 1px solid var(--app-line);
  border-radius: 0 0 8px 8px;
  background: transparent;
  color: var(--app-text);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}
.side-account-logout:hover {
  color: var(--app-danger);
}
.content {
  min-width: 0;
  height: 100vh;
  overflow: hidden;
}
.header {
  display: flex;
  align-items: center;
  height: 60px;
  background: var(--app-header-bg);
  border-bottom: 1px solid var(--app-header-border);
  color: var(--app-text);
}
.header-title {
  font-size: 18px;
  font-weight: 600;
}
.main {
  height: calc(100vh - 60px);
  overflow: auto;
  padding: 20px;
  background: transparent;
}
:deep(.el-container) {
  background: transparent;
}
:deep(.el-menu) {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  border-right: none;
  background: transparent;
}
:deep(.el-menu-item:hover) {
  background: rgba(59, 109, 255, 0.08) !important;
}
:deep(.el-menu-item.is-active) {
  background: rgba(59, 109, 255, 0.14) !important;
  font-weight: 600;
}
</style>
