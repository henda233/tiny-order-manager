package handlers

import (
	"encoding/json"
	"net/http"
)

// writeJSON 将 v 序列化为 JSON 写入响应，自动设置 Content-Type。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// encoding 失败时写入纯文本 fallback（极少发生）
		http.Error(w, `{"error":"JSON encoding failed"}`, http.StatusInternalServerError)
	}
}

// writeError 写入统一格式的错误 JSON：{"error": msg}。
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
