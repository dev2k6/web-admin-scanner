package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"web-admin-scanner/internal/scanner"
	"web-admin-scanner/internal/ui"
)

func main() {
	urlFlag := flag.String("u", "", "Base URL (prompt if omitted)")
	flag.StringVar(urlFlag, "url", "", "Base URL (prompt if omitted)")
	flag.Parse()
	defer ui.WaitBeforeExit()

	baseURL := strings.TrimSpace(*urlFlag)
	ui.PrintBanner()

	if baseURL == "" {
		fmt.Print("Base URL: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "read input: %v\n", err)
			return
		}
		baseURL = strings.TrimSpace(line)
	}

	scanner.Run(baseURL)
}
