<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>账号管理</span>
        <div>
          <el-button size="small" @click="loadAll">刷新</el-button>
          <el-button type="primary" size="small" @click="openCreate">新建账号</el-button>
        </div>
      </div>
    </template>

    <el-table :data="users" v-loading="loading" empty-text="暂无账号">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="username" label="用户名" min-width="120" />
      <el-table-column prop="display_name" label="显示名称" min-width="120" />
      <el-table-column label="角色" min-width="180">
        <template #default="{ row }">
          <el-tag v-for="rc in row.role_codes" :key="rc" size="small" style="margin-right: 4px">
            {{ rc }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.enabled ? 'success' : 'danger'" size="small">
            {{ row.enabled ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="160">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openEdit(row)">编辑</el-button>
          <el-popconfirm title="确定删除该账号吗？" @confirm="onDelete(row.id)">
            <template #reference>
              <el-button link type="danger" size="small">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑账号' : '新建账号'" width="460px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="!!editingId" placeholder="例如 operator01" />
        </el-form-item>
        <el-form-item label="显示名称">
          <el-input v-model="form.display_name" placeholder="例如 张三" />
        </el-form-item>
        <el-form-item :label="editingId ? '重置密码' : '密码'">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            :placeholder="editingId ? '留空表示不修改' : '请输入初始密码'"
          />
        </el-form-item>
        <el-form-item label="分配角色">
          <el-select v-model="form.role_ids" multiple placeholder="选择角色" style="width: 100%">
            <el-option v-for="r in roles" :key="r.id" :label="`${r.name} (${r.code})`" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用状态">
          <el-switch v-model="form.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="onSave">保存</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createUser,
  deleteUser,
  fetchRoles,
  fetchUsers,
  updateUser,
  type RoleItem,
  type UserItem
} from '../api'

const users = ref<UserItem[]>([])
const roles = ref<RoleItem[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  username: '',
  display_name: '',
  password: '',
  enabled: true,
  role_ids: [] as number[]
})

async function loadAll() {
  loading.value = true
  try {
    const [u, r] = await Promise.all([fetchUsers(), fetchRoles()])
    users.value = u
    roles.value = r
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '加载账号失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.username = ''
  form.display_name = ''
  form.password = ''
  form.enabled = true
  form.role_ids = []
  dialogVisible.value = true
}

function openEdit(row: UserItem) {
  editingId.value = row.id
  form.username = row.username
  form.display_name = row.display_name
  form.password = ''
  form.enabled = row.enabled
  form.role_ids = [...(row.role_ids || [])]
  dialogVisible.value = true
}

async function onSave() {
  if (!editingId.value && (!form.username.trim() || !form.password)) {
    ElMessage.warning('新建账号需填写用户名与密码')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await updateUser(editingId.value, {
        display_name: form.display_name,
        enabled: form.enabled,
        password: form.password || undefined,
        role_ids: form.role_ids
      })
      ElMessage.success('账号已更新')
    } else {
      await createUser({
        username: form.username.trim(),
        password: form.password,
        display_name: form.display_name || form.username.trim(),
        enabled: form.enabled,
        role_ids: form.role_ids
      })
      ElMessage.success('账号已创建')
    }
    dialogVisible.value = false
    await loadAll()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

async function onDelete(id: number) {
  try {
    await deleteUser(id)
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
</style>
