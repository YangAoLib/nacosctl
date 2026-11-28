package backend

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/YangAoLib/nacosctl/internal/profile"
)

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
		client, err := New(profile.Profile{ServerType: item.serverType, URL: item.url})
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.ConfigGet(ConfigKey{"public", "DEFAULT_GROUP", "app.yaml"})
		if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
			t.Fatalf("%s 请求的错误为 %v", item.serverType, err)
		}
		if target := <-targets; target != item.path {
			t.Fatalf("%s 请求路径为 %q，期望 %q", item.serverType, target, item.path)
		}
	}
	for _, p := range []profile.Profile{{ServerType: "invalid", URL: server.URL}, {ServerType: "rnacos", URL: "ftp://localhost"}} {
		if _, err := New(p); err == nil {
			t.Fatalf("应拒绝无效连接 %#v", p)
		}
	}
	if _, err := decode[json.RawMessage]([]byte("invalid")); err == nil {
		t.Fatal("应拒绝无效 JSON 响应")
	}
}
