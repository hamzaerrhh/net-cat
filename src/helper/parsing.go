package helper

import (
	"fmt"
	"os"
)

func Parsing() string {
	port := ""
	switch len(os.Args) {
	case 1:
		// Default port if none is given
		port = ":8989"
	case 2:
		arguments := os.Args[1]

		if !IsValidPortName(arguments) {
			fmt.Println("Invalid port number. Must be between 1024 and 65535.")
			os.Exit(1)
		}
		port = ":" + arguments

	default:
		fmt.Println("Too many arguments. Usage: ./program [port]")
		os.Exit(1)
	}

	return  port
}

// IsValidPortName checks if the given string is a valid TCP port number.
func IsValidPortName(port string) bool {
	var nb int

	// Try to parse integer
	_, err := fmt.Sscanf(port, "%d", &nb)
	if err != nil {
		return false
	}
	return nb >= 1024 && nb <= 65535
}
