package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

//go:embed skills/nacosctl/SKILL.md
var skillContent []byte

func skillCommands() *cobra.Command {
	var global bool
	group := &cobra.Command{Use: "skill", Short: "管理内置 Agent Skill"}
	install := &cobra.Command{
		Use:   "install",
		Short: "安装 nacosctl Agent Skill",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			baseDir := os.Getwd
			if global {
				baseDir = os.UserHomeDir
			}
			base, err := baseDir()
			if err != nil {
				return err
			}
			path := filepath.Join(base, ".agents", "skills", "nacosctl", "SKILL.md")
			if err := installSkill(path); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
			return err
		},
	}
	install.Flags().BoolVarP(&global, "global", "g", false, "安装到用户主目录下的 .agents/skills")
	group.AddCommand(install)
	return group
}

func installSkill(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		current, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, skillContent) {
			return fmt.Errorf("%s 已存在且内容不同", path)
		}
		return nil
	}
	if err != nil {
		return err
	}
	_, writeErr := file.Write(skillContent)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
