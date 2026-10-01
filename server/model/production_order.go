package model

// ProductionOrder 生产单
type ProductionOrder struct {
	BaseModel
	OrderNo              string    `gorm:"size:30;uniqueIndex;not null" json:"order_no"`
	CustomerID           uint      `gorm:"not null;index" json:"customer_id"`
	Customer             *Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	ProductName          string    `gorm:"size:200;not null" json:"product_name"`
	ProductCode          string    `gorm:"size:100;index" json:"product_code"`
	Quantity             int       `gorm:"not null;default:0" json:"quantity"`
	Material             string    `gorm:"size:100;default:''" json:"material"`     // 产品材料
	Unit                 string    `gorm:"size:20;default:''" json:"unit"`           // 单位：件/米/套/...
	UnitPrice            float64   `gorm:"type:decimal(10,2);default:0" json:"unit_price"` // 单价
	PrintType            string    `gorm:"size:20;not null" json:"print_type"` // digital（丝网 screen 已下线，仅历史数据存在）
	OrderType            string    `gorm:"size:20;default:''" json:"order_type"` // sample=打样单 / mass=量产单（仅数码印花使用）
	ProductionMethod     string    `gorm:"size:20;default:''" json:"production_method"` // 生产方式：piece=片印 / batch=批印
	MachineID            uint      `gorm:"default:0" json:"machine_id"`                 // 生产机器
	Machine              *Machine  `gorm:"foreignKey:MachineID" json:"machine,omitempty"`
	ArchivePath          string    `gorm:"size:255;default:''" json:"archive_path"` // 档案路径
	Pressurized          bool      `gorm:"default:false" json:"pressurized"`        // 加压
	Temperature          string    `gorm:"size:50;default:''" json:"temperature"`   // 温度
	Speed                string    `gorm:"size:50;default:''" json:"speed"`         // 转速
	IsRush               bool      `gorm:"default:false;index" json:"is_rush"`      // 加急（列表置顶+角标显示）
	NeedCutting          bool      `gorm:"not null" json:"need_cutting"`            // 是否需要裁剪（量产单：否则分化完成后直接出货完单；false 不能加 default 标签，否则零值会被 GORM 跳过写入）
	ArtworkURLs          string    `gorm:"type:text" json:"artwork_urls"`           // 图稿，JSON 数组
	CurrentStatus        string    `gorm:"size:30;not null;default:created;index" json:"current_status"`
	LineDraftFile        string    `gorm:"size:500" json:"line_draft_file"`
	PrintLength          float64   `gorm:"type:decimal(10,2);default:0" json:"print_length"` // 打纸数（米），数码印刷用
	MaterialReady        bool      `gorm:"default:false" json:"material_ready"`
	CurrentSampleVersion int       `gorm:"default:0" json:"current_sample_version"`
	CreatedBy            *uint     `json:"created_by"`
}

func (ProductionOrder) TableName() string {
	return "orders"
}
