/*
Exercise 3.11: 

Enhance comma so that it deals correctly with floating-point numbers and an
optional sign.
*/
package main

import (

	"fmt"
	"strings"
	"bytes"
)

func comma_helper(s string) string {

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


func comma(s string) string {

	if s[0] == '+' || s[0] == '-' {
		return s[0:1] + comma(s[1:]) 
	}
	idx := strings.Index(s, ".")
	if idx == -1 {
		return comma_helper(s)
	}
	return comma_helper(s[0:idx]) + s[idx:]

}

func main() {

	nums := []string{"123.56", "+12334", "-19199", "222.777", "-3636.55"}

	for _, s := range nums {
		fmt.Printf("%s ==> %s\n", s, comma(s))
	}

}
