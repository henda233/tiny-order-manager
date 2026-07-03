// Package model 定义订单管理系统的领域数据结构。
package model

import "encoding/json"

// User 表示系统用户。
type User struct {
	UserID   int    `json:"userId"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Item 表示商品。
// Options 在内存中为 []string；写入数据库时通过 OptionsToJSON 序列化为 JSON 字符串。
type Item struct {
	ItemID   int      `json:"itemId"`
	ItemName string   `json:"itemName"`
	Options  []string `json:"options"`
	Price    float64  `json:"price"`
}

// GetOptions 安全返回 Options 切片，nil 时返回空切片。
func (i *Item) GetOptions() []string {
	if i.Options == nil {
		return []string{}
	}
	return i.Options
}

// OptionsToJSON 将 Options 序列化为 JSON 字符串，用于写入 SQLite TEXT 字段。
func (i *Item) OptionsToJSON() (string, error) {
	if i.Options == nil {
		return "[]", nil
	}
	b, err := json.Marshal(i.Options)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SetOptionsFromJSON 从 JSON 字符串反序列化到 Options，用于从 SQLite TEXT 字段读取。
func (i *Item) SetOptionsFromJSON(jsonStr string) error {
	if jsonStr == "" {
		i.Options = []string{}
		return nil
	}
	return json.Unmarshal([]byte(jsonStr), &i.Options)
}

// Order 表示订单。
// OrderOptions 在内存中为 []bool；写入数据库时通过 OrderOptionsToJSON 序列化为 JSON 字符串。
// Archive 在 SQLite 中以 INTEGER（0/1）存储。
type Order struct {
	OrderID      int    `json:"orderId"`
	ItemID       int    `json:"itemId"`
	OrderNum     int    `json:"orderNum"`
	OrderOptions []bool `json:"orderOptions"`
	Notice       string `json:"notice"`
	OrderTime    string `json:"orderTime"`
	EditTime     string `json:"editTime"`
	Archive      bool   `json:"archive"`
}

// GetOrderOptions 安全返回 OrderOptions 切片，nil 时返回空切片。
func (o *Order) GetOrderOptions() []bool {
	if o.OrderOptions == nil {
		return []bool{}
	}
	return o.OrderOptions
}

// OrderOptionsToJSON 将 OrderOptions 序列化为 JSON 字符串，用于写入 SQLite TEXT 字段。
func (o *Order) OrderOptionsToJSON() (string, error) {
	if o.OrderOptions == nil {
		return "[]", nil
	}
	b, err := json.Marshal(o.OrderOptions)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SetOrderOptionsFromJSON 从 JSON 字符串反序列化到 OrderOptions，用于从 SQLite TEXT 字段读取。
func (o *Order) SetOrderOptionsFromJSON(jsonStr string) error {
	if jsonStr == "" {
		o.OrderOptions = []bool{}
		return nil
	}
	return json.Unmarshal([]byte(jsonStr), &o.OrderOptions)
}

// ArchiveToInt 将 bool 转换为 SQLite INTEGER（true→1，false→0）。
func (o *Order) ArchiveToInt() int {
	if o.Archive {
		return 1
	}
	return 0
}

// SetArchiveFromInt 从 SQLite INTEGER 恢复 bool（1→true，0→false）。
func (o *Order) SetArchiveFromInt(v int) {
	o.Archive = v != 0
}
