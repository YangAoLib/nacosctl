package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Profile struct {
	ServerType string `json:"serverType"`
	URL        string `json:"url"`
	Namespace  string `json:"namespace"`
	Group      string `json:"group"`
	Username   string `json:"username"`
	Password   string `json:"password"`
}

type profileFile struct {
	Default  string             `json:"default"`
	Profiles map[string]Profile `json:"profiles"`
}

func Load(path, name string) (Profile, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Profile{}, err
		}
		path = filepath.Join(home, ".nacosctl", "config.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, fmt.Errorf("读取连接配置: %w", err)
	}
	var config profileFile
	if err := json.Unmarshal(data, &config); err != nil {
		return Profile{}, fmt.Errorf("连接配置 %q 不是有效的 JSON 档案", path)
	}
	if name == "" {
		name = config.Default
	}
	if name == "" {
		return Profile{}, fmt.Errorf("请设置默认档案或通过 --profile 选择档案")
	}
	p, ok := config.Profiles[name]
	if !ok {
		return Profile{}, fmt.Errorf("连接档案 %q 不存在", name)
	}
	if strings.TrimSpace(p.ServerType) == "" || strings.TrimSpace(p.URL) == "" {
		return Profile{}, fmt.Errorf("连接档案 %q 必须填写 serverType 和 url", name)
	}
	return p, nil
}
