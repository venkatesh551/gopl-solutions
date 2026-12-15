/*
Exercise 4.1: Write a function that counts the number of bits that are different in two SHA256
hashes. (See PopCount from Section 2.6.2.)
*/
package main

import (
	"crypto/sha256"
	"fmt"
)

var pc [256]byte

func init() {

	for i := range pc {
		pc[i] = pc[i/2] + byte(i & 1)
	}
}

func PopCount(n byte) byte {
	
	return pc[n]
}

func main() {

	c1 := sha256.Sum256([]byte("y"))
	c2:= sha256.Sum256([]byte("Y"))

	fmt.Printf("c1 = %x\nc2 = %x\n", c1, c2)
	
	diffCount := 0
	for i := range c1 {
		diffCount += int(PopCount(c1[i] ^ c2[i]))
	}
	fmt.Printf("diffCount = %d\n", diffCount)

}

