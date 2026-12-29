<template>
  <LoginView v-if="!access" @success="onLoginSuccess" />

  <div v-else class="shell">
    <!-- 暖奶油原木风侧边栏 -->
    <aside class="sidebar">
      <div class="sidebar-brand">
        <div class="paw-badge" aria-hidden="true">
          <svg viewBox="0 0 64 64" width="20" height="20" fill="currentColor">
            <circle cx="17" cy="24" r="6.5" />
            <circle cx="29" cy="14" r="6.5" />
            <circle cx="43" cy="17" r="6.5" />
            <circle cx="51" cy="29" r="5.5" />
            <path d="M33 27c-9.5 0-17 7.6-17 15.2 0 5.4 4.2 8.8 9.2 8.8 2.8 0 5.3-1.1 7.8-1.1s5 1.1 7.8 1.1c5 0 9.2-3.4 9.2-8.8C50 34.6 42.5 27 33 27z" />
          </svg>
        </div>
        <div class="brand-text">
          <div class="brand-name">PawNest 3D</div>
          <div class="brand-sub">Maker Edition</div>
        </div>
      </div>

      <div class="menu-section-label">工作空间</div>

      <el-menu
        :default-active="activePath"
        class="sidebar-menu"
        @select="onSelectMenu"
      >
        <template v-for="menu in access.menus" :key="menu.id">
          <el-sub-menu v-if="menu.children && menu.children.length > 0" :index="menu.path || menu.code">
            <template #title>
              <el-icon><component :is="resolveIcon(menu.icon)" /></el-icon>
              <span>{{ menu.name }}</span>
            </template>
            <el-menu-item
              v-for="child in menu.children"
              :key="child.id"
              :index="child.path || child.code"
            >
              <el-icon><component :is="resolveIcon(child.icon)" /></el-icon>
              <span>{{ child.name }}</span>
            </el-menu-item>
          </el-sub-menu>

          <el-menu-item v-else :index="menu.path || menu.code">
            <el-icon><component :is="resolveIcon(menu.icon)" /></el-icon>
            <span>{{ menu.name }}</span>
          </el-menu-item>
        </template>
      </el-menu>

      <!-- 底部迷你设备预览卡 -->
      <div class="sidebar-footer-card">
        <img src="/assets/pawnest-hero.jpg" alt="PawNest 3D" class="mini-thumb" />
        <div class="mini-meta">
          <div class="mini-title">ESP32 Cassette</div>
          <div class="mini-status">
            <span class="mini-dot" :class="{ on: health?.mqtt }"></span>
            {{ health?.mqtt ? 'MQTT 已连接' : 'MQTT 重连中' }}
          </div>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <div class="main-area">
      <header class="topbar">
        <div class="topbar-left">
          <div class="page-title">{{ activeTitle }}</div>
          <span class="page-crumb">PawNest 3D / {{ activeTitle }}</span>
        </div>

        <div class="topbar-right">
          <div class="oled-status-bar">
            <span class="oled-item">
              <span class="status-dot" :class="health?.db ? 'ok' : 'err'"></span>
              DB
            </span>
            <span class="oled-divider"></span>
            <span class="oled-item">
              <span class="status-dot" :class="health?.mqtt ? 'ok' : 'warn'"></span>
              MQTT
            </span>
            <span class="oled-divider"></span>
            <span class="oled-item">
              <span class="status-dot" :class="wsConnected ? 'ok' : 'muted'"></span>
              WS
            </span>
          </div>

          <div class="user-pill">
            <div class="user-avatar">
              {{ (access.user.display_name || access.user.username || 'A').slice(0, 1).toUpperCase() }}
            </div>
            <div class="user-meta">
              <span class="user-name">{{ access.user.display_name || access.user.username }}</span>
              <span class="user-role">{{ access.user.role_codes?.join(' / ') || 'member' }}</span>
            </div>
          </div>

          <el-button size="small" plain @click="onLogout">退出</el-button>
        </div>
      </header>

      <main class="content">
        <!-- 监控总览 -->
        <template v-if="activePath === '/dashboard'">
          <!-- 产品氛围欢迎条 -->
          <div class="hero-strip">
            <div class="hero-strip-left">
              <div class="hero-eyebrow">多设备云边协同 · {{ selectedDeviceId || '等待设备接入' }}</div>
              <h2>欢迎回到 PawNest 3D 控制台</h2>
              <p>支持多台设备自动发现接入，实时汇聚各猫窝光照遥测、在线心跳与 IoT 控制回执。</p>
            </div>
            <div class="hero-strip-right">
              <div class="hero-oled">
                <div class="hero-oled-row">
                  <span class="hero-oled-label">光照度</span>
                  <span class="hero-oled-val">{{ selectedDevice?.last_payload?.light_pct ?? '--' }}%</span>
                </div>
                <div class="hero-oled-row">
                  <span class="hero-oled-label">状态</span>
                  <span class="hero-oled-val cyan">
                    <template v-if="selectedDevice?.last_payload?.is_dark === true">暗光</template>
                    <template v-else-if="selectedDevice?.last_payload?.is_dark === false">明亮</template>
                    <template v-else>待机</template>
                  </span>
                </div>
              </div>
              <img src="/assets/pawnest-hero.jpg" alt="PawNest 3D" class="hero-strip-img" />
            </div>
          </div>

          <!-- KPI 卡片 -->
          <el-row :gutter="16" class="mb16">
            <el-col :span="6">
              <div class="kpi-card">
                <div class="kpi-icon wood">
                  <el-icon><Cpu /></el-icon>
                </div>
                <div>
                  <div class="kpi-label">设备总数</div>
                  <div class="kpi-value">{{ devices.length }}</div>
                </div>
              </div>
            </el-col>
            <el-col :span="6">
              <div class="kpi-card">
                <div class="kpi-icon green">
                  <el-icon><CircleCheck /></el-icon>
                </div>
                <div>
                  <div class="kpi-label">在线设备</div>
                  <div class="kpi-value text-green">{{ onlineCount }}</div>
                </div>
              </div>
            </el-col>
            <el-col :span="6">
              <div class="kpi-card">
                <div class="kpi-icon amber">
                  <el-icon><Sunny /></el-icon>
                </div>
                <div>
                  <div class="kpi-label">当前光照度</div>
                  <div class="kpi-value">{{ selectedDevice?.last_payload?.light_pct ?? '--' }}<span class="kpi-unit">%</span></div>
                </div>
              </div>
            </el-col>
            <el-col :span="6">
              <div class="kpi-card">
                <div class="kpi-icon paw">
                  <el-icon><Moon /></el-icon>
                </div>
                <div>
                  <div class="kpi-label">当前环境</div>
                  <div class="kpi-value" style="font-size: 22px">
                    <template v-if="selectedDevice?.last_payload?.is_dark === true">暗光</template>
                    <template v-else-if="selectedDevice?.last_payload?.is_dark === false">明亮</template>
                    <template v-else>--</template>
                  </div>
                </div>
              </div>
            </el-col>
          </el-row>

          <el-row :gutter="16">
            <el-col :span="9">
              <el-card shadow="never">
                <template #header>
                  <div class="card-head">
                    <span>设备列表</span>
                    <el-button size="small" text @click="refreshDevices">刷新</el-button>
                  </div>
                </template>
                <el-table :data="devices" highlight-current-row empty-text="等待 ESP32 设备上报..." @row-click="onSelectDevice">
                  <el-table-column prop="device_id" label="设备 ID" min-width="130" />
                  <el-table-column label="状态" width="76">
                    <template #default="{ row }">
                      <el-tag :type="row.online ? 'success' : 'info'" size="small" effect="light">
                        {{ row.online ? '在线' : '离线' }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column label="光照" width="70">
                    <template #default="{ row }">{{ row.last_payload?.light_pct ?? '--' }}%</template>
                  </el-table-column>
                  <el-table-column label="上报" min-width="86">
                    <template #default="{ row }">{{ formatTime(row.last_seen_at) }}</template>
                  </el-table-column>
                </el-table>
              </el-card>
            </el-col>
            <el-col :span="15">
              <el-card shadow="never">
                <template #header>
                  <div class="card-head">
                    <span>实时光照曲线 · {{ selectedDeviceId || '未选择设备' }}</span>
                    <span class="subtle-pill">每 2 秒采样</span>
                  </div>
                </template>
                <TelemetryChart :points="telemetry" />
              </el-card>
            </el-col>
          </el-row>
        </template>

        <!-- 设备管理 -->
        <template v-else-if="activePath === '/devices'">
          <el-card shadow="never">
            <template #header>
              <div class="card-head">
                <span>设备台账</span>
                <el-button size="small" @click="refreshDevices">刷新</el-button>
              </div>
            </template>
            <el-table :data="devices" empty-text="暂无设备上报">
              <el-table-column prop="device_id" label="设备 ID" min-width="150" />
              <el-table-column prop="device_type" label="类型" width="120" />
              <el-table-column label="在线状态" width="100">
                <template #default="{ row }">
                  <el-tag :type="row.online ? 'success' : 'info'" size="small">
                    {{ row.online ? '在线' : '离线' }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column label="光照度" width="100">
                <template #default="{ row }">{{ row.last_payload?.light_pct ?? '--' }}%</template>
              </el-table-column>
              <el-table-column label="AO 原始值" width="100">
                <template #default="{ row }">{{ row.last_payload?.ao ?? '--' }}</template>
              </el-table-column>
              <el-table-column label="LED" width="90">
                <template #default="{ row }">
                  <el-tag v-if="row.last_payload?.led_on === true" type="warning" size="small">开启</el-tag>
                  <el-tag v-else-if="row.last_payload?.led_on === false" type="info" size="small">关闭</el-tag>
                  <span v-else>--</span>
                </template>
              </el-table-column>
              <el-table-column label="上报间隔" width="100">
                <template #default="{ row }">
                  {{ row.last_payload?.interval_ms ? `${row.last_payload.interval_ms} ms` : '--' }}
                </template>
              </el-table-column>
              <el-table-column label="最后上报" min-width="120">
                <template #default="{ row }">{{ formatTime(row.last_seen_at) }}</template>
              </el-table-column>
            </el-table>
          </el-card>
        </template>

        <!-- IoT 控制 -->
        <template v-else-if="activePath === '/control'">
          <el-row :gutter="16">
            <el-col :span="10">
              <el-card shadow="never">
                <template #header>
                  <div class="card-head">
                    <span>IoT 控制指令下发</span>
                    <span class="subtle-pill">device/{{ selectedDeviceId || '...' }}/cmd</span>
                  </div>
                </template>
                <el-form label-position="top">
                  <el-form-item label="目标设备">
                    <el-select
                      v-model="selectedDeviceId"
                      filterable
                      allow-create
                      default-first-option
                      placeholder="选择或输入设备 ID"
                      style="width: 100%"
                      @change="refreshDevices"
                    >
                      <el-option
                        v-for="d in devices"
                        :key="d.device_id"
                        :label="`${d.device_id}${d.online ? ' (在线)' : ' (离线)'}`"
                        :value="d.device_id"
                      />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="快捷指令">
                    <div class="preset-btns">
                      <el-button size="small" @click="applyPreset({ cmd: 'led', state: 'on' })">开灯</el-button>
                      <el-button size="small" @click="applyPreset({ cmd: 'led', state: 'off' })">关灯</el-button>
                      <el-button size="small" @click="applyPreset({ cmd: 'set_interval', ms: 2000 })">采样 2s</el-button>
                      <el-button size="small" @click="applyPreset({ cmd: 'status' })">读取状态</el-button>
                    </div>
                  </el-form-item>
                  <el-form-item label="JSON 指令载荷">
                    <el-input v-model="cmdText" type="textarea" :rows="5" />
                  </el-form-item>
                  <el-button
                    type="primary"
                    size="large"
                    style="width: 100%"
                    :disabled="!hasPerm('device:control')"
                    :loading="sending"
                    @click="onSendCommand"
                  >
                    立即下发指令
                  </el-button>
                </el-form>
              </el-card>
            </el-col>
            <el-col :span="14">
              <el-card shadow="never">
                <template #header>
                  <div class="card-head">
                    <span>指令与 ACK 回执记录</span>
                    <el-button size="small" text @click="refreshDevices">刷新</el-button>
                  </div>
                </template>
                <el-table :data="commands" empty-text="暂无控制记录" max-height="390">
                  <el-table-column prop="id" label="ID" width="56" />
                  <el-table-column prop="topic" label="Topic" min-width="150" />
                  <el-table-column label="载荷" min-width="140">
                    <template #default="{ row }">
                      <code class="mono">{{ JSON.stringify(row.payload) }}</code>
                    </template>
                  </el-table-column>
                  <el-table-column label="状态" width="84">
                    <template #default="{ row }">
                      <el-tag
                        :type="row.status === 'acked' ? 'success' : row.status === 'sent' ? 'warning' : 'danger'"
                        size="small"
                      >
                        {{ row.status }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column label="回执 / 错误" min-width="135">
                    <template #default="{ row }">
                      <span v-if="row.error_msg" class="text-red">{{ row.error_msg }}</span>
                      <code v-else-if="row.ack_payload" class="mono">
                        {{ row.ack_payload.msg || JSON.stringify(row.ack_payload) }}
                      </code>
                      <span v-else class="text-muted">--</span>
                    </template>
                  </el-table-column>
                  <el-table-column label="时间" width="86">
                    <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
                  </el-table-column>
                </el-table>
              </el-card>
            </el-col>
          </el-row>
        </template>

        <!-- 系统管理 -->
        <UsersView v-else-if="activePath === '/system/users'" />
        <RolesView v-else-if="activePath === '/system/roles'" @access-changed="reloadAccess" />
        <MenusView v-else-if="activePath === '/system/menus'" @access-changed="reloadAccess" />

        <el-card v-else shadow="never">
          <el-empty :description="`自定义动态菜单页：${activeTitle} (${activePath})`" />
        </el-card>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  buildWsUrl,
  fetchCommands,
  fetchDevices,
  fetchHealth,
  fetchMe,
  fetchTelemetry,
  getToken,
  sendCommand,
  setToken,
  setUnauthorizedHandler,
  type AuthAccess,
  type CommandRecord,
  type DeviceItem,
  type HealthStatus,
  type MenuItem,
  type TelemetryPoint
} from './api'
import TelemetryChart from './components/TelemetryChart.vue'
import LoginView from './views/LoginView.vue'
import UsersView from './views/UsersView.vue'
import RolesView from './views/RolesView.vue'
import MenusView from './views/MenusView.vue'

const access = ref<AuthAccess | null>(null)
const activePath = ref('/dashboard')

const health = ref<HealthStatus | null>(null)
const devices = ref<DeviceItem[]>([])
const selectedDeviceId = ref<string>('')
const telemetry = ref<TelemetryPoint[]>([])
const commands = ref<CommandRecord[]>([])
const cmdText = ref('{\n  "cmd": "led",\n  "state": "on"\n}')
const sending = ref(false)
const wsConnected = ref(false)

let ws: WebSocket | null = null
let reconnectTimer: number | null = null
let healthTimer: number | null = null

const onlineCount = computed(() => devices.value.filter((d) => d.online).length)
const selectedDevice = computed(() =>
  devices.value.find((d) => d.device_id === selectedDeviceId.value) ?? null
)

function flattenMenus(list: MenuItem[]): MenuItem[] {
  const res: MenuItem[] = []
  for (const m of list) {
    res.push(m)
    if (m.children?.length) res.push(...flattenMenus(m.children))
  }
  return res
}

const activeTitle = computed(() => {
  if (!access.value) return ''
  const hit = flattenMenus(access.value.menus).find((m) => (m.path || m.code) === activePath.value)
  return hit?.name || '管理平台'
})

function hasPerm(perm: string): boolean {
  if (!access.value) return false
  if (access.value.user.role_codes?.includes('admin')) return true
  return access.value.permissions?.includes(perm) ?? false
}

function resolveIcon(name: string): string {
  return name || 'Menu'
}

function formatTime(iso: string | null): string {
  if (!iso) return '--'
  return new Date(iso).toLocaleTimeString('zh-CN', { hour12: false })
}

function applyPreset(obj: Record<string, unknown>) {
  cmdText.value = JSON.stringify(obj, null, 2)
}

function pickDefaultMenu(menus: MenuItem[]): string {
  for (const m of menus) {
    if (m.children?.length) return m.children[0].path || m.children[0].code
    return m.path || m.code
  }
  return '/dashboard'
}

function onSelectMenu(path: string) {
  activePath.value = path
  window.location.hash = path
  if (path === '/dashboard' || path === '/devices' || path === '/control') {
    refreshDevices()
  }
}

async function loadHealth() {
  try {
    health.value = await fetchHealth()
  } catch {
    health.value = { ok: false, db: false, mqtt: false, ws_clients: 0, time: '' }
  }
}

async function refreshDevices() {
  if (!access.value || !hasPerm('device:read')) return
  try {
    devices.value = await fetchDevices()
    if (!selectedDeviceId.value && devices.value.length > 0) {
      const firstOnline = devices.value.find((d) => d.online)
      selectedDeviceId.value = (firstOnline ?? devices.value[0]).device_id
    }
    if (selectedDeviceId.value) {
      const [pts, cmds] = await Promise.all([
        fetchTelemetry(selectedDeviceId.value, 120),
        fetchCommands(selectedDeviceId.value, 30)
      ])
      telemetry.value = pts
      commands.value = cmds
    }
  } catch {
    // ignore transient error
  }
}

async function onSelectDevice(row: DeviceItem) {
  selectedDeviceId.value = row.device_id
  await refreshDevices()
}

async function onSendCommand() {
  if (!selectedDeviceId.value.trim()) {
    ElMessage.warning('请填写目标设备 ID')
    return
  }
  let parsed: Record<string, unknown>
  try {
    parsed = JSON.parse(cmdText.value)
  } catch {
    ElMessage.error('指令载荷必须是合法的 JSON')
    return
  }
  sending.value = true
  try {
    const rec = await sendCommand(selectedDeviceId.value.trim(), parsed)
    ElMessage.success(`指令已发送 (#${rec.id})`)
    await refreshDevices()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error_msg || err?.response?.data?.error || '指令发送失败')
  } finally {
    sending.value = false
  }
}

function connectWS() {
  if (!access.value || !getToken()) return
  closeWS()
  try {
    ws = new WebSocket(buildWsUrl())
  } catch {
    scheduleReconnect()
    return
  }
  ws.onopen = () => {
    wsConnected.value = true
  }
  ws.onclose = () => {
    wsConnected.value = false
    scheduleReconnect()
  }
  ws.onerror = () => {
    wsConnected.value = false
  }
  ws.onmessage = (event) => {
    try {
      const msg = JSON.parse(event.data)
      if (msg.type === 'telemetry') {
        const pt = msg.data as TelemetryPoint
        const existing = devices.value.find((d) => d.device_id === pt.device_id)
        if (existing) {
          existing.online = true
          existing.last_seen_at = pt.time
          existing.last_payload = pt.raw_payload
        } else {
          refreshDevices()
        }
        if (pt.device_id === selectedDeviceId.value) {
          telemetry.value.push(pt)
          if (telemetry.value.length > 120) telemetry.value.shift()
        }
      } else if (msg.type === 'command' || msg.type === 'command_ack') {
        const rec = msg.data as CommandRecord
        if (rec.device_id === selectedDeviceId.value) {
          const idx = commands.value.findIndex((c) => c.id === rec.id)
          if (idx >= 0) {
            commands.value[idx] = rec
          } else {
            commands.value.unshift(rec)
            if (commands.value.length > 30) commands.value.pop()
          }
        }
      } else if (msg.type === 'devices_updated') {
        refreshDevices()
      }
    } catch {
      // ignore malformed
    }
  }
}

function closeWS() {
  if (reconnectTimer !== null) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  ws?.close()
  ws = null
  wsConnected.value = false
}

function scheduleReconnect() {
  if (!access.value || reconnectTimer !== null) return
  reconnectTimer = window.setTimeout(() => {
    reconnectTimer = null
    connectWS()
  }, 3000)
}

async function onLoginSuccess(res: AuthAccess) {
  access.value = res
  activePath.value = pickDefaultMenu(res.menus)
  window.location.hash = activePath.value
  await Promise.all([loadHealth(), refreshDevices()])
  connectWS()
}

async function reloadAccess() {
  try {
    const res = await fetchMe()
    access.value = res
  } catch {
    // ignore
  }
}

function onLogout() {
  setToken('')
  access.value = null
  closeWS()
  devices.value = []
  telemetry.value = []
  commands.value = []
}

onMounted(async () => {
  setUnauthorizedHandler(() => {
    access.value = null
    closeWS()
  })
  await loadHealth()
  healthTimer = window.setInterval(loadHealth, 10000)

  if (getToken()) {
    try {
      const res = await fetchMe()
      access.value = res
      const hash = window.location.hash.replace(/^#/, '')
      const allowedPaths = flattenMenus(res.menus).map((m) => m.path || m.code)
      activePath.value = allowedPaths.includes(hash) ? hash : pickDefaultMenu(res.menus)
      await refreshDevices()
      connectWS()
    } catch {
      setToken('')
    }
  }
})

onBeforeUnmount(() => {
  closeWS()
  if (healthTimer !== null) clearInterval(healthTimer)
})
</script>

<style scoped>
.shell {
  min-height: 100vh;
  display: flex;
  background:
    radial-gradient(circle at 92% 4%, rgba(245, 185, 113, 0.12), transparent 36%),
    var(--pn-bg);
}

/* ---------- 暖奶油侧边栏 ---------- */
.sidebar {
  width: 236px;
  background: var(--pn-sidebar);
  border-right: 1px solid var(--pn-border);
  display: flex;
  flex-direction: column;
  padding: 18px 14px 16px;
  flex-shrink: 0;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 4px 8px 18px;
  border-bottom: 1px solid #efe7da;
}

.paw-badge {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: linear-gradient(145deg, #fff1f3, #ffe2e7);
  border: 1px solid rgba(240, 108, 130, 0.28);
  color: var(--pn-paw);
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 12px rgba(240, 108, 130, 0.15);
}

.brand-name {
  font-size: 16px;
  font-weight: 700;
  color: var(--pn-text);
  line-height: 1.2;
}

.brand-sub {
  font-size: 11px;
  color: var(--pn-wood);
  font-weight: 500;
  margin-top: 2px;
}

.menu-section-label {
  font-size: 11px;
  font-weight: 600;
  color: var(--pn-text-muted);
  padding: 16px 12px 6px;
  letter-spacing: 0.6px;
}

.sidebar-menu {
  border-right: none;
  background: transparent;
  flex: 1;
}

.sidebar-menu :deep(.el-menu-item),
.sidebar-menu :deep(.el-sub-menu__title) {
  height: 42px;
  line-height: 42px;
  border-radius: 12px;
  margin-bottom: 4px;
  color: #5c5148;
  font-size: 13.5px;
  font-weight: 500;
}

.sidebar-menu :deep(.el-menu-item:hover),
.sidebar-menu :deep(.el-sub-menu__title:hover) {
  background: #f1e9dc;
  color: var(--pn-text);
}

.sidebar-menu :deep(.el-menu-item.is-active) {
  background: linear-gradient(135deg, #3a3027 0%, #241d17 100%);
  color: #fffaf3;
  box-shadow: 0 6px 16px rgba(43, 36, 30, 0.18);
}

.sidebar-menu :deep(.el-menu--inline) {
  background: transparent;
  padding-left: 8px;
}

.sidebar-footer-card {
  margin-top: 12px;
  padding: 10px;
  border-radius: 14px;
  background: #ffffff;
  border: 1px solid var(--pn-border);
  display: flex;
  align-items: center;
  gap: 10px;
  box-shadow: 0 4px 14px rgba(92, 72, 50, 0.05);
}

.mini-thumb {
  width: 44px;
  height: 36px;
  border-radius: 8px;
  object-fit: cover;
  flex-shrink: 0;
}

.mini-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--pn-text);
}

.mini-status {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--pn-text-secondary);
  margin-top: 2px;
}

.mini-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #d97706;
}

