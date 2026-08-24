package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	name := "myproject"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	tmpl := "go"
	if len(os.Args) > 2 {
		tmpl = os.Args[2]
	}
	fmt.Printf("Project Scaffolder\n")
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Template: %s\n\n", tmpl)
	dirs := []string{"cmd", "internal", "pkg", "configs", "scripts", "docs"}
	files := []string{"main.go", "go.mod", "README.md", "Makefile", ".gitignore"}
	os.MkdirAll(name, 0755)
	for _, d := range dirs {
		p := filepath.Join(name, d)
		os.MkdirAll(p, 0755)
		fmt.Printf("  Created: %s/\n", p)
	}
	for _, f := range files {
		p := filepath.Join(name, f)
		fmt.Printf("  Created: %s\n", p)
	}
	fmt.Printf("\nProject scaffolded: %d dirs, %d files\n", len(dirs), len(files))
}