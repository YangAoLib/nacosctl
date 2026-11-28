package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/YangAoLib/nacosctl/internal/cli"
)

// 每个档案连接独立测试服务。测试创建并清理自己的命名空间。
func TestLiveBackends(t *testing.T) {
	path := os.Getenv("NACOSCTL_LIVE_CONFIG")
	if path == "" {
		t.Skip("设置 NACOSCTL_LIVE_CONFIG 以运行真实服务端测试")
	}
	names := strings.Fields(os.Getenv("NACOSCTL_LIVE_PROFILES"))
	if len(names) == 0 {
		names = []string{"rnacos", "nacos3"}
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) { verifyLiveProfile(t, path, name) })
	}
}

func verifyLiveProfile(t *testing.T, path, name string) {
	t.Helper()
	namespace := fmt.Sprintf("nacosctl-test-%x", time.Now().UnixNano())
	run := func(input string, args ...string) (string, error) {
		var out bytes.Buffer
		cli := cli.New("test")
		cli.SetArgs(append([]string{"--config", path, "--profile", name, "--namespace", namespace}, args...))
		cli.SetOut(&out)
		cli.SetIn(strings.NewReader(input))
		err := cli.Execute()
		return out.String(), err
	}
	must := func(input string, args ...string) string {
		t.Helper()
		out, err := run(input, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out
	}
	matchJSON := func(want string, args ...string) {
		t.Helper()
		out := must("", args...)
		if !json.Valid([]byte(out)) || !strings.Contains(out, want) {
			t.Fatalf("%v 返回结果缺少 %q: %s", args, want, out)
		}
	}
	must("", "namespace", "create", namespace, "--name", "nacosctl-test")
	t.Cleanup(func() { _, _ = run("", "namespace", "delete", namespace) })
	matchJSON(namespace, "namespace", "list")
	matchJSON(namespace, "namespace", "get", namespace)
	must("", "namespace", "update", namespace, "--name", "nacosctl-updated")
	matchJSON("nacosctl-updated", "namespace", "get", namespace)
	verifyLiveConfig(t, must, matchJSON, run)
	verifyLiveService(t, must, matchJSON, run)
	must("", "namespace", "delete", namespace)
	if _, err := run("", "namespace", "get", namespace); err == nil {
		t.Error("删除后仍能检索命名空间")
	}
}

func verifyLiveConfig(t *testing.T, must func(string, ...string) string, matchJSON func(string, ...string), run func(string, ...string) (string, error)) {
	t.Helper()
	const dataID = "nacosctl-test.yaml"
	for _, body := range []string{"enabled: true\n\n", "enabled: false\n"} {
		must(body, "config", "set", dataID, "--file", "-", "--type", "yaml")
		// 配置 API 可能在异步通知更新本地缓存后才可读。
		deadline := time.Now().Add(5 * time.Second)
		for {
			if actual, err := run("", "config", "get", dataID); err == nil && actual == body {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("配置回读不匹配，期望 %q，得到 %q", body, must("", "config", "get", dataID))
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	matchJSON(dataID, "config", "list", "--data-id", dataID)
	must("", "config", "delete", dataID)
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := run("", "config", "get", dataID); err != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("删除后仍能读取配置")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func verifyLiveService(t *testing.T, must func(string, ...string) string, matchJSON func(string, ...string), run func(string, ...string) (string, error)) {
	t.Helper()
	const name = "nacosctl-test-service"
	must("", "service", "create", name)
	matchJSON(name, "service", "list")
	matchJSON(name, "service", "get", name)
	matchJSON("", "service", "instances", name)
	must("", "service", "delete", name)
	if out := must("", "service", "list"); strings.Contains(out, name) {
		t.Errorf("删除后仍能列出服务: %s", out)
	}
}
