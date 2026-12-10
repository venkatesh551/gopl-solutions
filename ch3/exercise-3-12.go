/*
Exercise 3.12: 

Write a function that reports whether two strings are anagrams of each other,
that is, they contain the same letters in a different order.

*/
package main

import (
	"fmt"
)

func isAnagram(s, t string) bool {

	freqMap := make(map[rune]int)

	if len(s) != len(t) {
		return false
	}
	for _, ch := range s {
		freqMap[ch]++
	}
	for _, ch := range t {
		freqMap[ch]--
		if freqMap[ch] == 0 {
			delete(freqMap, ch)
		}
	}
	return len(freqMap) == 0


}

func main() {

	s, t := "abbbc", "bacbb"
	fmt.Printf("isAnagram(%s, %s) = %v\n", s, t, isAnagram(s, t))
	s, t = "abc", "ccc"
	fmt.Printf("isAnagram(%s, %s) = %v\n", s, t, isAnagram(s, t))
	s, t = "nnn", "nnn"
	fmt.Printf("isAnagram(%s, %s) = %v\n", s, t, isAnagram(s, t))
	s, t = "aaabbb", "aaabb"
	fmt.Printf("isAnagram(%s, %s) = %v\n", s, t, isAnagram(s, t))
	s, t = "aabbcc", "aaabbb"
	fmt.Printf("isAnagram(%s, %s) = %v\n", s, t, isAnagram(s, t))

}
