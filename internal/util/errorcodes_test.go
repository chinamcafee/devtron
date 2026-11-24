/*
 * RexynOps addition — 错误码登记表校验
 *
 * 这些断言就是 CI 门禁：码格式、唯一性、双语完整、占位符与参数一致、参数不涉敏。
 */

package util

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type errorCodeParam struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
}

type errorCodeEntry struct {
	Code       string           `yaml:"code"`
	HTTPStatus int              `yaml:"httpStatus"`
	Status     string           `yaml:"status"`
	ReplacedBy string           `yaml:"replacedBy"`
	Summary    string           `yaml:"summary"`
	Params     []errorCodeParam `yaml:"params"`
	Messages   map[string]string `yaml:"messages"`
}

type errorCodeRegistry struct {
	Version int              `yaml:"version"`
	Codes   []errorCodeEntry `yaml:"codes"`
}

var (
	codePattern      = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,63}$`)
	placeholderRegex = regexp.MustCompile(`\{\{([a-zA-Z][a-zA-Z0-9]*)\}\}`)
)

func loadRegistry(t *testing.T) errorCodeRegistry {
	t.Helper()

	path := filepath.Join("..", "..", "contracts", "error-codes.yaml")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取错误码登记表失败: %v", err)
	}

	var registry errorCodeRegistry
	if err = yaml.Unmarshal(content, &registry); err != nil {
		t.Fatalf("解析错误码登记表失败: %v", err)
	}
	return registry
}

func TestErrorCodeRegistryIsValid(t *testing.T) {
	registry := loadRegistry(t)
	if registry.Version < 1 {
		t.Fatal("version 必须 >= 1")
	}

	seen := map[string]bool{}
	for _, entry := range registry.Codes {
		if !codePattern.MatchString(entry.Code) {
			t.Errorf("码格式非法: %q", entry.Code)
		}
		if seen[entry.Code] {
			t.Errorf("码重复: %q", entry.Code)
		}
		seen[entry.Code] = true

		if entry.HTTPStatus < 100 || entry.HTTPStatus > 599 {
			t.Errorf("%s: httpStatus 非法: %d", entry.Code, entry.HTTPStatus)
		}
		if strings.TrimSpace(entry.Summary) == "" {
			t.Errorf("%s: summary 不能为空", entry.Code)
		}
		if entry.Messages["en"] == "" || entry.Messages["zh"] == "" {
			t.Errorf("%s: en/zh 文案必须同时存在", entry.Code)
		}
		if entry.Status == "deprecated" {
			if entry.ReplacedBy == "" || !containsCode(registry, entry.ReplacedBy) {
				t.Errorf("%s: 废弃码必须指向存在的 replacedBy", entry.Code)
			}
		}

		declared := map[string]bool{}
		for _, param := range entry.Params {
			if !isSafeParamKey(param.Name) {
				t.Errorf("%s: 参数名非法或涉敏: %q", entry.Code, param.Name)
			}
			declared[param.Name] = true
		}

		for _, message := range entry.Messages {
			for _, match := range placeholderRegex.FindAllStringSubmatch(message, -1) {
				if !declared[match[1]] {
					t.Errorf("%s: 文案引用了未声明的参数 {{%s}}", entry.Code, match[1])
				}
			}
		}
	}
}

func TestUsedErrorCodesAreRegistered(t *testing.T) {
	registry := loadRegistry(t)

	used := []string{
		ErrCodeResourceNotFound, ErrCodeResourceConflict, ErrCodeValidationFailed,
		ErrCodeK8sForbidden, ErrCodeK8sNotFound, ErrCodeK8sConflict, ErrCodeK8sInvalid,
		ErrCodeUpstreamTimeout, ErrCodeUpstreamUnavailable, ErrCodeUnknown,
		ErrCodeAppNotFound, ErrCodeAppDeleteFailed, ErrCodeAppNotFoundInArgoCD,
		ErrCodeWorkflowNotFound, ErrCodePipelineNotFound, ErrCodeCDPipelineNotFound,
		ErrCodeCIPipelineNotFound, ErrCodeExternalCIPipelineNotFound, ErrCodeGitMaterialNotFound,
		ErrCodeStatusNotFound, ErrCodeDataNotFound, ErrCodeDataValidationFailed,
		ErrCodeGitProviderUpdateFailed, ErrCodeGitOpsConfigUpdateFailed, ErrCodeGitOpsConfigNotExist,
		ErrCodeGitOpsNotConfigured, ErrCodeGitOpsRepoChangeNotAllowed, ErrCodeTokenVerificationFailed,
		ErrCodeUnauthorized, ErrCodeActionNotSupported, ErrCodeValuesOutdated,
	}

	for _, code := range used {
		if !containsCode(registry, code) {
			t.Errorf("代码里使用的业务码未在 contracts/error-codes.yaml 登记: %s", code)
		}
	}
}

func TestSanitizeParams(t *testing.T) {
	params := SanitizeErrorParams(map[string]interface{}{
		"appName":  "demo",
		"token":    "should-be-dropped",
		"password": "should-be-dropped",
		"nested":   map[string]string{"a": "b"},
		"longText": strings.Repeat("x", 500),
	})

	if _, exists := params["token"]; exists {
		t.Error("敏感参数 token 不应进入响应")
	}
	if _, exists := params["password"]; exists {
		t.Error("敏感参数 password 不应进入响应")
	}
	if _, exists := params["nested"]; exists {
		t.Error("非标量参数不应进入响应")
	}
	if value, ok := params["longText"].(string); ok && len([]rune(value)) > 201 {
		t.Error("超长参数应被截断")
	}
	if params["appName"] != "demo" {
		t.Error("普通参数应保留")
	}
}

func containsCode(registry errorCodeRegistry, code string) bool {
	for _, entry := range registry.Codes {
		if entry.Code == code {
			return true
		}
	}
	return false
}
