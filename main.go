package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"

	"github.com/StelianStefanov/NetCrafts/src"
)

func main() {
	if runtime.GOOS == "windows" {
		defer func() {
			fmt.Print("\nPress Enter to exit...")
			_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
		}()
	}

	src.DisplayData()
}
