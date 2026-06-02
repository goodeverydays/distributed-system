package service

import (
	"context"
	"distributed/registry"
	"fmt"
	"log"
	"net/http"
)

func Start(ctx context.Context, host, port string, reg registry.Registration,
	registerHandlersFunc func()) (context.Context, error) {
	registerHandlersFunc()
	ctx = startService(ctx, reg.ServiceName, host, port)
	err := registry.RegisterService(reg)
	if err != nil {
		return ctx, err
	}
	return ctx, nil
}

func startService(ctx context.Context, serviceName registry.ServiceName, host, port string) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	var srv http.Server
	srv.Addr = ":" + port
	go func() {
		log.Println(srv.ListenAndServe()) // 该行代码启动了HTTP服务器，并在后台运行。它监听指定的端口，并处理传入的HTTP请求。如果服务器遇到错误，它会将错误信息记录到日志中。
		err := registry.ShutdownService(fmt.Sprintf("http://%s:%s", host, port))
		if err != nil {
			log.Println(err)
		}
		cancel() // 该行代码调用cancel函数，取消上下文，以便通知其他部分服务已经停止。
	}()

	go func() {
		fmt.Printf("%v started. Press any key to stop. \n", serviceName)
		var s string
		fmt.Scanln(&s) // 该行代码等待用户输入。当用户按下任意键时，它会继续执行下一行代码。
		err := registry.ShutdownService(fmt.Sprintf("http://%s:%s", host, port))
		if err != nil {
			log.Println(err)
		}
		srv.Shutdown(ctx)
		cancel() // 该行代码调用HTTP服务器的Shutdown方法，优雅地关闭服务器，并取消上下文，以便通知其他部分服务已经停止。
	}()

	return ctx
}
