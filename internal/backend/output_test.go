package backend

import (
	"reflect"
	"testing"
)

func TestUnifiedOutput(t *testing.T) {
	cfg := ConfigListInput{ConfigKey: ConfigKey{Namespace: "dev"}, Page: 1, Size: 20}
	svc := ServiceListInput{Namespace: "dev", Group: "APP", Page: 1, Size: 20}
	key := ServiceKey{"dev", "APP", "demo"}
	for _, test := range []struct {
		name, rust, java string
		translate        func([]byte) (any, error)
		want             any
	}{
		{"命名空间", `{"namespace":"dev","namespaceShowName":"开发","namespaceDesc":null}`, `{"namespace":"dev","namespaceShowName":"开发","namespaceDesc":""}`,
			func(b []byte) (any, error) { return NamespaceOutput(b, nil) }, namespaceView{"dev", "开发", ""}},
		{"公共命名空间", `[{"namespace":"","namespaceShowName":"public"}]`, `[{"namespace":"public","namespaceShowName":"public"}]`,
			func(b []byte) (any, error) { return NamespaceListOutput(b, nil) }, []namespaceView{{"public", "public", ""}}},
		{"配置列表", `{"totalCount":1,"pageItems":[{"tenant":"dev","group":"APP","dataId":"app.yaml","md5":"hash"}]}`, `{"totalCount":1,"pageItems":[{"namespaceId":"dev","groupName":"APP","dataId":"app.yaml","md5":"hash"}]}`,
			func(b []byte) (any, error) { return ConfigListOutput(cfg, b, nil) }, resourcePage[configView]{1, 20, 1, []configView{{"dev", "APP", "app.yaml", "hash"}}}},
		{"服务列表", `{"count":1,"doms":["demo"]}`, `{"totalCount":1,"pageItems":[{"name":"demo","groupName":"APP"}]}`,
			func(b []byte) (any, error) { return ServiceListOutput(svc, b, nil) }, resourcePage[serviceView]{1, 20, 1, []serviceView{{"dev", "APP", "demo"}}}},
		{"服务详情", `{"name":"demo","metadata":null}`, `{"serviceName":"demo","metadata":{}}`,
			func(b []byte) (any, error) { return ServiceOutput(key, b, nil) }, serviceDetailView{serviceView{"dev", "APP", "demo"}, map[string]string{}, 0}},
		{"实例列表", `{"hosts":[{"ip":"127.0.0.1","port":8080,"clusterName":"DEFAULT","healthy":true,"enabled":true,"ephemeral":true,"weight":1}]}`, `[{"ip":"127.0.0.1","port":8080,"clusterName":"DEFAULT","healthy":true,"enabled":true,"ephemeral":true,"weight":1,"metadata":{}}]`,
			func(b []byte) (any, error) { return InstanceListOutput(b, nil) }, []instanceView{{"127.0.0.1", 8080, "DEFAULT", true, true, true, 1, map[string]string{}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, wire := range []string{test.rust, test.java} {
				value, err := test.translate([]byte(wire))
				if err != nil || !reflect.DeepEqual(value, test.want) {
					t.Fatalf("输出为 %#v，期望 %#v，错误为 %v", value, test.want, err)
				}
			}
		})
	}
}
