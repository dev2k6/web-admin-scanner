package ui

import "fmt"

func PrintBanner() {
	fmt.Println()
	fmt.Println(Cyan + "  WEB ADMIN" + Magenta + " SCANNER" + Reset + Dim + "  ·  ~700 paths" + Reset)
	fmt.Println(Dim + "  Authorized targets only." + Reset)
	fmt.Println()
	fmt.Println("  Usage:")
	fmt.Println(Dim + "    -u https://example.com" + Reset + "     pass base URL")
	fmt.Println(Dim + "    (no flags)" + Reset + "                  prompt for base URL")
	fmt.Println()
	fmt.Println(Yellow + "  Thai Nguyen " + Dim + "@dev2k6" + Reset)
	fmt.Println()
}
