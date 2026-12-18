package util

import (
	"log"
	"os"
	"strings"
)

func ReadFile() string {
	arglen := len(os.Args)
	if arglen < 2 {
		log.Fatalf("input file is missing\n")
	}
	filepath := os.Args[1]

	data, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("failed to read file: %s\n", err)
	}

	return strings.TrimSpace(string(data))
}
