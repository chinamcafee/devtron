/*
 * RexynOps addition — 业务错误码与参数脱敏
 *
 * 权威定义在 devtron/contracts/error-codes.yaml；这里的常量供代码引用，避免手写字符串拼错。
 * 约定：
 *   1. 业务码只新增，不改名、不删除（废弃走 YAML 的 status: deprecated）；
 *   2. Code 字段继续是 HTTP 状态字符串，业务码放在新增的 BusinessCode 字段；
 *   3. Params 只允许标量且必须脱敏，敏感词直接丢弃。
 */

package util

import "strings"

// L1：出口分档码（由 WriteJsonResp 统一分配，业务代码不需要关心）
const (
	ErrCodeResourceNotFound    = "RESOURCE_NOT_FOUND"
	ErrCodeResourceConflict    = "RESOURCE_CONFLICT"
	ErrCodeValidationFailed    = "VALIDATION_FAILED"
	ErrCodeK8sForbidden        = "K8S_FORBIDDEN"
	ErrCodeK8sNotFound         = "K8S_NOT_FOUND"
	ErrCodeK8sConflict         = "K8S_CONFLICT"
	ErrCodeK8sInvalid          = "K8S_INVALID"
	ErrCodeUpstreamTimeout     = "UPSTREAM_TIMEOUT"
	ErrCodeUpstreamUnavailable = "UPSTREAM_UNAVAILABLE"
	ErrCodeUnknown             = "UNKNOWN"
)

// L2：高频业务码（在抛错处显式设置，按出现频率逐步补全）
const (
	ErrCodeAppNotFound                = "APP_NOT_FOUND"
	ErrCodeAppDeleteFailed            = "APP_DELETE_FAILED"
	ErrCodeAppNotFoundInArgoCD        = "APP_NOT_FOUND_IN_ARGOCD"
	ErrCodeWorkflowNotFound           = "WORKFLOW_NOT_FOUND"
	ErrCodePipelineNotFound           = "PIPELINE_NOT_FOUND"
	ErrCodeCDPipelineNotFound         = "CD_PIPELINE_NOT_FOUND"
	ErrCodeCIPipelineNotFound         = "CI_PIPELINE_NOT_FOUND"
	ErrCodeExternalCIPipelineNotFound = "EXTERNAL_CI_PIPELINE_NOT_FOUND"
	ErrCodeGitMaterialNotFound        = "GIT_MATERIAL_NOT_FOUND"
	ErrCodeStatusNotFound             = "STATUS_NOT_FOUND"
	ErrCodeDataNotFound               = "DATA_NOT_FOUND"
	ErrCodeDataValidationFailed       = "DATA_VALIDATION_FAILED"
	ErrCodeGitProviderUpdateFailed    = "GIT_PROVIDER_UPDATE_FAILED"
	ErrCodeGitOpsConfigUpdateFailed   = "GITOPS_CONFIG_UPDATE_FAILED"
	ErrCodeGitOpsConfigNotExist       = "GITOPS_CONFIG_NOT_EXIST"
	ErrCodeGitOpsNotConfigured        = "GITOPS_NOT_CONFIGURED"
	ErrCodeGitOpsRepoChangeNotAllowed = "GITOPS_REPO_CHANGE_NOT_ALLOWED"
	ErrCodeTokenVerificationFailed    = "TOKEN_VERIFICATION_FAILED"
	ErrCodeUnauthorized               = "UNAUTHORIZED"
	ErrCodeActionNotSupported         = "ACTION_NOT_SUPPORTED"
	ErrCodeValuesOutdated             = "VALUES_OUTDATED"
)

const maxParamValueLength = 200

// 这些 key 可能携带凭证或配置内容，一律不进响应
var sensitiveParamKeys = map[string]struct{}{
	"token": {}, "password": {}, "passwd": {}, "secret": {}, "secretkey": {},
	"apikey": {}, "accesstoken": {}, "refreshtoken": {}, "authorization": {},
	"kubeconfig": {}, "privatekey": {}, "sshkey": {}, "clientsecret": {},
}

func isSafeParamKey(key string) bool {
	if len(key) == 0 || len(key) > 40 {
		return false
	}
	for index, char := range key {
		isLower := char >= 'a' && char <= 'z'
		isUpper := char >= 'A' && char <= 'Z'
		isDigit := char >= '0' && char <= '9'
		if index == 0 && !isLower {
			return false
		}
		if !isLower && !isUpper && !isDigit {
			return false
		}
	}
	_, sensitive := sensitiveParamKeys[strings.ToLower(key)]
	return !sensitive
}

func sanitizeParamValue(value interface{}) (interface{}, bool) {
	switch typed := value.(type) {
	case string:
		return truncateParam(typed), true
	case bool:
		return typed, true
	case int:
		return typed, true
	case int32:
		return typed, true
	case int64:
		return typed, true
	case float32:
		return typed, true
	case float64:
		return typed, true
	default:
		return nil, false
	}
}

func truncateParam(value string) string {
	runes := []rune(value)
	if len(runes) <= maxParamValueLength {
		return value
	}
	return string(runes[:maxParamValueLength]) + "…"
}

func sanitizeParams(params map[string]interface{}) map[string]interface{} {
	if len(params) == 0 {
		return nil
	}

	sanitized := make(map[string]interface{}, len(params))
	for key, value := range params {
		if !isSafeParamKey(key) {
			continue
		}
		if safeValue, ok := sanitizeParamValue(value); ok {
			sanitized[key] = safeValue
		}
	}

	if len(sanitized) == 0 {
		return nil
	}
	return sanitized
}

// SanitizeErrorParams 供出口分档使用，保证 params 不越界、不泄密。
func SanitizeErrorParams(params map[string]interface{}) map[string]interface{} {
	return sanitizeParams(params)
}
