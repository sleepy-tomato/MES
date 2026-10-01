<template>
  <PageContainer>
    <PageHeader title="订单管理">
      <template #actions>
        <el-button v-if="userStore.userInfo?.role !== 'worker'" type="primary" @click="$router.push('/orders/new')">
          <el-icon style="margin-right:4px"><Plus /></el-icon>
          新建订单
        </el-button>
      </template>
    </PageHeader>

    <!-- Filters -->
    <div class="filter-bar">
      <el-input
        v-model="filters.keyword"
        placeholder="搜索订单号 / 产品名..."
        :prefix-icon="Search"
        clearable
        class="filter-input"
        @change="handleFilter"
      />
      <el-select
        v-model="filters.customer_id"
        placeholder="全部客户"
        clearable
        filterable
        class="filter-select"
        style="min-width: 140px"
        @change="handleFilter"
      >
        <el-option v-for="cu in customerOptions" :key="cu.id" :label="cu.name" :value="cu.id" />
      </el-select>
      <el-select
        v-model="filters.status"
        placeholder="全部状态"
        clearable
        class="filter-select"
        @change="handleFilter"
      >
        <el-option-group v-for="g in ORDER_STATUS_OPTIONS" :key="g.group" :label="g.group">
          <el-option v-for="opt in g.items" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-option-group>
      </el-select>
    </div>

    <!-- Data Table -->
    <DataTable
      :data="list"
      :loading="loading"
      :total="total"
      v-model:page="page"
      v-model:page-size="pageSize"
      :empty-text="hasFilter ? '当前筛选条件下暂无订单，可调整筛选条件或清空筛选' : '暂无订单'"
      @row-click="(row: any) => $router.push(`/orders/${row.id}`)"
      @page-change="fetchList"
    >
      <!-- Desktop columns -->
      <template #columns>
        <el-table-column prop="order_no" label="订单号" width="150">
          <template #default="{ row }">
            <span style="font-family:var(--font-family-mono); font-weight:500">{{ row.order_no }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="product_name" label="产品名称" show-overflow-tooltip>
          <template #default="{ row }">
            <span>{{ row.product_name }}</span>
            <el-tag v-if="row.is_rush" type="danger" size="small" effect="dark" style="margin-left:6px">加急</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="客户" width="150">
          <template #default="{ row }">{{ row.customer?.name || '-' }}</template>
        </el-table-column>
        <el-table-column label="类型" width="90">
          <template #default="{ row }">
            <el-tag size="small" effect="light" :type="row.print_type === 'digital' ? '' : 'warning'">
              {{ row.print_type === 'digital' ? '数码' : '丝印' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="160">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.current_status)" size="small" effect="light">
              {{ orderStatusText(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click.stop="$router.push(`/orders/${row.id}`)">详情</el-button>
            <el-button v-if="userStore.userInfo?.role === 'boss'" type="danger" link size="small" @click.stop="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </template>

      <!-- Mobile card -->
      <template #mobileCard="{ row }">
        <div class="mobile-card-top">
          <el-tag :type="statusTagType(row.current_status)" size="small" effect="light">
            {{ orderStatusText(row) }}
          </el-tag>
          <span class="mobile-card-no">{{ row.order_no }}</span>
        </div>
        <div class="mobile-card-title">
          {{ row.product_name }}
          <el-tag v-if="row.is_rush" type="danger" size="small" effect="dark" style="margin-left:6px">加急</el-tag>
        </div>
        <div class="mobile-card-row">
          <span>{{ row.customer?.name || '-' }}</span>
          <span>{{ row.print_type === 'digital' ? '数码' : '丝印' }}</span>
        </div>
        <div class="mobile-card-actions" @click.stop>
          <el-button size="small" @click="$router.push(`/orders/${row.id}`)">详情</el-button>
          <el-button v-if="userStore.userInfo?.role === 'boss'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </div>
      </template>
    </DataTable>

    <!-- FAB: New Order (mobile) -->
    <FloatingActionButton v-if="userStore.userInfo?.role !== 'worker'" :visible="isMobile" @click="$router.push('/orders/new')">
      <el-icon :size="24"><Plus /></el-icon>
    </FloatingActionButton>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'
import { getOrderList, deleteOrder } from '@/api/order'
import { getCustomerAll } from '@/api/customer'
import { ORDER_STATUS_OPTIONS, orderStatusText, statusOptionParams } from '@/utils/constants'
import { useDevice } from '@/composables/useDevice'
import { useUserStore } from '@/pinia/user'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
import DataTable from '@/components/DataTable.vue'
import FloatingActionButton from '@/components/FloatingActionButton.vue'

const { isMobile } = useDevice()
const userStore = useUserStore()
const route = useRoute()

const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)

const filters = reactive<any>({ keyword: '', status: '', customer_id: '' })
const hasFilter = computed(() => !!(filters.keyword || filters.status || filters.customer_id))

const customerOptions = ref<any[]>([])

const statusTagType = (s: string) => {
  if (s === 'created' || s === 'shipped') return 'info'
  if (s === 'customer_review') return 'warning'
  if (s === 'customer_approved' || s === 'production_done' || s === 'transfer_done' || s === 'quality_done' || s === 'cutting_completed') return 'success'
  return ''
}

function handleFilter() {
  page.value = 1
  fetchList()
}

// 请求序号：快速切换筛选时丢弃过期响应，防止旧结果覆盖新结果
let fetchSeq = 0

async function fetchList() {
  const seq = ++fetchSeq
  loading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.status) {
      // 组合选项（分化已完成/出货已完单 × 裁剪分支）拆成 status + need_cutting
      const sp = statusOptionParams(filters.status)
      params.status = sp.status
      if (sp.need_cutting !== undefined) params.need_cutting = sp.need_cutting
    }
    if (filters.customer_id) params.customer_id = filters.customer_id
    const res = await getOrderList(params)
    if (seq !== fetchSeq) return
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

async function handleDelete(row: any) {
  // 已完单订单含结算依据，删除前额外警示
  const tip = row.current_status === 'shipped'
    ? `订单「${row.order_no}」已出货完单，删除将同时清除图稿、线稿和打样记录，不可恢复。确定删除吗？`
    : `确定要删除订单「${row.order_no}」吗？`
  const confirmed = await ElMessageBox.confirm(tip, '确认删除', {
    type: 'warning',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  }).then(() => true).catch(() => false)
  if (!confirmed) return
  try {
    await deleteOrder(row.id)
    // 删的是当前页最后一条且不在第一页时，回退一页，避免停留在空页
    if (list.value.length === 1 && page.value > 1) page.value--
    ElMessage.success('已删除')
    await fetchList()
  } catch { /* 错误提示由拦截器处理 */ }
}

async function fetchCustomers() {
  try {
    // 全量轻量接口：修复分页上限导致下拉只有最新 10 家客户的问题
    const res = await getCustomerAll()
    customerOptions.value = (res.data as any[]) || []
  } catch { /* 下拉为空不影响列表 */ }
}

onMounted(() => {
  // 支持从客户统计等页面带 customer_id 跳转进来
  const qid = route.query.customer_id
  if (qid) {
    filters.customer_id = Number(qid)
  }
  fetchCustomers()
  fetchList()
})
</script>

<style scoped>
.filter-bar {
  display: flex;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-lg);
  flex-wrap: wrap;
}

.filter-input {
  flex: 1;
  min-width: 200px;
  max-width: 320px;
}

.filter-select {
  width: 150px;
}

/* ── Mobile ── */
@media (max-width: 768px) {
  .filter-input { max-width: none; }
  .filter-select { width: 100%; }
  .mobile-card-actions { flex-direction: column; }
  .mobile-card-actions .el-button { width: 100%; margin-left: 0 !important; }
}

/* Mobile card styles */
.mobile-card-top {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  margin-bottom: var(--spacing-sm);
}

.mobile-card-no {
  font-family: var(--font-family-mono);
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-sm);
  color: var(--color-primary);
  margin-left: auto;
}

.mobile-card-title {
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin-bottom: var(--spacing-sm);
}

.mobile-card-row {
  display: flex;
  justify-content: space-between;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.mobile-card-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--spacing-sm);
  margin-top: var(--spacing-md);
  padding-top: var(--spacing-md);
  border-top: 1px solid var(--color-border-light);
}
</style>
