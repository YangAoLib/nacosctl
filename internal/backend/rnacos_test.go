package backend

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/YangAoLib/nacosctl/internal/profile"
)

func TestRnacosLoginAndConfigOperations(t *testing.T) {
	seen := make([]string, 0, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/nacos/v1/auth/users/login":
			if err := r.ParseForm(); err != nil || r.Form.Get("username") != "user" || r.Form.Get("password") != "pass" {
				t.Fatalf("登录表单错误: %v", r.Form)
			}
			fmt.Fprint(w, `{"accessToken":"token"}`)
		case "/nacos/v1/cs/configs":
			if r.URL.Query().Get("accessToken") != "token" {
				t.Errorf("缺少 accessToken: %q", r.URL.Query().Get("accessToken"))
			}
			switch r.Method {
			case http.MethodGet:
				if r.URL.Query().Get("dataId") == "list" && r.URL.Query().Get("search") != "accurate" {
					t.Errorf("配置列表搜索模式错误: %q", r.URL.Query().Get("search"))
				}
				if r.URL.Query().Get("dataId") == "list" {
					fmt.Fprint(w, `{"pageItems":[]}`)
				} else {
					fmt.Fprint(w, "old content")
				}
			case http.MethodPost:
				if err := r.ParseForm(); err != nil || r.Form.Get("content") != "new content" || r.Form.Get("type") != "yaml" {
					t.Errorf("发布表单错误: %v", r.Form)
				}
				fmt.Fprint(w, "true")
			case http.MethodDelete:
				fmt.Fprint(w, "true")
			}
		default:
			t.Errorf("意外请求 %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	backend := testRnacosBackend(server.URL, "user", "pass")
	if err := backend.Login(); err != nil {
		t.Fatal(err)
	}
	if got, err := backend.ConfigList(ConfigListInput{ConfigKey: ConfigKey{Namespace: "dev", Group: "APP", DataID: "list"}, Page: 1, Size: 20}); err != nil || string(got) != `{"pageItems":[]}` {
		t.Fatalf("配置列表结果错误: %s, %v", got, err)
	}
	if got, err := backend.ConfigGet(ConfigKey{Namespace: "dev", Group: "APP", DataID: "app.yaml"}); err != nil || got != "old content" {
		t.Fatalf("配置读取结果错误: %q, %v", got, err)
	}
	if err := backend.ConfigSet(ConfigKey{Namespace: "dev", Group: "APP", DataID: "app.yaml"}, "new content", "yaml"); err != nil {
		t.Fatal(err)
	}
	if err := backend.ConfigDelete(ConfigKey{Namespace: "dev", Group: "APP", DataID: "app.yaml"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /nacos/v1/auth/users/login", "GET /nacos/v1/cs/configs", "GET /nacos/v1/cs/configs", "POST /nacos/v1/cs/configs", "DELETE /nacos/v1/cs/configs"}
	if strings.Join(seen, "|") != strings.Join(want, "|") {
		t.Fatalf("请求顺序错误: %v", seen)
	}
}

func TestRnacosNamespaceAndNamingOperations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("accessToken") != "token" {
			t.Errorf("缺少 token")
		}
		switch r.URL.Path {
		case "/nacos/v2/console/namespace/list":
			fmt.Fprint(w, `{"code":0,"data":[]}`)
		case "/nacos/v2/console/namespace":
			if r.Method == http.MethodGet {
				fmt.Fprint(w, `{"code":0,"data":{"namespace":"dev"}}`)
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.Method == http.MethodPost && r.Form.Get("customNamespaceId") != "dev" {
				t.Errorf("创建命名空间参数错误: %v", r.Form)
			}
			fmt.Fprint(w, `{"code":0,"data":true}`)
		case "/nacos/v1/ns/service/list":
			fmt.Fprint(w, `{"count":0,"doms":[]}`)
		case "/nacos/v1/ns/service":
			if r.Method == http.MethodGet && r.URL.Query().Get("serviceName") != "APP@@demo" {
				t.Errorf("服务查询参数错误: %v", r.URL.Query())
			}
			if r.Method == http.MethodDelete && (r.URL.Query().Get("groupName") != "APP" || r.URL.Query().Get("serviceName") != "demo") {
				t.Errorf("服务删除参数错误: %v", r.URL.Query())
			}
			if r.Method == http.MethodPost {
				if err := r.ParseForm(); err != nil || r.Form.Get("groupName") != "APP" || r.Form.Get("serviceName") != "demo" {
					t.Errorf("服务创建参数错误: %v", r.Form)
				}
			}
			fmt.Fprint(w, "ok")
		case "/nacos/v1/ns/instance/list":
			fmt.Fprint(w, `{"hosts":[]}`)
		default:
			t.Errorf("意外请求 %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	backend := testRnacosBackend(server.URL, "", "")
	*backend.api.token = "token"
	if _, err := backend.NamespaceList(); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.NamespaceGet("dev"); err != nil {
		t.Fatal(err)
	}
	if err := backend.NamespaceWrite("create", NamespaceInput{ID: "dev", Name: "开发", Description: "测试"}); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.ServiceList(ServiceListInput{Namespace: "dev", Group: "APP", Page: 1, Size: 20}); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.ServiceGet(ServiceKey{Namespace: "dev", Group: "APP", Name: "demo"}); err != nil {
		t.Fatal(err)
	}
	if err := backend.ServiceWrite("create", ServiceKey{Namespace: "dev", Group: "APP", Name: "demo"}); err != nil {
		t.Fatal(err)
	}
	if err := backend.ServiceWrite("delete", ServiceKey{Namespace: "dev", Group: "APP", Name: "demo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.InstanceList(ServiceKey{Namespace: "dev", Group: "APP", Name: "demo"}); err != nil {
		t.Fatal(err)
	}
}

func TestRnacosUnsupportedOperations(t *testing.T) {
	backend := testRnacosBackend("http://127.0.0.1:1", "", "")
	if err := backend.NamespaceWrite("unknown", NamespaceInput{}); err == nil {
		t.Fatal("未知命名空间操作应报错")
	}
	if err := backend.ServiceWrite("unknown", ServiceKey{}); err == nil {
		t.Fatal("未知服务操作应报错")
	}
	if err := requireTrue([]byte("false")); err == nil {
		t.Fatal("false 响应应报错")
	}
}

func testRnacosBackend(rawURL, username, password string) rnacosBackend {
	base, _ := url.Parse(rawURL + "/nacos")
	return rnacosBackend{api: apiClient{
		profile: profile.Profile{URL: rawURL + "/nacos", ServerType: "rnacos", Username: username, Password: password},
		base:    base, client: http.DefaultClient, token: new(string),
	}}
}
