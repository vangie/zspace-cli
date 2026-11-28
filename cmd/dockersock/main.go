// dockersock 把 Docker Unix socket 转发到 TCP 端口，用于家庭 NAS 场景。
// 完全静态，不需要任何外部依赖。
//
// 用法：dockersock -listen :12376 -sock /var/run/docker.sock
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	listen := flag.String("listen", ":12376", "TCP listen address")
	sock := flag.String("sock", "/var/run/docker.sock", "Docker Unix socket path")
	flag.Parse()

	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen %s: %v\n", *listen, err)
		os.Exit(1)
	}
	log.Printf("dockersock: forwarding %s → %s", *listen, *sock)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go handle(conn, *sock)
	}
}

func handle(tcp net.Conn, sockPath string) {
	defer tcp.Close()
	unix, err := net.Dial("unix", sockPath)
	if err != nil {
		log.Printf("dial %s: %v", sockPath, err)
		return
	}
	defer unix.Close()
	done := make(chan struct{}, 2)
	// client → docker
	go func() {
		io.Copy(unix, tcp)
		if uc, ok := unix.(*net.UnixConn); ok {
			uc.CloseWrite()
		}
		done <- struct{}{}
	}()
	// docker → client
	go func() {
		io.Copy(tcp, unix)
		if tc, ok := tcp.(*net.TCPConn); ok {
			tc.CloseWrite()
		}
		done <- struct{}{}
	}()
	// exec/hijack 需要等双向都传完，不能提前关闭
	<-done
	<-done
}
