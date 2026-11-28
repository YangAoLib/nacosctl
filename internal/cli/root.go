package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/YangAoLib/nacosctl/internal/backend"
	"github.com/YangAoLib/nacosctl/internal/profile"

	"github.com/spf13/cobra"
)

type cliOptions struct{ path, profile, namespace, group, username, password string }

type action func(*cobra.Command, backend.Client, profile.Profile, []string) error

func New(version string) *cobra.Command {
	opts := new(cliOptions)
	root := &cobra.Command{Use: "nacosctl", Short: "管理 r-nacos 和 Alibaba Nacos 3.x", Version: version, SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringVar(&opts.path, "config", "", "连接档案路径")
	root.PersistentFlags().StringVar(&opts.profile, "profile", "", "连接档案名称")
	root.PersistentFlags().StringVarP(&opts.namespace, "namespace", "n", "", "当前命名空间 ID")
	root.PersistentFlags().StringVar(&opts.username, "username", "", "本次操作使用的 Nacos 用户名")
	root.PersistentFlags().StringVar(&opts.password, "password", "", "本次操作使用的 Nacos 密码")
	root.AddCommand(namespaceCommands(opts), configCommands(opts), serviceCommands(opts), skillCommands())
	return root
}

func (opts *cliOptions) command(use, summary string, count int, run action) *cobra.Command {
	return &cobra.Command{Use: use, Short: summary, Args: cobra.ExactArgs(count), RunE: func(cmd *cobra.Command, args []string) error {
		p, err := profile.Load(opts.path, opts.profile)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("namespace") {
			p.Namespace = opts.namespace
		}
		if cmd.Flags().Changed("group") {
			p.Group = opts.group
		}
		if err := opts.completeProfile(cmd, &p); err != nil {
			return err
		}
		client, err := backend.New(p)
		if err != nil {
			return err
		}
		if err := client.Login(); err != nil {
			return err
		}
		return run(cmd, client, p, args)
	}}
}

func (opts *cliOptions) completeProfile(cmd *cobra.Command, p *profile.Profile) error {
	if cmd.Flags().Changed("username") {
		p.Username = opts.username
	} else if strings.TrimSpace(p.Username) == "" {
		p.Username = os.Getenv("NACOSCTL_USERNAME")
	}
	if cmd.Flags().Changed("password") {
		p.Password = opts.password
	} else if strings.TrimSpace(p.Password) == "" {
		p.Password = os.Getenv("NACOSCTL_PASSWORD")
	}
	var missing []string
	for _, field := range []struct{ value, hint string }{
		{p.Namespace, "namespace（档案或 --namespace）"},
		{p.Group, "group（档案或 --group）"},
		{p.Username, "username（--username、档案或 NACOSCTL_USERNAME）"},
		{p.Password, "password（--password、档案或 NACOSCTL_PASSWORD）"},
	} {
		if strings.TrimSpace(field.value) == "" {
			missing = append(missing, field.hint)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("执行前请补齐连接字段 %s", strings.Join(missing, "、"))
	}
	return nil
}
