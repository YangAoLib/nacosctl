package cli

import (
	"github.com/YangAoLib/nacosctl/internal/backend"
	"github.com/YangAoLib/nacosctl/internal/profile"

	"github.com/spf13/cobra"
)

func namespaceCommands(opts *cliOptions) *cobra.Command {
	group := &cobra.Command{Use: "namespace", Short: "管理命名空间"}
	group.PersistentFlags().StringVarP(&opts.group, "group", "g", "", "配置或服务组，覆盖连接档案中的 group")
	group.AddCommand(opts.command("list", "列出命名空间", 0, func(cmd *cobra.Command, client backend.Client, _ profile.Profile, _ []string) error {
		data, err := backend.NamespaceListOutput(client.NamespaceList())
		return printJSON(cmd, data, err)
	}), opts.command("get ID", "查询命名空间", 1, func(cmd *cobra.Command, client backend.Client, _ profile.Profile, args []string) error {
		data, err := backend.NamespaceOutput(client.NamespaceGet(args[0]))
		return printJSON(cmd, data, err)
	}))
	for _, operation := range []string{"create", "update", "delete"} {
		input := backend.NamespaceInput{}
		cmd := opts.command(operation+" ID", "写入命名空间", 1, func(cmd *cobra.Command, client backend.Client, _ profile.Profile, args []string) error {
			input.ID = args[0]
			return printOK(cmd, client.NamespaceWrite(operation, input))
		})
		if operation != "delete" {
			cmd.Flags().StringVar(&input.Name, "name", "", "命名空间显示名")
			cmd.Flags().StringVar(&input.Description, "description", "", "命名空间说明")
			_ = cmd.MarkFlagRequired("name")
		}
		group.AddCommand(cmd)
	}
	return group
}
