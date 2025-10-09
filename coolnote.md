### Go Run Command
```bash
go run filename.go
```

### GO Build
Note that go run executed your file, but it didn’t produce a standalone
binary file. That’s where go build comes in. The go build command compiles your application, including any packages and their dependencies,Go Fundamentals 7
without installing the results. It creates a binary file on disk but doesn’t
execute your program. The files it creates follow reasonable naming conventions, but it’s not uncommon to change the name of the created binary
file by using the -o output command line option.
In a terminal window, execute go build hello.go. If everything goes as intended, this
command should create an executable file with the name hello. Now
enter this command:
```bash
./hello
```
This should run the standalone binary file.
By default, the produced binary file contains debugging information
and the symbol table. This can bloat the size of the file. To reduce the file
size, you can include additional flags during the build process to strip this
information from the binary. For example, the following command will
reduce the binary size by approximately 30 percent:
```bash
go build -ldflags "-w -s"
```

### Cross Compiling
Cross compiling = building a program on one system so it can run on another (different OS or CPU).
```bash
GOOS="linux" GOARCH="amd64" go build hello.go
```
The output confirms that the resulting binary is a 64-bit ELF 

### TCP Handshake
If the port is open, a three-way handshake takes place. First, the client
sends a syn packet, which signals the beginning of a communication. The
server then responds with a syn-ack, or acknowledgment of the syn packet
it received, prompting the client to finish with an ack, or acknowledgment
of the server’s response. The transfer of data can then occur. If the port
is closed, the server responds with a rst packet instead of a syn-ack. If the
traffic is being filtered by a firewall, the client will typically receive no
response from the server.TCP, Scanners, and Proxies 23
These responses are important to understand when writing networkbased tools. Correlating the output of your tools to these low-level packet
flows will help you validate that you’ve properly established a network connection and troubleshoot potential problems. As you’ll see later in this
chapter, you can easily introduce bugs into your code if you fail to allow
full client-server TCP connection handshakes to complete, resulting in
inaccurate or misleading results.
```
Open port → Service is listening → server replies SYN/ACK → full handshake possible.

Closed port → No service → server replies with RST → connection refused.

Filtered port → Firewall (or something else) blocks traffic → no response (or ICMP blocked message).
```

### Working Functional Portscanner
```go
package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

func worker(ports, results chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range ports {
		address := fmt.Sprintf("scanme.nmap.org:%d", p)
		conn, err := net.DialTimeout("tcp", address, time.Millisecond*300)
		if err != nil {
			results <- 0
			continue
		}
		conn.Close()
		results <- p
	}
}

// func portscanner() {
// 	ports := make(chan int, 100)
// 	results := make(chan int, 100)
// 	var openports []int
// 	for i := 0; i < cap(ports); i++ {
// 		go worker(ports, results)
// 	}
// 	go func() {
// 		for i := 1; i <= 1024; i++ {
// 			ports <- i
// 		}
// 		close(ports)
// 	}()
// 	go func() {
// 		close(results)
// 	}()

//		for i := 0; i <= 1024; i++ {
//			port := <-results
//			if port != 0 {
//				openports = append(openports, port)
//			}
//		}
//		close(ports)
//		close(results)
//		sort.Ints(openports)
//		for _, port := range openports {
//			fmt.Printf("%d open\n", port)
//		}
//	}
// func portscanner() {
// 	ports := make(chan int, 100)
// 	results := make(chan int, 100)
// 	var openports []int

// 	var wg sync.WaitGroup

// 	// start workers
// 	for i := 0; i < cap(ports); i++ {
// 		wg.Add(1)
// 		go worker(ports, results, &wg)
// 	}

// 	// send ports
// 	go func() {
// 		for i := 1; i <= 1024; i++ {
// 			ports <- i
// 		}
// 		close(ports)
// 	}()

// 	// close results after all workers finish
// 	go func() {
// 		wg.Wait()
// 		close(results)
// 	}()

// 	// collect results
// 	for port := range results {
// 		if port != 0 {
// 			openports = append(openports, port)
// 		}
// 	}

//		sort.Ints(openports)
//		for _, port := range openports {
//			fmt.Printf("%d open\n", port)
//		}
//	}
func portscanner() {
	ports := make(chan int, 100)
	results := make(chan int)
	var openports []int
	var wg sync.WaitGroup

	const numWorkers = 100

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ports, results, &wg)
	}

	// Feed ports
	go func() {
		for i := 1; i <= 1024; i++ {
			ports <- i
		}
		close(ports)
	}()

	// Close results after all workers done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for port := range results {
		if port != 0 {
			openports = append(openports, port)
		}
	}

	sort.Ints(openports)
	for _, port := range openports {
		fmt.Printf("%d open\n", port)
	}
}
```


