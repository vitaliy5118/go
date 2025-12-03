package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	fmt.Println("FibonacciIterative(10):", FibonacciIterative(10))
	fmt.Println("FibonacciRecursive(10):", FibonacciRecursive(10))

	fmt.Println("IsPrime(2):", IsPrime(2))   // true
	fmt.Println("IsPrime(15):", IsPrime(15)) // false
	fmt.Println("IsPrime(29):", IsPrime(29)) // true

	fmt.Println("IsBinaryPalindrome(7):", IsBinaryPalindrome(7)) // true (111)
	fmt.Println("IsBinaryPalindrome(6):", IsBinaryPalindrome(6)) // false (110)

	fmt.Println(`ValidParentheses("[]{}()"):`, ValidParentheses("[]{}()")) // true
	fmt.Println(`ValidParentheses("[{]}"):`, ValidParentheses("[{]}"))     // false

	fmt.Println(`Increment("101") ->`, Increment("101")) // 6
}

func FibonacciIterative(n int) int {
	if n < 0 {
		return n
	}

	if n == 0 {
		return 0
	}

	if n == 1 {
		return 1
	}

	prev, curr := 0, 1
	for i := 2; i <= n; i++ {
		next := prev + curr
		prev = curr
		curr = next
	}

	return curr
}

func FibonacciRecursive(n int) int {
	if n < 0 {
		return n
	}

	if n == 0 {
		return 0
	}

	if n == 1 {
		return 1
	}

	return FibonacciRecursive(n-1) + FibonacciRecursive(n-2)
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}

	if n == 2 {
		return true
	}

	if n%2 == 0 {
		return false
	}

	limit := int(math.Sqrt(float64(n)))
	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func IsBinaryPalindrome(n int) bool {
	if n < 0 {
		return false
	}

	bin := strconv.FormatInt(int64(n), 2)

	left, right := 0, len(bin)-1
	for left < right {
		if bin[left] != bin[right] {
			return false
		}
		left++
		right--
	}

	return true
}

func ValidParentheses(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, ch := range s {
		if ch == '(' || ch == '[' || ch == '{' {
			stack = append(stack, ch)
			continue
		}

		if open, exists := pairs[ch]; exists {
			if len(stack) == 0 {
				return false
			}

			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if top != open {
				return false
			}
		} else {
			return false
		}
	}

	return len(stack) == 0
}

func Increment(num string) int {
	for _, ch := range num {
		if ch != '0' && ch != '1' {
			return 0
		}
	}

	bits := []rune(num)
	incremented := false

	for i := len(bits) - 1; i >= 0; i-- {
		if bits[i] == '0' {
			bits[i] = '1'
			incremented = true
			break
		}

		bits[i] = '0'
	}

	if !incremented {
		bits = append([]rune{'1'}, bits...)
	}

	result, err := strconv.ParseInt(string(bits), 2, 64)
	if err != nil {
		return 0
	}

	return int(result)
}
