package main

import (
	"fmt"
	"os"
)

// project_scaffolder - Project scaffolding tool
func project_scaffolder(path string) {
	fmt.Println("========================================")
	fmt.Println("  Project-Scaffolder")
	fmt.Println("  Project scaffolding tool")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	project_scaffolder(path)
}
