<template>
  <PageContainer>
    <PageHeader title="我的确认" subtitle="需要你确认推进的订单" />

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
      <el-select v-model="filters.customer_id" placeholder="全部客户" clearable filterable class="filter-select" @change="handleFilter">
        <el-option v-for="cu in customerOptions" :key="cu.id" :label="cu.name" :value="cu.id" />
      </el-select>
      <el-select v-model="filters.status" placeholder="全部状态" clearable class="filter-select" @change="handleFilter">
        <el-option-group v-for="g in ORDER_STATUS_OPTIONS" :key="g.group" :label="g.group">
          <el-option v-for="opt in g.items" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-option-group>
      </el-select>
      <el-select v-model="filters.print_type" placeholder="全部类型" clearable class="filter-select" @change="handleFilter">
        <el-option v-for="(label, val) in PRINT_TYPE" :key="val" :label="label" :value="val" />
      </el-select>
    </div>

    <DataTable
      :data="list"
      :loading="loading"
      :total="total"
      v-model:page="page"
      v-model:page-size="pageSize"
      :empty-text="hasFilter ? '当前筛选条件下暂无订单，可调整筛选条件或清空筛选' : '暂无待确认订单'"
      @row-click="(row: any) => $router.push(`/orders/${row.id}`)"
      @page-change="fetchList"
    >
      <template #columns>
        <el-table-column prop="order_no" label="订单号" width="150">
          <template #default="{ row }">
            <span style="font-family:var(--font-family-mono); font-weight:500">{{ row.order_no }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="product_name" label="产品名称" show-overflow-tooltip />
        <el-table-column label="客户" width="140">
          <template #default="{ row }">{{ row.customer?.name || '-' }}</template>
        </el-table-column>
        <el-table-column label="类型" width="80">
          <template #default="{ row }">
            <el-tag size="small" effect="light">{{ row.print_type === 'digital' ? '数码' : '丝印' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="160">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.current_status)" size="small" effect="light">
              {{ orderStatusText(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click.stop="handleConfirm(row)">确认推进</el-button>
            <el-button link size="small" @click.stop="$router.push(`/orders/${row.id}`)">详情</el-button>
          </template>
        </el-table-column>
      </template>

      <template #mobileCard="{ row }">
        <div class="mobile-card-top">
          <el-tag :type="statusTagType(row.current_status)" size="small" effect="light">
            {{ orderStatusText(row) }}
          </el-tag>
          <span class="mobile-card-no">{{ row.order_no }}</span>
        </div>
        <div class="mobile-card-title">{{ row.product_name }}</div>
        <div class="mobile-card-row">
          <span>{{ row.customer?.name || '-' }}</span>
          <span>{{ row.print_type === 'digital' ? '数码' : '丝印' }}</span>
        </div>
        <div class="mobile-card-actions" @click.stop>
          <el-button size="small" type="primary" @click="handleConfirm(row)">确认推进</el-button>
          <el-button size="small" @click="$router.push(`/orders/${row.id}`)">详情</el-button>
        </div>
      </template>
    </DataTable>

    <!-- Confirm Dialog -->
    <ConfirmDialog
      :visible="confirmDialogVisible"
      :title="confirmDialogTitle"
      :order-no="confirmOrder?.order_no"
      :loading="confirming"
      :show-approve-form="isApproveForm"
      :show-approve-reject="confirmOrder?.current_status === 'customer_review' && !isApproveForm"
      :show-confirm="confirmOrder?.current_status !== 'customer_review'"
      :upload-url="`/api/orders/${confirmOrder?.id}/sample-image`"
      @update:visible="confirmDialogVisible = $event"
      @approve="doConfirm('approve')"
      @reject="doConfirm('reject')"
      @confirm="doConfirm()"
      @approve-params="doApproveWithParams"
    >
      <el-input
        v-if="confirmOrder?.current_status !== 'customer_review'"
        v-model="confirmRemark"
        type="textarea"
        :rows="2"
        placeholder="备注（可选）"
      />
    </ConfirmDialog>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { getMyConfirmations, confirmOrder as apiConfirmOrder } from '@/api/order'
import { getCustomerAll } from '@/api/customer'
import { ORDER_STATUS_OPTIONS, orderStatusText, statusOptionParams, PRINT_TYPE } from '@/utils/constants'
import type { ApproveForm } from '@/components/ConfirmDialog.vue'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
import DataTable from '@/components/DataTable.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'

const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)

const filters = reactive({ keyword: '', customer_id: '' as number | '', status: '', print_type: '' })
const hasFilter = computed(() => !!(filters.keyword || filters.customer_id || filters.status || filters.print_type))

const customerOptions = ref<any[]>([])

const confirmDialogVisible = ref(false)
const confirming = ref(false)
const confirmOrder = ref<any>(null)
const confirmRemark = ref('')

const confirmDialogTitle = computed(() =>
  confirmOrder.value?.current_status === 'customer_review' ? '客户审查' : '确认推进'
)

// 数码订单客户审核中：显示审批表单（上传确认样品图 + 打样参数）
const isApproveForm = computed(() =>
  confirmOrder.value?.current_status === 'customer_review' && confirmOrder.value?.print_type === 'digital'
)

function statusTagType(s: string) {
  if (s === 'created' || s === 'shipped') return 'info'
  if (s === 'customer_review') return 'warning'
  return ''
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
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.customer_id) params.customer_id = filters.customer_id
    if (filters.status) {
      // 组合选项（分化已完成/出货已完单 × 裁剪分支）拆成 status + need_cutting
      const sp = statusOptionParams(filters.status)
      params.status = sp.status
      if (sp.need_cutting !== undefined) params.need_cutting = sp.need_cutting
    }
    if (filters.print_type) params.print_type = filters.print_type
    const res = await getMyConfirmations(params)
    if (seq !== fetchSeq) return
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

function handleConfirm(row: any) {
  confirmOrder.value = row
  confirmRemark.value = ''
  confirmDialogVisible.value = true
}

async function doConfirm(action?: string) {
  confirming.value = true
  try {
    await apiConfirmOrder(confirmOrder.value.id, action, confirmRemark.value || undefined)
    ElMessage.success('确认成功')
    confirmDialogVisible.value = false
    await fetchList()
  } catch { /* ignore */ }
  finally { confirming.value = false }
}

// 审核通过：携带确认样品图 + 机器/温度/转速/加压参数
async function doApproveWithParams(form: ApproveForm) {
  confirming.value = true
  try {
    await apiConfirmOrder(confirmOrder.value.id, 'approve', undefined, {
      machine: form.machine,
      temperature: form.temperature,
      speed: form.speed,
      pressure: form.pressure,
      confirmImage: form.image,
    })
    ElMessage.success('审核通过')
    confirmDialogVisible.value = false
    await fetchList()
  } catch { /* ignore */ } finally { confirming.value = false }
}

async function fetchCustomerOptions() {
  try {
    const res = await getCustomerAll()
    customerOptions.value = (res.data as any[]) || []
  } catch { /* 下拉为空不影响列表 */ }
}

onMounted(() => {
  fetchList()
  fetchCustomerOptions()
})
</script>

<style scoped>
.filter-bar {
  display: flex;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-lg);
  flex-wrap: wrap;
}
.filter-input { flex: 1; min-width: 200px; max-width: 320px; }
.filter-select { width: 150px; }

@media (max-width: 768px) {
  .filter-input { max-width: none; }
  .filter-select { width: 100%; }
  .mobile-card-actions { flex-direction: column; }
  .mobile-card-actions .el-button { width: 100%; margin-left: 0 !important; min-height: 40px; }
}

.mobile-card-top { display: flex; align-items: center; gap: var(--spacing-sm); margin-bottom: var(--spacing-sm); }
.mobile-card-no { font-family: var(--font-family-mono); font-weight: var(--font-weight-semibold); font-size: var(--font-size-sm); color: var(--color-primary); margin-left: auto; }
.mobile-card-title { font-size: var(--font-size-md); font-weight: var(--font-weight-semibold); color: var(--color-text-primary); margin-bottom: var(--spacing-sm); }
.mobile-card-row { display: flex; justify-content: space-between; font-size: var(--font-size-sm); color: var(--color-text-secondary); }
.mobile-card-actions { display: flex; justify-content: flex-end; gap: var(--spacing-sm); margin-top: var(--spacing-md); padding-top: var(--spacing-md); border-top: 1px solid var(--color-border-light); }
</style>
