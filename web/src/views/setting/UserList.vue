<template>
  <PageContainer>
    <PageHeader title="人员管理">
      <template #actions>
        <el-button type="primary" @click="openDialog()">
          <el-icon style="margin-right:4px"><Plus /></el-icon>添加人员
        </el-button>
      </template>
    </PageHeader>

    <div class="filter-bar">
      <el-input
        v-model="keyword"
        placeholder="搜索用户名 / 姓名 / 电话..."
        :prefix-icon="Search"
        clearable
        class="filter-input"
        @change="handleFilter"
      />
    </div>

    <DataTable
      :data="list"
      :loading="loading"
      :total="total"
      v-model:page="page"
      v-model:page-size="pageSize"
      empty-text="暂无人员"
      @row-click="(row: any) => openDialog(row)"
      @page-change="fetchList"
    >
      <template #columns>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="real_name" label="姓名" width="100">
          <template #default="{ row }"><span style="font-weight:500">{{ row.real_name }}</span></template>
        </el-table-column>
        <el-table-column label="角色" width="100">
          <template #default="{ row }">
            <el-tag size="small" effect="light">{{ USER_ROLE[row.role] || row.role }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="phone" label="电话" width="140" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'danger'" size="small" effect="light">
              {{ row.is_active ? '正常' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="170" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click.stop="openDialog(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click.stop="handleDelete(row)">停用</el-button>
            <el-button type="danger" link size="small" @click.stop="handleForceDelete(row)" style="color:#dc2626">删除</el-button>
          </template>
        </el-table-column>
      </template>

      <template #mobileCard="{ row }">
        <div class="mobile-card-top">
          <span class="mobile-card-name">{{ row.real_name }}</span>
          <el-tag :type="row.is_active ? 'success' : 'danger'" size="small" effect="light">
            {{ row.is_active ? '正常' : '停用' }}
          </el-tag>
        </div>
        <div class="mobile-card-row">
          <span>{{ row.username }}</span>
          <span>{{ USER_ROLE[row.role] || row.role }}</span>
        </div>
        <div class="mobile-card-row"><span>{{ row.phone || '-' }}</span></div>
        <div class="mobile-card-actions" @click.stop>
          <el-button size="small" type="primary" @click="openDialog(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">停用</el-button>
          <el-button size="small" type="danger" @click="handleForceDelete(row)" style="color:#dc2626;border-color:#dc2626">删除</el-button>
        </div>
      </template>
    </DataTable>

    <!-- Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑人员' : '添加人员'"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="密码" :prop="isEdit ? '' : 'password'">
          <el-input v-model="form.password" type="password" show-password :placeholder="isEdit ? '留空则不修改' : '请输入密码'" />
        </el-form-item>
        <el-form-item label="姓名" prop="real_name"><el-input v-model="form.real_name" /></el-form-item>
        <el-form-item label="角色" prop="role">
          <el-select v-model="form.role" style="width:100%">
            <el-option v-for="(label, val) in USER_ROLE" :key="val" :label="label" :value="val" />
          </el-select>
        </el-form-item>
        <el-form-item label="电话"><el-input v-model="form.phone" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'
import { getUserList, createUser, updateUser, deleteUser, forceDeleteUser, type User } from '@/api/user'
import { USER_ROLE } from '@/utils/constants'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
import DataTable from '@/components/DataTable.vue'

const list = ref<User[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const keyword = ref('')

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref()
const editId = ref<number>()

const form = reactive<Partial<User>>({ username: '', password: '', real_name: '', role: 'worker', phone: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur', min: 6 }],
  real_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  role: [{ required: true, message: '请选择角色', trigger: 'change' }],
}

function handleFilter() {
  page.value = 1
  fetchList()
}

// 请求序号：丢弃过期响应
let fetchSeq = 0

async function fetchList() {
  const seq = ++fetchSeq
  loading.value = true
  try {
    const res = await getUserList({ page: page.value, page_size: pageSize.value, keyword: keyword.value })
    if (seq !== fetchSeq) return
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

function openDialog(row?: User) {
  if (row) {
    isEdit.value = true; editId.value = row.id
    Object.assign(form, { username: row.username, real_name: row.real_name, role: row.role, phone: row.phone, password: '' })
  } else {
    isEdit.value = false; editId.value = undefined; resetForm()
  }
  dialogVisible.value = true
}

function resetForm() {
  formRef.value?.resetFields()
  Object.assign(form, { username: '', password: '', real_name: '', role: 'worker', phone: '' })
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    if (isEdit.value && editId.value) {
      await updateUser(editId.value, { ...form })
      ElMessage.success('更新成功')
    } else {
      await createUser({ ...form } as User)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally { submitting.value = false }
}

async function handleDelete(row: User) {
  await ElMessageBox.confirm(`确定要停用用户「${row.real_name}」吗？`, '确认停用', { type: 'warning' }).catch(() => null)
  try {
    await deleteUser(row.id!)
    if (list.value.length === 1 && page.value > 1) page.value--
    ElMessage.success('已停用')
    await fetchList()
  } catch { /* 错误提示由拦截器处理 */ }
}

async function handleForceDelete(row: User) {
  await ElMessageBox.confirm(
    `确定要永久删除用户「${row.real_name}」吗？此操作不可恢复！`,
    '确认永久删除',
    { type: 'error', confirmButtonText: '永久删除', cancelButtonText: '取消' }
  ).catch(() => null)
  try {
    await forceDeleteUser(row.id!)
    if (list.value.length === 1 && page.value > 1) page.value--
    ElMessage.success('已永久删除')
    await fetchList()
  } catch { /* 错误提示由拦截器处理 */ }
}

onMounted(fetchList)
</script>

<style scoped>
.filter-bar { margin-bottom: var(--spacing-lg); }
.filter-input { max-width: 360px; }

.mobile-card-top { display: flex; align-items: center; justify-content: space-between; margin-bottom: var(--spacing-sm); }
.mobile-card-name { font-size: var(--font-size-md); font-weight: var(--font-weight-semibold); color: var(--color-text-primary); }
.mobile-card-row { display: flex; gap: var(--spacing-lg); font-size: var(--font-size-sm); color: var(--color-text-secondary); padding: 2px 0; }
.mobile-card-actions { display: flex; justify-content: flex-end; gap: var(--spacing-sm); margin-top: var(--spacing-md); padding-top: var(--spacing-md); border-top: 1px solid var(--color-border-light); }

@media (max-width: 768px) {
  .mobile-card-actions { flex-direction: column; }
  .mobile-card-actions .el-button { width: 100%; margin-left: 0 !important; }
}
</style>
