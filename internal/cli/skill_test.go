package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YangAoLib/nacosctl/skills"
)

func TestSkillInstallGlobal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".agents", "skills", "nacosctl", "SKILL.md")
	for range 2 {
		var output bytes.Buffer
		cli := New("test")
		cli.SetOut(&output)
		cli.SetArgs([]string{"--config", filepath.Join(home, "missing.json"), "skill", "install", "--global"})
		if err := cli.Execute(); err != nil || strings.TrimSpace(output.String()) != path {
			t.Fatalf("安装失败，输出 %q，错误 %v", output.String(), err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, skills.Nacosctl) || !bytes.Contains(data, []byte("name: nacosctl")) {
		t.Fatalf("安装后未得到预期的 Skill，错误 %v", err)
	}
}

func TestInstallSkillPreservesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SKILL.md")
	const original = "现有 Skill"
	writeTestFile(t, path, original)
	if err := installSkill(path); err == nil || !strings.Contains(err.Error(), "已存在且内容不同") {
		t.Fatalf("预期出现文件冲突，得到 %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != original {
		t.Fatalf("现有内容应保留，错误 %v", err)
	}
}
