<template>
  <PageContainer>
    <div class="form-back">
      <el-button link @click="$router.push('/orders')"><el-icon><ArrowLeft /></el-icon>返回订单列表</el-button>
    </div>

    <div class="form-card">
      <h2 class="form-title">{{ isEdit ? '编辑订单' : copyFrom ? `新建订单（复制自 ${copyFrom}）` : '新建订单' }}</h2>

      <el-form ref="formRef" :model="form" :rules="rules" :label-position="isMobile ? 'top' : 'right'" label-width="100px">
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="客户" prop="customer_id">
              <el-select v-model="form.customer_id" filterable placeholder="选择客户" style="width:100%">
                <el-option v-for="c in customers" :key="c.id" :label="c.name" :value="c.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="订单号">
              <el-input v-model="form.order_no" placeholder="留空自动生成" />
              <div class="form-hint">留空则自动生成 YYYYMMDD-XXX 格式</div>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="产品名称" prop="product_name">
              <el-input v-model="form.product_name" placeholder="如：涤纶印花T恤" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="生产方式">
              <el-select v-model="form.production_method" clearable placeholder="选择生产方式" style="width:100%">
                <el-option v-for="(label, val) in PRODUCTION_METHOD" :key="val" :label="label" :value="val" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="数量" prop="quantity">
              <el-input-number v-model="form.quantity" :min="0" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="产品材料">
              <el-select
                v-model="form.material"
                filterable
                allow-create
                default-first-option
                clearable
                placeholder="选择或输入材料"
                style="width:100%"
              >
                <el-option v-for="m in materials" :key="m.id" :label="m.name" :value="m.name" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="机器选择">
              <el-select v-model="form.machine_id" clearable placeholder="选择机器" style="width:100%">
                <el-option
                  v-for="m in machines"
                  :key="m.id"
                  :label="m.model ? `${m.name}（${m.model}）` : m.name"
                  :value="m.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="档案路径">
              <el-input v-model="form.archive_path" placeholder="输入档案路径" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="订单类型" prop="order_type">
              <el-radio-group v-model="form.order_type" :disabled="isEdit">
                <el-radio-button v-for="(label, val) in ORDER_TYPE" :key="val" :value="val">{{ label }}</el-radio-button>
              </el-radio-group>
              <div class="form-hint">创建后不可更改</div>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="加急">
              <el-radio-group v-model="form.is_rush">
                <el-radio-button :value="true">是</el-radio-button>
                <el-radio-button :value="false">否</el-radio-button>
              </el-radio-group>
              <div class="form-hint">加急订单在列表中置顶并显示红色角标</div>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="加压">
              <el-radio-group v-model="form.pressurized">
                <el-radio-button :value="true">是</el-radio-button>
                <el-radio-button :value="false">否</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="温度/转速">
              <div class="temp-speed">
                <el-input v-model="form.temperature" placeholder="温度，如 180℃" maxlength="20" />
                <el-input v-model="form.speed" placeholder="转速，如 500" maxlength="20" />
              </div>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12" v-if="form.order_type === 'mass'">
            <el-form-item label="需要裁剪">
              <el-radio-group v-model="form.need_cutting">
                <el-radio-button :value="true">是</el-radio-button>
                <el-radio-button :value="false">否</el-radio-button>
              </el-radio-group>
              <div class="form-hint">选"否"：分化完成后直接出货完单，不走裁剪</div>
            </el-form-item>
          </el-col>
        </el-row>

        <!-- 图稿上传 -->
        <div class="form-upload-section">
          <div class="form-upload-title">图稿上传</div>
          <el-upload
            v-model:file-list="artworkFiles"
            action="/api/uploads/artwork"
            :headers="uploadHeaders"
            list-type="picture-card"
            accept="image/*"
            :before-upload="beforeArtworkUpload"
            :on-success="onArtworkSuccess"
            :on-error="onArtworkError"
            :on-preview="handleArtworkPreview"
          >
            <el-icon :size="22"><Plus /></el-icon>
          </el-upload>
        </div>

        <div class="form-actions">
          <el-button type="primary" :loading="submitting" size="large" @click="handleSubmit">
            {{ isEdit ? '保存修改' : '创建订单' }}
          </el-button>
          <el-button size="large" @click="$router.push('/orders')">取消</el-button>
        </div>
      </el-form>

      <!-- 图稿预览 -->
      <el-dialog v-model="previewVisible" title="图稿查看" width="720px" append-to-body>
        <img v-if="previewUrl" :src="previewUrl" style="width: 100%" alt="图稿预览" />
      </el-dialog>
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Plus } from '@element-plus/icons-vue'
import type { UploadFile, UploadRawFile } from 'element-plus'
import { createOrder, updateOrder, getOrder, type ProductionOrder } from '@/api/order'
import { getCustomerAll } from '@/api/customer'
import { getMaterialList } from '@/api/material'
import { getMachines } from '@/api/machine'
import { ORDER_TYPE, PRODUCTION_METHOD } from '@/utils/constants'
import { useDevice } from '@/composables/useDevice'
import { useUserStore } from '@/pinia/user'
import PageContainer from '@/components/PageContainer.vue'

