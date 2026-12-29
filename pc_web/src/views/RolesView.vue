<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>角色与权限管理</span>
        <div>
          <el-button size="small" @click="loadAll">刷新</el-button>
          <el-button type="primary" size="small" @click="openCreate">新建角色</el-button>
        </div>
      </div>
    </template>

    <el-table :data="roles" v-loading="loading" empty-text="暂无角色">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="code" label="角色编码" width="120" />
      <el-table-column prop="name" label="角色名称" width="140" />
      <el-table-column prop="description" label="说明" min-width="180" />
      <el-table-column label="权限点" min-width="220">
        <template #default="{ row }">
          <el-tag v-for="p in row.permissions" :key="p" size="small" type="info" style="margin: 2px 4px 2px 0">
            {{ p }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="210">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openGrant(row)">授权/菜单</el-button>
          <el-button link type="primary" size="small" @click="openEdit(row)">编辑</el-button>
          <el-popconfirm v-if="row.code !== 'admin'" title="确定删除该角色吗？" @confirm="onDelete(row.id)">
            <template #reference>
              <el-button link type="danger" size="small">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="roleDialog" :title="editingId ? '编辑角色' : '新建角色'" width="440px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="编码">
          <el-input v-model="form.code" :disabled="!!editingId" placeholder="例如 auditor" />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="例如 审计员" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="onSaveRole">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="grantDialog" :title="`配置权限与动态菜单 - ${grantRole?.name || ''}`" width="520px">
      <div class="grant-section">
        <div class="grant-title">功能权限</div>
        <el-checkbox-group v-model="grantPerms">
          <div v-for="p in allPerms" :key="p.code" style="margin-bottom: 6px">
            <el-checkbox :value="p.code">
              <strong>{{ p.label }}</strong> <span class="perm-code">({{ p.code }})</span>
            </el-checkbox>
          </div>
        </el-checkbox-group>
      </div>

      <el-divider />

      <div class="grant-section">
        <div class="grant-title">可见菜单</div>
        <el-checkbox-group v-model="grantMenuIds">
          <div v-for="m in allMenus" :key="m.id" style="margin-bottom: 6px">
            <el-checkbox :value="m.id">
              <span v-if="m.parent_id > 0" class="menu-sub">└ </span>
              {{ m.name }} <span class="perm-code">({{ m.path || m.code }})</span>
            </el-checkbox>
          </div>
        </el-checkbox-group>
      </div>

      <template #footer>
        <el-button @click="grantDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="onSaveGrants">保存授权</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createRole,
  deleteRole,
  fetchMenus,
  fetchPermissions,
  fetchRoles,
  updateRole,
  updateRoleGrants,
  type MenuItem,
  type PermissionDef,
  type RoleItem
} from '../api'

const emit = defineEmits<{
  (e: 'access-changed'): void
}>()

const roles = ref<RoleItem[]>([])
const allPerms = ref<PermissionDef[]>([])
const allMenus = ref<MenuItem[]>([])
const loading = ref(false)
const saving = ref(false)

const roleDialog = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ code: '', name: '', description: '' })

const grantDialog = ref(false)
const grantRole = ref<RoleItem | null>(null)
const grantPerms = ref<string[]>([])
const grantMenuIds = ref<number[]>([])

async function loadAll() {
  loading.value = true
  try {
    const [r, p, m] = await Promise.all([fetchRoles(), fetchPermissions(), fetchMenus()])
    roles.value = r
    allPerms.value = p
    allMenus.value = m.items
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '加载角色数据失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.code = ''
  form.name = ''
  form.description = ''
  roleDialog.value = true
}

function openEdit(row: RoleItem) {
  editingId.value = row.id
  form.code = row.code
  form.name = row.name
  form.description = row.description
  roleDialog.value = true
}

async function onSaveRole() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateRole(editingId.value, { name: form.name, description: form.description })
    } else {
      await createRole({ code: form.code.trim(), name: form.name.trim(), description: form.description })
    }
    ElMessage.success('已保存')
    roleDialog.value = false
    await loadAll()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

function openGrant(row: RoleItem) {
  grantRole.value = row
  grantPerms.value = [...(row.permissions || [])]
  grantMenuIds.value = [...(row.menu_ids || [])]
  grantDialog.value = true
}

async function onSaveGrants() {
  if (!grantRole.value) return
  saving.value = true
  try {
    await updateRoleGrants(grantRole.value.id, {
      permissions: grantPerms.value,
      menu_ids: grantMenuIds.value
    })
    ElMessage.success('授权已保存')
    grantDialog.value = false
    await loadAll()
    emit('access-changed')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '保存授权失败')
  } finally {
    saving.value = false
  }
}

async function onDelete(id: number) {
  try {
    await deleteRole(id)
    ElMessage.success('已删除')
    await loadAll()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '删除失败')
  }
}

onMounted(loadAll)
</script>

<style scoped>
.card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.grant-title {
  font-weight: 600;
  margin-bottom: 10px;
  color: #101828;
}
.perm-code {
  color: #64748b;
  font-size: 12px;
}
.menu-sub {
  color: #94a3b8;
}
</style>
