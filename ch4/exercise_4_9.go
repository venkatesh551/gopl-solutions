/*

Exercise 4.9: Write a program wordfreq to report the frequency of each word in an input text
file. Call input.Split(bufio.ScanWords) before the first call to Scan to break the input into words instead of lines.

*/
package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {

	counts := make(map[string]int) // a set of strings

	input := bufio.NewScanner(os.Stdin)
	input.Split(bufio.ScanWords)

	for input.Scan() {
		word := input.Text()
		counts[word]++
	}
	for k, v := range counts {
		fmt.Printf("%s\t%d\n", k, v)
	}
	if err := input.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}

}
