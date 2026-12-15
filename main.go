package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"

	"github.com/StelianStefanov/NetCrafts/src"
)

func main() {
	// If you run the exe, the window closes immidietly after the program is done, this prevents it.
	if runtime.GOOS == "windows" {
		defer func() {
			fmt.Print("\nPress Enter to exit...")
			_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
		}()
	}

	src.DisplayData()
}
