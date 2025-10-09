package recon

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func Echo(conn net.Conn) {
	defer conn.Close()
	b := make([]byte, 512)
	//Buffer to recieve data
	for {
		size, err := conn.Read(b[0:])
		if err == io.EOF {
			log.Println("Disconnected")
			break
		}
		if err != nil {
			log.Println("Unexpected Error", err)
			break
		}
		log.Printf("Recieve %d bytes: %s\n", size, string(b))

		//Sending Data through Connection.Write
		log.Println("Writting Data....")
		if _, err := conn.Write(b[0:size]); err != nil {
			log.Fatalln("Unable to write Data")
		}
	}
}

func WebEcho(reader *bufio.Reader) {
	//Port input
	fmt.Printf("Input Website Port: ")
	RawPort, _ := reader.ReadString('\n')
	port := strings.TrimSpace(RawPort)
	if port == "" {
		fmt.Println("{-}No Port provided, Terminating...")
		return
	}
	//Bind to the inputted port
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalln("{#}Unable to bind to port")
	}
	log.Println("{+}Listening on 0.0.0.0:" + port)
	for {
		// Wait for connection. Create net.Conn on connection established.
		conn, err := listener.Accept()
		log.Println("{!}Received connection")
		if err != nil {
			log.Fatalln("{-}Unable to accept connection")
		}
		// Handle the connection. Using goroutine for concurrency.

		go Echo(conn)
	}
}
