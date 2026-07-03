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

// OrderHandler 处理订单相关的 HTTP 请求。
type OrderHandler struct {
	orderManager *manager.OrderManager
}

// NewOrderHandler 创建 OrderHandler 实例。
func NewOrderHandler(om *manager.OrderManager) *OrderHandler {
	return &OrderHandler{orderManager: om}
}

// List 处理 GET /orders → 200 + []Order（archive=0）。
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderManager.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "获取订单列表失败")
		return
	}
	if orders == nil {
		orders = []model.Order{}
	}
	writeJSON(w, http.StatusOK, orders)
}

// ListArchived 处理 GET /orders/archived → 200 + []Order（archive=1）。
func (h *OrderHandler) ListArchived(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderManager.ListArchived()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "获取归档订单列表失败")
		return
	}
	if orders == nil {
		orders = []model.Order{}
	}
	writeJSON(w, http.StatusOK, orders)
}

// Create 处理 POST /orders → 201 + 创建的 Order。
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if err := h.orderManager.Create(&order); err != nil {
		writeError(w, http.StatusInternalServerError, "新增订单失败")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

// Update 处理 PUT /orders/{id} → 200 + 更新后的数据。
func (h *OrderHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的订单 ID")
		return
	}

	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if err := h.orderManager.Update(id, &order); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "订单不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "修改订单失败")
		return
	}

	writeJSON(w, http.StatusOK, order)
}

// Delete 处理 DELETE /orders/{id} → 204 无响应体。
func (h *OrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的订单 ID")
		return
	}

	if err := h.orderManager.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "订单不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "删除订单失败")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Archive 处理 PUT /orders/{id}/archive → 200 + {"message":"归档成功"}。
func (h *OrderHandler) Archive(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的订单 ID")
		return
	}

	if err := h.orderManager.Archive(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "订单不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "归档订单失败")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "归档成功"})
}

// Unarchive 处理 PUT /orders/{id}/unarchive → 200 + {"message":"取消归档成功"}。
func (h *OrderHandler) Unarchive(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的订单 ID")
		return
	}

	if err := h.orderManager.Unarchive(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "订单不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "取消归档失败")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "取消归档成功"})
}

// ResetNum 处理 POST /orders/reset-num → 200 + {"orderNum":1}。
func (h *OrderHandler) ResetNum(w http.ResponseWriter, r *http.Request) {
	h.orderManager.ResetOrderNum()
	writeJSON(w, http.StatusOK, map[string]int{"orderNum": 1})
}
