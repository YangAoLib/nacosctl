package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIReportsErrorsWithoutSuccessOutput(t *testing.T) {
	t.Setenv("NACOSCTL_USERNAME", "")
	t.Setenv("NACOSCTL_PASSWORD", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/nacos/v3/auth/user/login" {
			if r.FormValue("username") != "operator" {
				fmt.Fprint(w, `{"accessToken":"token"}`)
				return
			}
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "profiles.json")
	writeTestFile(t, path, fmt.Sprintf(`{"default":"local","profiles":{"local":{"serverType":"nacos3","url":%q,"namespace":"public","group":"APP","username":"local","password":"fixture"},"auth":{"serverType":"nacos3","url":%q,"namespace":"public","group":"APP","username":"operator","password":"fixture"},"invalid":{"serverType":"unknown","url":%q,"namespace":"public","group":"APP","username":"local","password":"fixture"},"sparse":{"serverType":"nacos3","url":%q}}}`, server.URL, server.URL, server.URL, server.URL))
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--profile", "absent", "namespace", "list"}, "不存在"},
		{[]string{"--profile", "invalid", "namespace", "list"}, "服务端类型"},
		{[]string{"--profile", "auth", "namespace", "list"}, "HTTP 403"},
		{[]string{"namespace", "list"}, "HTTP 404"},
		{[]string{"--profile", "sparse", "namespace", "list"}, "password（--password、档案或 NACOSCTL_PASSWORD）"},
		{[]string{"namespace", "create", "ns"}, "name"},
		{[]string{"config", "set", "x", "--file", path + ".missing"}, ".missing"},
	} {
		cli := New("test")
		var out bytes.Buffer
		cli.SetOut(&out)
		cli.SetArgs(append([]string{"--config", path}, tt.args...))
		err := cli.Execute()
		if err == nil || !strings.Contains(err.Error(), tt.want) || out.Len() != 0 || strings.Contains(err.Error(), "fixture") {
			t.Fatalf("%v 期望错误包含 %q，实际 %v，输出 %q", tt.args, tt.want, err, out.String())
		}
	}
}
