package manager

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/henda233/tiny-order-manager/model"
)

// orderNum 存储当前最新订单号（包级变量）。
// 单用户系统，不考虑并发竞争。
var orderNum int

// OrderManager 管理订单的 CRUD 与归档操作。
type OrderManager struct {
	db *sql.DB
}

// NewOrderManager 创建 OrderManager 实例。
func NewOrderManager(db *sql.DB) *OrderManager {
	return &OrderManager{db: db}
}

// InitOrderNum 从 DB 加载当前最大 order_num 到内存 orderNum。
// 无记录时 orderNum 保持为 0，下次 Create 从 1 开始。
// 启动时调用一次；重置后若需恢复到 DB 中的最大值也可重新调用。
func (m *OrderManager) InitOrderNum() error {
	var maxNum sql.NullInt64
	err := m.db.QueryRow("SELECT MAX(order_num) FROM orders").Scan(&maxNum)
	if err != nil {
		return fmt.Errorf("InitOrderNum: %w", err)
	}
	if maxNum.Valid {
		orderNum = int(maxNum.Int64)
	}
	return nil
}

// ResetOrderNum 将订单号重置为 0（下次 Create 将从 1 开始）。
func (m *OrderManager) ResetOrderNum() {
	orderNum = 0
}

// List 返回所有活跃（未归档）订单（按 order_id 升序）。
func (m *OrderManager) List() ([]model.Order, error) {
	return m.listByArchive(0)
}

// ListArchived 返回所有已归档订单（按 order_id 升序）。
// 归档订单的 OrderNum 为零值（DB 中有值但无须展示）。
func (m *OrderManager) ListArchived() ([]model.Order, error) {
	return m.listByArchive(1)
}

// listByArchive 是 List/ListArchived 的内部实现。
func (m *OrderManager) listByArchive(archive int) ([]model.Order, error) {
	rows, err := m.db.Query(
		`SELECT order_id, item_id, order_num, order_options, notice, order_time, edit_time, archive
		 FROM orders WHERE archive = ? ORDER BY order_id`, archive,
	)
	if err != nil {
		return nil, fmt.Errorf("listByArchive: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var order model.Order
		var optionsJSON string
		var archiveInt int
		if err := rows.Scan(
			&order.OrderID, &order.ItemID, &order.OrderNum, &optionsJSON,
			&order.Notice, &order.OrderTime, &order.EditTime, &archiveInt,
		); err != nil {
			return nil, fmt.Errorf("listByArchive scan: %w", err)
		}
		if err := order.SetOrderOptionsFromJSON(optionsJSON); err != nil {
			return nil, fmt.Errorf("listByArchive unmarshal options: %w", err)
		}
		order.SetArchiveFromInt(archiveInt)
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listByArchive rows: %w", err)
	}
	return orders, nil
}

// Create 新增订单。
// 入参 order 中 OrderID、OrderNum、OrderTime、EditTime 为零值，
// 由本方法自动填充：从 orderNum 自增取号，时间戳为当前时间。
func (m *OrderManager) Create(order *model.Order) error {
	optionsJSON, err := order.OrderOptionsToJSON()
	if err != nil {
		return fmt.Errorf("Create marshal options: %w", err)
	}

	orderNum++
	order.OrderNum = orderNum
	now := time.Now().Format("2006-01-02 15:04:05")
	order.OrderTime = now
	order.EditTime = now

	result, err := m.db.Exec(
		`INSERT INTO orders (item_id, order_num, order_options, notice, order_time, edit_time, archive)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		order.ItemID, order.OrderNum, optionsJSON, order.Notice,
		order.OrderTime, order.EditTime, order.ArchiveToInt(),
	)
	if err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("Create LastInsertId: %w", err)
	}
	order.OrderID = int(id)
	return nil
}

// Update 根据 id 修改订单的业务字段（ItemID、OrderOptions、Notice）。
// 自动更新 editTime；不修改 OrderNum、OrderTime、Archive。
func (m *OrderManager) Update(id int, order *model.Order) error {
	optionsJSON, err := order.OrderOptionsToJSON()
	if err != nil {
		return fmt.Errorf("Update marshal options: %w", err)
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	result, err := m.db.Exec(
		`UPDATE orders SET item_id = ?, order_options = ?, notice = ?, edit_time = ?
		 WHERE order_id = ?`,
		order.ItemID, optionsJSON, order.Notice, now, id,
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

// Delete 根据 id 物理删除订单（不可恢复）。
func (m *OrderManager) Delete(id int) error {
	result, err := m.db.Exec("DELETE FROM orders WHERE order_id = ?", id)
	if err != nil {
		return fmt.Errorf("Delete: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Archive 将订单标记为归档（SET archive=1）。
func (m *OrderManager) Archive(id int) error {
	result, err := m.db.Exec("UPDATE orders SET archive = 1 WHERE order_id = ?", id)
	if err != nil {
		return fmt.Errorf("Archive: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Unarchive 取消归档（SET archive=0）。
func (m *OrderManager) Unarchive(id int) error {
	result, err := m.db.Exec("UPDATE orders SET archive = 0 WHERE order_id = ?", id)
	if err != nil {
		return fmt.Errorf("Unarchive: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
