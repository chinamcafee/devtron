/*
 * RexynOps addition — 401 响应补码的单元测试
 */

package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithUnauthorizedBusinessCode(t *testing.T) {
	handler := WithUnauthorizedBusinessCode("UNAUTHORIZED", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":401,"result":"UN-AUTHENTICATED"}`))
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/orchestrator/app/list", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("状态码应保持 401, got %d", recorder.Code)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}

	if payload["businessCode"] != "UNAUTHORIZED" {
		t.Errorf("应补 businessCode=UNAUTHORIZED, got %v", payload["businessCode"])
	}
	if payload["result"] != "UN-AUTHENTICATED" {
		t.Errorf("原有 result 字段不应被改动, got %v", payload["result"])
	}
	if payload["code"] != float64(http.StatusUnauthorized) {
		t.Errorf("原有 code 字段不应被改动, got %v", payload["code"])
	}
}

func TestWithUnauthorizedBusinessCodePassesThroughSuccess(t *testing.T) {
	handler := WithUnauthorizedBusinessCode("UNAUTHORIZED", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":200,"result":"ok"}`))
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("200 响应应直通, got %d", recorder.Code)
	}
	if recorder.Body.String() != `{"code":200,"result":"ok"}` {
		t.Errorf("200 响应体不应被改写, got %s", recorder.Body.String())
	}
}
