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

// setupOrderTestDB 创建内存数据库 + items 表 + orders 表。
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

	return db
}

// newOrderMux 创建注册了 OrderHandler 全部路由的 ServeMux。
func newOrderMux(h *OrderHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", h.List)
	mux.HandleFunc("GET /orders/archived", h.ListArchived)
	mux.HandleFunc("POST /orders", h.Create)
	mux.HandleFunc("PUT /orders/{id}", h.Update)
	mux.HandleFunc("DELETE /orders/{id}", h.Delete)
	mux.HandleFunc("PUT /orders/{id}/archive", h.Archive)
	mux.HandleFunc("PUT /orders/{id}/unarchive", h.Unarchive)
	mux.HandleFunc("POST /orders/reset-num", h.ResetNum)
	return mux
}

// prepItem 为订单测试准备一个商品，返回 itemId。
func prepItem(t *testing.T, db *sql.DB) int {
	t.Helper()
	im := manager.NewItemManager(db)
	item := createItem(t, im, "肠粉", []string{"加辣", "加蛋"}, 6.0)
	return item.ItemID
}

func TestOrderHandler_List_Empty(t *testing.T) {
	db := setupOrderTestDB(t)
	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var orders []model.Order
	if err := json.NewDecoder(rec.Body).Decode(&orders); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(orders) != 0 {
		t.Fatalf("expected empty list, got %d orders", len(orders))
	}
}

func TestOrderHandler_Create(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[true,false],"notice":"少放辣"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var order model.Order
	if err := json.NewDecoder(rec.Body).Decode(&order); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if order.OrderID != 1 {
		t.Fatalf("orderId = %d, want 1", order.OrderID)
	}
	if order.OrderNum != 1 {
		t.Fatalf("orderNum = %d, want 1", order.OrderNum)
	}
	if order.Notice != "少放辣" {
		t.Fatalf("notice = %s, want 少放辣", order.Notice)
	}
	if order.OrderTime == "" || order.EditTime == "" {
		t.Fatal("orderTime and editTime should not be empty")
	}
	if len(order.OrderOptions) != 2 || order.OrderOptions[0] != true || order.OrderOptions[1] != false {
		t.Fatalf("orderOptions = %v, want [true false]", order.OrderOptions)
	}
}

func TestOrderHandler_ArchiveAndListArchived(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	// 创建订单
	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[true,false],"notice":""}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var created model.Order
	json.NewDecoder(rec.Body).Decode(&created)

	// 归档
	req2 := httptest.NewRequest(http.MethodPut, "/orders/"+strconv.Itoa(created.OrderID)+"/archive", nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("archive status = %d, want %d", rec2.Code, http.StatusOK)
	}

	// 活跃列表不含该订单
	req3 := httptest.NewRequest(http.MethodGet, "/orders", nil)
	rec3 := httptest.NewRecorder()
	mux.ServeHTTP(rec3, req3)

	var active []model.Order
	json.NewDecoder(rec3.Body).Decode(&active)
	if len(active) != 0 {
		t.Fatalf("active orders should be empty after archive, got %d", len(active))
	}

	// 归档列表含该订单
	req4 := httptest.NewRequest(http.MethodGet, "/orders/archived", nil)
	rec4 := httptest.NewRecorder()
	mux.ServeHTTP(rec4, req4)

	var archived []model.Order
	json.NewDecoder(rec4.Body).Decode(&archived)
	if len(archived) != 1 {
		t.Fatalf("archived orders should have 1, got %d", len(archived))
	}
	if archived[0].OrderID != created.OrderID {
		t.Fatalf("archived orderId = %d, want %d", archived[0].OrderID, created.OrderID)
	}
}

