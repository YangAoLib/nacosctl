package cli

import (
	"github.com/YangAoLib/nacosctl/internal/backend"
	"github.com/YangAoLib/nacosctl/internal/profile"

	"github.com/spf13/cobra"
)

type cliOptions struct{ path, profile, namespace string }

type action func(*cobra.Command, backend.Client, profile.Profile, []string) error

func New(version string) *cobra.Command {
	opts := new(cliOptions)
	root := &cobra.Command{Use: "nacosctl", Short: "管理 r-nacos 和 Alibaba Nacos 3.x", Version: version, SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringVar(&opts.path, "config", "", "连接档案路径")
	root.PersistentFlags().StringVar(&opts.profile, "profile", "", "连接档案名称")
	root.PersistentFlags().StringVarP(&opts.namespace, "namespace", "n", "", "当前命名空间 ID")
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
		if flag := cmd.Flags().Lookup("group"); flag != nil && flag.Changed {
			p.Group = flag.Value.String()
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
