<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-head">
        <span>动态菜单管理</span>
        <div>
          <el-button size="small" @click="loadAll">刷新</el-button>
          <el-button type="primary" size="small" @click="openCreate">新建菜单</el-button>
        </div>
      </div>
    </template>

    <el-table :data="menus" v-loading="loading" empty-text="暂无菜单">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column label="菜单名称" min-width="150">
        <template #default="{ row }">
          <span v-if="row.parent_id > 0" class="menu-sub">└ </span>{{ row.name }}
        </template>
      </el-table-column>
      <el-table-column prop="code" label="编码" width="120" />
      <el-table-column prop="path" label="路由路径" min-width="140" />
      <el-table-column prop="icon" label="图标" width="100" />
      <el-table-column prop="permission" label="绑定权限" width="130" />
      <el-table-column prop="sort_order" label="排序" width="70" />
      <el-table-column label="显示" width="80">
        <template #default="{ row }">
          <el-tag :type="row.visible ? 'success' : 'info'" size="small">
            {{ row.visible ? '显示' : '隐藏' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openEdit(row)">编辑</el-button>
          <el-popconfirm title="删除该菜单（及其子菜单）？" @confirm="onDelete(row.id)">
            <template #reference>
              <el-button link type="danger" size="small">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑菜单' : '新建菜单'" width="480px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="父级菜单">
          <el-select v-model="form.parent_id" style="width: 100%">
            <el-option :value="0" label="（顶级菜单）" />
            <el-option v-for="m in rootMenus" :key="m.id" :value="m.id" :label="`${m.name} (${m.code})`" />
          </el-select>
        </el-form-item>
        <el-form-item label="菜单编码">
          <el-input v-model="form.code" placeholder="例如 alarms" />
        </el-form-item>
        <el-form-item label="菜单名称">
          <el-input v-model="form.name" placeholder="例如 告警中心" />
        </el-form-item>
        <el-form-item label="路由路径">
          <el-input v-model="form.path" placeholder="例如 /alarms" />
        </el-form-item>
        <el-form-item label="图标名称">
          <el-input v-model="form.icon" placeholder="Element Plus 图标名，如 Bell" />
        </el-form-item>
        <el-form-item label="绑定权限">
          <el-select v-model="form.permission" clearable placeholder="可选" style="width: 100%">
            <el-option v-for="p in allPerms" :key="p.code" :value="p.code" :label="`${p.label} (${p.code})`" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort_order" :min="0" :max="999" />
        </el-form-item>
        <el-form-item label="是否显示">
          <el-switch v-model="form.visible" />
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createMenu,
  deleteMenu,
  fetchMenus,
  fetchPermissions,
  updateMenu,
  type MenuItem,
  type PermissionDef
} from '../api'

const emit = defineEmits<{
  (e: 'access-changed'): void
}>()

const menus = ref<MenuItem[]>([])
const allPerms = ref<PermissionDef[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  parent_id: 0,
  code: '',
  name: '',
  path: '',
  icon: 'Menu',
  permission: '',
  sort_order: 10,
  visible: true
})

const rootMenus = computed(() => menus.value.filter((m) => m.parent_id === 0 && m.id !== editingId.value))

async function loadAll() {
  loading.value = true
  try {
    const [m, p] = await Promise.all([fetchMenus(), fetchPermissions()])
    menus.value = m.items
    allPerms.value = p
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '加载菜单失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.parent_id = 0
  form.code = ''
  form.name = ''
  form.path = ''
  form.icon = 'Menu'
  form.permission = ''
  form.sort_order = 50
  form.visible = true
  dialogVisible.value = true
}

function openEdit(row: MenuItem) {
  editingId.value = row.id
  form.parent_id = row.parent_id
  form.code = row.code
  form.name = row.name
  form.path = row.path
  form.icon = row.icon
  form.permission = row.permission
  form.sort_order = row.sort_order
  form.visible = row.visible
  dialogVisible.value = true
}

async function onSave() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateMenu(editingId.value, { ...form })
      ElMessage.success('菜单已更新')
    } else {
      await createMenu({ ...form })
      ElMessage.success('菜单已创建')
    }
    dialogVisible.value = false
    await loadAll()
    emit('access-changed')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

async function onDelete(id: number) {
  try {
    await deleteMenu(id)
    ElMessage.success('已删除')
    await loadAll()
    emit('access-changed')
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
.menu-sub {
  color: #94a3b8;
}
</style>
