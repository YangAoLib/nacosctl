package cli

import (
	"github.com/YangAoLib/nacosctl/internal/backend"
	"github.com/YangAoLib/nacosctl/internal/profile"

	"github.com/spf13/cobra"
)

func serviceCommands(opts *cliOptions) *cobra.Command {
	var groupName string
	var page, size int
	group := &cobra.Command{Use: "service", Short: "管理服务和查询实例"}
	group.PersistentFlags().StringVarP(&groupName, "group", "g", "DEFAULT_GROUP", "服务组")
	list := opts.command("list", "列出服务", 0, func(cmd *cobra.Command, client backend.Client, p profile.Profile, _ []string) error {
		query := backend.ServiceListInput{Namespace: p.Namespace, Group: groupName, Page: page, Size: size}
		data, err := client.ServiceList(query)
		result, err := backend.ServiceListOutput(query, data, err)
		return printJSON(cmd, result, err)
	})
	list.Flags().IntVar(&page, "page", 1, "页码")
	list.Flags().IntVar(&size, "size", 20, "每页数量")
	get := opts.command("get NAME", "查询服务详情", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
		key := backend.ServiceKey{Namespace: p.Namespace, Group: groupName, Name: args[0]}
		data, err := client.ServiceGet(key)
		result, err := backend.ServiceOutput(key, data, err)
		return printJSON(cmd, result, err)
	})
	instances := opts.command("instances NAME", "列出服务实例", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
		data, err := backend.InstanceListOutput(client.InstanceList(backend.ServiceKey{Namespace: p.Namespace, Group: groupName, Name: args[0]}))
		return printJSON(cmd, data, err)
	})
	group.AddCommand(list, get, instances)
	for _, operation := range []string{"create", "delete"} {
		group.AddCommand(opts.command(operation+" NAME", "写入服务", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
			return printOK(cmd, client.ServiceWrite(operation, backend.ServiceKey{Namespace: p.Namespace, Group: groupName, Name: args[0]}))
		}))
	}
	return group
}
