package main

import (
	"fmt"
	"net"
	"time"
)


func main(){
	fmt.Println("here")
	conn, err := net.Dial("tcp", "20.235.30.122:8080")
	if err != nil {
		fmt.Println(err)
	}
	message := "Hello, server!\n"
	for {
		_, err = conn.Write([]byte(message))
		if err != nil {
			fmt.Println("write error:", err)
			return
		}
		buffer := make([]byte, 1024)
		_ , err = conn.Read(buffer)
		if err != nil {
			fmt.Println("Read error:", err)
			return
		}
		fmt.Println(string(buffer))
		time.Sleep(5*time.Second)
	}
}