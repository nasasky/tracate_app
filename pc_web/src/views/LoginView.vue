<template>
  <div class="login-shell">
    <!-- 左侧：PawNest 3D 产品视觉展示区 -->
    <section class="showcase" :class="{ 'is-diagram': activeView === 'diagram' }">
      <!-- 顶部：仿机身 OLED 实时状态胶囊 + 视图切换 -->
      <div class="showcase-top">
        <div class="oled-pill">
          <span class="oled-dot"></span>
          <span class="oled-label">ESP32 Cassette</span>
          <span class="oled-sep">·</span>
          <span class="oled-val">25°C</span>
          <span class="oled-sep">·</span>
          <span class="oled-val cyan">MQTT</span>
        </div>

        <div class="view-switch">
          <button
            type="button"
            class="switch-btn"
            :class="{ active: activeView === 'hero' }"
            @click="activeView = 'hero'"
          >
            产品实景
          </button>
          <button
            type="button"
            class="switch-btn"
            :class="{ active: activeView === 'diagram' }"
            @click="activeView = 'diagram'"
          >
            结构图解
          </button>
        </div>
      </div>

      <!-- 中间：完整无裁剪产品展示画框 -->
      <div class="showcase-stage">
        <img
          :src="activeView === 'hero' ? '/assets/pawnest-hero.jpg' : '/assets/pawnest-exploded.jpg'"
          :alt="activeView === 'hero' ? 'PawNest 3D Maker Edition' : 'PawNest 3D 爆炸结构图'"
          class="showcase-img"
        />
      </div>

      <!-- 底部：核心硬件卖点标签 -->
      <div class="showcase-bottom">
        <div class="feature-row">
          <span class="feat-chip">干湿分离水粮仓</span>
          <span class="feat-chip">称重托盘实时感知</span>
          <span class="feat-chip">S 型柔光灯带</span>
          <span class="feat-chip">模块化 3D 打印</span>
        </div>
        <p class="showcase-note">
          PawNest 3D Maker Edition · 面向智能猫窝与居家物联网设备的云边协同管理平台
        </p>
      </div>
    </section>

    <!-- 右侧：温暖奶油白登录表单区 -->
    <section class="auth-pane">
      <div class="auth-card">
        <div class="brand-header">
          <div class="paw-badge" aria-hidden="true">
            <svg viewBox="0 0 64 64" width="26" height="26" fill="currentColor">
              <circle cx="17" cy="24" r="6.5" />
              <circle cx="29" cy="14" r="6.5" />
              <circle cx="43" cy="17" r="6.5" />
              <circle cx="51" cy="29" r="5.5" />
              <path d="M33 27c-9.5 0-17 7.6-17 15.2 0 5.4 4.2 8.8 9.2 8.8 2.8 0 5.3-1.1 7.8-1.1s5 1.1 7.8 1.1c5 0 9.2-3.4 9.2-8.8C50 34.6 42.5 27 33 27z" />
            </svg>
          </div>
          <div>
            <h1 class="brand-title">
              PawNest 3D
              <span class="brand-tag">Maker</span>
            </h1>
            <p class="brand-sub">智能猫窝 · IoT 设备管理控制台</p>
          </div>
        </div>

        <div class="welcome-block">
          <h2>欢迎回来</h2>
          <p>登录以查看 MQTT 实时遥测、控制灯光与采样频率，并管理账号权限。</p>
        </div>

        <el-form :model="form" label-position="top" class="login-form" @submit.prevent="onSubmit">
          <el-form-item label="账号">
            <el-input
              v-model="form.username"
              placeholder="请输入用户名"
              size="large"
              clearable
              prefix-icon="User"
            />
          </el-form-item>

          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              placeholder="请输入密码"
              size="large"
              prefix-icon="Lock"
              @keyup.enter="onSubmit"
            />
          </el-form-item>

          <div class="form-meta">
            <span class="meta-tip">默认环境：本地 PostgreSQL · MQTT 在线</span>
            <button type="button" class="fill-btn" @click="fillDemo">填入演示账号</button>
          </div>

          <button type="submit" class="submit-btn" :disabled="loading">
            <span v-if="loading" class="spinner"></span>
            <span>{{ loading ? '正在验证...' : '进入管理台' }}</span>
          </button>
        </el-form>

        <div class="demo-footer">
          <span class="footer-label">默认管理员</span>
          <code>admin</code>
          <span class="footer-sep">/</span>
          <code>admin123</code>
        </div>
      </div>

      <footer class="auth-copyright">
        PawNest 3D · ESP32 MQTT & RBAC Console
      </footer>
    </section>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { loginApi, setToken, type AuthAccess } from '../api'

