// Package main is the linkwy command: the program that serves Linkwy and runs its own commands.
package main

import "fmt"

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

func main() {
	fmt.Println("linkwy", version)
}
