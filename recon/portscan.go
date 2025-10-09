package recon

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

func Worker(ports, results chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range ports {
		address := fmt.Sprintf("xanadium.my.id:%d", p)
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
func Portscanner() {
	ports := make(chan int, 100)
	results := make(chan int)
	var openports []int
	var wg sync.WaitGroup

	const numWorkers = 100

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go Worker(ports, results, &wg)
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
