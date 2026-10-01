package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"mes-server/config"
	"mes-server/global"
	"mes-server/model"

	"go.uber.org/zap"
)

// 企业微信通知：仅单向推送（出货已完单），失败只记日志，绝不阻塞订单主流程。
// 文档：https://developer.work.weixin.qq.com/document/path/90236

var (
	wecomTokenMu  sync.Mutex
	wecomToken    string
	wecomTokenExp time.Time
)

var wecomHTTP = &http.Client{Timeout: 6 * time.Second}

// wecomAccessToken 获取 access_token，缓存至过期前 5 分钟
func wecomAccessToken() (string, error) {
	cfg := global.CONFIG.WeCom
	wecomTokenMu.Lock()
	defer wecomTokenMu.Unlock()
	if wecomToken != "" && time.Now().Before(wecomTokenExp) {
		return wecomToken, nil
	}

	url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s", cfg.CorpID, cfg.Secret)
	resp, err := wecomHTTP.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res struct {
		Errcode  int    `json:"errcode"`
		Errmsg   string `json:"errmsg"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}
	if res.Errcode != 0 {
		return "", fmt.Errorf("gettoken %d: %s", res.Errcode, res.Errmsg)
	}
	wecomToken = res.AccessToken
	wecomTokenExp = time.Now().Add(time.Duration(res.ExpiresIn-300) * time.Second)
	return wecomToken, nil
}

func invalidateWecomToken() {
	wecomTokenMu.Lock()
	wecomToken = ""
	wecomTokenMu.Unlock()
}

// sendWecomTextCard 发送图文卡片消息（toUser 为企微 userid，多个用 | 分隔，@all 为全员），
// token 失效自动刷新重试一次
func sendWecomTextCard(cfg config.WeComConfig, title, description, toUser, url string) error {
	payload := map[string]interface{}{
		"touser":  toUser,
		"msgtype": "textcard",
		"agentid": cfg.AgentID,
		"textcard": map[string]string{
			"title":       title,
			"description": description,
			"url":         url,
			"btntxt":      "查看详情",
		},
	}
	body, _ := json.Marshal(payload)

	for attempt := 0; attempt < 2; attempt++ {
		token, err := wecomAccessToken()
		if err != nil {
			return err
		}
		api := "https://qyapi.weixin.qq.com/cgi-bin/message/send?access_token=" + token
		resp, err := wecomHTTP.Post(api, "application/json", bytes.NewReader(body))
		if err != nil {
			return err
		}
		var res struct {
			Errcode int    `json:"errcode"`
			Errmsg  string `json:"errmsg"`
		}
		err = json.NewDecoder(resp.Body).Decode(&res)
		resp.Body.Close()
		if err != nil {
			return err
		}
		if res.Errcode == 0 {
			return nil
		}
		// token 失效：清缓存重试一次
		if res.Errcode == 40014 || res.Errcode == 42001 {
			invalidateWecomToken()
			continue
		}
		return fmt.Errorf("send %d: %s", res.Errcode, res.Errmsg)
	}
	return fmt.Errorf("send retry exhausted")
}

// NotificationEvent 可配置通知的环节（与状态机一致）
type NotificationEvent struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// NotificationEvents 通知配置页展示的环节列表（数码现行流程全部节点）。
// 分化完成后量产流程按"需要裁剪/免裁剪"分叉，两条流程的环节各自配置通知对象。
var NotificationEvents = []NotificationEvent{
	{"created", "订单已创建"},
	{"material_ready", "材料已就位"},
	{"separation_paper_ready", "分化纸已就位"},
	{"separation_completed_cut", "分化已完成（需裁剪）"},
	{"cutting_completed", "裁剪已完成"},
	{"shipped_cut", "出货已完单（需裁剪）"},
	{"separation_completed_direct", "分化已完成（免裁剪）"},
	{"shipped_direct", "出货已完单（免裁剪）"},
	{"line_draft_generated", "线稿已上传"},
	{"line_draft_confirmed", "线稿已确认"},
	{"initial_sample", "初样制作"},
	{"customer_review", "客户审核中"},
	{"customer_approved", "审核已通过"},
}

// NotificationEventKey 根据状态与订单是否需要裁剪，解析出实际的通知环节 key。
// 分化完成后流程分叉：需裁剪走 裁剪已完成→出货已完单，免裁剪直接出货已完单。
func NotificationEventKey(status string, needCutting bool) string {
	switch status {
	case "separation_completed":
		if needCutting {
			return "separation_completed_cut"
		}
		return "separation_completed_direct"
	case "shipped":
		if needCutting {
			return "shipped_cut"
		}
		return "shipped_direct"
	default:
		return status
	}
}

// wecomRuleRecipients 查某通知环节配置的对象（企微 userid 列表）。
// 未配置的环节一律静默不发（含出货已完单，应用户要求已取消全员回退）。
func wecomRuleRecipients(eventKey string) []string {
	var rules []model.NotificationRule
	global.DB.Where("event_key = ?", eventKey).Find(&rules)
	ids := make([]string, 0, len(rules))
	for _, r := range rules {
		ids = append(ids, r.WecomUserid)
	}
	return ids
}

// NotifyStatusChanged 订单推进到某环节 → 按通知规则推送企业微信（go 协程中调用）
func NotifyStatusChanged(orderID uint, status, operator string) {
	notifyOrderCard(orderID, status, operator, false)
}

// NotifyStatusRolledBack 订单被退回到某环节 → 通知该环节配置的人重新处理（go 协程中调用）
func NotifyStatusRolledBack(orderID uint, status, operator string) {
	notifyOrderCard(orderID, status, operator, true)
}

func notifyOrderCard(orderID uint, status, operator string, rolledBack bool) {
	defer func() {
		if r := recover(); r != nil {
			global.LOG.Error("企业微信通知 panic", zap.Any("recover", r))
		}
	}()

	cfg := global.CONFIG.WeCom
	if !cfg.Enabled || cfg.CorpID == "" || cfg.Secret == "" || cfg.AgentID == 0 {
		return
	}

	var order model.ProductionOrder
	if err := global.DB.Preload("Customer").First(&order, "id = ?", orderID).Error; err != nil {
		return
	}

	// 分化完成后按订单"是否需要裁剪"路由到对应流程环节
	eventKey := NotificationEventKey(status, order.NeedCutting)

	recipients := wecomRuleRecipients(eventKey)
	if len(recipients) == 0 {
		return
	}

	customerName := "-"
	if order.Customer != nil {
		customerName = order.Customer.Name
	}

	name := eventKey
	for _, ev := range NotificationEvents {
		if ev.Key == eventKey {
			name = ev.Name
			break
		}
	}

	action, icon := "订单推进", "📦"
	if rolledBack {
		action, icon = "订单退回", "↩️"
	}
	rushTag := ""
	if order.IsRush {
		rushTag = "【加急】"
	}
	title := icon + rushTag + action + "：" + name

	description := ""
	if rolledBack {
		description += "⚠️ 该订单已被退回，请重新处理\n"
	}
	description += fmt.Sprintf(
		"环节：%s\n订单号：%s\n客户：%s\n产品：%s\n数量：%d",
		name, order.OrderNo, customerName, order.ProductName, order.Quantity,
	)
	if operator != "" {
		description += "\n操作人：" + operator
	}
	description += "\n时间：" + time.Now().Format("2006-01-02 15:04")

	url := strings.TrimSuffix(cfg.BaseURL, "/") + "/orders/" + strconv.FormatUint(uint64(order.ID), 10)

	if err := sendWecomTextCard(cfg, title, description, strings.Join(recipients, "|"), url); err != nil {
		global.LOG.Warn("企业微信环节通知发送失败", zap.Uint("order_id", orderID), zap.String("order_no", order.OrderNo), zap.String("status", status), zap.Error(err))
	} else {
		global.LOG.Info("企业微信环节通知已发送", zap.Uint("order_id", orderID), zap.String("order_no", order.OrderNo), zap.String("status", status), zap.String("event_key", eventKey), zap.String("title", title), zap.Strings("to", recipients))
	}
}

// WecomContact 企微通讯录成员（配置通知时选择用）
type WecomContact struct {
	Userid string `json:"userid"`
	Name   string `json:"name"`
}

// FetchWecomContacts 拉取企微通讯录成员（应用可见范围内）
func FetchWecomContacts() ([]WecomContact, error) {
	token, err := wecomAccessToken()
	if err != nil {
		return nil, err
	}
	api := "https://qyapi.weixin.qq.com/cgi-bin/user/list?access_token=" + token + "&department_id=1&fetch_child=1"
	resp, err := wecomHTTP.Get(api)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res struct {
		Errcode int    `json:"errcode"`
		Errmsg  string `json:"errmsg"`
		Userlist []struct {
			Userid string `json:"userid"`
			Name   string `json:"name"`
		} `json:"userlist"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if res.Errcode != 0 {
		return nil, fmt.Errorf("user/list %d: %s", res.Errcode, res.Errmsg)
	}
	contacts := make([]WecomContact, 0, len(res.Userlist))
	for _, u := range res.Userlist {
		contacts = append(contacts, WecomContact{Userid: u.Userid, Name: u.Name})
	}
	return contacts, nil
}
