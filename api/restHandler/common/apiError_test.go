/*
 * RexynOps addition — 错误响应契约测试
 *
 * 锁住三件事：
 *   1. 老的 code / userMessage / internalMessage 字段语义不变；
 *   2. 每个错误都带 businessCode（没有显式设置的落到 UNKNOWN）；
 *   3. params 只保留安全标量。
 */

package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/devtron-labs/devtron/internal/util"
)

func TestMain(m *testing.M) {
	if _, err := util.InitLogger(); err != nil {
		fmt.Println("初始化日志失败:", err)
	}
	os.Exit(m.Run())
}

type errorResponse struct {
	Code   int               `json:"code"`
	Status string            `json:"status"`
	Errors []*util.ApiError  `json:"errors"`
}

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder) errorResponse {
	t.Helper()

	var response errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	return response
}

func TestWriteJsonRespRawErrorGetsUnknownCode(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteJsonResp(recorder, errors.New("pg: no rows in result set"), nil, http.StatusInternalServerError)

	response := decodeResponse(t, recorder)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("envelope code 应保持 HTTP 状态, got %d", response.Code)
	}
	if len(response.Errors) != 1 {
		t.Fatalf("期望 1 条错误, got %d", len(response.Errors))
	}

	apiErr := response.Errors[0]
	if apiErr.BusinessCode != util.ErrCodeUnknown {
		t.Errorf("裸错误应落到 UNKNOWN, got %q", apiErr.BusinessCode)
	}
	if apiErr.Code != "000" {
		t.Errorf("code 字段语义应保持不变, got %q", apiErr.Code)
	}
	if apiErr.UserMessage != "pg: no rows in result set" {
		t.Errorf("userMessage 应保持英文原文, got %v", apiErr.UserMessage)
	}
	if apiErr.Params["detail"] != "pg: no rows in result set" {
		t.Errorf("params.detail 应保留原文, got %v", apiErr.Params["detail"])
	}
}

func TestWriteJsonRespKeepsExplicitBusinessCode(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteJsonResp(recorder, util.NewBusinessApiError(
		http.StatusNotFound,
		util.ErrCodeAppNotFound,
		map[string]interface{}{"appName": "demo", "token": "secret"},
		"application demo not found",
		"db lookup failed",
	), nil, http.StatusNotFound)

	response := decodeResponse(t, recorder)
	apiErr := response.Errors[0]

	if apiErr.BusinessCode != util.ErrCodeAppNotFound {
		t.Errorf("显式业务码不应被覆盖, got %q", apiErr.BusinessCode)
	}
	if apiErr.Code != "404" {
		t.Errorf("code 应仍为 HTTP 状态字符串, got %q", apiErr.Code)
	}
	if apiErr.Params["appName"] != "demo" {
		t.Errorf("普通参数应保留, got %v", apiErr.Params["appName"])
	}
	if _, exists := apiErr.Params["token"]; exists {
		t.Error("敏感参数不应进入响应")
	}
}

func TestWriteJsonRespWrappedErrorKeepsUnknownWithDetail(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteJsonResp(recorder, fmt.Errorf("failed to sync: %w", errors.New("connection refused")), nil, http.StatusBadGateway)

	response := decodeResponse(t, recorder)
	apiErr := response.Errors[0]

	if apiErr.BusinessCode != util.ErrCodeUnknown {
		t.Errorf("包装错误应落到 UNKNOWN, got %q", apiErr.BusinessCode)
	}
	if detail, ok := apiErr.Params["detail"].(string); !ok || detail == "" {
		t.Error("包装错误应带 params.detail")
	}
}
