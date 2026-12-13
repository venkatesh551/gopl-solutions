/*

Exercise 3.13:

Write const declarations for KB, MB, up through YB as compactly as you can.

*/
package main

import (
	"fmt"
)

const (
	_ = 1 << (10 * iota)
	KiB // 1024
	MiB // 1048576
	GiB // 1073741824
	TiB // 1099511627776
	PiB // 1125899906842624
	EiB // 1152921504606846976
	ZiB // 1180591620717411303424
	YiB // 1208925819614629174706176
)

const (
	_ = 1000 * iota
	KB
	MB = 1000 * KB
	GB = 1000 * MB
	TB = 1000 * GB
	PB = 1000 * TB
	EB = 1000 * PB
	ZB = 1000 * EB
	YB = 1000 * ZB
)

func main(){

	fmt.Printf("KB = %v, KiB = %v\n", KB, KiB)
	fmt.Printf("MB = %v\n", MB)
	fmt.Printf("GB = %v\n", GB)
	fmt.Printf("TB = %v\n", TB)
	fmt.Printf("PB = %v\n", PB)
	fmt.Printf("EB = %v\n", EB)
	// fmt.Printf("ZB = %v\n", ZB)
	// fmt.Printf("YB = %T\n", YB)
	fmt.Printf("YiB / ZiB = %v\n", YiB / ZiB)
	fmt.Printf("YB / ZB = %v\n", YB / ZB)

}