const userStore = useUserStore()
const isWorker = computed(() => userStore.userInfo?.role === 'worker')

const { isMobile } = useDevice()
const route = useRoute()
const router = useRouter()
const formRef = ref()
const submitting = ref(false)
const isEdit = ref(false)
const copyFrom = ref('')

const form = reactive<any>({
  customer_id: undefined,
  order_no: '',
  product_name: '',
  product_code: '',
  quantity: 0,
  material: '',
  unit: '',
  unit_price: 0,
  print_type: 'digital',
  order_type: 'sample',
  print_length: 0,
  production_method: '',
  machine_id: undefined as number | undefined,
  archive_path: '',
  pressurized: false,
  temperature: '',
  speed: '',
  is_rush: false,
  need_cutting: true,
})

const rules = {
  customer_id: [{ required: true, message: '请选择客户', trigger: 'change' }],
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  quantity: [
    { required: true, message: '请输入数量', trigger: 'blur' },
    { type: 'number', min: 1, message: '数量必须大于0', trigger: 'blur' },
  ],
  order_type: [
    {
      validator: (_rule: any, value: string, callback: any) => {
        if (value !== 'sample' && value !== 'mass') {
          callback(new Error('请选择订单类型'))
        } else {
          callback()
        }
      },
      trigger: 'change',
    },
  ],
}

const customers = ref<any[]>([])
const materials = ref<any[]>([])
const machines = ref<any[]>([])
const artworkFiles = ref<any[]>([])
const previewVisible = ref(false)
const previewUrl = ref('')

const uploadHeaders = computed(() => ({ Authorization: `Bearer ${userStore.token}` }))

function beforeArtworkUpload(file: UploadRawFile) {
  if (!file.type.startsWith('image/')) {
    ElMessage.error('图稿仅支持图片格式')
    return false
  }
  if (file.size > 50 * 1024 * 1024) {
    ElMessage.error('图片不能超过 50MB')
    return false
  }
  return true
}

function onArtworkSuccess(response: any, file: UploadFile) {
  if (response?.code === 0 && response.data?.file_path) {
    file.url = response.data.file_path
  } else {
    ElMessage.error(response?.msg || '图稿上传失败')
    removeArtworkFile(file)
  }
}

function onArtworkError(_err: Error, file: UploadFile) {
  ElMessage.error(`「${file.name}」上传失败，请检查网络后重试`)
  removeArtworkFile(file)
}

// 从列表移除失败的文件，避免提交时被静默丢弃
function removeArtworkFile(file: UploadFile) {
  artworkFiles.value = artworkFiles.value.filter((f) => f.uid !== file.uid)
}

function handleArtworkPreview(file: UploadFile) {
  previewUrl.value = file.url || ''
  previewVisible.value = true
}

function parseArtworkUrls(raw: any): string[] {
  if (!raw) return []
  try {
    const list = JSON.parse(raw)
    return Array.isArray(list) ? list : []
  } catch {
    return []
  }
}