func TestOrderHandler_Unarchive(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	// 创建 → 归档
	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[true],"notice":""}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var created model.Order
	json.NewDecoder(rec.Body).Decode(&created)

	reqArc := httptest.NewRequest(http.MethodPut, "/orders/"+strconv.Itoa(created.OrderID)+"/archive", nil)
	mux.ServeHTTP(httptest.NewRecorder(), reqArc)

	// 取消归档
	reqUn := httptest.NewRequest(http.MethodPut, "/orders/"+strconv.Itoa(created.OrderID)+"/unarchive", nil)
	recUn := httptest.NewRecorder()
	mux.ServeHTTP(recUn, reqUn)

	if recUn.Code != http.StatusOK {
		t.Fatalf("unarchive status = %d, want %d", recUn.Code, http.StatusOK)
	}

	// 活跃列表再次包含该订单
	reqList := httptest.NewRequest(http.MethodGet, "/orders", nil)
	recList := httptest.NewRecorder()
	mux.ServeHTTP(recList, reqList)

	var active []model.Order
	json.NewDecoder(recList.Body).Decode(&active)
	if len(active) != 1 {
		t.Fatalf("active orders should be 1 after unarchive, got %d", len(active))
	}
}

func TestOrderHandler_Update(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	// 创建
	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[true,false],"notice":"少放辣"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var created model.Order
	json.NewDecoder(rec.Body).Decode(&created)

	// 修改
	updateBody := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[false,true],"notice":"多放辣"}`
	req2 := httptest.NewRequest(http.MethodPut, "/orders/"+strconv.Itoa(created.OrderID), strings.NewReader(updateBody))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d", rec2.Code, http.StatusOK)
	}

	var updated model.Order
	json.NewDecoder(rec2.Body).Decode(&updated)
	if updated.Notice != "多放辣" {
		t.Fatalf("notice = %s, want 多放辣", updated.Notice)
	}
}

func TestOrderHandler_Update_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[],"notice":""}`
	req := httptest.NewRequest(http.MethodPut, "/orders/99999", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestOrderHandler_Delete(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[],"notice":""}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var created model.Order
	json.NewDecoder(rec.Body).Decode(&created)

	req2 := httptest.NewRequest(http.MethodDelete, "/orders/"+strconv.Itoa(created.OrderID), nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec2.Code, http.StatusNoContent)
	}
}

func TestOrderHandler_Delete_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	req := httptest.NewRequest(http.MethodDelete, "/orders/99999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestOrderHandler_Archive_NotFound(t *testing.T) {
	db := setupOrderTestDB(t)
	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	req := httptest.NewRequest(http.MethodPut, "/orders/99999/archive", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestOrderHandler_ResetNum(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	// 创建第一个订单（orderNum=1）
	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[],"notice":""}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var order1 model.Order
	json.NewDecoder(rec.Body).Decode(&order1)
	if order1.OrderNum != 1 {
		t.Fatalf("first orderNum = %d, want 1", order1.OrderNum)
	}

	// 重置订单号
	req2 := httptest.NewRequest(http.MethodPost, "/orders/reset-num", nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("reset-num status = %d, want %d", rec2.Code, http.StatusOK)
	}

	var resp map[string]int
	json.NewDecoder(rec2.Body).Decode(&resp)
	if resp["orderNum"] != 1 {
		t.Fatalf("reset-num response orderNum = %d, want 1", resp["orderNum"])
	}

	// 创建第二个订单（orderNum 重置后再次变为 1）
	req3 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req3.Header.Set("Content-Type", "application/json")
	rec3 := httptest.NewRecorder()
	mux.ServeHTTP(rec3, req3)
	var order2 model.Order
	json.NewDecoder(rec3.Body).Decode(&order2)
	if order2.OrderNum != 1 {
		t.Fatalf("second orderNum after reset = %d, want 1", order2.OrderNum)
	}
}

func TestOrderHandler_InvalidID(t *testing.T) {
	db := setupOrderTestDB(t)
	itemID := prepItem(t, db)

	om := manager.NewOrderManager(db)
	om.ResetOrderNum()
	if err := om.InitOrderNum(); err != nil {
		t.Fatalf("InitOrderNum: %v", err)
	}

	h := &OrderHandler{orderManager: om}
	mux := newOrderMux(h)

	body := `{"itemId":` + strconv.Itoa(itemID) + `,"orderOptions":[],"notice":""}`
	req := httptest.NewRequest(http.MethodPut, "/orders/abc", strings.NewReader(body))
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
	if errResp.Error != "无效的订单 ID" {
		t.Fatalf("error = %s, want 无效的订单 ID", errResp.Error)
	}
}
