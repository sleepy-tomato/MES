// 状态枚举常量（新量产单流程在前，旧状态 key 保留用于历史订单显示）
export const ORDER_STATUS: Record<string, string> = {
  created: '已创建',
  material_ready: '材料已就位',
  separation_paper_ready: '分化纸已就位',
  separation_completed: '分化已完成',
  cutting_completed: '裁剪已完成',
  shipped: '出货已完单',
  // 打样单流程
  line_draft_generated: '线稿已上传',
  line_draft_confirmed: '线稿已确认',
  initial_sample: '初样制作',
  sample_confirmed: '样品已确认',
  customer_review: '客户审核中',
  customer_approved: '审核已通过',
  // 丝网/旧量产流程（丝网已下线，仅供历史订单显示）
  mass_production: '量产中',
  production_done: '生产完成',
  quality_check: '品检中',
  quality_done: '品检完成',
  // 旧量产单状态（历史订单）
  material_not_arrived: '材料未到',
  material_arrived: '材料已到',
  paper_printing: '打纸中',
  paper_ready: '纸张已就位',
  transfer_print: '转印中',
  transfer_done: '转印完成',
} as const

// 订单类型（数码印花建单时二选一）
export const ORDER_TYPE = {
  sample: '打样单',
  mass: '量产单',
} as const

// 印刷类型（丝网已下线，screen 仅供历史订单显示）
export const PRINT_TYPE = {
  digital: '数码印花',
  screen: '丝网印花',
} as const

export const PRODUCTION_METHOD = {
  piece: '片印',
  batch: '批印',
} as const

export const USER_ROLE = {
  boss: '管理员',
  merchandiser: '跟单员',
  worker: '工人',
} as const

export const SAMPLE_STATUS = {
  pending: '待确认',
  approved: '已通过',
  rejected: '已驳回',
} as const

// 状态筛选下拉选项（仅现行数码流程；量产链分化后按"需裁剪/免裁剪"分叉）
// 带 _cut/_direct 后缀的组合项：筛选时拆成 status + need_cutting 两个参数（见 statusOptionParams）
export const ORDER_STATUS_OPTIONS: { group: string; items: { value: string; label: string }[] }[] = [
  {
    group: '量产流程',
    items: [
      { value: 'created', label: '已创建' },
      { value: 'material_ready', label: '材料已就位' },
      { value: 'separation_paper_ready', label: '分化纸已就位' },
      { value: 'separation_completed_cut', label: '分化已完成（需裁剪）' },
      { value: 'separation_completed_direct', label: '分化已完成（免裁剪）' },
      { value: 'cutting_completed', label: '裁剪已完成（需裁剪单）' },
      { value: 'shipped_cut', label: '出货已完单（需裁剪）' },
      { value: 'shipped_direct', label: '出货已完单（免裁剪）' },
    ],
  },
  {
    group: '打样流程',
    items: [
      { value: 'line_draft_generated', label: '线稿已上传' },
      { value: 'line_draft_confirmed', label: '线稿已确认' },
      { value: 'initial_sample', label: '初样制作' },
      { value: 'customer_review', label: '客户审核中' },
      { value: 'customer_approved', label: '审核已通过' },
    ],
  },
]

// 状态筛选选项值 -> 接口查询参数
export function statusOptionParams(value: string): { status: string; need_cutting?: boolean } {
  switch (value) {
    case 'separation_completed_cut':
      return { status: 'separation_completed', need_cutting: true }
    case 'separation_completed_direct':
      return { status: 'separation_completed', need_cutting: false }
    case 'shipped_cut':
      return { status: 'shipped', need_cutting: true }
    case 'shipped_direct':
      return { status: 'shipped', need_cutting: false }
    default:
      return { status: value }
  }
}

// 状态显示文案：处于分化已完成/出货已完单的订单按裁剪属性带流程后缀
export function orderStatusText(row: { current_status: string; need_cutting?: boolean | null }): string {
  const base = ORDER_STATUS[row.current_status] || row.current_status
  if (
    (row.current_status === 'separation_completed' || row.current_status === 'shipped') &&
    row.need_cutting !== undefined &&
    row.need_cutting !== null
  ) {
    return base + (row.need_cutting ? '（需裁剪）' : '（免裁剪）')
  }
  return base
}
