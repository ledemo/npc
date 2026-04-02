package main

import (
	"flag"
	"io"
	"log"
	"os"
	"github.com/ledemo/npc/client"
)

func main() {
	clientID    := flag.String("id", "", "客户端唯一标识（必填）")
	serverAddr  := flag.String("server", "", "NPS 服务器地址（必填），如 1.2.3.4")
	controlPort := flag.String("control-port", "8024", "NPS 控制端口")
	tunnelPort  := flag.String("tunnel-port", "8025", "NPS 隧道数据端口")
	logFile     := flag.String("log", "", "日志文件路径，不指定则只输出到终端")
	flag.Parse()

	// 初始化日志输出
	if *logFile != "" {
		f, err := os.OpenFile(*logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("打开日志文件失败: %v", err)
		}
		defer f.Close()
		log.SetOutput(io.MultiWriter(os.Stdout, f))
		log.Printf("[日志] 同时写入文件: %s", *logFile)
	}

	if *clientID == "" {
		log.Fatal("请通过 -id 指定客户端 ID，例如：-id mypc")
	}
	if *serverAddr == "" {
		log.Fatal("请通过 -server 指定 NPS 服务器地址，例如：-server 1.2.3.4")
	}

	controlAddr := *serverAddr + ":" + *controlPort
	tunnelAddr  := *serverAddr + ":" + *tunnelPort

	log.Printf("NPC 客户端启动，ID=%s，控制: %s，隧道: %s", *clientID, controlAddr, tunnelAddr)

	c := client.New(*clientID, controlAddr, tunnelAddr)
	c.Run()
}
