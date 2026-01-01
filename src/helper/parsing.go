package helper

import "fmt"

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
