/*
 * RexynOps addition — 认证 401 的 businessCode
 *
 * 登录态失效时，响应由 vendor 里的 authenticator 中间件直接写出：
 *   {"code":401,"result":"UN-AUTHENTICATED"}
 * 它不经过 WriteJsonResp，因此没有 businessCode。
 *
 * 这里在 HTTP 入口包一层：只拦截 401，把原 JSON 补上 businessCode 后原样写回，
 * 其他状态码、流式响应（SSE/WebSocket）全部直通，避免影响日志与终端。
 */

package middleware

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

type unauthorizedResponseWriter struct {
	http.ResponseWriter
	intercepted bool
	statusCode  int
	body        bytes.Buffer
}

func (writer *unauthorizedResponseWriter) WriteHeader(statusCode int) {
	if statusCode == http.StatusUnauthorized {
		writer.intercepted = true
		writer.statusCode = statusCode
		return
	}
	writer.ResponseWriter.WriteHeader(statusCode)
}

func (writer *unauthorizedResponseWriter) Write(payload []byte) (int, error) {
	if writer.intercepted {
		return writer.body.Write(payload)
	}
	return writer.ResponseWriter.Write(payload)
}

// Flush 保证 SSE / 流式日志不被缓冲层挡住
func (writer *unauthorizedResponseWriter) Flush() {
	if flusher, ok := writer.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack 保证 WebSocket（终端）仍可升级
func (writer *unauthorizedResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := writer.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("response writer does not support hijacking")
	}
	return hijacker.Hijack()
}

// WithUnauthorizedBusinessCode 给 401 响应补 businessCode，其余响应直通。
// businessCode 由调用方传入，避免 internal/middleware 反向依赖 internal/util 造成循环引用。
func WithUnauthorizedBusinessCode(businessCode string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &unauthorizedResponseWriter{ResponseWriter: w}
		next.ServeHTTP(writer, r)

		if !writer.intercepted {
			return
		}

		payload := writer.body.Bytes()
		var decoded map[string]interface{}
		if err := json.Unmarshal(payload, &decoded); err == nil {
			if _, exists := decoded["businessCode"]; !exists {
				decoded["businessCode"] = businessCode
			}
			if encoded, err := json.Marshal(decoded); err == nil {
				payload = encoded
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(writer.statusCode)
		_, _ = w.Write(payload)
	})
}
