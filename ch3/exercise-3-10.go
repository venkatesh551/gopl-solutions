package main

import (
	"bytes"
	"fmt"
)

func comma(s string) string {

	var buf bytes.Buffer

	n := len(s)
	if n <= 3 {
		return s
	}
	r := n % 3
	start := 0
	if r == 0 {
		buf.WriteString(s[0:3])
		start  = 3
	} else {
		buf.WriteString(s[0:r])
		start = r
	}

	for i := start; i < n; i += 3 {
		buf.WriteString(",")
		buf.WriteString(s[i:i+3])
	}
	return buf.String()

}

func main() {

	for _, s := range []string{"12345", "12", "123456", "123", "1234", "123456789"}{
		fmt.Println(comma(s))
	}

}
