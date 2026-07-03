package manager

import (
	"database/sql"
	"fmt"

	"github.com/henda233/tiny-order-manager/model"
)

// ItemManager 管理商品的 CRUD 操作。
type ItemManager struct {
	db *sql.DB
}

// NewItemManager 创建 ItemManager 实例。
func NewItemManager(db *sql.DB) *ItemManager {
	return &ItemManager{db: db}
}

// List 返回所有商品列表（按 item_id 升序）。
func (m *ItemManager) List() ([]model.Item, error) {
	rows, err := m.db.Query("SELECT item_id, item_name, options, price FROM items ORDER BY item_id")
	if err != nil {
		return nil, fmt.Errorf("List: %w", err)
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item model.Item
		var optionsJSON string
		if err := rows.Scan(&item.ItemID, &item.ItemName, &optionsJSON, &item.Price); err != nil {
			return nil, fmt.Errorf("List scan: %w", err)
		}
		if err := item.SetOptionsFromJSON(optionsJSON); err != nil {
			return nil, fmt.Errorf("List unmarshal options: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("List rows: %w", err)
	}
	return items, nil
}

// Get 根据 id 返回单个商品。不存在时返回 sql.ErrNoRows。
func (m *ItemManager) Get(id int) (*model.Item, error) {
	var item model.Item
	var optionsJSON string
	err := m.db.QueryRow(
		"SELECT item_id, item_name, options, price FROM items WHERE item_id = ?", id,
	).Scan(&item.ItemID, &item.ItemName, &optionsJSON, &item.Price)
	if err != nil {
		return nil, fmt.Errorf("Get: %w", err)
	}
	if err := item.SetOptionsFromJSON(optionsJSON); err != nil {
		return nil, fmt.Errorf("Get unmarshal options: %w", err)
	}
	return &item, nil
}

// Create 新增商品。item.ItemID 被忽略（由 DB 自增）；插入成功后 item.ItemID 会被回填。
func (m *ItemManager) Create(item *model.Item) error {
	optionsJSON, err := item.OptionsToJSON()
	if err != nil {
		return fmt.Errorf("Create marshal options: %w", err)
	}
	result, err := m.db.Exec(
		"INSERT INTO items (item_name, options, price) VALUES (?, ?, ?)",
		item.ItemName, optionsJSON, item.Price,
	)
	if err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("Create LastInsertId: %w", err)
	}
	item.ItemID = int(id)
	return nil
}

// Update 根据 id 修改商品所有字段（item_name、options、price）。
func (m *ItemManager) Update(id int, item *model.Item) error {
	optionsJSON, err := item.OptionsToJSON()
	if err != nil {
		return fmt.Errorf("Update marshal options: %w", err)
	}
	result, err := m.db.Exec(
		"UPDATE items SET item_name = ?, options = ?, price = ? WHERE item_id = ?",
		item.ItemName, optionsJSON, item.Price, id,
	)
	if err != nil {
		return fmt.Errorf("Update: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete 根据 id 物理删除商品。
func (m *ItemManager) Delete(id int) error {
	result, err := m.db.Exec("DELETE FROM items WHERE item_id = ?", id)
	if err != nil {
		return fmt.Errorf("Delete: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