.mini-dot.on {
  background: #16a34a;
  box-shadow: 0 0 6px rgba(22, 163, 74, 0.55);
}

/* ---------- 顶栏 ---------- */
.main-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.topbar {
  height: 64px;
  padding: 0 24px;
  background: rgba(255, 253, 249, 0.84);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--pn-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: sticky;
  top: 0;
  z-index: 10;
}

.page-title {
  font-size: 17px;
  font-weight: 700;
  color: var(--pn-text);
}

.page-crumb {
  font-size: 11.5px;
  color: var(--pn-text-muted);
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.oled-status-bar {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 6px 14px;
  border-radius: 999px;
  background: var(--pn-oled);
  color: #e2e8f0;
  font-size: 11.5px;
  font-weight: 500;
}

.oled-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.oled-divider {
  width: 1px;
  height: 11px;
  background: rgba(255, 255, 255, 0.16);
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}

.status-dot.ok {
  background: #4ade80;
  box-shadow: 0 0 6px rgba(74, 222, 128, 0.7);
}
.status-dot.warn {
  background: #fbbf24;
}
.status-dot.err {
  background: #f87171;
}
.status-dot.muted {
  background: #94a3b8;
}

.user-pill {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 12px 4px 4px;
  border-radius: 999px;
  background: #fff;
  border: 1px solid var(--pn-border);
}

.user-avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: linear-gradient(145deg, #f5e5d0, #e6cdb0);
  color: #5c4328;
  font-size: 12px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}

.user-meta {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
}

.user-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--pn-text);
}

