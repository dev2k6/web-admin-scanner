package ui

import (
	"bufio"
	"fmt"
	"os"
)

func WaitBeforeExit() {
	fmt.Print("\nPress Enter to exit...")
	_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
}
