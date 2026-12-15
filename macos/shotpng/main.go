// shotpng reconstructs an original QA screenshot on stdout for verification.
package main

import (
	"fmt"
	"os"

	"github.com/kazzmir/master-of-magic/macos/internal/shot"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: shotpng CAPTURE.jxl")
		os.Exit(2)
	}
	if err := shot.WritePNG(os.Stdout, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
