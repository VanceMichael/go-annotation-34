// Command arenactl 是世界人形机器人运动会赛程编排与场景赛计分平台的命令行入口。
package main

import (
	"os"

	"roboarena/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args, os.Stdout, os.Stderr))
}
