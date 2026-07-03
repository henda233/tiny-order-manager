package manager

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/henda233/tiny-order-manager/model"
	_ "modernc.org/sqlite"
)

// setupOrderTestDB 创建内存数据库并建 items + orders 表。
func setupOrderTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			item_id   INTEGER PRIMARY KEY AUTOINCREMENT,
			item_name TEXT    NOT NULL,
			options   TEXT    NOT NULL DEFAULT '[]',
			price     REAL    NOT NULL
		);
		CREATE TABLE IF NOT EXISTS orders (
			order_id      INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id       INTEGER NOT NULL,
			order_num     INTEGER NOT NULL,
			order_options TEXT    NOT NULL DEFAULT '[]',
			notice        TEXT    NOT NULL DEFAULT '',
			order_time    TEXT    NOT NULL,
			edit_time     TEXT    NOT NULL,
			archive       INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY (item_id) REFERENCES items(item_id)
		);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}

	// 插入一条商品供订单引用
	_, err = db.Exec("INSERT INTO items (item_name, options, price) VALUES (?, ?, ?)", "肠粉", "[]", 6.0)
	if err != nil {
		t.Fatalf("insert default item: %v", err)
	}

	// 每个测试开始时重置 orderNum
	orderNum = 0

	return db
}

// insertOrder 插入一条订单并返回 *model.Order（含回填字段）。
func insertOrder(t *testing.T, db *sql.DB, itemID int, options []bool, notice string, archive bool) *model.Order {
	t.Helper()
	order := &model.Order{
		ItemID:       itemID,
		OrderOptions: options,
		Notice:       notice,
		Archive:      archive,
	}
	m := NewOrderManager(db)
	if err := m.Create(order); err != nil {
		t.Fatalf("insertOrder Create: %v", err)
	}
	return order
}

// ==================== InitOrderNum / ResetOrderNum ====================

func TestOrderManager_InitOrderNum_Empty(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0 // 确保初始状态
	m := NewOrderManager(db)

	err := m.InitOrderNum()
	if err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}
	if orderNum != 0 {
		t.Fatalf("expected orderNum 0 for empty DB, got %d", orderNum)
	}
}

func TestOrderManager_InitOrderNum_WithOrders(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	// 先创建几条订单，orderNum 会自增
	insertOrder(t, db, 1, nil, "", false) // orderNum = 1
	insertOrder(t, db, 1, nil, "", false) // orderNum = 2
	insertOrder(t, db, 1, nil, "", false) // orderNum = 3

	// 模拟重启：orderNum 归零，再 InitOrderNum
	orderNum = 0
	err := m.InitOrderNum()
	if err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}
	if orderNum != 3 {
		t.Fatalf("expected orderNum 3 (max from DB), got %d", orderNum)
	}
}

func TestOrderManager_ResetOrderNum(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	insertOrder(t, db, 1, nil, "", false) // orderNum = 1
	if orderNum != 1 {
		t.Fatalf("after insert, expected orderNum 1, got %d", orderNum)
	}

	m.ResetOrderNum()
	if orderNum != 0 {
		t.Fatalf("after reset, expected orderNum 0, got %d", orderNum)
	}

	// 验证下次 Create 从 1 开始
	order2 := &model.Order{ItemID: 1}
	if err := m.Create(order2); err != nil {
		t.Fatalf("Create after reset: %v", err)
	}
	if order2.OrderNum != 1 {
		t.Fatalf("expected OrderNum 1 after reset, got %d", order2.OrderNum)
	}
}

// ==================== List / ListArchived ====================

func TestOrderManager_List_ActiveOnly(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	active1 := insertOrder(t, db, 1, []bool{true}, "note1", false)
	insertOrder(t, db, 1, []bool{false}, "note2", true) // 归档的
	active2 := insertOrder(t, db, 1, nil, "", false)

	orders, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(orders) != 2 {
		t.Fatalf("expected 2 active orders, got %d", len(orders))
	}
	if orders[0].OrderID != active1.OrderID || orders[1].OrderID != active2.OrderID {
		t.Fatalf("expected order IDs %d and %d, got %d and %d",
			active1.OrderID, active2.OrderID, orders[0].OrderID, orders[1].OrderID)
	}
	for _, o := range orders {
		if o.Archive {
			t.Fatalf("active list should not contain archived order (id=%d)", o.OrderID)
		}
	}
}

