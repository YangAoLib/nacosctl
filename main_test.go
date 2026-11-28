package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	writeTestFile(t, path, `{"default":"local","profiles":{"local":{"serverType":"rnacos","url":"http://localhost"},"test":{"serverType":"nacos3","namespace":"dev"}}}`)
	for _, tt := range []struct{ path, name, kind, ns, wantError string }{
		{"", "", "rnacos", "public", ""},
		{path, "test", "nacos3", "dev", ""},
		{path, "missing", "", "", "不存在"},
		{path + ".missing", "", "", "", "读取连接配置"},
	} {
		p, err := loadProfile(tt.path, tt.name)
		if tt.wantError != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("期望错误 %q，实际 %v", tt.wantError, err)
			}
			continue
		}
		if err != nil || p.ServerType != tt.kind || p.Namespace != tt.ns {
			t.Fatalf("档案解析错误: %#v, %v", p, err)
		}
	}
	writeTestFile(t, path, `{"profiles":{}}`)
	if _, err := loadProfile(path, ""); err == nil {
		t.Fatal("缺少默认档案时应失败")
	}
	writeTestFile(t, path, `{`)
	if _, err := loadProfile(path, ""); err == nil {
		t.Fatal("无效 JSON 应失败")
	}
}

func TestCLIConfigReadWrite(t *testing.T) {
	const data = "enabled: true\n\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/context/v1/cs/configs" {
			t.Errorf("请求路径错误: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.FormValue("dataId") != "app.yaml" || r.FormValue("group") != "APP_GROUP" || r.FormValue("tenant") != "dev" {
			t.Error("请求缺少目标配置三元组")
		}
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, data)
		case http.MethodPost:
			if r.FormValue("content") != data || r.FormValue("type") != "yaml" {
				t.Error("提交的正文或类型不符")
			}
			fmt.Fprint(w, "true")
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "profiles.json")
	writeTestFile(t, path, fmt.Sprintf(`{"default":"local","profiles":{"local":{"serverType":"rnacos","url":%q}}}`, server.URL+"/context"))
	dataPath := filepath.Join(t.TempDir(), "app.yaml")
	writeTestFile(t, dataPath, data)
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"get", "app.yaml"}, data},
		{[]string{"set", "app.yaml", "--file", dataPath, "--type", "yaml"}, "ok\n"},
	} {
		cli := newCLI()
		var stdout bytes.Buffer
		cli.SetOut(&stdout)
		cli.SetArgs(append([]string{"--config", path, "--namespace", "dev", "config", "--group", "APP_GROUP"}, tt.args...))
		if err := cli.Execute(); err != nil || stdout.String() != tt.want {
			t.Fatalf("%v 输出 %q，执行结果 %v", tt.args, stdout.String(), err)
		}
	}
}

func TestAPIErrorAndRouting(t *testing.T) {
	targets := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targets <- r.URL.Path
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	for _, item := range []struct{ serverType, url, path string }{
		{"rnacos", server.URL + "/", "/v1/cs/configs"},
		{"nacos3", server.URL, "/nacos/v3/admin/cs/config"},
	} {
		client, err := newBackend(profile{ServerType: item.serverType, URL: item.url})
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.ConfigGet(configKey{"public", "DEFAULT_GROUP", "app.yaml"})
		if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
			t.Fatalf("%s 请求的错误为 %v", item.serverType, err)
		}
		if target := <-targets; target != item.path {
			t.Fatalf("%s 请求路径为 %q，期望 %q", item.serverType, target, item.path)
		}
	}
	for _, p := range []profile{{ServerType: "invalid", URL: server.URL}, {ServerType: "rnacos", URL: "ftp://localhost"}} {
		if _, err := newBackend(p); err == nil {
			t.Fatalf("应拒绝无效连接 %#v", p)
		}
	}
	if _, err := decode[json.RawMessage]([]byte("invalid")); err == nil {
		t.Fatal("应拒绝无效 JSON 响应")
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