.user-role {
  font-size: 10.5px;
  color: var(--pn-text-muted);
}

/* ---------- 内容区域 ---------- */
.content {
  padding: 20px 24px 36px;
}

.hero-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 20px 24px;
  margin-bottom: 16px;
  border-radius: 20px;
  background: linear-gradient(125deg, #fffdf9 0%, #f5ecdf 58%, #f1e3d0 100%);
  border: 1px solid var(--pn-border);
  box-shadow: 0 10px 28px rgba(92, 72, 50, 0.05);
  overflow: hidden;
}

.hero-eyebrow {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 999px;
  background: #fff;
  border: 1px solid rgba(166, 132, 94, 0.25);
  font-size: 11px;
  font-weight: 600;
  color: #8f6b47;
  margin-bottom: 8px;
}

.hero-strip h2 {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 700;
  color: var(--pn-text);
}

.hero-strip p {
  margin: 0;
  font-size: 13px;
  color: var(--pn-text-secondary);
}

.hero-strip-right {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-shrink: 0;
}

.hero-oled {
  padding: 10px 14px;
  border-radius: 14px;
  background: var(--pn-oled);
  color: #f8fafc;
  min-width: 120px;
  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.16);
}

.hero-oled-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  font-size: 12px;
  padding: 2px 0;
}

