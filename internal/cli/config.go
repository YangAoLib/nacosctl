package cli

import (
	"io"

	"github.com/YangAoLib/nacosctl/internal/backend"
	"github.com/YangAoLib/nacosctl/internal/profile"

	"github.com/spf13/cobra"
)

func configCommands(opts *cliOptions) *cobra.Command {
	var groupName, filter, file, kind string
	var page, size int
	group := &cobra.Command{Use: "config", Short: "管理配置"}
	group.PersistentFlags().StringVarP(&groupName, "group", "g", "DEFAULT_GROUP", "配置组")
	list := opts.command("list", "列出配置", 0, func(cmd *cobra.Command, client backend.Client, p profile.Profile, _ []string) error {
		query := backend.ConfigListInput{ConfigKey: backend.ConfigKey{Namespace: p.Namespace, Group: groupName, DataID: filter}, Page: page, Size: size}
		data, err := client.ConfigList(query)
		result, err := backend.ConfigListOutput(query, data, err)
		return printJSON(cmd, result, err)
	})
	list.Flags().StringVar(&filter, "data-id", "", "按完整 Data ID 筛选")
	list.Flags().IntVar(&page, "page", 1, "页码")
	list.Flags().IntVar(&size, "size", 20, "每页数量")
	get := opts.command("get DATA_ID", "读取配置原文", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
		content, err := client.ConfigGet(backend.ConfigKey{Namespace: p.Namespace, Group: groupName, DataID: args[0]})
		if err != nil {
			return err
		}
		_, err = io.WriteString(cmd.OutOrStdout(), content)
		return err
	})
	set := opts.command("set DATA_ID", "发布或更新配置", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
		data, err := readContent(cmd, file)
		if err != nil {
			return err
		}
		return printOK(cmd, client.ConfigSet(backend.ConfigKey{Namespace: p.Namespace, Group: groupName, DataID: args[0]}, string(data), kind))
	})
	set.Flags().StringVarP(&file, "file", "f", "", "正文文件，- 从标准输入读取")
	set.Flags().StringVar(&kind, "type", "", "配置类型，例如 yaml 或 json")
	_ = set.MarkFlagRequired("file")
	remove := opts.command("delete DATA_ID", "删除配置", 1, func(cmd *cobra.Command, client backend.Client, p profile.Profile, args []string) error {
		return printOK(cmd, client.ConfigDelete(backend.ConfigKey{Namespace: p.Namespace, Group: groupName, DataID: args[0]}))
	})
	group.AddCommand(list, get, set, remove)
	return group
}
