package main

import (
	"fmt"
	"strings"
)

func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}

	orig := n
	var factors []string

	for p := 2; p*p <= n; p++ {
		if n%p != 0 {
			continue
		}
		count := 0
		for n%p == 0 {
			count++
			n /= p
		}
		if count > 1 {
			factors = append(factors, fmt.Sprintf("%d^%d", p, count))
		} else {
			factors = append(factors, fmt.Sprintf("%d", p))
		}
	}

	if n > 1 {
		factors = append(factors, fmt.Sprintf("%d", n))
	}

	return fmt.Sprintf("%d = %s", orig, strings.Join(factors, " * "))
}

func IsPerfect(n int) bool {
	if n <= 1 {
		return false
	}

	sum := 1
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			sum += i
			if i != n/i {
				sum += n / i
			}
		}
	}

	return sum == n
}

func IsArmstrong(n int) bool {
	if n <= 0 {
		return false
	}

	digits := 0
	for temp := n; temp > 0; temp /= 10 {
		digits++
	}

	sum := 0
	for temp := n; temp > 0; temp /= 10 {
		d := temp % 10
		power := 1
		for i := 0; i < digits; i++ {
			power *= d
		}
		sum += power
	}

	return sum == n
}

func main() {
	tests := []int{360, 97, 1001, 1024, 1}
	for _, n := range tests {
		fmt.Println(Factorize(n))
	}

	fmt.Print("Perfect numbers up to 10000:")
	for i := 1; i <= 10000; i++ {
		if IsPerfect(i) {
			fmt.Printf(" %d", i)
		}
	}
	fmt.Println()

	fmt.Print("Armstrong numbers up to 10000:")
	for i := 1; i <= 10000; i++ {
		if IsArmstrong(i) {
			fmt.Printf(" %d", i)
		}
	}
	fmt.Println()
}