# flaggroup

flaggroup 实现了 [cobra](https://github.com/spf13/cobra) 命令的分组 Flag 显示。将大量 Flag 按功能分组展示，提升帮助文档的可读性。

## 特性

- Flag 分组显示
  - 使用 `Add` 添加分组，使用 `Patch` 对模板打补丁以启用分组显示
  - 分组按 `Add` 调用顺序显示，分组内 Flag 按添加顺序显示，不重新排序
  - 未分组的 Flag 自动收集到 "Additional Flags" 部分（可重命名），排在所有分组之后
- 处理 持久 Flag
  - 本地 Flag、自身持久 Flag、父命令持久 Flag 可以混合在同一个分组
  - 打补丁后不再有单独的 "Global Flags" 部分，所有 Flag 统一分组显示
- 函数重复调用
  - 多次 `Add` 同一分组会自动合并，Flag 按添加顺序追加
  - 同一分组内重复添加同一 Flag 会被跳过（幂等）
  - 同一 Flag 分配到不同分组会返回 error，一个 Flag 只能属于一个分组
  - 不存在的 Flag 会返回 error，避免拼写错误被静默忽略

<br />

## 安装

```bash
go get github.com/vvfock3r/cobra-flaggroup
```

<br />

## 示例

```go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vvfock3r/cobra-flaggroup"
)

var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "My CLI application",
}

var addCmd = &cobra.Command{
	Use:   "add [flags] profile",
	Short: "Add something",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Add: " + strings.Join(args, " "))
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Persistent flags
	rootCmd.PersistentFlags().StringP("env", "e", "dev", "Environment")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose output")

	// Input flags
	addCmd.Flags().StringP("file", "F", "", "Input file")
	addCmd.Flags().StringP("dir", "D", "", "Input directory")
	addCmd.Flags().StringArrayP("tags", "T", []string{}, "Tags")

	// Output flags
	addCmd.Flags().StringP("format", "f", "json", "Output format")
	addCmd.Flags().StringP("output", "o", "", "Output path")
	addCmd.Flags().BoolP("quiet", "q", false, "Quiet mode")

	// --------------------------------------------------------------------------------------

	// Root command grouping (InitDefaultHelpFlag registers the help flag for Add)
	rootCmd.InitDefaultHelpFlag()
	flaggroup.MustAdd(rootCmd, "My Flags", "env", "verbose", "help")
	flaggroup.MustPatch(rootCmd)

	// --------------------------------------------------------------------------------------

	// addCmd grouping (env is a persistent flag from root)
	flaggroup.MustAdd(addCmd, "Input Flags", "file", "dir", "tags")
	flaggroup.MustAdd(addCmd, "Output Flags", "format", "output", "quiet")
	flaggroup.MustAdd(addCmd, "Input Flags", "env")
	flaggroup.MustPatch(addCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
```

输出：

```bash
$ go run . -h
My CLI application

Usage:
  app [command]

Available Commands:
  add         Add something
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command

My Flags:
  -e, --env string   Environment (default "dev")
  -v, --verbose      Verbose output
  -h, --help         help for app

Use "app [command] --help" for more information about a command.
```

```bash
$ go run . add -h
Add something

Usage:
  app add [flags] profile

Input Flags:
  -F, --file string        Input file
  -D, --dir string         Input directory
  -T, --tags stringArray   Tags
  -e, --env string         Environment (default "dev")

Output Flags:
  -f, --format string      Output format (default "json")
  -o, --output string      Output path
  -q, --quiet              Quiet mode

Additional Flags:
  -h, --help               help for add
  -v, --verbose            Verbose output
```

<br />

## API

**`Add(cmd *cobra.Command, groupName string, flags ...string) error`** / 

**`MustAdd(cmd *cobra.Command, groupName string, flags ...string)`**

`Add` 为命令添加一个 Flag 分组。同名分组会合并为一个，同一分组内重复的 Flag 会被跳过（幂等）。

`MustAdd` 在出错时 panic，适合在 `init()` 中使用。

返回 error 的情况：

* Flag 在命令上不存在

* Flag 已分配到其他分组

```go
flaggroup.MustAdd(cmd, "Network Options", "host", "port", "timeout")
flaggroup.MustAdd(cmd, "Output Options", "format", "output", "verbose")

// 不存在的 Flag — 返回 error
err := flaggroup.Add(cmd, "Group", "config", "nonexistent", "output")
// err: flaggroup: flag "nonexistent" not found on command "app"

// Flag 重复分配到不同分组 — 返回 error
flaggroup.Add(cmd, "Input Options", "config")
flaggroup.Add(cmd, "Output Options", "config")
// err: flaggroup: flag "config" already in group "Input Options"

// 同一分组内重复添加 — 幂等，返回 nil
flaggroup.Add(cmd, "Input Options", "config")
flaggroup.Add(cmd, "Input Options", "config") // nil
```

<br />

**`Patch(cmd *cobra.Command) error`** / 

**`MustPatch(cmd *cobra.Command)`**

为命令的使用模板打补丁，以支持分组显示。`MustPatch` 在出错时 panic，且命令未定义任何分组时也会 panic。对同一命令多次调用是安全的。`MustPatch` 必须在所有 `Add` 调用之后调用。

返回 error 的情况：

1. 自定义模板缺少 `Flags:` 部分
2. cobra 版本更改了默认模板结构

```go
flaggroup.MustPatch(cmd)

// 优雅处理错误
if err := flaggroup.Patch(cmd); err != nil {
    // 处理错误
}
```

<br />

**`SetDefaultGroupName(name string)`**

设置未分组 Flag 的标题，默认为 "Additional Flags"。

```go
flaggroup.SetDefaultGroupName("其他选项")
```

<br />

## 许可证

MIT
