package main

import (
	"fmt"

	"github.com/ADmex1/workstation/recon"
)

func main() {
	for {
		var UserChoice string

		fmt.Println("============== Go Tools ==============")
		fmt.Println("1. Port Scanner (Reconnaissance)")
		fmt.Println("Exit")
		fmt.Println("======================================")
		fmt.Println("(Input by index number, for exit just type exit)")
		fmt.Printf("Choose the tools you want to use: ")
		fmt.Scanf("%s", &UserChoice)

		switch UserChoice {
		case "1":
			recon.Portscanner()
		case "exit":
			fmt.Println("Auf Wiedersen!")
			return

		default:
			fmt.Println("Invalid choice")
			continue
		}
	}
}
