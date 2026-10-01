<template>
  <el-dialog
    :model-value="visible"
    :title="title"
    :close-on-click-modal="false"
    class="confirm-dialog"
    @update:model-value="$emit('update:visible', $event)"
  >
    <div class="confirm-body">
      <div class="confirm-info">
        <span class="confirm-label">订单号</span>
        <span class="confirm-value">{{ orderNo }}</span>
      </div>

      <!-- 客户审查通过（数码打样单）：上传确认样品图 + 打样参数 -->
      <div v-if="showApproveForm" class="approve-form">
        <el-form :model="approveForm" label-width="70px" size="default">
          <el-form-item label="确认样品图">
            <el-upload
              :action="uploadUrl"
              :headers="uploadHeaders"
              :show-file-list="false"
              :on-success="onConfirmImageUploaded"
              :on-error="() => ElMessage.error('确认样品图上传失败，请重试')"
              accept="image/*"
            >
              <div v-if="approveForm.image" class="confirm-img-wrap">
                <img :src="approveForm.image" class="confirm-img" />
                <div class="confirm-img-reupload">点击重新上传</div>
              </div>
              <el-button v-else type="primary" plain>上传确认样品图</el-button>
            </el-upload>
          </el-form-item>
          <el-form-item label="机器" required>
            <el-select v-model="approveForm.machine" placeholder="请选择机器" style="width:100%">
              <el-option
                v-for="m in machines"
                :key="m.id"
                :label="m.name + (m.model ? ' (' + m.model + ')' : '')"
                :value="m.name"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="温度">
            <el-input v-model="approveForm.temperature" placeholder="如：180℃" />
          </el-form-item>
          <el-form-item label="转速">
            <el-input v-model="approveForm.speed" placeholder="如：1200" />
          </el-form-item>
          <el-form-item label="加压">
            <el-switch v-model="approveForm.pressure" active-text="是" inactive-text="否" />
          </el-form-item>
        </el-form>
        <div class="confirm-actions-row">
          <el-button
            type="success"
            :loading="loading"
            :disabled="!canApprove"
            @click="$emit('approveParams', { ...approveForm })"
          >通过</el-button>
          <el-button type="danger" :loading="loading" @click="$emit('reject')">驳回</el-button>
        </div>
      </div>

      <!-- 客户审查（丝网/旧订单）：单纯通过/驳回 -->
      <div v-else-if="showApproveReject" class="confirm-actions-row">
        <el-button type="success" :loading="loading" @click="$emit('approve')">通过</el-button>
        <el-button type="danger" :loading="loading" @click="$emit('reject')">驳回</el-button>
      </div>

      <!-- 普通确认 -->
      <div v-else-if="showConfirm" class="confirm-single">
        <slot />
        <div class="confirm-single-action">
          <el-button @click="$emit('update:visible', false)">取消</el-button>
          <el-button type="primary" :loading="loading" @click="$emit('confirm')">确定</el-button>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getMachines, type Machine } from '@/api/machine'
import { useUserStore } from '@/pinia/user'

export interface ApproveForm {
  machine: string
  temperature: string
  speed: string
  pressure: boolean
  image: string
}

const props = defineProps<{
  visible: boolean
  title?: string
  orderNo?: string
  loading?: boolean
  showApproveForm?: boolean
  showApproveReject?: boolean
  showConfirm?: boolean
  uploadUrl?: string
}>()

defineEmits<{
  'update:visible': [val: boolean]
  approve: []
  reject: []
  confirm: []
  approveParams: [form: ApproveForm]
}>()

const userStore = useUserStore()
const uploadHeaders = computed(() => ({ Authorization: `Bearer ${userStore.token}` }))

const machines = ref<Machine[]>([])
const approveForm = reactive<ApproveForm>({ machine: '', temperature: '', speed: '', pressure: false, image: '' })
// 机器必填，确认样品图可选
const canApprove = computed(() => !!approveForm.machine)

// 每次打开弹窗时重置表单
watch(() => props.visible, (val) => {
  if (val) {
    approveForm.machine = ''
    approveForm.temperature = ''
    approveForm.speed = ''
    approveForm.pressure = false
    approveForm.image = ''
  }
})

function onConfirmImageUploaded(res: any) {
  if (res.code === 0 && res.data?.file_path) {
    approveForm.image = res.data.file_path
    ElMessage.success('图片上传成功')
  } else {
    ElMessage.error(res.msg || '图片上传失败')
  }
}

onMounted(async () => {
  try {
    const res = await getMachines()
    machines.value = (res.data as Machine[]).filter(m => m.status === 'active')
  } catch { /* ignore */ }
})
</script>

<style scoped>
.confirm-body { padding: var(--spacing-sm) 0; }

.confirm-info {
  display: flex;
  gap: var(--spacing-md);
  align-items: center;
  margin-bottom: var(--spacing-lg);
  padding: var(--spacing-md) var(--spacing-lg);
  background: var(--color-bg-page);
  border-radius: var(--radius-md);
}
.confirm-label { font-size: var(--font-size-sm); color: var(--color-text-tertiary); }
.confirm-value { font-size: var(--font-size-base); font-weight: var(--font-weight-semibold); font-family: var(--font-family-mono); }

.confirm-actions-row {
  display: flex;
  justify-content: center;
  gap: var(--spacing-md);
  margin-top: var(--spacing-lg);
  padding-top: var(--spacing-md);
  border-top: 1px solid var(--color-border-light);
}

.confirm-single-action {
  display: flex;
  justify-content: flex-end;
  gap: var(--spacing-sm);
  margin-top: var(--spacing-lg);
  padding-top: var(--spacing-md);
  border-top: 1px solid var(--color-border-light);
}

/* 确认样品图 */
.confirm-img-wrap {
  position: relative;
  width: 100%;
  max-width: 200px;
  border-radius: var(--radius-md);
  overflow: hidden;
  cursor: pointer;
}
.confirm-img {
  width: 100%;
  max-height: 150px;
  object-fit: contain;
  display: block;
  background: var(--color-bg-page);
}
.confirm-img-reupload {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--font-size-sm);
  color: #fff;
  background: rgba(15, 23, 42, 0.55);
  opacity: 0;
  transition: opacity var(--transition-fast);
}
.confirm-img-wrap:hover .confirm-img-reupload { opacity: 1; }
</style>
