package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIConfigReadWrite(t *testing.T) {
	const data = "enabled: true\n\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/context/v1/auth/users/login" {
			fmt.Fprint(w, `{"accessToken":"token"}`)
			return
		}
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
	writeTestFile(t, path, fmt.Sprintf(`{"default":"local","profiles":{"local":{"serverType":"rnacos","url":%q,"username":"operator","password":"fixture"}}}`, server.URL+"/context"))
	dataPath := filepath.Join(t.TempDir(), "app.yaml")
	writeTestFile(t, dataPath, data)
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"get", "app.yaml"}, data},
		{[]string{"set", "app.yaml", "--file", dataPath, "--type", "yaml"}, "ok\n"},
	} {
		cli := New("test")
		var stdout bytes.Buffer
		cli.SetOut(&stdout)
		cli.SetArgs(append([]string{"--config", path, "--namespace", "dev", "config", "--group", "APP_GROUP"}, tt.args...))
		if err := cli.Execute(); err != nil || stdout.String() != tt.want {
			t.Fatalf("%v 输出 %q，执行结果 %v", tt.args, stdout.String(), err)
		}
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
