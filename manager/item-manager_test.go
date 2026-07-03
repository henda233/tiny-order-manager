package manager

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/henda233/tiny-order-manager/model"
	_ "modernc.org/sqlite"
)

// setupItemTestDB 创建内存数据库并建 items 表。
func setupItemTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS items (
		item_id   INTEGER PRIMARY KEY AUTOINCREMENT,
		item_name TEXT    NOT NULL,
		options   TEXT    NOT NULL DEFAULT '[]',
		price     REAL    NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create items table: %v", err)
	}

	return db
}

// insertItem 向 DB 插入一条商品并返回 *model.Item（含回填的 ItemID）。
func insertItem(t *testing.T, db *sql.DB, name string, options []string, price float64) *model.Item {
	t.Helper()
	item := &model.Item{ItemName: name, Options: options, Price: price}
	m := NewItemManager(db)
	if err := m.Create(item); err != nil {
		t.Fatalf("insertItem Create: %v", err)
	}
	return item
}

// ==================== List ====================

func TestItemManager_List_Empty(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	items, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty list, got %d items", len(items))
	}
}

func TestItemManager_List_WithItems(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	insertItem(t, db, "肠粉", []string{"加辣", "加蛋"}, 6.0)
	insertItem(t, db, "豆浆", nil, 2.0)

	items, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	// 验证 Options JSON 往返
	if len(items[0].Options) != 2 || items[0].Options[0] != "加辣" || items[0].Options[1] != "加蛋" {
		t.Fatalf("unexpected options[0]: %v", items[0].Options)
	}
	if len(items[1].Options) != 0 {
		t.Fatalf("expected empty options[1], got %v", items[1].Options)
	}
	// 验证全字段
	if items[0].ItemName != "肠粉" || items[0].Price != 6.0 {
		t.Fatalf("unexpected item[0]: name=%q price=%v", items[0].ItemName, items[0].Price)
	}
}

// ==================== Get ====================

func TestItemManager_Get_Found(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	created := insertItem(t, db, "肠粉", []string{"加辣", "加蛋"}, 6.0)

	got, err := m.Get(created.ItemID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ItemID != created.ItemID {
		t.Fatalf("expected ItemID %d, got %d", created.ItemID, got.ItemID)
	}
	if got.ItemName != "肠粉" {
		t.Fatalf("expected ItemName '肠粉', got %q", got.ItemName)
	}
	if len(got.Options) != 2 || got.Options[0] != "加辣" || got.Options[1] != "加蛋" {
		t.Fatalf("unexpected options: %v", got.Options)
	}
	if got.Price != 6.0 {
		t.Fatalf("expected price 6.0, got %v", got.Price)
	}
}

func TestItemManager_Get_NotFound(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	_, err := m.Get(999)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

// ==================== Create ====================

func TestItemManager_Create(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	item := &model.Item{ItemName: "肠粉", Options: []string{"加辣", "加蛋"}, Price: 6.0}
	err := m.Create(item)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if item.ItemID != 1 {
		t.Fatalf("expected ItemID 1 (auto-increment), got %d", item.ItemID)
	}

	// 从 DB 验证
	got, err := m.Get(item.ItemID)
	if err != nil {
		t.Fatalf("Get after Create: %v", err)
	}
	if got.ItemName != item.ItemName {
		t.Fatalf("ItemName mismatch: %q vs %q", got.ItemName, item.ItemName)
	}
	if len(got.Options) != 2 {
		t.Fatalf("Options length mismatch: %d vs 2", len(got.Options))
	}
}

func TestItemManager_Create_NilOptions(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	item := &model.Item{ItemName: "豆浆", Options: nil, Price: 2.0}
	err := m.Create(item)
	if err != nil {
		t.Fatalf("Create with nil options: %v", err)
	}

	got, err := m.Get(item.ItemID)
	if err != nil {
		t.Fatalf("Get after Create: %v", err)
	}
	if len(got.Options) != 0 {
		t.Fatalf("expected empty options for nil input, got %v", got.Options)
	}
}

// ==================== Update ====================

func TestItemManager_Update(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	created := insertItem(t, db, "肠粉", []string{"加辣"}, 6.0)

	update := &model.Item{ItemName: "豆浆", Options: []string{"加糖", "加冰"}, Price: 3.0}
	err := m.Update(created.ItemID, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := m.Get(created.ItemID)
	if err != nil {
		t.Fatalf("Get after Update: %v", err)
	}
	if got.ItemName != "豆浆" {
		t.Fatalf("expected ItemName '豆浆', got %q", got.ItemName)
	}
	if len(got.Options) != 2 || got.Options[0] != "加糖" || got.Options[1] != "加冰" {
		t.Fatalf("unexpected options: %v", got.Options)
	}
	if got.Price != 3.0 {
		t.Fatalf("expected price 3.0, got %v", got.Price)
	}
}

func TestItemManager_Update_NotFound(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	update := &model.Item{ItemName: "豆浆", Options: nil, Price: 3.0}
	err := m.Update(999, update)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

// ==================== Delete ====================

func TestItemManager_Delete(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	created := insertItem(t, db, "肠粉", nil, 6.0)

	err := m.Delete(created.ItemID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = m.Get(created.ItemID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows after Delete, got %v", err)
	}
}

func TestItemManager_Delete_NotFound(t *testing.T) {
	db := setupItemTestDB(t)
	m := NewItemManager(db)

	err := m.Delete(999)
	if err == nil {
		t.Fatal("expected error for non-existent id, got nil")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}
