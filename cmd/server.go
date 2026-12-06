package main

import (
	"fmt"
	"io"
	"net"
	"os"
)


var heldConn net.Conn
func main(){
	listner, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listner.Close()

	fmt.Println("server started")
	fmt.Println("process ID")
	pid := os.Getpid()
	fmt.Println(pid)


	for{

		conn, err  := listner.Accept()
		if err != nil {
			fmt.Println(err)
		}
		go HandleConn(conn)

	}
}

func HandleConn(conn net.Conn){
	buff := make([]byte, 1024)

	for{
		_, err := conn.Read(buff)
		if err == io.EOF{
			fmt.Println("Client sent FIN")
			heldConn = conn
            select {}
		}
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(string(buff))
		clear(buff)
		buff = append(buff, []byte("hi there")...)
		conn.Write(buff)
		clear(buff)

	}

}