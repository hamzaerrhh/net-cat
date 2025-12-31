package helper

import (
	"strconv"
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
