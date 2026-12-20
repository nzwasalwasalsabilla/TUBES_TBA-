package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Pemakaian: go run . path/to/input.cpp")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca file:", err)
		os.Exit(1)
	}

	// Tahap 1: Split
	parts := Split(string(data))

	// Tahap 2: Multi-DFA
	tokens, _, ok := MultiDFA(parts)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(tokens))
	for i, t := range tokens {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}
