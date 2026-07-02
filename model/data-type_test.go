package model

import (
	"encoding/json"
	"testing"
)

// ==================== Item ====================

func TestItem_GetOptions_Nil(t *testing.T) {
	item := Item{}
	got := item.GetOptions()
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got len=%d", len(got))
	}
}

func TestItem_GetOptions_Values(t *testing.T) {
	item := Item{Options: []string{"微辣", "不要葱"}}
	got := item.GetOptions()
	if len(got) != 2 || got[0] != "微辣" || got[1] != "不要葱" {
		t.Fatalf("unexpected result: %v", got)
	}
}

func TestItem_OptionsToJSON_Nil(t *testing.T) {
	item := Item{}
	s, err := item.OptionsToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s != "[]" {
		t.Fatalf("expected \"[]\", got %q", s)
	}
}

func TestItem_OptionsToJSON_Values(t *testing.T) {
	item := Item{Options: []string{"微辣", "不要葱"}}
	s, err := item.OptionsToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 验证是合法 JSON 数组
	var v []string
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("result not valid JSON: %q, err: %v", s, err)
	}
	if len(v) != 2 || v[0] != "微辣" || v[1] != "不要葱" {
		t.Fatalf("unexpected value: %v", v)
	}
}

func TestItem_SetOptionsFromJSON_Empty(t *testing.T) {
	item := Item{Options: nil}
	err := item.SetOptionsFromJSON("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(item.Options) != 0 {
		t.Fatalf("expected empty slice, got len=%d", len(item.Options))
	}
}

func TestItem_SetOptionsFromJSON_Valid(t *testing.T) {
	item := Item{}
	err := item.SetOptionsFromJSON(`["微辣","不要葱"]`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(item.Options) != 2 || item.Options[0] != "微辣" || item.Options[1] != "不要葱" {
		t.Fatalf("unexpected value: %v", item.Options)
	}
}

func TestItem_SetOptionsFromJSON_Invalid(t *testing.T) {
	item := Item{}
	err := item.SetOptionsFromJSON(`{bad json}`)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

// ==================== Order ====================

func TestOrder_GetOrderOptions_Nil(t *testing.T) {
	order := Order{}
	got := order.GetOrderOptions()
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got len=%d", len(got))
	}
}

func TestOrder_GetOrderOptions_Values(t *testing.T) {
	order := Order{OrderOptions: []bool{true, false, true}}
	got := order.GetOrderOptions()
	if len(got) != 3 || !got[0] || got[1] || !got[2] {
		t.Fatalf("unexpected result: %v", got)
	}
}

func TestOrder_OrderOptionsToJSON_Nil(t *testing.T) {
	order := Order{}
	s, err := order.OrderOptionsToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s != "[]" {
		t.Fatalf("expected \"[]\", got %q", s)
	}
}

func TestOrder_OrderOptionsToJSON_Values(t *testing.T) {
	order := Order{OrderOptions: []bool{true, false, true}}
	s, err := order.OrderOptionsToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var v []bool
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("result not valid JSON: %q, err: %v", s, err)
	}
	if len(v) != 3 || !v[0] || v[1] || !v[2] {
		t.Fatalf("unexpected value: %v", v)
	}
}

func TestOrder_SetOrderOptionsFromJSON_Empty(t *testing.T) {
	order := Order{OrderOptions: nil}
	err := order.SetOrderOptionsFromJSON("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order.OrderOptions) != 0 {
		t.Fatalf("expected empty slice, got len=%d", len(order.OrderOptions))
	}
}

func TestOrder_SetOrderOptionsFromJSON_Valid(t *testing.T) {
	order := Order{}
	err := order.SetOrderOptionsFromJSON(`[true, false, true]`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order.OrderOptions) != 3 || !order.OrderOptions[0] || order.OrderOptions[1] || !order.OrderOptions[2] {
		t.Fatalf("unexpected value: %v", order.OrderOptions)
	}
}

func TestOrder_SetOrderOptionsFromJSON_Invalid(t *testing.T) {
	order := Order{}
	err := order.SetOrderOptionsFromJSON(`{bad json}`)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
