package main

import (
	"fmt"
	"net"
	"os"
	"pty-test-server/custom"
)

func main() {
	addr := ":4000"
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}
	fmt.Printf("Connect on %s \n", addr)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}
	fmt.Printf("listening on %s \n", addr)

	// serve multiple connections
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("accept:", err)
			continue
		}
		go custom.HandleConn(conn)
	}
}
