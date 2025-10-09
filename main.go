package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ADmex1/workstation/recon"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		var UserChoice string

		fmt.Println("============== Go Tools ==============")
		fmt.Println("1. Port Scanner (Reconnaissance)")
		fmt.Println("Exit")
		fmt.Println("======================================")
		fmt.Println("(Input by index number, for exit just type exit)")
		fmt.Printf("Choose the tools you want to use: ")

		//Replace the usage of Scanf with reader, because it leaves newline in the buffer
		//Where it will skip the next input
		//so switched with rawchoice, where it reads the entire input, and it will takes the next input
		rawChoice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Input not found:", err)
			continue
		}
		UserChoice = strings.ToLower(strings.TrimSpace(rawChoice))

		switch UserChoice {
		case "1":
			recon.Portscanner(reader)
		case "exit":
			fmt.Println("Auf Wiedersen!")
			return

		default:
			fmt.Println("Invalid choice")
			continue
		}
	}
}
