import request from '@/core/axios'

export interface WecomContact {
  userid: string
  name: string
}

export interface NotificationRule {
  event_key: string
  wecom_userid: string
  user_name?: string
}

export interface NotificationConfig {
  events: { key: string; name: string }[]
  rules: NotificationRule[]
}

// 企微通讯录成员（通知配置选人）
export function getWecomContacts() {
  return request.get('/wecom/contacts')
}

export function getNotificationConfig() {
  return request.get('/wecom/notifications')
}

// 整体替换通知规则
export function saveNotificationConfig(rules: NotificationRule[]) {
  return request.put('/wecom/notifications', { rules })
}

// 隐藏的企微成员（通知配置名单过滤，仅影响通知配置，不动企微通讯录）
export interface WecomHidden {
  id?: number
  wecom_userid: string
  user_name?: string
}

export function getHiddenContacts() {
  return request.get('/wecom/hidden')
}

export function hideContact(userid: string, name: string) {
  return request.post('/wecom/hidden', { wecom_userid: userid, user_name: name })
}

export function unhideContact(userid: string) {
  return request.delete(`/wecom/hidden/${encodeURIComponent(userid)}`)
}
