// Version 1.0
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
		fmt.Println("============================================================")
		fmt.Println(`
 _____         _    _            _        _        _   _             
|  __ \       | |  | |          | |      | |      | | (_)            
| |  \/ ___   | |  | | ___  _ __| | _____| |_ __ _| |_ _  ___  _ __  
| | __ / _ \  | |/\| |/ _ \| '__| |/ / __| __/ _` + "`" + ` | __| |/ _ \| '_ \ 
| |_\ \ (_) | \  /\  / (_) | |  |   <\__ \ || (_| | |_| | (_) | | | |
 \____/\___/   \/  \/ \___/|_|  |_|\_\___/\__\__,_|\__|_|\___/|_| |_|
 __   __          _            _   __  
 \ \ / /__ _ _ __(_)___ _ _   / | /  \ 
  \ V / -_) '_(_-< / _ \ ' \  | || () |
   \_/\___|_| /__/_\___/_||_| |_(_)__/ 
                                       
`)

		fmt.Println("(Reconnaissance)")
		fmt.Println("1. Port Scanner")
		fmt.Println("2. WebPort Echo")
		fmt.Println("3. Web Tcp Proxy")
		fmt.Println("==============(Other tools coming soon!)==============")
		fmt.Println("Exit")
		fmt.Println("============================================================")
		fmt.Println("(Input by index number for Tools, for others like exit just type exit)")
		fmt.Print("{/}Choose the tools you want to use: ")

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
		case "2":
			recon.WebEcho(reader)
		// case "documentation":
		case "exit":
			fmt.Println("Auf Wiedersen!")
			return

		default:
			fmt.Println("Invalid choice")
			continue
		}
	}
}
