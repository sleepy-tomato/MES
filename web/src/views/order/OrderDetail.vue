<template>
  <PageContainer>
    <!-- Back navigation -->
    <div class="detail-back">
      <el-button link @click="$router.push('/orders')">
        <el-icon><ArrowLeft /></el-icon>返回订单列表
      </el-button>
    </div>

    <div v-loading="loading">
      <!-- Header Card -->
      <div class="detail-header">
        <div class="detail-header-left">
          <h2 class="detail-order-no">{{ order.order_no }}</h2>
          <div class="detail-tags">
            <el-tag :type="statusTagType(order.current_status)" size="large" effect="light">
              {{ ORDER_STATUS[order.current_status] || order.current_status }}
            </el-tag>
            <el-tag v-if="order.is_rush" type="danger" size="large" effect="dark">加急</el-tag>
            <el-tag size="large" effect="plain">
              {{ PRINT_TYPE[order.print_type] || order.print_type }}
            </el-tag>
            <el-tag v-if="order.order_type" size="large" effect="plain" type="warning">
              {{ ORDER_TYPE[order.order_type] || order.order_type }}
            </el-tag>
          </div>
        </div>
        <div class="detail-header-actions">
          <el-button v-if="canConfirm" type="primary" @click="openConfirmDialog">确认推进</el-button>
          <el-button v-if="canRollback" type="warning" plain @click="doRollback">退回上一步</el-button>
          <el-button v-if="!isWorker" @click="$router.push(`/orders/${order.id}/edit`)">编辑</el-button>
          <el-button v-if="!isWorker" @click="$router.push(`/orders/new?copy=${order.id}`)">复制新建</el-button>
          <el-button v-if="!isWorker" @click="downloadShipping">生成发货单</el-button>
          <el-button v-if="isBoss" type="danger" plain @click="handleDelete">删除</el-button>
        </div>
      </div>

      <!-- Basic Info -->
      <div class="detail-card">
        <h4 class="detail-card-title">基本信息</h4>
        <el-descriptions :column="isMobile ? 1 : 2" border>
          <el-descriptions-item label="订单号">{{ order.order_no }}</el-descriptions-item>
          <el-descriptions-item label="客户">{{ order.customer?.name }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ order.product_name }}</el-descriptions-item>
          <el-descriptions-item label="产品编号">{{ order.product_code || '-' }}</el-descriptions-item>
          <el-descriptions-item label="数量">{{ order.quantity || 0 }}</el-descriptions-item>
          <el-descriptions-item label="单位">{{ order.unit || '-' }}</el-descriptions-item>
          <el-descriptions-item label="产品材料">{{ order.material || '-' }}</el-descriptions-item>
          <el-descriptions-item v-if="!isWorker" label="单价">{{ order.unit_price ? '¥' + order.unit_price : '-' }}</el-descriptions-item>
          <el-descriptions-item label="印刷类型">{{ PRINT_TYPE[order.print_type] }}</el-descriptions-item>
          <el-descriptions-item label="订单类型">{{ ORDER_TYPE[order.order_type] || '-' }}</el-descriptions-item>
          <el-descriptions-item label="生产方式">{{ PRODUCTION_METHOD[order.production_method] || '-' }}</el-descriptions-item>
          <el-descriptions-item label="机器">{{ order.machine?.name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="档案路径">{{ order.archive_path || '-' }}</el-descriptions-item>
          <el-descriptions-item label="加压">{{ order.pressurized ? '是' : '否' }}</el-descriptions-item>
          <el-descriptions-item label="温度/转速">
            <template v-if="order.temperature || order.speed">
              {{ [order.temperature, order.speed].filter(Boolean).join(' / ') }}
            </template>
            <template v-else>-</template>
          </el-descriptions-item>
          <el-descriptions-item v-if="order.order_type === 'mass'" label="需要裁剪">
            {{ order.need_cutting !== false ? '是' : '否（分化完成后直接出货完单）' }}
          </el-descriptions-item>
          <el-descriptions-item v-if="order.print_type === 'digital' && order.print_length" label="打纸数(米)">{{ order.print_length }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ fmtTime(order.created_at) }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- Line Draft -->
      <div class="detail-card">
        <h4 class="detail-card-title">线稿文件</h4>
        <div v-if="order.line_draft_file" class="line-draft-preview">
          <img
            v-if="isImageFile(order.line_draft_file)"
            :src="order.line_draft_file"
            class="line-draft-img"
            @click="previewImage([order.line_draft_file], 0)"
          />
          <a v-else :href="order.line_draft_file" target="_blank" class="file-link">
            {{ order.line_draft_file.split('/').pop() }}
          </a>
          <div class="line-draft-actions">
            <a :href="order.line_draft_file" target="_blank" class="file-link">新窗口打开</a>
          </div>
        </div>
        <div v-else class="text-muted">暂无线稿</div>
        <div v-if="!isWorker" style="margin-top: var(--spacing-md)">
          <el-upload
            :action="`/api/orders/${order.id}/line-draft`"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="onLineDraftUploaded"
            :on-error="() => ElMessage.error('线稿上传失败，请检查网络或文件大小后重试')"
            accept="image/*,.psd,.cdr,.ai,.pdf"
          >
            <el-button size="small">上传线稿</el-button>
          </el-upload>
        </div>
      </div>

      <!-- Artworks -->
      <div v-if="artworkList.length > 0" class="detail-card">
        <h4 class="detail-card-title">图稿</h4>
        <div class="artwork-grid">
          <img
            v-for="(url, i) in artworkList"
            :key="url"
            :src="url"
            class="artwork-thumb"
            @click="previewImage(artworkList, i)"
          />
        </div>
        <div class="form-hint" style="margin-top: var(--spacing-sm)">点击图片可放大查看</div>
      </div>

      <!-- Status Flow -->
      <div class="detail-card">
        <div class="detail-card-header">
          <h4 class="detail-card-title">状态流转</h4>
          <span class="detail-card-badge">进度 {{ statusProgress }}</span>
        </div>
        <StatusFlowBar v-if="statusFlow.length > 0" :steps="statusFlow" :current="order.current_status" />

        <!-- Status Log Timeline -->
        <div v-if="statusLogs.length > 0" style="margin-top: var(--spacing-lg)">
          <el-timeline>
            <el-timeline-item
              v-for="log in statusLogs" :key="log.id"
              :timestamp="fmtTime(log.created_at)"
              placement="top"
              :color="log.from_status ? '#0e7490' : '#1b7f4b'"
            >
              <div class="log-item">
                <el-tag v-if="log.from_status" size="small" type="info" effect="light">
                  {{ ORDER_STATUS[log.from_status] || log.from_status }}
                </el-tag>
                <span v-if="log.from_status" style="margin: 0 6px; color:#94a3b8">→</span>
                <el-tag size="small" effect="light">
                  {{ ORDER_STATUS[log.to_status] || log.to_status }}
                </el-tag>
                <span class="log-operator">{{ log.operator_name }}</span>
                <span v-if="log.remark" class="log-remark">{{ log.remark }}</span>
              </div>
            </el-timeline-item>
          </el-timeline>
        </div>
        <div v-else class="text-muted text-center py-3">暂无操作记录</div>
      </div>

      <!-- Samples -->
      <div class="detail-card">
        <h4 class="detail-card-title">打样版本</h4>
        <div v-if="samples.length === 0" class="text-muted text-center py-3">暂无打样记录</div>
        <div v-for="sample in samples" :key="sample.id" class="sample-item">
          <div class="sample-header">
            <el-tag
              size="small"
              :type="sample.status === 'approved' ? 'success' : sample.status === 'rejected' ? 'danger' : 'warning'"
              effect="light"
            >
              版本 {{ sample.version }} — {{ SAMPLE_STATUS[sample.status] || sample.status }}
            </el-tag>
            <span class="sample-date">{{ fmtTime(sample.created_at) }}</span>
          </div>

          <!-- 打样参数 -->
          <div v-if="sample.machine || sample.temperature || sample.speed" class="sample-params">
            <span v-if="sample.machine" class="param-item"><strong>机器：</strong>{{ sample.machine }}</span>
            <span v-if="sample.temperature" class="param-item"><strong>温度：</strong>{{ sample.temperature }}</span>
            <span v-if="sample.speed" class="param-item"><strong>转速：</strong>{{ sample.speed }}</span>
            <span class="param-item"><strong>加压：</strong>{{ sample.pressure ? '是' : '否' }}</span>
          </div>

          <div v-if="sample.images.length > 0" class="sample-images">
            <img
              v-for="(img, i) in sample.images" :key="i"
              :src="img"
              class="sample-image"
              @click="previewImage(sample.images, i)"
            />
          </div>

          <el-upload
            :action="`/api/orders/${order.id}/sample-image`"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="onSampleImageUploaded"
            :on-error="() => ElMessage.error('打样图上传失败，请检查网络或文件大小后重试')"
            accept="image/*"
          >
            <el-button size="small" link type="primary">上传打样图</el-button>
          </el-upload>
        </div>
      </div>
    </div>

    <!-- Image Preview Dialog -->
    <el-dialog
      v-model="previewVisible"
      :title="`图片预览 (${previewIndex + 1}/${previewList.length})`"
      :close-on-click-modal="true"
      class="image-preview-dialog"
      width="90vw"
      top="2vh"
      destroy-on-close
    >
      <div class="preview-body">
        <img :src="previewList[previewIndex]" class="preview-img" />
      </div>
      <template #footer>
        <div class="preview-footer">
          <el-button
            v-if="previewList.length > 1"
            :disabled="previewIndex === 0"
            @click="previewIndex--"
          >上一张</el-button>
          <el-button
            v-if="previewList.length > 1"
            :disabled="previewIndex >= previewList.length - 1"
            @click="previewIndex++"
          >下一张</el-button>
          <el-button type="primary" @click="previewVisible = false">关闭</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- Confirm Dialog -->
    <ConfirmDialog
      :visible="confirmDialogVisible"
      :title="confirmDialogTitle"
      :order-no="order.order_no"
      :loading="confirming"
      :show-approve-form="isApproveForm"
      :show-approve-reject="order.current_status === 'customer_review' && !isApproveForm"
      :show-confirm="order.current_status !== 'customer_review'"
      :upload-url="`/api/orders/${order.id}/sample-image`"
      @update:visible="confirmDialogVisible = $event"
      @approve="doConfirm('approve')"
      @reject="doConfirm('reject')"
      @confirm="doConfirm()"
      @approve-params="doApproveWithParams"
    />
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'
import { getOrder, confirmOrder, rollbackOrder, deleteOrder } from '@/api/order'
import type { ApproveForm } from '@/components/ConfirmDialog.vue'
import { ORDER_STATUS, ORDER_TYPE, PRINT_TYPE, PRODUCTION_METHOD, SAMPLE_STATUS } from '@/utils/constants'
import { useDevice } from '@/composables/useDevice'
import { useUserStore } from '@/pinia/user'
import PageContainer from '@/components/PageContainer.vue'
import StatusFlowBar from '@/components/StatusFlowBar.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'

const { isMobile } = useDevice()
const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const confirming = ref(false)
const confirmDialogVisible = ref(false)
const confirmRemark = ref('')
const order = ref<any>({})
const statusLogs = ref<any[]>([])
const samples = ref<any[]>([])
const statusFlow = ref<any[]>([])

// Image preview state
const previewVisible = ref(false)
const previewList = ref<string[]>([])
const previewIndex = ref(0)

function previewImage(list: string[], index: number) {
  previewList.value = list
  previewIndex.value = index
  previewVisible.value = true
}

const artworkList = computed<string[]>(() => {
  try {
    const list = JSON.parse(order.value.artwork_urls || '[]')
    return Array.isArray(list) ? list : []
  } catch {
    return []
  }
})

const uploadHeaders = computed(() => ({ Authorization: `Bearer ${userStore.token}` }))
const isWorker = computed(() => userStore.userInfo?.role === 'worker')
const isBoss = computed(() => userStore.userInfo?.role === 'boss')

// 后端时间是带时区的 ISO 串（2026-09-26T16:08:33+08:00），统一格式化为本地 YYYY-MM-DD HH:mm
function fmtTime(s?: string) {
  if (!s) return '-'
  const d = new Date(s)
  if (isNaN(d.getTime())) return s
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

// 可确认推进：非终态，且数码打样单审核通过后即完成
const canConfirm = computed(() => {
  if (!order.value.current_status) return false
  if (order.value.current_status === 'shipped') return false
  if (order.value.print_type === 'digital' && order.value.order_type === 'sample' && order.value.current_status === 'customer_approved') return false
  return true
})
// 可退回上一步：数码现行流程的节点（起点 created 及丝网/旧状态除外）
const ROLLBACKABLE = new Set([
  'material_ready', 'separation_paper_ready', 'separation_completed', 'cutting_completed', 'shipped',
  'line_draft_generated', 'line_draft_confirmed', 'initial_sample', 'customer_review', 'customer_approved',
])
const canRollback = computed(() => !isWorker.value && ROLLBACKABLE.has(order.value.current_status))
// 数码订单客户审核中：显示审批表单（上传确认样品图 + 打样参数）
const isApproveForm = computed(() => order.value.current_status === 'customer_review' && order.value.print_type === 'digital')
const currentStatusIndex = computed(() => {
  const idx = statusFlow.value.findIndex((s: any) => s.key === order.value.current_status)
  return idx >= 0 ? idx : 0
})
const statusProgress = computed(() => statusFlow.value.length === 0 ? '' : `${currentStatusIndex.value}/${statusFlow.value.length}`)
const confirmDialogTitle = computed(() => order.value.current_status === 'customer_review' ? '客户审查' : '确认推进')

function statusTagType(s: string) {
  if (s === 'created' || s === 'shipped') return 'info'
  if (s === 'customer_review') return 'warning'
  if (s === 'customer_approved' || s === 'production_done' || s === 'transfer_done' || s === 'quality_done' || s === 'cutting_completed') return 'success'
  return ''
}

// Standardise sample images to plain arrays ONCE at load time
function normaliseSampleImages(s: any): string[] {
  if (!s.images) return []
  if (Array.isArray(s.images)) return s.images
  if (typeof s.images === 'string') {
    try { return JSON.parse(s.images) } catch { return [] }
  }
  return []
}

async function loadOrder() {
  loading.value = true
  try {
    const id = route.params.id as string
    const res = await getOrder(Number(id))
    order.value = res.data.order || res.data
    statusLogs.value = res.data.status_logs || []
    statusFlow.value = res.data.status_flow || []
    // Normalise sample images into stable arrays so the template
    // never calls JSON.parse twice with the same data
    samples.value = (res.data.samples || []).map((s: any) => ({
      ...s,
      images: normaliseSampleImages(s)
    }))
  } finally { loading.value = false }
}

function openConfirmDialog() { confirmRemark.value = ''; confirmDialogVisible.value = true }

async function doConfirm(action?: string) {
  confirming.value = true
  try {
    await confirmOrder(order.value.id, action, confirmRemark.value || undefined)
    ElMessage.success('确认成功')
    confirmDialogVisible.value = false
    await loadOrder()
  } catch { /* ignore */ } finally { confirming.value = false }
}

// 流程退回上一步（纠错）
async function doRollback() {
  const from = ORDER_STATUS[order.value.current_status] || order.value.current_status
  try {
    await ElMessageBox.confirm(
      `确定把流程从「${from}」退回上一步吗？退回后可重新推进。`,
      '流程退回',
      { type: 'warning', confirmButtonText: '退回', cancelButtonText: '取消' }
    )
  } catch { return }
  try {
    await rollbackOrder(order.value.id)
    ElMessage.success('已退回上一步')
    await loadOrder()
  } catch { /* 错误提示由拦截器处理 */ }
}

// 删除订单（仅管理员）：已完单订单额外警示
async function handleDelete() {
  const isShipped = order.value.current_status === 'shipped'
  const tip = isShipped
    ? `订单「${order.value.order_no}」已出货完单，删除将同时清除图稿、线稿和打样记录，不可恢复。确定删除吗？`
    : `确定要删除订单「${order.value.order_no}」吗？`
  try {
    await ElMessageBox.confirm(tip, '确认删除', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' })
  } catch { return }
  try {
    await deleteOrder(order.value.id)
    ElMessage.success('已删除')
    router.push('/orders')
  } catch { /* 错误提示由拦截器处理 */ }
}

// 审核通过：携带确认样品图 + 机器/温度/转速/加压参数
async function doApproveWithParams(form: ApproveForm) {
  confirming.value = true
  try {
    await confirmOrder(order.value.id, 'approve', undefined, {
      machine: form.machine,
      temperature: form.temperature,
      speed: form.speed,
      pressure: form.pressure,
      confirmImage: form.image,
    })
    ElMessage.success('审核通过')
    confirmDialogVisible.value = false
    await loadOrder()
  } catch { /* ignore */ } finally { confirming.value = false }
}

// 判断文件是否为图片格式（PSD/CDR 等设计源文件显示为链接）
function isImageFile(path: string): boolean {
  const ext = (path.split('?')[0].split('.').pop() || '').toLowerCase()
  return ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp'].includes(ext)
}

function onLineDraftUploaded(res: any) { if (res.code === 0) { ElMessage.success('线稿上传成功'); loadOrder() } }

async function downloadShipping() {
  try {
    const token = userStore.token
    const response = await fetch(`/api/orders/${order.value.id}/shipping`, { headers: { Authorization: `Bearer ${token}` } })
    if (!response.ok) throw new Error('下载失败')
    const blob = await response.blob()
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a'); link.href = url; link.download = `shipping_${order.value.order_no}.xlsx`; link.click()
    window.URL.revokeObjectURL(url)
    ElMessage.success('发货单下载成功')
  } catch { ElMessage.error('下载失败') }
}

function onSampleImageUploaded(res: any) { if (res.code === 0) { ElMessage.success('打样图上传成功'); loadOrder() } }

onMounted(loadOrder)
</script>

<style scoped>
.detail-back { margin-bottom: var(--spacing-lg); }

.detail-header {
  display: flex; justify-content: space-between; align-items: flex-start;
  flex-wrap: wrap; gap: var(--spacing-lg);
  background: var(--color-bg-card); border-radius: var(--radius-xl);
  padding: var(--spacing-xl); box-shadow: var(--shadow-card); margin-bottom: var(--spacing-lg);
}
.detail-header-left { display: flex; flex-direction: column; gap: var(--spacing-md); }
.detail-order-no { font-size: var(--font-size-2xl); font-weight: var(--font-weight-bold); color: var(--color-text-primary); margin: 0; letter-spacing: -0.5px; font-family: var(--font-family-mono); }
.detail-tags { display: flex; gap: var(--spacing-sm); }
.detail-header-actions { display: flex; gap: var(--spacing-sm); flex-wrap: wrap; }

.detail-card {
  background: var(--color-bg-card); border-radius: var(--radius-xl);
  padding: var(--spacing-xl); box-shadow: var(--shadow-card); margin-bottom: var(--spacing-lg);
}
.detail-card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: var(--spacing-sm); }
.detail-card-title { font-size: var(--font-size-base); font-weight: var(--font-weight-semibold); color: var(--color-text-primary); margin: 0 0 var(--spacing-lg); }
.detail-card-badge { font-size: var(--font-size-xs); color: var(--color-text-tertiary); background: var(--color-bg-page); padding: 2px 10px; border-radius: var(--radius-full); }

.text-muted { color: var(--color-text-tertiary); font-size: var(--font-size-sm); }
.text-center { text-align: center; }
.py-3 { padding: var(--spacing-xl) 0; }

.file-link { color: var(--color-primary); font-weight: var(--font-weight-medium); }

.line-draft-preview { display: flex; flex-direction: column; gap: var(--spacing-sm); }
.line-draft-img { max-width: 200px; max-height: 150px; object-fit: contain; border-radius: var(--radius-md); cursor: pointer; border: 1px solid var(--color-border-light); }

/* 图稿画廊 */
.artwork-grid {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-md);
}
.artwork-thumb {
  width: 140px;
  height: 140px;
  object-fit: cover;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border-light);
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast);
}
.artwork-thumb:hover {
  transform: scale(1.03);
  box-shadow: var(--shadow-card);
}
.line-draft-img:hover { opacity: 0.85; }
.line-draft-actions { display: flex; gap: var(--spacing-md); }

