package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

type cliOptions struct{ path, profile, namespace string }

type action func(*cobra.Command, backend, profile, []string) error

func main() {
	if err := newCLI().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newCLI() *cobra.Command {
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
		p, err := loadProfile(opts.path, opts.profile)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("namespace") {
			p.Namespace = opts.namespace
		}
		client, err := newBackend(p)
		if err != nil {
			return err
		}
		if err := client.Login(); err != nil {
			return err
		}
		return run(cmd, client, p, args)
	}}
}

func namespaceCommands(opts *cliOptions) *cobra.Command {
	group := &cobra.Command{Use: "namespace", Short: "管理命名空间"}
	group.AddCommand(opts.command("list", "列出命名空间", 0, func(cmd *cobra.Command, client backend, _ profile, _ []string) error {
		data, err := namespaceListOutput(client.NamespaceList())
		return printJSON(cmd, data, err)
	}), opts.command("get ID", "查询命名空间", 1, func(cmd *cobra.Command, client backend, _ profile, args []string) error {
		data, err := namespaceOutput(client.NamespaceGet(args[0]))
		return printJSON(cmd, data, err)
	}))
	for _, operation := range []string{"create", "update", "delete"} {
		input := namespaceInput{}
		cmd := opts.command(operation+" ID", "写入命名空间", 1, func(cmd *cobra.Command, client backend, _ profile, args []string) error {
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

func configCommands(opts *cliOptions) *cobra.Command {
	var groupName, filter, file, kind string
	var page, size int
	group := &cobra.Command{Use: "config", Short: "管理配置"}
	group.PersistentFlags().StringVarP(&groupName, "group", "g", "DEFAULT_GROUP", "配置组")
	list := opts.command("list", "列出配置", 0, func(cmd *cobra.Command, client backend, p profile, _ []string) error {
		query := configListInput{configKey{p.Namespace, groupName, filter}, page, size}
		data, err := client.ConfigList(query)
		result, err := configListOutput(query, data, err)
		return printJSON(cmd, result, err)
	})
	list.Flags().StringVar(&filter, "data-id", "", "按完整 Data ID 筛选")
	list.Flags().IntVar(&page, "page", 1, "页码")
	list.Flags().IntVar(&size, "size", 20, "每页数量")
	get := opts.command("get DATA_ID", "读取配置原文", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
		content, err := client.ConfigGet(configKey{p.Namespace, groupName, args[0]})
		if err != nil {
			return err
		}
		_, err = io.WriteString(cmd.OutOrStdout(), content)
		return err
	})
	set := opts.command("set DATA_ID", "发布或更新配置", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
		data, err := readContent(cmd, file)
		if err != nil {
			return err
		}
		return printOK(cmd, client.ConfigSet(configKey{p.Namespace, groupName, args[0]}, string(data), kind))
	})
	set.Flags().StringVarP(&file, "file", "f", "", "正文文件，- 从标准输入读取")
	set.Flags().StringVar(&kind, "type", "", "配置类型，例如 yaml 或 json")
	_ = set.MarkFlagRequired("file")
	remove := opts.command("delete DATA_ID", "删除配置", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
		return printOK(cmd, client.ConfigDelete(configKey{p.Namespace, groupName, args[0]}))
	})
	group.AddCommand(list, get, set, remove)
	return group
}

func serviceCommands(opts *cliOptions) *cobra.Command {
	var groupName string
	var page, size int
	group := &cobra.Command{Use: "service", Short: "管理服务和查询实例"}
	group.PersistentFlags().StringVarP(&groupName, "group", "g", "DEFAULT_GROUP", "服务组")
	list := opts.command("list", "列出服务", 0, func(cmd *cobra.Command, client backend, p profile, _ []string) error {
		query := serviceListInput{p.Namespace, groupName, page, size}
		data, err := client.ServiceList(query)
		result, err := serviceListOutput(query, data, err)
		return printJSON(cmd, result, err)
	})
	list.Flags().IntVar(&page, "page", 1, "页码")
	list.Flags().IntVar(&size, "size", 20, "每页数量")
	get := opts.command("get NAME", "查询服务详情", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
		key := serviceKey{p.Namespace, groupName, args[0]}
		data, err := client.ServiceGet(key)
		result, err := serviceOutput(key, data, err)
		return printJSON(cmd, result, err)
	})
	instances := opts.command("instances NAME", "列出服务实例", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
		data, err := instanceListOutput(client.InstanceList(serviceKey{p.Namespace, groupName, args[0]}))
		return printJSON(cmd, data, err)
	})
	group.AddCommand(list, get, instances)
	for _, operation := range []string{"create", "delete"} {
		group.AddCommand(opts.command(operation+" NAME", "写入服务", 1, func(cmd *cobra.Command, client backend, p profile, args []string) error {
			return printOK(cmd, client.ServiceWrite(operation, serviceKey{p.Namespace, groupName, args[0]}))
		}))
	}
	return group
}

func readContent(cmd *cobra.Command, file string) ([]byte, error) {
	if file == "-" {
		return io.ReadAll(cmd.InOrStdin())
	}
	return os.ReadFile(file)
}

func printOK(cmd *cobra.Command, err error) error {
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return err
}

func printJSON[T any](cmd *cobra.Command, data T, err error) error {
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
