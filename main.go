package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

const (
	host = "0.0.0.0:52833"
)

func main()  {
	fmt.Println("starting the server...")
	lis, err := net.Listen("tcp", host)
	if err != nil {
		log.Fatal(err)
	}
	defer lis.Close()
	fmt.Printf("Listen on %v\n", lis.Addr().String())

	conn, err := lis.Accept()
	if err != nil {
		println(err)
	}
	conn.Write([]byte("hello homi am tony\n"))

	done := make(chan bool)

	go res(conn, done)
	go send(conn, done)
	<-done
}

func res(conn net.Conn, done chan bool) {
	in := make([]byte, 1024)
	for {
		n, err := conn.Read(in)
		if err == io.EOF {
			fmt.Println(err)
			done<-true
		}
		fmt.Printf("\033[90m%v\033[0m %v", conn.RemoteAddr().String(), string(in[:n]))
	}
}

func send(conn net.Conn, done chan bool) {
	out := make([]byte, 1024)
	for {
		n, err := os.Stdin.Read(out)
		if err != nil {
			fmt.Println(err)
			done<-true
		}

		_, err = conn.Write(out[:n])
		if err != nil {
			fmt.Println(err)
			done<-true
		}
	}
}

