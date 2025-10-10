// Version 1.0
package recon

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

func Echo(conn net.Conn) {
	defer conn.Close()
	// b := make([]byte, 512)

	//Buffer to recieve data
	for {
		// size, err := conn.Read(b[0:])
		// if err == io.EOF {
		// 	log.Println("Disconnected")
		// 	break
		// }
		// if err != nil {
		// 	log.Println("Unexpected Error", err)
		// 	break
		// }
		// log.Printf("Recieve %d bytes: %s\n", size, string(b))

		reader := bufio.NewReader(conn)
		s, err := reader.ReadString('\n')
		if err != nil {
			log.Println("{-}Disconnected: \n", err)
			break
		}
		log.Printf("{+}Read %d, bytes: %s", len(s), s)
		//Sending Data through Connection.Write
		log.Printf("{+}Writting Data\n")
		writer := bufio.NewWriter(conn)
		// if _, err := conn.Write(b[0:size]); err != nil {
		// 	log.Fatalln("Unable to write Data")
		// }
		//Copying Data from io.Reader To io.Writter using io.Copy()
		if _, err := io.Copy(conn, conn); err != nil {
			log.Fatalln("{-}Unable to Write Data!")
			break
		}
		writer.Flush()
	}
}

func WebEcho(reader *bufio.Reader) {
	//Port input
	for {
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
			fmt.Fprintln(os.Stderr, "{-}Unable to bind to port", err)
			continue
		}
		log.Print("{+}Listening on 0.0.0.0:" + port)
		for {
			// Wait for connection. Create net.Conn on connection established.
			conn, err := listener.Accept()
			if err != nil {
				log.Fatalln("{-}Unable to accept connection")
			}
			log.Println("{!}Received connection")
			// Handle the connection. Using goroutine for concurrency.
			go Echo(conn)
		}
	}
}
