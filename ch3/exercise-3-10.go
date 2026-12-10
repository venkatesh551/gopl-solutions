/*
Exercise 3.10: Write a non-recursive version of comma, using bytes.Buffer instead of string
concatenation.

Recursive function:

	// comma inserts commas in a non-negative decimal integer string.
	func comma(s string) string {
		n := len(s)
		if n <= 3 {
			return s
		}
		return comma(s[:n-3]) + "," + s[n-3:]
	}

*/
package main

import (
	"bytes"
	"fmt"
)

/*
If string length is exactly divided by 3, then insert commas after every 3 digits except at the end
Otherwise, skip the first few digits, whose size is len(s) % 3, then insert commas after 3 digits
*/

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
