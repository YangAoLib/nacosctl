package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadProfile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	configDir := filepath.Join(dir, ".nacosctl")
	if err := os.Mkdir(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "config.json")
	writeTestFile(t, path, `{"default":"local","profiles":{"local":{"serverType":"rnacos","url":"http://localhost"},"test":{"serverType":"nacos3","url":"http://localhost","namespace":"dev"},"no-url":{"serverType":"rnacos"},"no-type":{"url":"http://localhost"}}}`)
	for _, tt := range []struct{ path, name, kind, ns, wantError string }{
		{"", "", "rnacos", "", ""},
		{path, "no-url", "", "", "serverType 和 url"},
		{path, "no-type", "", "", "serverType 和 url"},
		{path, "test", "nacos3", "dev", ""},
		{path, "missing", "", "", "不存在"},
		{path + ".missing", "", "", "", "读取连接配置"},
	} {
		p, err := Load(tt.path, tt.name)
		if tt.wantError != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("期望错误 %q，实际 %v", tt.wantError, err)
			}
			continue
		}
		if err != nil || p.ServerType != tt.kind || p.Namespace != tt.ns || p.Group != "" || p.Username != "" || p.Password != "" {
			t.Fatalf("档案解析错误: %#v, %v", p, err)
		}
	}
	writeTestFile(t, path, `{"profiles":{}}`)
	if _, err := Load(path, ""); err == nil {
		t.Fatal("缺少默认档案时应失败")
	}
	writeTestFile(t, path, `{`)
	if _, err := Load(path, ""); err == nil {
		t.Fatal("无效 JSON 应失败")
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