const emit = defineEmits<{
  (e: 'success', access: AuthAccess): void
}>()

const activeView = ref<'hero' | 'diagram'>('hero')
const form = reactive({
  username: 'admin',
  password: ''
})
const loading = ref(false)

function fillDemo() {
  form.username = 'admin'
  form.password = 'admin123'
}

async function onSubmit() {
  if (!form.username.trim() || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await loginApi(form.username.trim(), form.password)
    if (res.token) setToken(res.token)
    ElMessage.success(`欢迎回来，${res.user.display_name || res.user.username}`)
    emit('success', res)
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: minmax(0, 1.38fr) minmax(420px, 0.92fr);
  background: #f6f1e9;
  color: #2b241e;
  font-family: 'PingFang SC', 'Microsoft YaHei', system-ui, -apple-system, sans-serif;
}

/* ---------- 左侧产品视觉展示区 ---------- */
.showcase {
  position: relative;
  overflow: hidden;
  background:
    radial-gradient(circle at 20% 20%, rgba(255, 250, 240, 0.85), transparent 55%),
    linear-gradient(155deg, #f3ebdf 0%, #e9dfd0 100%);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 20px;
  padding: 28px 32px;
}

.showcase.is-diagram {
  background: #f7f3ec;
}

.showcase-stage {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.showcase-img {
  width: 100%;
  height: auto;
  max-height: calc(100vh - 200px);
  object-fit: contain;
  border-radius: 18px;
  box-shadow:
    0 20px 44px rgba(74, 58, 42, 0.14),
    0 2px 8px rgba(74, 58, 42, 0.06);
  background: #f7f3ec;
  transition: opacity 0.25s ease;
}

.showcase-top,
.showcase-bottom {
  position: relative;
  z-index: 2;
}

.showcase-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.oled-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  border-radius: 999px;
  background: rgba(20, 24, 31, 0.88);
  border: 1px solid rgba(255, 255, 255, 0.14);
  backdrop-filter: blur(10px);
  color: #f8fafc;
  font-size: 12px;
  letter-spacing: 0.2px;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.18);
}

.oled-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #4ade80;
  box-shadow: 0 0 8px rgba(74, 222, 128, 0.8);
}

.oled-label {
  color: #cbd5e1;
}

.oled-sep {
  color: rgba(255, 255, 255, 0.28);
}

.oled-val {
  font-weight: 600;
  color: #f8fafc;
}

.oled-val.cyan {
  color: #7dd3fc;
}

.view-switch {
  display: inline-flex;
  padding: 4px;
  border-radius: 999px;
  background: rgba(251, 248, 243, 0.82);
  border: 1px solid rgba(166, 132, 94, 0.25);
  backdrop-filter: blur(10px);
}

.switch-btn {
  border: none;
  background: transparent;
  color: #5c5148;
  font-size: 12px;
  font-weight: 500;
  padding: 6px 14px;
  border-radius: 999px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.switch-btn.active {
  background: #2b241e;
  color: #fbf8f3;
  box-shadow: 0 2px 8px rgba(43, 36, 30, 0.2);
}

.feature-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
}

.feat-chip {
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12px;
  color: #4a3f35;
  background: rgba(255, 252, 247, 0.9);
  border: 1px solid rgba(166, 132, 94, 0.26);
  box-shadow: 0 2px 6px rgba(74, 58, 42, 0.04);
}

.showcase-note {
  margin: 0;
  font-size: 13px;
  color: #6b5d50;
}

