package v1

import (
	"fmt"
	"math"
	"mime"
	"time"

	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// ShippingAPI 发货单 API
type ShippingAPI struct{}

// numberToChinese 数字转中文大写
func numberToChinese(n float64) string {
	if n < 0.005 {
		return "零元整"
	}

	digits := []string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}
	units := []string{"", "拾", "佰", "仟"}
	bigUnits := []string{"", "万", "亿"}

	intPart := int64(math.Floor(n + 0.5))
	if intPart == 0 {
		return "零元整"
	}

	segments := []int64{}
	temp := intPart
	for temp > 0 {
		segments = append(segments, temp%10000)
		temp /= 10000
	}

	result := ""
	for i := len(segments) - 1; i >= 0; i-- {
		seg := segments[i]
		segStr := segmentToChinese(seg, digits, units)
		if segStr == "" {
			if i < len(segments)-1 {
				runes := []rune(result)
				if len(runes) > 0 && runes[len(runes)-1] != '零' {
					result += "零"
				}
			}
			continue
		}
		result += segStr + bigUnits[i]
	}

	runes := []rune(result)
	for len(runes) > 0 && runes[len(runes)-1] == '零' {
		runes = runes[:len(runes)-1]
	}
	result = string(runes)

	if result == "" {
		result = "零"
	}
	return result + "元整"
}

func segmentToChinese(n int64, digits, units []string) string {
	if n == 0 {
		return ""
	}
	s := fmt.Sprintf("%04d", n)
	res := ""
	prevZero := false

	for j := 0; j < 4; j++ {
		digit := int(s[j] - '0')
		if digit != 0 {
			if prevZero && len(res) > 0 {
				res += "零"
			}
			res += digits[digit] + units[3-j]
			prevZero = false
		} else {
			if len(res) > 0 {
				prevZero = true
			}
		}
	}
	return res
}

