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

	seen := make(map[string]int) // a set of strings
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		word := scanner.Text()
		seen[word]++
	}
	for word, count := range seen {
		fmt.Printf("%s\t%d\n", word, count)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}

}
