// 241RDB316
// Vladisav Ebert
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) > 1 {
		Args()
	} else {
		Input()
	}
}

func Args() {
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		n, err := strconv.Atoi(arg)
		if err != nil {
			continue
		}
		if n < 2 {
			continue
		}
		pfn := BegginingN(n)
		fmt.Printf("%d: ", n)
		for j, factor := range pfn {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Print(factor)
		}
		fmt.Println()
	}
}

func Input() {
	var n string
	fmt.Print("Input number: ")
	_, err := fmt.Scan(&n)
	if err != nil {
		fmt.Println("input-output error")
		return
	}
	num, err := strconv.Atoi(n)
	if err != nil || num < 2 {
		fmt.Println("input-output error")
		return
	}
	pfn := BegginingN(num)
	fmt.Printf("%d: ", num)
	for i, factor := range pfn {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(factor)
	}
	fmt.Println()
}

func BegginingN(n int) []int {
	pfn := []int{}
	factor := 2
	originalN := n
	for factor <= originalN {
		if n%factor == 0 {
			pfn = append(pfn, factor)
			n = n / factor
			if n < factor {
				break
			}
		} else {
			factor++
		}
	}
	return pfn
}
