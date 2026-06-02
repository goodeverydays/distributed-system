package main

import (
	"context"
	"distributed/registry"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.Handle("/services", &registry.RegistryService{}) // 该行代码将HTTP请求路径"/services"与RegistryService类型的HTTP处理程序关联起来。当收到对"/services"路径的HTTP请求时，RegistryService的ServerHTTP方法将被调用来处理该请求。

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var srv http.Server
	srv.Addr = registry.ServerPort

	go func() {
		log.Println(srv.ListenAndServe()) // 该行代码启动了HTTP服务器，并在后台运行。它监听指定的端口，并处理传入的HTTP请求。如果服务器遇到错误，它会将错误信息记录到日志中。
		cancel()                          // 该行代码调用cancel函数，取消上下文，以便通知其他部分服务已经停止。
	}()

	go func() {
		fmt.Println("Registry service started. Press any key to stop.")
		var s string
		fmt.Scanln(&s) // 该行代码等待用户输入。当用户按下任意键时，它会继续执行下一行代码。
		srv.Shutdown(ctx)
		cancel() // 该行代码调用HTTP服务器的Shutdown方法，优雅地关闭服务器，并取消上下文，以便通知其他部分服务已经停止。
	}()

	<-ctx.Done() // 该行代码阻塞主函数，直到上下文被取消。这意味着服务将一直运行，直到用户按下任意键来停止服务。
	fmt.Println("Shutting down registry service...")

}
