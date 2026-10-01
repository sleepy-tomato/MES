<template>
  <PageContainer>
    <PageHeader title="通知配置">
      <template #actions>
        <el-button type="primary" :loading="saving" @click="handleSave">
          <el-icon style="margin-right:4px"><Check /></el-icon>保存配置
        </el-button>
      </template>
    </PageHeader>

    <div class="config-card">
      <el-alert
        v-if="loadError"
        type="error"
        :title="loadError"
        :closable="false"
        style="margin-bottom: 16px"
      />
      <el-alert
        v-else
        type="info"
        title="按人员配置：给每位成员勾选需要接收的通知环节，可多选；订单推进到勾选的环节时推送给勾选的人，未配置的环节不通知（包括出货已完单）。不是公司的人员可点“隐藏”移出名单，随时可恢复。"
        :closable="false"
        style="margin-bottom: 16px"
      />

      <div v-loading="loading" class="member-list">
        <div v-for="m in visibleMembers" :key="m.userid" class="member-row">
          <div class="member-head">
            <span class="member-name" :class="{ ghost: m.orphan }">{{ m.name }}</span>
            <span class="member-count" :class="{ active: (perUser[m.userid] || []).length > 0 }">
              {{ (perUser[m.userid] || []).length ? `已选 ${perUser[m.userid].length} 个环节` : '未配置' }}
            </span>
            <el-button v-if="!m.orphan" link type="info" size="small" class="hide-btn" @click="doHide(m)">隐藏</el-button>
          </div>
          <el-checkbox-group v-model="perUser[m.userid]" class="event-group">
            <el-checkbox v-for="ev in events" :key="ev.key" :value="ev.key" border size="small">
              {{ ev.name }}
            </el-checkbox>
          </el-checkbox-group>
        </div>
        <div v-if="!loading && visibleMembers.length === 0" class="empty">企微通讯录暂无成员</div>

        <div v-if="hiddenList.length" class="hidden-section">
          <div class="hidden-title">已隐藏 {{ hiddenList.length }} 人（不参与通知配置，点可恢复）</div>
          <div class="hidden-tags">
            <span v-for="h in hiddenList" :key="h.userid" class="hidden-tag">
              {{ h.name }}
              <el-button link type="primary" size="small" @click="doUnhide(h)">恢复</el-button>
            </span>
          </div>
        </div>
      </div>
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Check } from '@element-plus/icons-vue'
import { getWecomContacts, getNotificationConfig, saveNotificationConfig, getHiddenContacts, hideContact, unhideContact, type WecomContact } from '@/api/wecom'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'

interface MemberRow extends WecomContact {
  // 已离开通讯录但历史规则里还有的人，保留展示避免保存时丢配置
  orphan?: boolean
}

const loading = ref(false)
const saving = ref(false)
const loadError = ref('')

const events = ref<{ key: string; name: string }[]>([])
const members = ref<MemberRow[]>([])
// 企微 userid -> 选中的环节 key 列表
const perUser = reactive<Record<string, string[]>>({})
// 已隐藏的成员（不参与通知配置，可恢复）
const hiddenList = ref<{ userid: string; name: string }[]>([])

const visibleMembers = computed(() => {
  const hidden = new Set(hiddenList.value.map((h) => h.userid))
  return members.value.filter((m) => !hidden.has(m.userid))
})

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    // 通讯录/规则/隐藏名单并行拉取，任一失败不阻塞其他展示
    const [cfgRes, ctRes, hdRes] = await Promise.allSettled([getNotificationConfig(), getWecomContacts(), getHiddenContacts()])
    if (cfgRes.status === 'fulfilled') {
      events.value = cfgRes.value.data.events || []
    } else {
      loadError.value = '通知规则加载失败，请刷新重试'
    }
    if (ctRes.status === 'fulfilled') {
      members.value = (ctRes.value.data || []).map((c: WecomContact) => ({ ...c }))
      for (const m of members.value) perUser[m.userid] = []
    } else {
      loadError.value = '企微通讯录拉取失败：' + (ctRes.reason?.response?.data?.msg || '请确认企微后台已授权通讯录读取，稍后刷新重试')
    }
    if (hdRes.status === 'fulfilled') {
      hiddenList.value = (hdRes.value.data || []).map((h: any) => ({ userid: h.wecom_userid, name: h.user_name || h.wecom_userid }))
    }

    const rules = cfgRes.status === 'fulfilled' ? cfgRes.value.data.rules || [] : []
    const validEvents = new Set(events.value.map((e) => e.key))
    const known = new Set(members.value.map((m) => m.userid))
    for (const r of rules) {
      if (!validEvents.has(r.event_key)) continue
      if (!known.has(r.wecom_userid) && !perUser[r.wecom_userid]) {
        members.value.push({
          userid: r.wecom_userid,
          name: (r.user_name || r.wecom_userid) + '（已不在通讯录）',
          orphan: true,
        })
        perUser[r.wecom_userid] = []
      }
      perUser[r.wecom_userid]?.push(r.event_key)
    }
  } finally {
    loading.value = false
  }
}

// 隐藏成员：名单不再显示，后端同时清掉其通知规则
async function doHide(m: MemberRow) {
  try {
    await ElMessageBox.confirm(
      `隐藏后“${m.name}”将从名单中消失且不再收到任何通知（企微通讯录不受影响），可随时在页面底部恢复。`,
      '隐藏成员',
      { type: 'warning', confirmButtonText: '隐藏', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  try {
    await hideContact(m.userid, m.name)
    ElMessage.success('已隐藏')
    await load()
  } catch { /* 错误提示由拦截器处理 */ }
}

async function doUnhide(h: { userid: string; name: string }) {
  try {
    await unhideContact(h.userid)
    ElMessage.success('已恢复显示')
    await load()
  } catch { /* 错误提示由拦截器处理 */ }
}

async function handleSave() {
  saving.value = true
  try {
    const rules: { event_key: string; wecom_userid: string; user_name: string }[] = []
    for (const m of visibleMembers.value) {
      for (const evKey of perUser[m.userid] || []) {
        rules.push({ event_key: evKey, wecom_userid: m.userid, user_name: m.name })
      }
    }
    await saveNotificationConfig(rules)
    ElMessage.success('通知配置已保存')
  } catch { /* 错误提示由拦截器处理 */ } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.config-card {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  padding: var(--spacing-xl);
}

.member-row {
  padding: var(--spacing-md) 0;
  border-bottom: 1px solid var(--color-border-light);
}
.member-row:last-child { border-bottom: none; }

.member-head {
  display: flex;
  align-items: baseline;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-sm);
}
.member-name {
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}
.member-name.ghost { color: var(--color-text-tertiary); }
.member-count { font-size: var(--font-size-xs); color: var(--color-text-tertiary); }
.member-count.active { color: var(--color-primary); }
.hide-btn { margin-left: auto; flex-shrink: 0; }

.hidden-section {
  margin-top: var(--spacing-lg);
  padding-top: var(--spacing-md);
  border-top: 1px dashed var(--color-border);
}
.hidden-title {
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
  margin-bottom: var(--spacing-sm);
}
.hidden-tags { display: flex; flex-wrap: wrap; gap: var(--spacing-sm); }
.hidden-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
  background: var(--color-bg-page);
}

.event-group {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-sm);
}
.event-group :deep(.el-checkbox) { margin-right: 0; }
.event-group :deep(.el-checkbox.is-bordered) { height: 30px; padding: 0 10px; }

.empty {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--spacing-2xl) 0;
}

@media (max-width: 768px) {
  .config-card { padding: var(--spacing-lg); }
}
</style>
