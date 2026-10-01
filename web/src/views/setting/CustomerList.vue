<template>
  <PageContainer>
    <PageHeader title="客户管理">
      <template #actions>
        <el-button type="primary" @click="openDialog()">
          <el-icon style="margin-right:4px"><Plus /></el-icon>添加客户
        </el-button>
      </template>
    </PageHeader>

    <div class="filter-bar">
      <el-input
        v-model="keyword"
        placeholder="搜索客户名称 / 联系人 / 电话..."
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
      empty-text="暂无客户"
      @row-click="(row: any) => openDialog(row)"
      @page-change="fetchList"
    >
      <template #columns>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" label="客户名称">
          <template #default="{ row }">
            <span style="font-weight:500">{{ row.name }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="contact" label="联系人" width="120" />
        <el-table-column prop="phone" label="电话" width="140" />
        <el-table-column prop="notes" label="备注" show-overflow-tooltip />
        <el-table-column label="订单统计" width="150">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click.stop="goOrders(row)" class="stat-btn">
              {{ row.order_count || 0 }} 单 · 完单 {{ row.shipped_count || 0 }}
            </el-button>
          </template>
        </el-table-column>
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
        </div>
        <div class="mobile-card-row">
          <span>{{ row.contact || '-' }}</span>
          <span>{{ row.phone || '-' }}</span>
        </div>
        <div class="mobile-card-row stat-row">
          <span>订单 {{ row.order_count || 0 }}</span>
          <span>已完单 {{ row.shipped_count || 0 }}</span>
          <el-button link type="primary" size="small" @click.stop="goOrders(row)">查看订单</el-button>
        </div>
        <div v-if="row.notes" class="mobile-card-note">{{ row.notes }}</div>
        <div class="mobile-card-actions" @click.stop>
          <el-button size="small" type="primary" @click="openDialog(row)">编辑</el-button>
          <el-button v-if="userStore.userInfo?.role === 'boss'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </div>
      </template>
    </DataTable>

    <!-- Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑客户' : '添加客户'"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="客户名称" prop="name"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="联系人"><el-input v-model="form.contact" /></el-form-item>
        <el-form-item label="电话"><el-input v-model="form.phone" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="form.notes" type="textarea" :rows="2" /></el-form-item>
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
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'
import { useUserStore } from '@/pinia/user'
import { getCustomerList, createCustomer, updateCustomer, deleteCustomer, type Customer } from '@/api/customer'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
import DataTable from '@/components/DataTable.vue'

const router = useRouter()
const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const keyword = ref('')

const userStore = useUserStore()

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref()
const editId = ref<number>()

const form = reactive<Customer>({ name: '', contact: '', phone: '', notes: '' })
const rules = { name: [{ required: true, message: '请输入客户名称', trigger: 'blur' }] }

function handleFilter() {
  page.value = 1
  fetchList()
}

// 查看该客户的全部订单（跳转订单列表并自动带上客户筛选）
function goOrders(row: any) {
  router.push({ path: '/orders', query: { customer_id: row.id } })
}

// 请求序号：丢弃过期响应
let fetchSeq = 0

async function fetchList() {
  const seq = ++fetchSeq
  loading.value = true
  try {
    const res = await getCustomerList({ page: page.value, page_size: pageSize.value, keyword: keyword.value })
    if (seq !== fetchSeq) return
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

function openDialog(row?: Customer) {
  if (row) { isEdit.value = true; editId.value = row.id; Object.assign(form, row) }
  else { isEdit.value = false; editId.value = undefined; resetForm() }
  dialogVisible.value = true
}

function resetForm() {
  formRef.value?.resetFields()
  Object.assign(form, { name: '', contact: '', phone: '', notes: '' })
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    if (isEdit.value && editId.value) {
      await updateCustomer(editId.value, { ...form })
      ElMessage.success('更新成功')
    } else {
      await createCustomer({ ...form })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally { submitting.value = false }
}

async function handleDelete(row: Customer) {
  await ElMessageBox.confirm(`确定要删除客户「${row.name}」吗？`, '确认删除', { type: 'warning' }).catch(() => null)
  try {
    await deleteCustomer(row.id!)
    if (list.value.length === 1 && page.value > 1) page.value--
    ElMessage.success('已删除')
    await fetchList()
  } catch { /* 错误提示由拦截器处理 */ }
}

onMounted(fetchList)
</script>

<style scoped>
.filter-bar { margin-bottom: var(--spacing-lg); }
.filter-input { max-width: 360px; }

.mobile-card-top { margin-bottom: var(--spacing-sm); }
.stat-btn { font-family: var(--font-family-mono); }
.stat-row { align-items: center; }
.mobile-card-name { font-size: var(--font-size-md); font-weight: var(--font-weight-semibold); color: var(--color-text-primary); }
.mobile-card-row { display: flex; gap: var(--spacing-lg); font-size: var(--font-size-sm); color: var(--color-text-secondary); }
.mobile-card-note { font-size: var(--font-size-xs); color: var(--color-text-tertiary); margin-top: var(--spacing-xs); }
.mobile-card-actions { display: flex; justify-content: flex-end; gap: var(--spacing-sm); margin-top: var(--spacing-md); padding-top: var(--spacing-md); border-top: 1px solid var(--color-border-light); }

@media (max-width: 768px) {
  .filter-input { max-width: none; }
  .mobile-card-actions { flex-direction: column; }
  .mobile-card-actions .el-button { width: 100%; margin-left: 0 !important; }
}
</style>
