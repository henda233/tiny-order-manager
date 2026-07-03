package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/henda233/tiny-order-manager/manager"
	"github.com/henda233/tiny-order-manager/model"
	_ "modernc.org/sqlite"
)

// setupItemTestDB 创建内存数据库 + items 表。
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

// createItem 通过 ItemManager.Create 新增商品并返回。
func createItem(t *testing.T, m *manager.ItemManager, name string, options []string, price float64) *model.Item {
	t.Helper()
	item := &model.Item{ItemName: name, Options: options, Price: price}
	if err := m.Create(item); err != nil {
		t.Fatalf("createItem: %v", err)
	}
	return item
}

// newItemMux 创建注册了 ItemHandler 全部路由的 ServeMux，方便测试路径参数解析。
func newItemMux(h *ItemHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", h.List)
	mux.HandleFunc("POST /items", h.Create)
	mux.HandleFunc("PUT /items/{id}", h.Update)
	mux.HandleFunc("DELETE /items/{id}", h.Delete)
	return mux
}

func TestItemHandler_List_Empty(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var items []model.Item
	if err := json.NewDecoder(rec.Body).Decode(&items); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty list, got %d items", len(items))
	}
}

func TestItemHandler_Create(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	body := `{"itemName":"肠粉","options":["加辣","加蛋"],"price":6.0}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var item model.Item
	if err := json.NewDecoder(rec.Body).Decode(&item); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if item.ItemID != 1 {
		t.Fatalf("itemId = %d, want 1", item.ItemID)
	}
	if item.ItemName != "肠粉" {
		t.Fatalf("itemName = %s, want 肠粉", item.ItemName)
	}
	if len(item.Options) != 2 || item.Options[0] != "加辣" || item.Options[1] != "加蛋" {
		t.Fatalf("options = %v, want [加辣 加蛋]", item.Options)
	}
}

func TestItemHandler_Create_EmptyName(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	body := `{"itemName":"","options":[],"price":1.0}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestItemHandler_Update(t *testing.T) {
	db := setupItemTestDB(t)
	im := manager.NewItemManager(db)
	created := createItem(t, im, "肠粉", []string{"加辣"}, 6.0)

	h := &ItemHandler{itemManager: im}
	mux := newItemMux(h)

	body := `{"itemName":"豆浆","options":["加糖","加冰"],"price":3.0}`
	req := httptest.NewRequest(http.MethodPut, "/items/"+strconv.Itoa(created.ItemID), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var item model.Item
	if err := json.NewDecoder(rec.Body).Decode(&item); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if item.ItemName != "豆浆" {
		t.Fatalf("itemName = %s, want 豆浆", item.ItemName)
	}
	if len(item.Options) != 2 || item.Options[0] != "加糖" || item.Options[1] != "加冰" {
		t.Fatalf("options = %v, want [加糖 加冰]", item.Options)
	}
}

func TestItemHandler_Update_NotFound(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	body := `{"itemName":"豆浆","options":[],"price":3.0}`
	req := httptest.NewRequest(http.MethodPut, "/items/99999", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestItemHandler_Delete(t *testing.T) {
	db := setupItemTestDB(t)
	im := manager.NewItemManager(db)
	created := createItem(t, im, "肠粉", nil, 6.0)

	h := &ItemHandler{itemManager: im}
	mux := newItemMux(h)

	req := httptest.NewRequest(http.MethodDelete, "/items/"+strconv.Itoa(created.ItemID), nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestItemHandler_Delete_NotFound(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	req := httptest.NewRequest(http.MethodDelete, "/items/99999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestItemHandler_InvalidID(t *testing.T) {
	db := setupItemTestDB(t)
	h := &ItemHandler{itemManager: manager.NewItemManager(db)}
	mux := newItemMux(h)

	body := `{"itemName":"豆浆","options":[],"price":3.0}`
	req := httptest.NewRequest(http.MethodPut, "/items/abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var errResp struct {
		Error string `json:"error"`
	}
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error != "无效的商品 ID" {
		t.Fatalf("error = %s, want 无效的商品 ID", errResp.Error)
	}
}