/* ---------- 右侧登录面板 ---------- */
.auth-pane {
  position: relative;
  background:
    radial-gradient(circle at 85% 12%, rgba(245, 185, 113, 0.16), transparent 42%),
    radial-gradient(circle at 12% 90%, rgba(240, 108, 130, 0.08), transparent 40%),
    #fbf8f3;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 36px;
  border-left: 1px solid rgba(166, 132, 94, 0.18);
}

.auth-card {
  width: 100%;
  max-width: 396px;
  padding: 34px 32px 30px;
  border-radius: 24px;
  background: #ffffff;
  border: 1px solid rgba(200, 168, 130, 0.28);
  box-shadow:
    0 20px 50px rgba(92, 72, 50, 0.08),
    0 2px 6px rgba(92, 72, 50, 0.04);
}

.brand-header {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 24px;
}

.paw-badge {
  width: 48px;
  height: 48px;
  border-radius: 15px;
  background: linear-gradient(145deg, #fff1f3, #ffe2e7);
  border: 1px solid rgba(240, 108, 130, 0.28);
  color: #f06c82;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 6px 18px rgba(240, 108, 130, 0.16);
}

.brand-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.3px;
  color: #2b241e;
  display: flex;
  align-items: center;
  gap: 8px;
}

.brand-tag {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  background: #f5ece0;
  color: #8f6b47;
  border: 1px solid rgba(166, 132, 94, 0.28);
}

.brand-sub {
  margin: 3px 0 0;
  font-size: 12.5px;
  color: #7b6f63;
}

.welcome-block {
  margin-bottom: 22px;
}

.welcome-block h2 {
  margin: 0 0 6px;
  font-size: 19px;
  font-weight: 600;
  color: #2b241e;
}

.welcome-block p {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  color: #7b6f63;
}

.login-form :deep(.el-form-item) {
  margin-bottom: 18px;
}

.login-form :deep(.el-form-item__label) {
  color: #4a3f35;
  font-weight: 500;
  font-size: 13px;
  padding-bottom: 6px;
}

.login-form :deep(.el-input__wrapper) {
  border-radius: 12px;
  background: #faf7f2;
  box-shadow: 0 0 0 1px #e6dccd inset;
  transition: all 0.2s ease;
}

.login-form :deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px #c8a882 inset;
}

.login-form :deep(.el-input__wrapper.is-focus) {
  background: #ffffff;
  box-shadow:
    0 0 0 1.5px #a6845e inset,
    0 0 0 4px rgba(245, 185, 113, 0.2);
}

.form-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 2px 0 20px;
  font-size: 12px;
}

.meta-tip {
  color: #8c7e70;
}

.fill-btn {
  border: none;
  background: none;
  padding: 0;
  color: #a66c44;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.fill-btn:hover {
  color: #f06c82;
  text-decoration: underline;
}

.submit-btn {
  width: 100%;
  height: 46px;
  border: none;
  border-radius: 12px;
  background: linear-gradient(135deg, #3a3027 0%, #241d17 100%);
  color: #fffaf3;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.4px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  box-shadow: 0 10px 24px rgba(43, 36, 30, 0.22);
  transition: transform 0.15s ease, box-shadow 0.2s ease, opacity 0.2s ease;
}

.submit-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow:
    0 14px 28px rgba(43, 36, 30, 0.26),
    0 0 0 3px rgba(245, 185, 113, 0.22);
}

.submit-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.spinner {
  width: 15px;
  height: 15px;
  border: 2px solid rgba(255, 255, 255, 0.35);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.demo-footer {
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px dashed #e6dccd;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 12px;
  color: #7b6f63;
}

.demo-footer code {
  padding: 2px 8px;
  border-radius: 6px;
  background: #f5eee4;
  color: #4a3f35;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.footer-sep {
  color: #c2b5a6;
}

.auth-copyright {
  margin-top: 22px;
  font-size: 12px;
  color: #9b8e80;
}

@media (max-width: 980px) {
  .login-shell {
    grid-template-columns: 1fr;
  }
  .showcase {
    min-height: 300px;
  }
  .auth-pane {
    border-left: none;
    border-top: 1px solid rgba(166, 132, 94, 0.18);
    padding: 28px 20px;
  }
}
</style>
