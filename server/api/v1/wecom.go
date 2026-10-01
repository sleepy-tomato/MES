package v1

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"mes-server/global"
	"mes-server/model"
	"mes-server/service"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// WeComAPI 企业微信回调
// 用途：后台"接收消息服务器URL"保存时会 GET 验证本接口（解密回显 echostr），
// 这是配置"企业可信IP"的前置条件。当前业务只做单向推送，不处理成员发来的消息。
type WeComAPI struct{}

// wecomSignature 回调签名：sha1(字典序排序(token, timestamp, nonce, encrypt))
func wecomSignature(token, timestamp, nonce, encrypt string) string {
	parts := []string{token, timestamp, nonce, encrypt}
	sort.Strings(parts)
	sum := sha1.Sum([]byte(strings.Join(parts, "")))
	return fmt.Sprintf("%x", sum)
}

// wecomDecrypt 企业微信回包解密：AES-256-CBC，
// 密文结构 = 16字节随机串 + 4字节消息长度(网络序) + 消息明文 + corpid，PKCS7 填充
func wecomDecrypt(encodingAESKey, b64Ciphertext string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(encodingAESKey + "=")
	if err != nil || len(key) != 32 {
		return "", errors.New("EncodingAESKey 无效")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(b64Ciphertext)
	if err != nil || len(ciphertext) < 32 || len(ciphertext)%aes.BlockSize != 0 {
		return "", errors.New("密文格式无效")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	mode := cipher.NewCBCDecrypter(block, key[:16])
	mode.CryptBlocks(ciphertext, ciphertext)

	// 去 PKCS7 填充
	pad := int(ciphertext[len(ciphertext)-1])
	if pad <= 0 || pad > aes.BlockSize || len(ciphertext) < pad {
		return "", errors.New("填充无效")
	}
	plain := ciphertext[:len(ciphertext)-pad]
	if len(plain) < 20 {
		return "", errors.New("明文过短")
	}
	msgLen := binary.BigEndian.Uint32(plain[16:20])
	if int(msgLen)+20 > len(plain) {
		return "", errors.New("消息长度无效")
	}
	return string(plain[20 : 20+msgLen]), nil
}

// Callback 接收消息服务器验证与回调（公开路由）
func (a *WeComAPI) Callback(c *gin.Context) {
	cfg := global.CONFIG.WeCom
	if cfg.CallbackToken == "" || cfg.CallbackAESKey == "" {
		c.String(400, "wecom callback not configured")
		return
	}

	msgSignature := c.Query("msg_signature")
	timestamp := c.Query("timestamp")
	nonce := c.Query("nonce")

	// 后台保存时的 URL 有效性验证：校验签名 → 解密 echostr → 明文回显
	if c.Request.Method == "GET" {
		echostr := c.Query("echostr")
		if wecomSignature(cfg.CallbackToken, timestamp, nonce, echostr) != msgSignature {
			global.LOG.Warn("企业微信回调验签失败", zap.String("ip", c.ClientIP()))
			c.String(400, "bad signature")
			return
		}
		plain, err := wecomDecrypt(cfg.CallbackAESKey, echostr)
		if err != nil {
			global.LOG.Warn("企业微信 echostr 解密失败", zap.Error(err))
			c.String(400, "decrypt failed")
			return
		}
		c.String(200, plain)
		return
	}

	// 成员在应用里发消息的 POST 推送：当前业务不处理，按协议回空表示无需回复
	body, _ := io.ReadAll(c.Request.Body)
	_ = body
	c.String(200, "")
}

// Contacts 拉取企微通讯录成员（通知配置选人用）
func (a *WeComAPI) Contacts(c *gin.Context) {
	contacts, err := service.FetchWecomContacts()
	if err != nil {
		global.LOG.Warn("拉取企微通讯录失败", zap.Error(err))
		utils.Error(c, 500, "拉取企微通讯录失败："+err.Error())
		return
	}
	utils.Success(c, contacts)
}

// GetNotificationRules 读取通知环节列表与规则
func (a *WeComAPI) GetNotificationRules(c *gin.Context) {
	var rules []model.NotificationRule
	global.DB.Order("event_key ASC, id ASC").Find(&rules)
	utils.Success(c, gin.H{
		"events": service.NotificationEvents,
		"rules":  rules,
	})
}

// SaveNotificationRules 保存通知规则（整体替换，事务保证一致）
func (a *WeComAPI) SaveNotificationRules(c *gin.Context) {
	var req struct {
		Rules []struct {
			EventKey    string `json:"event_key" binding:"required"`
			WecomUserid string `json:"wecom_userid" binding:"required"`
			UserName    string `json:"user_name"`
		} `json:"rules" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	// 合法性：环节 key 必须在已知列表中，防止拼错导致永远不触发
	valid := make(map[string]bool, len(service.NotificationEvents))
	for _, ev := range service.NotificationEvents {
		valid[ev.Key] = true
	}
	for _, r := range req.Rules {
		if !valid[r.EventKey] {
			utils.BadRequest(c, "未知的通知环节："+r.EventKey)
			return
		}
	}

	err := global.DB.Transaction(func(tx *gorm.DB) error {
		// 硬删除：软删除的旧行仍占用 (event_key, wecom_userid) 唯一索引，
		// 会导致重复保存同一成员时插入冲突、整个保存失败
		if err := tx.Unscoped().Where("1 = 1").Delete(&model.NotificationRule{}).Error; err != nil {
			return err
		}
		for _, r := range req.Rules {
			row := model.NotificationRule{EventKey: r.EventKey, WecomUserid: r.WecomUserid, UserName: r.UserName}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		utils.Error(c, 500, "保存失败，请重试")
		return
	}
	utils.Success(c, nil)
}

// ListHiddenContacts 已隐藏的企微成员（通知配置名单过滤用）
func (a *WeComAPI) ListHiddenContacts(c *gin.Context) {
	var list []model.WecomHiddenContact
	global.DB.Order("id ASC").Find(&list)
	utils.Success(c, list)
}

// HideContact 隐藏成员：通知配置名单不再显示，且清掉指向该成员的通知规则（隐藏即不再参与任何通知）
func (a *WeComAPI) HideContact(c *gin.Context) {
	var input struct {
		WecomUserid string `json:"wecom_userid" binding:"required"`
		UserName    string `json:"user_name"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	input.WecomUserid = strings.TrimSpace(input.WecomUserid)

	var cnt int64
	global.DB.Model(&model.WecomHiddenContact{}).Where("wecom_userid = ?", input.WecomUserid).Count(&cnt)
	if cnt == 0 {
		row := model.WecomHiddenContact{WecomUserid: input.WecomUserid, UserName: strings.TrimSpace(input.UserName)}
		if err := global.DB.Create(&row).Error; err != nil {
			utils.Error(c, 500, "隐藏失败，请重试")
			return
		}
	}
	// 隐藏即退出通知：清掉指向该成员的规则
	global.DB.Where("wecom_userid = ?", input.WecomUserid).Delete(&model.NotificationRule{})
	utils.Success(c, nil)
}

// UnhideContact 恢复显示（硬删除，避免软删行占用唯一索引导致无法再次隐藏）
func (a *WeComAPI) UnhideContact(c *gin.Context) {
	userid := c.Param("userid")
	global.DB.Unscoped().Where("wecom_userid = ?", userid).Delete(&model.WecomHiddenContact{})
	utils.Success(c, nil)
}
