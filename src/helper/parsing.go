package helper

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// IsValidPortName checks if the given string is a valid TCP port number.
func IsValidPortName(port string) bool {
	nb, err := strconv.Atoi(port)
	if err != nil {
		return false
	}
	// Valid ports are between 1024 and 65535 (usually)
	if nb < 1024 || nb > 65535 {
		return false
	}
	return true
}

// Parsing returns the port string in the format ":PORT"
func Parsing() string {
	var res strings.Builder

	switch len(os.Args) {
	case 1:
		// Default port if none is given
		res.WriteString(":9898")
	case 2:
		port := os.Args[1]
		if !IsValidPortName(port) {
			fmt.Println("❌ Invalid port number. Must be between 1024 and 65535.")
			os.Exit(1)
		}
		res.WriteString(":")
		res.WriteString(port)
	default:
		fmt.Println("❌ Too many arguments. Usage: ./program [port]")
		os.Exit(1)
	}

	return res.String()
}