.log-item { display: flex; align-items: center; gap: var(--spacing-xs); flex-wrap: wrap; }
.log-operator { font-size: var(--font-size-xs); color: var(--color-text-tertiary); margin-left: var(--spacing-sm); }
.log-remark { font-size: var(--font-size-xs); color: var(--color-text-secondary); margin-left: var(--spacing-sm); }

.sample-item { padding: var(--spacing-md) 0; border-bottom: 1px solid var(--color-border-light); }
.sample-item:last-child { border-bottom: none; }
.sample-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: var(--spacing-sm); }
.sample-date { font-size: var(--font-size-xs); color: var(--color-text-tertiary); }
.sample-params { display: flex; flex-wrap: wrap; gap: var(--spacing-sm) var(--spacing-lg); padding: var(--spacing-sm) 0; font-size: var(--font-size-sm); color: var(--color-text-secondary); }
.param-item { white-space: nowrap; }
.sample-images { display: flex; flex-wrap: wrap; gap: var(--spacing-sm); margin-bottom: var(--spacing-sm); }
.sample-image { width: 80px; height: 80px; object-fit: cover; border-radius: var(--radius-md); cursor: pointer; }
.sample-image:hover { opacity: 0.85; }

/* Image preview dialog */
.image-preview-dialog .el-dialog__body { padding: 0; }
.preview-body { display: flex; align-items: center; justify-content: center; min-height: 200px; background: #0f172a; border-radius: var(--radius-lg); overflow: hidden; }
.preview-img { max-width: 100%; max-height: 70vh; object-fit: contain; display: block; }
.preview-footer { display: flex; justify-content: center; gap: var(--spacing-sm); }

@media (max-width: 768px) {
  .detail-header { flex-direction: column; gap: var(--spacing-md); }
  .detail-header-actions { width: 100%; flex-direction: column; }
  .detail-header-actions .el-button { width: 100%; margin-left: 0 !important; min-height: 44px; }
  .detail-order-no { font-size: var(--font-size-lg); }
  .detail-card { padding: var(--spacing-md); }
  .detail-card-title { font-size: var(--font-size-sm); margin-bottom: var(--spacing-md); }
  .sample-image { width: 64px; height: 64px; }
  .preview-body { min-height: 150px; }
  .preview-img { max-height: 55vh; }
}
</style>
