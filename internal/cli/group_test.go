package cli

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestCLIGroupPrecedence(t *testing.T) {
	t.Setenv("NACOSCTL_USERNAME", "env-user")
	t.Setenv("NACOSCTL_PASSWORD", "env-password")
	for _, tc := range []struct {
		name, profileGroup, flagGroup, want string
		useCredentialFlags                  bool
	}{
		{"档案默认组", `,"group":"APP_GROUP"`, "", "APP_GROUP", false},
		{"命令行覆盖", `,"group":"APP_GROUP"`, "OTHER_GROUP", "OTHER_GROUP", false},
		{"从命令补齐所有字段", "", "APP_GROUP", "APP_GROUP", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/nacos/v1/auth/users/login":
					username, password := "env-user", "env-password"
					if tc.useCredentialFlags {
						username, password = "flag-user", "flag-password"
					}
					if r.FormValue("username") != username || r.FormValue("password") != password {
						t.Error("登录请求未使用预期的凭据")
					}
					fmt.Fprint(w, `{"accessToken":"token"}`)
				case "/nacos/v1/cs/configs":
					if got := r.URL.Query().Get("group"); got != tc.want {
						t.Errorf("配置请求的 Group 为 %q，期望 %q", got, tc.want)
					}
					fmt.Fprint(w, `{"totalCount":0,"pageItems":[]}`)
				case "/nacos/v1/ns/service/list":
					if got := r.URL.Query().Get("groupName"); got != tc.want {
						t.Errorf("服务请求的 Group 为 %q，期望 %q", got, tc.want)
					}
					fmt.Fprint(w, `{"count":0,"doms":[]}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			path := filepath.Join(t.TempDir(), "profiles.json")
			writeTestFile(t, path, fmt.Sprintf(`{"default":"local","profiles":{"local":{"serverType":"rnacos","url":%q%s}}}`, server.URL, tc.profileGroup))
			for _, command := range []string{"config", "service"} {
				args := []string{"--config", path, "--namespace", "public", command, "list"}
				if tc.flagGroup != "" {
					args = append(args, "--group", tc.flagGroup)
				}
				if tc.useCredentialFlags {
					args = append(args, "--username", "flag-user", "--password", "flag-password")
				}
				cli := New("test")
				cli.SetOut(io.Discard)
				cli.SetArgs(args)
				if err := cli.Execute(); err != nil {
					t.Fatalf("%s list 执行失败：%v", command, err)
				}
			}
		})
	}
}