async function fetchCustomers() {
  // 全量轻量接口，避免分页上限导致漏客户
  const res = await getCustomerAll()
  customers.value = (res.data as any[]) || []
}

async function fetchMaterials() {
  const res = await getMaterialList()
  materials.value = res.data as any[]
}

async function fetchMachines() {
  const res = await getMachines()
  machines.value = (res.data as any[])?.filter((m: any) => m.status === 'active') || []
}

async function loadOrder() {
  const id = route.params.id as string
  if (!id || id === 'new') return
  isEdit.value = true
  const res = await getOrder(Number(id))
  const order = res.data.order || res.data
  Object.assign(form, order)
  // 未指定机器时 machine_id=0，置空以显示占位符而不是裸数字
  form.machine_id = order.machine_id || undefined
  form.need_cutting = order.need_cutting !== false
  artworkFiles.value = parseArtworkUrls(order.artwork_urls).map((u) => ({
    name: u.split('/').pop(),
    url: u,
    status: 'success',
    uid: Date.now() + Math.random(),
  }))
}

// 一键复制：载入既有订单内容作为新建预填（订单号留空自动生成）
async function loadCopy(id: number) {
  try {
    const res = await getOrder(id)
    const order = res.data.order || res.data
    copyFrom.value = order.order_no || `#${id}`
    Object.assign(form, order)
    form.order_no = ''
    form.machine_id = order.machine_id || undefined
    form.temperature = order.temperature || ''
    form.speed = order.speed || ''
    form.need_cutting = order.need_cutting !== false
    form.quantity = order.quantity || 0
    artworkFiles.value = parseArtworkUrls(order.artwork_urls).map((u) => ({
      name: u.split('/').pop(),
      url: u,
      status: 'success',
      uid: Date.now() + Math.random(),
    }))
    ElMessage.success(`已载入订单 ${copyFrom.value} 的信息，确认后提交即可创建新订单`)
  } catch {
    ElMessage.error('载入原订单信息失败')
  }
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    const payload: any = { ...form }
    payload.machine_id = form.machine_id || 0
    payload.artwork_urls = artworkFiles.value.map((f) => f.url).filter(Boolean)
    if (isEdit.value) {
      await updateOrder(Number(route.params.id), payload)
      ElMessage.success('订单已更新')
      router.push(`/orders/${route.params.id}`)
    } else {
      const res = await createOrder(payload)
      ElMessage.success(`订单 ${res.data.order_no || res.data.order?.order_no} 创建成功`)
      router.push(`/orders/${res.data.id || res.data.order?.id}`)
    }
  } finally { submitting.value = false }
}

onMounted(() => {
  fetchCustomers()
  fetchMaterials()
  fetchMachines()
  if (route.params.id) {
    loadOrder()
  } else if (route.query.copy) {
    loadCopy(Number(route.query.copy))
  }
})
</script>

<style scoped>
.form-back { margin-bottom: var(--spacing-lg); }

.form-card {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  padding: var(--spacing-3xl);
  max-width: 720px;
}

.form-title {
  font-size: var(--font-size-2xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
  margin: 0 0 var(--spacing-3xl);
}

.form-hint {
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
  margin-top: var(--spacing-xs);
}

.temp-speed { display: flex; gap: var(--spacing-sm); width: 100%; }
.temp-speed .el-input { flex: 1; }

.form-actions {
  display: flex;
  gap: var(--spacing-md);
  margin-top: var(--spacing-2xl);
  padding-top: var(--spacing-xl);
  border-top: 1px solid var(--color-border-light);
}

/* 图稿上传：右下角 */
.form-upload-section {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  margin-top: var(--spacing-xl);
}

.form-upload-title {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-secondary);
  margin-bottom: var(--spacing-sm);
}

@media (max-width: 768px) {
  .form-card { padding: var(--spacing-xl); }
  .form-actions { flex-direction: column; }
  .form-actions .el-button { width: 100%; margin-left: 0 !important; }
}
</style>
