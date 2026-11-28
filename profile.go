package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type profile struct {
	ServerType string `json:"serverType"`
	URL        string `json:"url"`
	Namespace  string `json:"namespace"`
	Username   string `json:"username"`
	Password   string `json:"password"`
}

type profileFile struct {
	Default  string             `json:"default"`
	Profiles map[string]profile `json:"profiles"`
}

func loadProfile(path, name string) (profile, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return profile{}, err
		}
		path = filepath.Join(home, ".nacosctl", "config.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return profile{}, fmt.Errorf("读取连接配置: %w", err)
	}
	var config profileFile
	if err := json.Unmarshal(data, &config); err != nil {
		return profile{}, fmt.Errorf("连接配置 %q 不是有效的 JSON 档案", path)
	}
	if name == "" {
		name = config.Default
	}
	if name == "" {
		return profile{}, fmt.Errorf("请设置默认档案或通过 --profile 选择档案")
	}
	p, ok := config.Profiles[name]
	if !ok {
		return profile{}, fmt.Errorf("连接档案 %q 不存在", name)
	}
	if p.Namespace == "" {
		p.Namespace = "public"
	}
	return p, nil
}
