<template>
  <div class="auth-page" :style="{ '--auth-bg-image': `url(${authBgImage})` }">
    <ThemeSwitch class="auth-theme" />
    <div class="auth-card">
      <div class="auth-brand">API GATEWAY</div>
      <h1>登录</h1>
      <p class="auth-hint">使用账号密码登录网关管理平台</p>
      <el-form :model="form" @submit.prevent="onSubmit" label-position="top">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" placeholder="用户名" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input
            v-model="form.password"
            type="password"
            show-password
            placeholder="密码"
            autocomplete="current-password"
          />
        </el-form-item>
        <el-button
          type="primary"
          class="auth-submit"
          native-type="submit"
          :loading="loading"
          :disabled="captchaVisible"
        >
          登录
        </el-button>
      </el-form>
      <div class="auth-footer">
        还没有账号？
        <router-link to="/register">去注册</router-link>
      </div>
    </div>
    <div class="page-links">
      <a
        href="https://github.com/kelvins-io"
        target="_blank"
        rel="noopener noreferrer"
      >kelvins-io</a>
      <a href="mailto:1225807604@qq.com">联系我们：1225807604@qq.com</a>
    </div>

    <!-- 参考 Eino RAG 登录弹窗交互：点击「登录」后弹出，不可随意关闭，倒计时结束自动登录 -->
    <el-dialog
      v-model="captchaVisible"
      title="行行好吧，求打赏"
      width="min(340px, calc(100vw - 32px))"
      align-center
      :show-close="false"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
      class="captcha-dialog"
    >
      <div class="captcha-body">
        <img :src="captchaImage" alt="行行好吧，求打赏" class="captcha-image" />
        <p class="captcha-tip">正在验证，请稍候</p>
      </div>
      <template #footer>
        <div class="captcha-footer">
          <div class="captcha-progress">
            <div
              class="captcha-progress-bar"
              :style="{ width: `${(countdown / CAPTCHA_SECONDS) * 100}%` }"
            />
          </div>
          <div class="captcha-footer-row">
            <span class="captcha-countdown">{{ countdown }} 秒后自动登录</span>
            <el-button text size="small" :disabled="loading" @click="cancelCaptcha">
              残忍拒绝
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import ThemeSwitch from '@/components/ThemeSwitch.vue'
import { useUserStore } from '@/stores/user'

const CAPTCHA_SECONDS = 30
// 放在 public 下，配合 Vite base，子路径部署时也能正确加载
const captchaImage = `${import.meta.env.BASE_URL}wxpay.jpeg`
const authBgImage = `${import.meta.env.BASE_URL}auth-bg.jpeg`

const store = useUserStore()
const router = useRouter()
const route = useRoute()
const loading = ref(false)
const captchaVisible = ref(false)
const countdown = ref(CAPTCHA_SECONDS)
let captchaTimer: number | undefined
const form = reactive({ username: 'admin', password: 'admin123' })

function stopCountdown() {
  if (captchaTimer !== undefined) {
    window.clearInterval(captchaTimer)
    captchaTimer = undefined
  }
}

// 残忍拒绝：只关闭弹窗并停止倒计时，不执行登录
function cancelCaptcha() {
  stopCountdown()
  captchaVisible.value = false
}

function startCaptcha() {
  if (captchaVisible.value || loading.value) return
  countdown.value = CAPTCHA_SECONDS
  captchaVisible.value = true
  stopCountdown()
  captchaTimer = window.setInterval(() => {
    countdown.value -= 1
    if (countdown.value > 0) return
    stopCountdown()
    void login()
  }, 1000)
}

async function login() {
  loading.value = true
  captchaVisible.value = false
  try {
    await store.login(form.username, form.password)
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/'
    await router.replace(redirect)
  } catch {
    // 请求错误已由 http 拦截器统一提示，回到表单让用户重试
  } finally {
    loading.value = false
  }
}

// 仅在点击「登录」按钮后弹出并开始倒计时；进入页面时不自动弹出
function onSubmit() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  startCaptcha()
}

onBeforeUnmount(stopCountdown)
</script>

<style scoped>
.auth-page {
  --bg: #f4f6fb;
  --panel: #ffffff;
  --line: #e6eaf2;
  --text: #1f2a37;
  --muted: #6b7280;
  --brand: #3b6dff;

  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 72px 24px 64px;
  position: relative;
  color: var(--text);
  background-color: var(--bg);
  background-image:
    linear-gradient(180deg, rgba(10, 20, 35, 0.10), rgba(10, 20, 35, 0.30)),
    var(--auth-bg-image);
  background-size: cover, cover;
  background-position: center;
  background-repeat: no-repeat;
  background-attachment: fixed;
}

.auth-card {
  width: 100%;
  max-width: 400px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 28px 28px 24px;
  box-shadow: 0 18px 50px rgba(10, 20, 35, 0.24);
}

.auth-brand {
  color: var(--brand);
  font-weight: 700;
  letter-spacing: 0.04em;
  margin-bottom: 12px;
}

.auth-card h1 {
  margin: 0 0 6px;
  font-size: 24px;
}

.auth-hint {
  margin: 0 0 20px;
  color: var(--muted);
  font-size: 14px;
}

.auth-submit {
  width: 100%;
}

.auth-footer {
  margin-top: 16px;
  text-align: center;
  color: var(--muted);
  font-size: 14px;
}

.auth-footer a {
  color: var(--brand);
  text-decoration: none;
}

.page-links {
  position: absolute;
  left: 50%;
  bottom: 20px;
  transform: translateX(-50%);
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px 20px;
  max-width: calc(100vw - 32px);
  padding: 8px 18px;
  border-radius: 999px;
  background: rgba(10, 20, 35, 0.38);
  backdrop-filter: blur(6px);
  font-size: 13px;
}

.page-links a {
  color: rgba(255, 255, 255, 0.92);
  text-shadow: 0 1px 4px rgba(0, 0, 0, 0.6);
  text-decoration: none;
}

.page-links a:hover {
  color: #ffffff;
  text-decoration: underline;
}

.auth-theme {
  position: absolute;
  top: 20px;
  right: 20px;
}
</style>

<!-- el-dialog 会被传送到 body，scoped 样式无法覆盖，使用全局样式 -->
<style>
.captcha-dialog .el-dialog__header {
  margin: 0;
  padding: 20px 20px 8px;
  text-align: center;
}

.captcha-dialog .el-dialog__title {
  font-size: 18px;
  font-weight: 600;
}

.captcha-dialog .el-dialog__body {
  padding: 12px 20px 0;
}

.captcha-dialog .el-dialog__footer {
  padding: 12px 20px 20px;
}

.captcha-body {
  text-align: center;
}

.captcha-image {
  display: block;
  width: 100%;
  max-width: 240px;
  max-height: 44vh;
  margin: 0 auto;
  object-fit: contain;
  border-radius: 12px;
}

.captcha-tip {
  margin: 12px 0 0;
  font-size: 13px;
  color: var(--app-muted, #909399);
}

.captcha-footer {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.captcha-progress {
  height: 4px;
  overflow: hidden;
  border-radius: 999px;
  background: var(--app-line, #e4e7ed);
}

.captcha-progress-bar {
  height: 100%;
  border-radius: inherit;
  background: var(--app-accent, #409eff);
  transition: width 1s linear;
}

.captcha-footer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.captcha-countdown {
  font-size: 13px;
  color: var(--app-muted, #909399);
}
</style>
