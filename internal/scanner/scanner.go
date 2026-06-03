package scanner

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"web-admin-scanner/internal/paths"
	"web-admin-scanner/internal/ui"
)

func Run(baseURL string) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		fmt.Println("Base URL is required.")
		return
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	for _, admin := range paths.Paths {
		target := base + admin
		resp, err := client.Get(target)
		if err != nil {
			fmt.Printf("%s%s --> error: %v\n", ui.Blue, target, err)
			continue
		}
		code := resp.StatusCode
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		switch code {
		case 200:
			fmt.Printf("%s%s%s --> found!\n", target, ui.Red, ui.Reset)
		case 403:
			fmt.Printf("%s --> Forbidden\n", target)
		case 404:
			fmt.Printf("%s --> Not Found :(\n", target)
		case 302:
			fmt.Printf("%s --> Redirecting -_-\n", target)
		default:
			fmt.Printf("%s%s --> %d%s\n", ui.Blue, target, code, ui.Reset)
		}
	}
	fmt.Println("\nScan complete.")
}