.hero-oled-label {
  color: #94a3b8;
}

.hero-oled-val {
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.hero-oled-val.cyan {
  color: var(--pn-cyan);
}

.hero-strip-img {
  width: 148px;
  height: 84px;
  border-radius: 12px;
  object-fit: cover;
  border: 1px solid rgba(255, 255, 255, 0.7);
  box-shadow: 0 8px 20px rgba(74, 58, 42, 0.14);
}

/* KPI 卡片 */
.kpi-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px 20px;
  border-radius: 18px;
  background: #ffffff;
  border: 1px solid var(--pn-border);
  box-shadow: 0 8px 24px rgba(92, 72, 50, 0.045);
  transition: transform 0.15s ease;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-icon {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  flex-shrink: 0;
}

.kpi-icon.wood {
  background: #f5ece0;
  color: #8f6b47;
}
.kpi-icon.green {
  background: var(--pn-green-soft);
  color: var(--pn-green);
}
.kpi-icon.amber {
  background: var(--pn-amber-soft);
  color: var(--pn-amber);
}
.kpi-icon.paw {
  background: var(--pn-paw-soft);
  color: var(--pn-paw);
}

.kpi-label {
  color: var(--pn-text-secondary);
  font-size: 12.5px;
  margin-bottom: 4px;
}

.kpi-value {
  font-size: 26px;
  font-weight: 700;
  color: var(--pn-text);
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}

.kpi-unit {
  font-size: 14px;
  font-weight: 500;
  color: var(--pn-text-muted);
  margin-left: 2px;
}

.subtle-pill {
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--pn-surface-soft);
  border: 1px solid var(--pn-border);
  color: var(--pn-text-secondary);
  font-size: 11.5px;
  font-weight: 500;
}

.card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.mb16 {
  margin-bottom: 16px;
}

.text-green {
  color: var(--pn-green);
}

.text-red {
  color: #dc2626;
  font-size: 12px;
}

.text-muted {
  color: var(--pn-text-muted);
}

.preset-btns {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}
</style>
