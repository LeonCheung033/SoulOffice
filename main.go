/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */

package main

import (
	"SoulOffice/internal/config"
	"SoulOffice/internal/handler/api"
	"SoulOffice/internal/handler/ws"
	"SoulOffice/internal/svc"
	"SoulOffice/pkg/conf"
	"flag"
	"fmt"
	"sync"
)

type Serve interface {
	Run() error
}

const (
	Api = "api"
)

// configFile 定义配置文件路径的命令行参数, 默认值为"./etc/api.yaml", 可通过-f参数指定其他配置文件路径
// modeType 定义服务器运行模式的命令行参数, 默认值为"api", 可通过-m参数指定其他运行模式
var (
	configFile = flag.String("f", "./etc/api.yaml", "the config file")
	modeType   = flag.String("m", "api", "server run mode")

	sw sync.WaitGroup
)

func main() {
	flag.Parse()

	var cfg config.Config
	conf.MustLoad(*configFile, &cfg)

	// 调试：打印langchain的配置信息
	fmt.Printf("Langchain URL: %s\n", cfg.Langchain.URL)
	fmt.Printf("Langchain API Key: %s\n", cfg.Langchain.APIKey)

	// initialize service context
	svcContext, err := svc.NewServiceContext(cfg)
	if err != nil {
		panic(err)
	}

	sw.Add(1)
	// 运行http服务
	go func() {
		defer sw.Done()
		httpSv := api.NewHandle(svcContext)
		httpSv.Run()
	}() // 注意末尾的 ()：这是对匿名函数的立即调用。如果没有 ()，就只是定义了一个函数值，但不会执行。

	sw.Add(1)
	// run websocket service
	go func() {
		defer sw.Done()
		wsSv := ws.NewWs(svcContext)
		wsSv.Run()
	}()

	sw.Wait()
}