func TestOrderManager_ListArchived(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	insertOrder(t, db, 1, nil, "", false)                // 活跃的
	archived := insertOrder(t, db, 1, []bool{true}, "归档", true)

	orders, err := m.ListArchived()
	if err != nil {
		t.Fatalf("ListArchived: %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("expected 1 archived order, got %d", len(orders))
	}
	if orders[0].OrderID != archived.OrderID {
		t.Fatalf("expected order ID %d, got %d", archived.OrderID, orders[0].OrderID)
	}
	if !orders[0].Archive {
		t.Fatal("expected archived order to have Archive=true")
	}
}

// ==================== Create ====================

func TestOrderManager_Create(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	order := &model.Order{
		ItemID:       1,
		OrderOptions: []bool{true, false, true},
		Notice:       "少盐",
	}
	err := m.Create(order)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if order.OrderID != 1 {
		t.Fatalf("expected OrderID 1, got %d", order.OrderID)
	}
	if order.OrderNum != 1 {
		t.Fatalf("expected OrderNum 1, got %d", order.OrderNum)
	}
	if order.OrderTime == "" {
		t.Fatal("expected OrderTime to be filled")
	}
	if order.EditTime == "" {
		t.Fatal("expected EditTime to be filled")
	}
	if order.OrderTime != order.EditTime {
		t.Fatalf("OrderTime (%q) and EditTime (%q) should be equal on Create", order.OrderTime, order.EditTime)
	}

	// 从 DB 验证
	orders, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("expected 1 order in DB, got %d", len(orders))
	}
	if orders[0].Notice != "少盐" {
		t.Fatalf("expected Notice '少盐', got %q", orders[0].Notice)
	}
	if len(orders[0].OrderOptions) != 3 || !orders[0].OrderOptions[0] || orders[0].OrderOptions[1] || !orders[0].OrderOptions[2] {
		t.Fatalf("unexpected OrderOptions: %v", orders[0].OrderOptions)
	}
}

func TestOrderManager_Create_OrderNumSequence(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	nums := make([]int, 3)
	for i := 0; i < 3; i++ {
		order := &model.Order{ItemID: 1}
		if err := m.Create(order); err != nil {
			t.Fatalf("Create %d: %v", i+1, err)
		}
		nums[i] = order.OrderNum
	}

	if nums[0] != 1 || nums[1] != 2 || nums[2] != 3 {
		t.Fatalf("expected orderNum sequence [1,2,3], got %v", nums)
	}
}

// ==================== Update ====================

func TestOrderManager_Update(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	created := insertOrder(t, db, 1, []bool{true}, "原备注", false)
	oldOrderTime := created.OrderTime

	update := &model.Order{
		ItemID:       1,
		OrderOptions: []bool{false, true},
		Notice:       "新备注",
	}
	err := m.Update(created.OrderID, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// 从 DB 验证
	orders, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
	got := orders[0]
	if got.Notice != "新备注" {
		t.Fatalf("expected Notice '新备注', got %q", got.Notice)
	}
	if len(got.OrderOptions) != 2 || got.OrderOptions[0] || !got.OrderOptions[1] {
		t.Fatalf("unexpected OrderOptions: %v", got.OrderOptions)
	}
	// Update 不应修改 OrderNum 和 OrderTime
	if got.OrderNum != created.OrderNum {
		t.Fatalf("OrderNum should not change: was %d, got %d", created.OrderNum, got.OrderNum)
	}
	if got.OrderTime != oldOrderTime {
		t.Fatalf("OrderTime should not change: was %q, got %q", oldOrderTime, got.OrderTime)
	}
	// EditTime 应非空（是否变化取决于执行速度，秒级精度可能相同）
	if got.EditTime == "" {
		t.Fatal("EditTime should not be empty")
	}
}

func TestOrderManager_Update_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	update := &model.Order{ItemID: 1}
	err := m.Update(999, update)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

// ==================== Delete ====================

func TestOrderManager_Delete(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	created := insertOrder(t, db, 1, nil, "", false)

	err := m.Delete(created.OrderID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	orders, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(orders) != 0 {
		t.Fatalf("expected no orders after Delete, got %d", len(orders))
	}
}

func TestOrderManager_Delete_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	err := m.Delete(999)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

// ==================== Archive / Unarchive ====================

func TestOrderManager_Archive(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	created := insertOrder(t, db, 1, nil, "", false)

	err := m.Archive(created.OrderID)
	if err != nil {
		t.Fatalf("Archive: %v", err)
	}

	// List 不应包含
	active, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected 0 active orders, got %d", len(active))
	}

	// ListArchived 应包含
	archived, err := m.ListArchived()
	if err != nil {
		t.Fatalf("ListArchived: %v", err)
	}
	if len(archived) != 1 {
		t.Fatalf("expected 1 archived order, got %d", len(archived))
	}
	if !archived[0].Archive {
		t.Fatal("expected Archive=true")
	}
}

func TestOrderManager_Archive_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	err := m.Archive(999)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestOrderManager_Unarchive(t *testing.T) {
	db := setupOrderTestDB(t)
	orderNum = 0
	m := NewOrderManager(db)

	created := insertOrder(t, db, 1, nil, "", true) // 直接插入归档订单

	err := m.Unarchive(created.OrderID)
	if err != nil {
		t.Fatalf("Unarchive: %v", err)
	}

	// List 应包含
	active, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(active) != 1 {
		t.Fatalf("expected 1 active order, got %d", len(active))
	}
	if active[0].Archive {
		t.Fatal("expected Archive=false after unarchive")
	}

	// ListArchived 不应包含
	archived, err := m.ListArchived()
	if err != nil {
		t.Fatalf("ListArchived: %v", err)
	}
	if len(archived) != 0 {
		t.Fatalf("expected 0 archived orders, got %d", len(archived))
	}
}

func TestOrderManager_Unarchive_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	m := NewOrderManager(db)

	err := m.Unarchive(999)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}
