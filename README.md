# nacosctl

`nacosctl` 是面向 r-nacos 和 Alibaba Nacos 3.x 的运维 CLI。命令统一，连接档案决定所用的服务端接口。

## 安装和初始化

```sh
go install github.com/YangAoLib/nacosctl@main
nacosctl --version
```

也可以克隆仓库后用 Go 1.23 或更新版本执行 `go build .`。

在用户主目录创建 `~/.nacosctl/config.json`，或用 `--config` 指定其他文件。

```json
{
  "default": "dev",
  "profiles": {
    "dev": {
      "serverType": "rnacos",
      +
      "namespace": "public",
      "group": "DEFAULT_GROUP"
    },
    "prod": {
      "serverType": "nacos3",
      "url": "https://nacos.example.com",
      "namespace": "production",
      "group": "APP_GROUP",
      "username": "nacos-operator"
    }
  }
}
```

档案至少填写 `serverType` 和 `url`。执行远程命令前必须补齐 `namespace`、`group`、`username`、`password`。`--namespace`、`--group`、`--username` 和 `--password` 可临时指定这四项，并优先于档案值。未传对应参数且档案凭据为空时，再从 `NACOSCTL_USERNAME` 和 `NACOSCTL_PASSWORD` 补齐。含密码的档案应限制为当前用户可读。URL 不含路径时默认使用 `/nacos`，以 `/` 结尾的根地址表示直接从根路径访问。`--profile` 可单次指定命名档案，`--namespace` 可覆盖档案的默认命名空间。

连接信息可以只写在本次命令中。例如，一个只填写了地址与服务端类型的 `dev` 档案可以这样使用：

```sh
nacosctl --profile dev --namespace public config list --group APP_GROUP --username nacos-operator --password '<密码>'
```

## 安装 Agent Skill

可用 [Skills CLI](https://github.com/vercel-labs/skills) 安装仓库内的 `nacosctl` Skill。默认安装到当前项目，添加 `--global` 可以安装到个人范围。

```sh
npx skills add YangAoLib/nacosctl --skill nacosctl
```

已有 `nacosctl` 二进制时，也可以用内置命令离线安装同一份 Skill。

```sh
nacosctl skill install
nacosctl skill install --global
```

内置命令将 Skill 写入当前项目或用户主目录下的 `.agents/skills/nacosctl/`。重复安装相同内容会成功，已有不同内容时会保留现有文件并报错。Skill 涵盖连接档案、命名空间、配置备份与发布、服务及实例查询。[查看 Skill](skills/nacosctl/SKILL.md)

## 常用操作

```sh
nacosctl namespace list
nacosctl namespace create app-dev --name "App Dev"
nacosctl namespace get app-dev
nacosctl namespace update app-dev --name "App Development"
nacosctl namespace delete app-dev

nacosctl config list --profile prod --data-id app.yaml --page 1 --size 20
nacosctl config get app.yaml --namespace app-dev > app.backup.yaml
nacosctl config set app.yaml --namespace app-dev --file app.yaml --type yaml
nacosctl config delete app.yaml --namespace app-dev

nacosctl service list --namespace app-dev
nacosctl service create app --namespace app-dev
nacosctl service get app --namespace app-dev
nacosctl service instances app --namespace app-dev
nacosctl service delete app --namespace app-dev
```

Group 优先使用 `--group`（`-g`），其次使用连接档案中的 `group`。使用公共命名空间或默认组时，分别显式填写 `public` 或 `DEFAULT_GROUP`。`config get` 将配置原文写到标准输出，保留原有换行。`config set --file -` 从标准输入读取正文。写入成功输出 `ok`，失败以非零状态退出。服务操作覆盖服务定义和实例查询。

### 查询输出

切换连接档案后，命令参数、退出状态和查询输出结构保持一致。

| 命令 | JSON 结构 |
| --- | --- |
| `namespace list` / `namespace get` | 数组 / 对象。字段为 `id`、`name`、`description` |
| `config list` | 分页对象。每项包含 `namespace`、`group`、`dataId`、`md5` |
| `service list` | 分页对象。每项包含 `namespace`、`group`、`name` |
| `service get` | 服务对象，附带 `metadata` 和 `protectThreshold` |
| `service instances` | 实例数组。每项包含 `ip`、`port`、`cluster`、`healthy`、`enabled`、`ephemeral`、`weight`、`metadata` |

分页对象统一包含 `page`、`size`、`total`、`items`。列表为空时返回空数组。命名空间描述未由服务端返回时使用空字符串。

## 项目目录

```text
nacosctl/
├── main.go               # CLI 入口，供 go install 和 go build 使用
├── internal/
│   ├── cli/              # Cobra 命令、输出和 Skill 安装
│   ├── backend/          # HTTP 客户端、双后端适配与统一输出模型
│   └── profile/          # 本地连接档案
├── skills/               # Agent Skill 源文件及 Go 嵌入入口
├── tests/integration/    # 真实服务端集成测试
└── .github/workflows/    # CI
```

单元测试放在所测代码旁。

## 设计与验证

新建 CLI 保留了 `ncli` 的 Go、Cobra 和本地连接档案方案。原工具的业务调用绑定旧版路由和响应格式，且服务命令需要重新实现。独立项目可以统一三个业务命令组，并让两套接口的差异集中在两个后端中。r-nacos 使用其 v1 配置及命名接口和 v2 命名空间接口。Alibaba Nacos 使用 v3 接口。连接档案中的服务端类型决定接口选择。

普通测试包含 CLI 路由、认证、请求参数、响应解析和错误处理。

```sh
go test ./... -cover
go vet ./...
```

真实服务端测试使用单独的测试实例和连接配置。指定 `NACOSCTL_LIVE_CONFIG` 并补齐档案的 Group 和凭据后，测试用两个名为 `rnacos`、`nacos3` 的档案各执行一次完整命令流程。`NACOSCTL_LIVE_PROFILES` 可指定要运行的档案名，多个名称用空格分隔。测试会在随机命名空间中验证配置发布与回读、服务创建与查询，并执行删除。

```sh
NACOSCTL_LIVE_CONFIG=/path/to/test-profiles.json go test ./tests/integration -run TestLiveBackends -v
```
