package helper

import "fmt"

func GetPrintableMessage(msg string) string {
	fmt.Println("message is ", msg)
	fmt.Println("the leng", len(msg))
	out := make([]byte, 0, len(msg))
	for i := 0; i < len(msg); i++ {
		b := msg[i]
		if b >= 32 && b <= 126 {
			out = append(out, b)
		}
	}
	return string(out)
}
