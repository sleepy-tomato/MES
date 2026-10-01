<template>
  <PageContainer>
    <PageHeader title="机器管理">
      <template #actions>
        <el-button type="primary" @click="openDialog()">
          <el-icon style="margin-right:4px"><Plus /></el-icon>添加机器
        </el-button>
      </template>
    </PageHeader>

    <DataTable
      :data="pagedList"
      :loading="loading"
      :total="total"
      v-model:page="page"
      v-model:page-size="pageSize"
      empty-text="暂无机器"
      @row-click="(row: any) => openDialog(row)"
    >
      <template #columns>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" label="机器名称">
          <template #default="{ row }">
            <span style="font-weight:500">{{ row.name }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="model" label="型号" width="140" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small" effect="light">
              {{ row.status === 'active' ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" show-overflow-tooltip />
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click.stop="openDialog(row)">编辑</el-button>
            <el-button v-if="userStore.userInfo?.role === 'boss'" type="danger" link size="small" @click.stop="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </template>

      <template #mobileCard="{ row }">
        <div class="mobile-card-top">
          <span class="mobile-card-name">{{ row.name }}</span>
          <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small" effect="light">
            {{ row.status === 'active' ? '启用' : '停用' }}
          </el-tag>
        </div>
        <div class="mobile-card-row">
          <span>型号：{{ row.model || '-' }}</span>
        </div>
        <div v-if="row.remark" class="mobile-card-note">{{ row.remark }}</div>
        <div class="mobile-card-actions" @click.stop>
          <el-button size="small" type="primary" @click="openDialog(row)">编辑</el-button>
          <el-button v-if="userStore.userInfo?.role === 'boss'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </div>
      </template>
    </DataTable>

    <!-- Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑机器' : '添加机器'"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="机器名称" prop="name">
          <el-input v-model="form.name" placeholder="如：理光1号" />
        </el-form-item>
        <el-form-item label="型号">
          <el-input v-model="form.model" placeholder="如：Ricoh 9200" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch
            :model-value="form.status === 'active'"
            active-text="启用"
            inactive-text="停用"
            @change="form.status = $event ? 'active' : 'inactive'"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="选填" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useUserStore } from '@/pinia/user'
import { getMachines, createMachine, updateMachine, deleteMachine, type Machine } from '@/api/machine'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
import DataTable from '@/components/DataTable.vue'

const list = ref<Machine[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)

const userStore = useUserStore()

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref()
const editId = ref<number>()

const form = reactive<Partial<Machine>>({ name: '', model: '', status: 'active', remark: '' })
const rules = { name: [{ required: true, message: '请输入机器名称', trigger: 'blur' }] }

// 请求序号：丢弃过期响应
let fetchSeq = 0

async function fetchList() {
  const seq = ++fetchSeq
  loading.value = true
  try {
    const res = await getMachines()
    if (seq !== fetchSeq) return
    list.value = res.data as Machine[]
    total.value = list.value.length
    // 删除/停用后当前页可能超出范围，回退到最后一页
    const maxPage = Math.max(1, Math.ceil(list.value.length / pageSize.value))
    if (page.value > maxPage) page.value = maxPage
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

// 接口无分页，前端切片实现真分页
const pagedList = computed(() => {
  const start = (page.value - 1) * pageSize.value
  return list.value.slice(start, start + pageSize.value)
})

function openDialog(row?: Machine) {
  if (row) { isEdit.value = true; editId.value = row.id; Object.assign(form, row) }
  else { isEdit.value = false; editId.value = undefined; resetForm() }
  dialogVisible.value = true
}

function resetForm() {
  formRef.value?.resetFields()
  Object.assign(form, { name: '', model: '', status: 'active', remark: '' })
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    if (isEdit.value && editId.value) {
      await updateMachine(editId.value, { ...form })
      ElMessage.success('更新成功')
    } else {
      await createMachine({ ...form })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally { submitting.value = false }
}

async function handleDelete(row: Machine) {
  await ElMessageBox.confirm(`确定要删除机器「${row.name}」吗？`, '确认删除', { type: 'warning' }).catch(() => null)
  try {
    await deleteMachine(row.id!)
    ElMessage.success('已删除')
    await fetchList()
  } catch { /* 错误提示由拦截器处理 */ }
}

onMounted(fetchList)
</script>

<style scoped>
.mobile-card-top { display: flex; align-items: center; gap: var(--spacing-sm); margin-bottom: var(--spacing-sm); }
.mobile-card-name { font-size: var(--font-size-md); font-weight: var(--font-weight-semibold); color: var(--color-text-primary); }
.mobile-card-row { font-size: var(--font-size-sm); color: var(--color-text-secondary); }
.mobile-card-note { font-size: var(--font-size-xs); color: var(--color-text-tertiary); margin-top: var(--spacing-xs); }
.mobile-card-actions { display: flex; justify-content: flex-end; gap: var(--spacing-sm); margin-top: var(--spacing-md); padding-top: var(--spacing-md); border-top: 1px solid var(--color-border-light); }
@media (max-width: 768px) {
  .mobile-card-actions { flex-direction: column; }
  .mobile-card-actions .el-button { width: 100%; margin-left: 0 !important; }
}
</style>
