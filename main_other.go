//go:build !windows

package main

import (
	"fmt"
	"os"
)

// Development only: serves the app for a browser. Usage: dayzcompanion DATAFILE PROFILEDIR
func main() {
	url, err := start(&Store{path: os.Args[1]}, os.Args[2:])
	if err != nil {
		panic(err)
	}
	fmt.Println(url)
	select {}
}