### TCP Proxy
Using io.Reader and io.Writer
To create the examples in this section, you need to use two significant types
that are crucial to essentially all input/output (I/O) tasks, whether you’re
using TCP, HTTP, a filesystem, or any other means: io.Reader and io.Writer.
Part of Go’s built-in io package, these types act as the cornerstone to any
data transmission, local or networked. 

example:
```go
type Reader interface {
Read(p []byte) (n int, err error)
}
type Writer interface {
Write(p []byte) (n int, err error)
}
```
### Portscanner with Input
```go
package recon

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func Worker(host string, ports, results chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range ports {
		address := net.JoinHostPort(host, strconv.Itoa(p))
		// address := fmt.Sprintf("example.com:%d", websitename, p)
		conn, err := net.DialTimeout("tcp", address, time.Millisecond*300)
		if err != nil {
			results <- 0
			continue
		}
		_ = conn.Close()
		results <- p
	}
}

// func portscanner() {
// 	ports := make(chan int, 100)
// 	results := make(chan int, 100)
// 	var openports []int
// 	for i := 0; i < cap(ports); i++ {
// 		go worker(ports, results)
// 	}
// 	go func() {
// 		for i := 1; i <= 1024; i++ {
// 			ports <- i
// 		}
// 		close(ports)
// 	}()
// 	go func() {
// 		close(results)
// 	}()

//		for i := 0; i <= 1024; i++ {
//			port := <-results
//			if port != 0 {
//				openports = append(openports, port)
//			}
//		}
//		close(ports)
//		close(results)
//		sort.Ints(openports)
//		for _, port := range openports {
//			fmt.Printf("%d open\n", port)
//		}
//	}
// func portscanner() {
// 	ports := make(chan int, 100)
// 	results := make(chan int, 100)
// 	var openports []int

// 	var wg sync.WaitGroup

// 	// start workers
// 	for i := 0; i < cap(ports); i++ {
// 		wg.Add(1)
// 		go worker(ports, results, &wg)
// 	}

// 	// send ports
// 	go func() {
// 		for i := 1; i <= 1024; i++ {
// 			ports <- i
// 		}
// 		close(ports)
// 	}()

// 	// close results after all workers finish
// 	go func() {
// 		wg.Wait()
// 		close(results)
// 	}()

// 	// collect results
// 	for port := range results {
// 		if port != 0 {
// 			openports = append(openports, port)
// 		}
// 	}

//		sort.Ints(openports)
//		for _, port := range openports {
//			fmt.Printf("%d open\n", port)
//		}
//	}
func Portscanner() {
	ports := make(chan int, 100)
	results := make(chan int)
	var openports []int
	var wg sync.WaitGroup
	const numWorkers = 100
	const maxport = 1024

	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Input the Website Name or IP: ")
	rawHost, _ := reader.ReadString('\n')
	host := strings.TrimSpace(rawHost)
	if host == "" {
		fmt.Println("No host provided, exiting...")
		return
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go Worker(host, ports, results, &wg)
	}
	go func() {
		for i := 1; i <= maxport; i++ {
			ports <- i
		}
		close(ports)
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	for port := range results {
		if port != 0 {
			openports = append(openports, port)
		}
	}
	sort.Ints(openports)
	for _, port := range openports {
		fmt.Printf("%d open\n", port)
	}
}
```
Both types are defined as interfaces, meaning they can’t be directly
instantiated. Each type contains the definition of a single exported function:
Read or Write. 