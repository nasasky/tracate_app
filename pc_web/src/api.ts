import axios from 'axios'

const TOKEN_KEY = 'esp32mq_token'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token: string) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

export interface HealthStatus {
  ok: boolean
  db: boolean
  mqtt: boolean
  ws_clients: number
  time: string
}

export interface LightPayload {
  ao?: number
  light_pct?: number
  is_dark?: boolean
  do?: number
  led_on?: boolean
  interval_ms?: number
  [key: string]: unknown
}

export interface DeviceItem {
  device_id: string
  name: string
  device_type: string
  online: boolean
  last_seen_at: string | null
  last_payload: LightPayload | null
  created_at: string
  updated_at: string
}

export interface TelemetryPoint {
  time: string
  device_id: string
  ao: number | null
  light_pct: number | null
  is_dark: boolean | null
  do?: number | null
  raw_payload: LightPayload
}

export interface CommandRecord {
  id: number
  device_id: string
  topic: string
  payload: Record<string, unknown>
  status: string
  error_msg: string
  ack_payload?: Record<string, unknown>
  acked_at?: string | null
  created_at: string
}

export interface UserItem {
  id: number
  username: string
  display_name: string
  enabled: boolean
  role_ids: number[]
  role_codes: string[]
  created_at: string
  updated_at: string
}

export interface RoleItem {
  id: number
  code: string
  name: string
  description: string
  permissions: string[]
  menu_ids: number[]
  created_at: string
}

export interface MenuItem {
  id: number
  parent_id: number
  code: string
  name: string
  path: string
  icon: string
  sort_order: number
  permission: string
  visible: boolean
  children?: MenuItem[]
}

export interface PermissionDef {
  code: string
  label: string
  group: string
}

export interface AuthAccess {
  token?: string
  user: UserItem
  permissions: string[]
  menus: MenuItem[]
}

let onUnauthorized: (() => void) | null = null
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

const http = axios.create({
  baseURL: '/api/v1',
  timeout: 8000
})

http.interceptors.request.use((cfg) => {
  const token = getToken()
  if (token) {
    cfg.headers = cfg.headers || {}
    cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})

http.interceptors.response.use(
  (resp) => resp,
  (err) => {
    if (err?.response?.status === 401 && !err?.config?.url?.includes('/auth/login')) {
      setToken('')
      onUnauthorized?.()
    }
    return Promise.reject(err)
  }
)

export async function loginApi(username: string, password: string): Promise<AuthAccess> {
  const { data } = await http.post<AuthAccess>('/auth/login', { username, password })
  return data
}

export async function fetchMe(): Promise<AuthAccess> {
  const { data } = await http.get<AuthAccess>('/auth/me')
  return data
}

export async function fetchPermissions(): Promise<PermissionDef[]> {
  const { data } = await http.get<{ items: PermissionDef[] }>('/permissions')
  return data.items ?? []
}

export async function fetchHealth(): Promise<HealthStatus> {
  const { data } = await http.get<HealthStatus>('/health')
  return data
}

export async function fetchDevices(): Promise<DeviceItem[]> {
  const { data } = await http.get<{ items: DeviceItem[] }>('/devices')
  return data.items ?? []
}

export async function fetchTelemetry(deviceId: string, limit = 120): Promise<TelemetryPoint[]> {
  const { data } = await http.get<{ items: TelemetryPoint[] }>(`/devices/${encodeURIComponent(deviceId)}/telemetry`, {
    params: { limit }
  })
  return data.items ?? []
}

export async function fetchCommands(deviceId: string, limit = 30): Promise<CommandRecord[]> {
  const { data } = await http.get<{ items: CommandRecord[] }>(`/devices/${encodeURIComponent(deviceId)}/commands`, {
    params: { limit }
  })
  return data.items ?? []
}

export async function sendCommand(deviceId: string, payload: Record<string, unknown>): Promise<CommandRecord> {
  const { data } = await http.post<CommandRecord>(`/devices/${encodeURIComponent(deviceId)}/commands`, { payload })
  return data
}

// Users
export async function fetchUsers(): Promise<UserItem[]> {
  const { data } = await http.get<{ items: UserItem[] }>('/users')
  return data.items ?? []
}

export async function createUser(payload: {
  username: string
  password: string
  display_name: string
  enabled: boolean
  role_ids: number[]
}) {
  return (await http.post('/users', payload)).data
}

export async function updateUser(
  id: number,
  payload: { display_name: string; enabled: boolean; password?: string; role_ids: number[] }
) {
  return (await http.put(`/users/${id}`, payload)).data
}

export async function deleteUser(id: number) {
  return (await http.delete(`/users/${id}`)).data
}

// Roles
export async function fetchRoles(): Promise<RoleItem[]> {
  const { data } = await http.get<{ items: RoleItem[] }>('/roles')
  return data.items ?? []
}

export async function createRole(payload: { code: string; name: string; description: string }) {
  return (await http.post('/roles', payload)).data
}

export async function updateRole(id: number, payload: { name: string; description: string }) {
  return (await http.put(`/roles/${id}`, payload)).data
}

export async function updateRoleGrants(id: number, payload: { permissions: string[]; menu_ids: number[] }) {
  return (await http.put(`/roles/${id}/grants`, payload)).data
}

export async function deleteRole(id: number) {
  return (await http.delete(`/roles/${id}`)).data
}

// Menus
export async function fetchMenus(): Promise<{ items: MenuItem[]; tree: MenuItem[] }> {
  const { data } = await http.get<{ items: MenuItem[]; tree: MenuItem[] }>('/menus')
  return { items: data.items ?? [], tree: data.tree ?? [] }
}

export async function createMenu(payload: Partial<MenuItem>) {
  return (await http.post('/menus', payload)).data
}

export async function updateMenu(id: number, payload: Partial<MenuItem>) {
  return (await http.put(`/menus/${id}`, payload)).data
}

export async function deleteMenu(id: number) {
  return (await http.delete(`/menus/${id}`)).data
}

export function buildWsUrl(): string {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const token = encodeURIComponent(getToken())
  return `${proto}//${window.location.host}/api/v1/ws?token=${token}`
}
