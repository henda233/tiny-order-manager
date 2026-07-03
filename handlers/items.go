package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/henda233/tiny-order-manager/manager"
	"github.com/henda233/tiny-order-manager/model"
)

// ItemHandler 处理商品相关的 HTTP 请求。
type ItemHandler struct {
	itemManager *manager.ItemManager
}

// NewItemHandler 创建 ItemHandler 实例。
func NewItemHandler(im *manager.ItemManager) *ItemHandler {
	return &ItemHandler{itemManager: im}
}

// List 处理 GET /items → 200 + []Item。
func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.itemManager.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "获取商品列表失败")
		return
	}
	if items == nil {
		items = []model.Item{}
	}
	writeJSON(w, http.StatusOK, items)
}

// Create 处理 POST /items → 201 + 创建的 Item。
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if item.ItemName == "" {
		writeError(w, http.StatusBadRequest, "商品名不能为空")
		return
	}

	if err := h.itemManager.Create(&item); err != nil {
		writeError(w, http.StatusInternalServerError, "新增商品失败")
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

// Update 处理 PUT /items/{id} → 200 + 更新后的 Item（当前不返回更新后实体，返回请求体）。
func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的商品 ID")
		return
	}

	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if item.ItemName == "" {
		writeError(w, http.StatusBadRequest, "商品名不能为空")
		return
	}

	if err := h.itemManager.Update(id, &item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "商品不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "修改商品失败")
		return
	}

	item.ItemID = id
	writeJSON(w, http.StatusOK, item)
}

// Delete 处理 DELETE /items/{id} → 204 无响应体。
func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的商品 ID")
		return
	}

	if err := h.itemManager.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "商品不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "删除商品失败")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