// Export 生成并下载发货单 Excel
func (a *ShippingAPI) Export(c *gin.Context) {
	id := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.Preload("Customer").First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	// 丝网印刷已下线，统一使用数码模板
	a.digitalExport(f, &order)

	buf, err := f.WriteToBuffer()
	if err != nil {
		utils.Error(c, 500, "生成失败")
		return
	}

	fileName := fmt.Sprintf("数码送货单_%s_%s.xlsx", order.OrderNo, time.Now().Format("20060102"))

	// RFC 6266：中文文件名需按 filename* 编码，避免乱码/头截断
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// ==================== 数码出货单 ====================
// 严格匹配 数码印刷.xls 模板格式
// 公司：晋江市汛彩兴印花工贸有限公司

func (a *ShippingAPI) digitalExport(f *excelize.File, order *model.ProductionOrder) {
	sheetName := "Sheet1"

	// 送货日期
	deliveryDate := time.Now().Format("2006年1月2日")

	// 金额
	qty := float64(order.Quantity)
	unitPrice := order.UnitPrice
	lineAmount := qty * unitPrice

	// === 列宽 - 严格匹配模板 ===
	f.SetColWidth(sheetName, "A", "A", 13.71)
	f.SetColWidth(sheetName, "B", "B", 28.71)
	f.SetColWidth(sheetName, "C", "C", 6.71)
	f.SetColWidth(sheetName, "D", "D", 10.71)
	f.SetColWidth(sheetName, "E", "E", 11.71)
	f.SetColWidth(sheetName, "F", "F", 9.71)
	f.SetColWidth(sheetName, "G", "G", 15.71)
	f.SetColWidth(sheetName, "H", "H", 2.71)
	f.SetColWidth(sheetName, "I", "I", 9.0)

	// === 行高 - 严格匹配模板 9 行 ===
	f.SetRowHeight(sheetName, 1, 32.0)
	f.SetRowHeight(sheetName, 2, 15.5)
	f.SetRowHeight(sheetName, 3, 15.5)
	f.SetRowHeight(sheetName, 4, 20.0)
	f.SetRowHeight(sheetName, 5, 20.0)
	f.SetRowHeight(sheetName, 6, 20.0)
	f.SetRowHeight(sheetName, 7, 20.0)
	f.SetRowHeight(sheetName, 8, 32.0)
	f.SetRowHeight(sheetName, 9, 15.5)

	// === 样式 ===

	// 标题 - 等线 Light 18pt
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "等线 Light", Size: 18},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	// NO. - 等线 Light 16pt, 红色
	noStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "等线 Light", Size: 16, Color: "FF0000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	// 联次标签 - 宋体 10pt (模板使用宋体)
	lianciStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "宋体", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})

	// 普通文字 - 等线 Light 12pt
	normal12, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "等线 Light", Size: 12},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})

	// 条款 - 等线 Light 9pt 自动换行
	terms9, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "等线 Light", Size: 9},
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})

	// 数据区边框样式
	borderLeft, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Family: "等线 Light", Size: 12},
		Border: []excelize.Border{
			{Type: "left", Style: 1}, {Type: "top", Style: 1},
			{Type: "right", Style: 1}, {Type: "bottom", Style: 1},
		},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})

	borderCenter, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Family: "等线 Light", Size: 12},
		Border: []excelize.Border{
			{Type: "left", Style: 1}, {Type: "top", Style: 1},
			{Type: "right", Style: 1}, {Type: "bottom", Style: 1},
		},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	// 订单号截断：前四位 2026 → 26（模板列宽限制）
	orderNo := order.OrderNo
	if len(orderNo) >= 2 {
		orderNo = orderNo[2:]
	}

	// === Row 1: 标题 + NO + 联次 ===
	f.SetCellValue(sheetName, "A1", "晋江市汛彩兴印花工贸有限公司     送货单")
	f.SetCellValue(sheetName, "G1", "NO.")

	f.SetCellStyle(sheetName, "A1", "F1", titleStyle)
	f.MergeCell(sheetName, "A1", "F1")

	f.SetCellStyle(sheetName, "G1", "G1", noStyle)

	// H1:H9 联次列（三大联合并在一列，垂直排列）
	f.SetCellValue(sheetName, "H1", "白\n联\n存\n根\n\n黄\n联\n客\n户\n\n红\n联\n结\n算")
	f.SetCellStyle(sheetName, "H1", "H9", lianciStyle)
	f.MergeCell(sheetName, "H1", "H9")

	// === Row 2: 收货单位 + 送货日期 ===
	f.SetCellValue(sheetName, "A2", "收货单位：")
	f.SetCellValue(sheetName, "B2", order.Customer.Name)
	f.SetCellValue(sheetName, "F2", "送货日期：")
	f.SetCellValue(sheetName, "G2", deliveryDate)

	f.SetCellStyle(sheetName, "A2", "A2", normal12)
	f.SetCellStyle(sheetName, "B2", "E2", normal12)
	f.SetCellStyle(sheetName, "F2", "G2", normal12)
	f.MergeCell(sheetName, "B2", "E2")

	// === Row 3: 表头 ===
	headers := []string{"订单号", "印花内容", "单位", "数量", "单价(元)", "金额(元)", "备注"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c3", 'A'+i)
		f.SetCellValue(sheetName, cell, h)
	}
	f.SetCellStyle(sheetName, "A3", "G3", borderCenter)

	// === Row 4-6: 数据区（3 行数据，Row 4 填实际数据） ===
	f.SetCellValue(sheetName, "A4", orderNo)
	f.SetCellValue(sheetName, "B4", order.ProductName)
	f.SetCellValue(sheetName, "C4", order.Unit)
	f.SetCellValue(sheetName, "D4", order.Quantity)
	f.SetCellValue(sheetName, "E4", unitPrice)
	f.SetCellValue(sheetName, "F4", lineAmount)

	for r := 4; r <= 6; r++ {
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), borderCenter)
		f.SetCellStyle(sheetName, fmt.Sprintf("C%d", r), fmt.Sprintf("F%d", r), borderCenter)
		f.SetCellStyle(sheetName, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), borderLeft)
		f.SetCellStyle(sheetName, fmt.Sprintf("G%d", r), fmt.Sprintf("G%d", r), borderLeft)
	}

	// Row 5-6: 空行只有边框，不填内容

	// === Row 7: 合计 ===
	amountChinese := numberToChinese(lineAmount)
	f.SetCellValue(sheetName, "A7", "合计(人民币大写)：")
	f.SetCellValue(sheetName, "C7", amountChinese)
	f.SetCellValue(sheetName, "F7", lineAmount)

	f.SetCellStyle(sheetName, "A7", "A7", borderLeft)
	f.SetCellStyle(sheetName, "B7", "B7", borderLeft)
	f.SetCellStyle(sheetName, "C7", "E7", borderLeft)
	f.SetCellStyle(sheetName, "F7", "F7", borderCenter)
	f.SetCellStyle(sheetName, "G7", "G7", borderLeft)

	f.MergeCell(sheetName, "A7", "B7")
	f.MergeCell(sheetName, "C7", "E7")

	// === Row 8: 条款 ===
	f.SetCellValue(sheetName, "A8",
		"·货物接收后请认真核对颜色、材质、数量，如有异常在7日内告知,如逾期默认为无异议。\n"+
			"·为确保产品质量，建议先完成试做确认。若未经验证直接投入大货生产，本公司将无法承担相关责任。")
	f.SetCellStyle(sheetName, "A8", "G8", terms9)
	f.MergeCell(sheetName, "A8", "G8")

	// === Row 9: 签名 ===
	f.SetCellValue(sheetName, "A9", "送货经手人：")
	f.SetCellValue(sheetName, "E9", "收货单位签收：")

	f.SetCellStyle(sheetName, "A9", "D9", normal12)
	f.SetCellStyle(sheetName, "E9", "G9", normal12)
	f.MergeCell(sheetName, "E9", "F9")

	// === 打印: portrait，匹配模板 ===
	orientation := "portrait"
	paperSize := 151
	f.SetPageLayout(sheetName, &excelize.PageLayoutOptions{
		Orientation: &orientation,
		Size:        &paperSize,
	})
	left := 0.315
	right := 0.0
	top := 0.393
	bottom := 0.393
	f.SetPageMargins(sheetName, &excelize.PageLayoutMarginsOptions{
		Left: &left, Right: &right, Top: &top, Bottom: &bottom,
	})
}
