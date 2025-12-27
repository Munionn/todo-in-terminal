package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fullCmd := strings.Join(os.Args, " ")
	fmt.Print(fullCmd)
}
