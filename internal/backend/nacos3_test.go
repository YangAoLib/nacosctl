package backend

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/YangAoLib/nacosctl/internal/profile"
)

func TestNacos3BackendRequests(t *testing.T) {
	cfg := ConfigKey{Namespace: "dev", Group: "TEAM", DataID: "fixture.yaml"}
	svc := ServiceKey{Namespace: "dev", Group: "TEAM", Name: "gateway"}
	cfgParams := url.Values{"namespaceId": {"dev"}, "groupName": {"TEAM"}, "dataId": {"fixture.yaml"}}
	svcParams := url.Values{"namespaceId": {"dev"}, "groupName": {"TEAM"}, "serviceName": {"gateway"}}
	nsParams := url.Values{"namespaceId": {"dev"}}
	nsForm := url.Values{"namespaceId": {"dev"}, "namespaceName": {"测试环境"}, "namespaceDesc": {"测试 & 联调"}}
	ns := NamespaceInput{ID: "dev", Name: "测试环境", Description: "测试 & 联调"}
	const yaml = "\nfeature: true\n"
	assertJSON := func(got json.RawMessage, err error) error {
		if err != nil {
			return err
		}
		if !json.Valid(got) || strings.Contains(string(got), `"code"`) {
			return fmt.Errorf("应只返回有效的 data JSON，得到 %s", got)
		}
		return nil
	}

	for _, tc := range []struct {
		name, method, path, body string
		query, form              url.Values
		call                     func(Client) error
	}{
		{"命名空间列表", "GET", "/v3/admin/core/namespace/list", `[{"namespace":"dev"}]`, nil, nil,
			func(b Client) error { return assertJSON(b.NamespaceList()) }},
		{"命名空间详情", "GET", "/v3/admin/core/namespace", `{"namespace":"dev"}`, nsParams, nil,
			func(b Client) error { return assertJSON(b.NamespaceGet("dev")) }},
		{"命名空间新建", "POST", "/v3/admin/core/namespace", `true`, nil, nsForm,
			func(b Client) error { return b.NamespaceWrite("create", ns) }},
		{"命名空间更新", "PUT", "/v3/admin/core/namespace", `true`, nil, nsForm,
			func(b Client) error { return b.NamespaceWrite("update", ns) }},
		{"命名空间删除", "DELETE", "/v3/admin/core/namespace", `true`, nsParams, nil,
			func(b Client) error { return b.NamespaceWrite("delete", ns) }},
		{"配置精确列表", "GET", "/v3/admin/cs/config/list", `{"pageItems":[],"totalCount":0}`,
			url.Values{"namespaceId": {"dev"}, "groupName": {"TEAM"}, "dataId": {"fixture.yaml"}, "search": {"accurate"}, "pageNo": {"2"}, "pageSize": {"25"}}, nil,
			func(b Client) error { return assertJSON(b.ConfigList(ConfigListInput{cfg, 2, 25})) }},
		{"配置正文", "GET", "/v3/admin/cs/config", `{"content":"\nfeature: true\n"}`, cfgParams, nil,
			func(b Client) error {
				got, err := b.ConfigGet(cfg)
				if err != nil {
					return err
				}
				if got != yaml {
					return fmt.Errorf("配置正文发生变化，得到 %q", got)
				}
				return nil
			}},
		{"配置发布", "POST", "/v3/admin/cs/config", `true`, nil,
			url.Values{"namespaceId": {"dev"}, "groupName": {"TEAM"}, "dataId": {"fixture.yaml"}, "content": {yaml}, "type": {"yaml"}},
			func(b Client) error { return b.ConfigSet(cfg, yaml, "yaml") }},
		{"配置删除", "DELETE", "/v3/admin/cs/config", `true`, cfgParams, nil,
			func(b Client) error { return b.ConfigDelete(cfg) }},
		{"服务列表", "GET", "/v3/admin/ns/service/list", `{"pageItems":[{"name":"gateway"}]}`,
			url.Values{"namespaceId": {"dev"}, "groupNameParam": {"TEAM"}, "pageNo": {"1"}, "pageSize": {"10"}}, nil,
			func(b Client) error { return assertJSON(b.ServiceList(ServiceListInput{"dev", "TEAM", 1, 10})) }},
		{"服务详情", "GET", "/v3/admin/ns/service", `{"name":"gateway"}`, svcParams, nil,
			func(b Client) error { return assertJSON(b.ServiceGet(svc)) }},
		{"服务新建", "POST", "/v3/admin/ns/service", `"ok"`, nil, svcParams,
			func(b Client) error { return b.ServiceWrite("create", svc) }},
		{"服务删除", "DELETE", "/v3/admin/ns/service", `"ok"`, svcParams, nil,
			func(b Client) error { return b.ServiceWrite("delete", svc) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := testNacos3Backend(t, "fixture-user", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/gateway/v3/auth/user/login" {
					assertNacos3Request(t, r, "POST", "/v3/auth/user/login", nil,
						url.Values{"username": {"fixture-user"}, "password": {"fixture+password"}}, "")
					fmt.Fprint(w, `{"accessToken":"fixture-token","tokenTtl":18000}`)
					return
				}
				assertNacos3Request(t, r, tc.method, tc.path, tc.query, tc.form, "Bearer fixture-token")
				fmt.Fprintf(w, `{"code":0,"message":"success","data":%s}`, tc.body)
			})
			if err := b.Login(); err != nil {
				t.Fatalf("登录错误 %v", err)
			}
			if err := tc.call(b); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNacos3InstanceList(t *testing.T) {
	key := ServiceKey{"dev", "TEAM", "gateway"}
	b := testNacos3Backend(t, "", func(w http.ResponseWriter, r *http.Request) {
		query := nacos3ServiceParams(key)
		if r.URL.Path == "/gateway"+nacos3ServicePath {
			assertNacos3Request(t, r, "GET", nacos3ServicePath, query, nil, "")
			fmt.Fprint(w, `{"code":0,"data":{"clusterMap":{"east":{},"west":{}}}}`)
			return
		}
		cluster := r.URL.Query().Get("clusterName")
		if cluster != "east" && cluster != "west" {
			t.Errorf("意外的集群 %q", cluster)
		}
		query.Set("clusterName", cluster)
		assertNacos3Request(t, r, "GET", nacos3InstancePath, query, nil, "")
		fmt.Fprintf(w, `{"code":0,"data":[{"clusterName":%q}]}`, cluster)
	})
	data, err := b.InstanceList(key)
	if err != nil || string(data) != `[{"clusterName":"east"},{"clusterName":"west"}]` {
		t.Fatalf("集群聚合错误，返回 %s，错误 %v", data, err)
	}
}

func TestNacos3BackendResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"code":20004,"message":"resource not found","data":null}`, "20004"},
		{`{"code":0,"message":"success","data":false}`, "未确认"},
		{`{"data":true}`, "缺少 code"},
		{`{"code":0}`, "缺少 data"},
		{`not json`, "格式"},
	} {
		b := testNacos3Backend(t, "", func(w http.ResponseWriter, r *http.Request) {
			assertNacos3Request(t, r, "DELETE", "/v3/admin/core/namespace", url.Values{"namespaceId": {"dev"}}, nil, "")
			fmt.Fprint(w, tc.body)
		})
		if err := b.Login(); err != nil {
			t.Fatal(err)
		}
		if err := b.NamespaceWrite("delete", NamespaceInput{ID: "dev"}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("响应 %s 应产生包含 %q 的错误，得到 %v", tc.body, tc.want, err)
		}
	}
}

func testNacos3Backend(t *testing.T, username string, handler http.HandlerFunc) Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	b, err := New(profile.Profile{
		ServerType: "nacos3", URL: server.URL + "/gateway/", Username: username, Password: "fixture+password",
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func assertNacos3Request(t *testing.T, r *http.Request, method, path string, query, form url.Values, auth string) {
	t.Helper()
	if method != r.Method || "/gateway"+path != r.URL.Path {
		t.Errorf("请求应为 %s %s，实际为 %s %s", method, path, r.Method, r.URL.Path)
	}
	if r.Header.Get("Authorization") != auth {
		t.Error("鉴权请求头与预期不符")
	}
	if err := r.ParseForm(); err != nil {
		t.Errorf("解析请求表单失败 %v", err)
		return
	}
	if query == nil {
		query = url.Values{}
	}
	if form == nil {
		form = url.Values{}
	}
	if !reflect.DeepEqual(r.URL.Query(), query) {
		t.Errorf("查询参数应为 %v，实际为 %v", query, r.URL.Query())
	}
	if !reflect.DeepEqual(r.PostForm, form) {
		t.Error("表单参数与预期不符")
	}
}
