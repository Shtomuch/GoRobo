package main

import (
	"fmt"
	"strconv"
)

func FibonacciIterative(n int) int {
	if n < 0 {
		return n
	}
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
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
	for i := 3; i*i <= n; i += 2 {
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
	s := strconv.FormatInt(int64(n), 2)
	length := len(s)
	for i := 0; i < length/2; i++ {
		if s[i] != s[length-1-i] {
			return false
		}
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
	for _, char := range s {
		switch char {
		case '(', '[', '{':
			stack = append(stack, char)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[char] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

func Increment(num string) int {
	for _, c := range num {
		if c != '0' && c != '1' {
			return 0
		}
	}
	if num == "" {
		return 0
	}
	value, err := strconv.ParseInt(num, 2, 64)
	if err != nil {
		return 0
	}
	return int(value) + 1
}

func main() {
	fmt.Println("=== FibonacciIterative ===")
	fmt.Println("FibonacciIterative(0):", FibonacciIterative(0))
	fmt.Println("FibonacciIterative(1):", FibonacciIterative(1))
	fmt.Println("FibonacciIterative(10):", FibonacciIterative(10))
	fmt.Println("FibonacciIterative(20):", FibonacciIterative(20))
	fmt.Println("FibonacciIterative(-5):", FibonacciIterative(-5))

	fmt.Println("\n=== FibonacciRecursive ===")
	fmt.Println("FibonacciRecursive(0):", FibonacciRecursive(0))
	fmt.Println("FibonacciRecursive(1):", FibonacciRecursive(1))
	fmt.Println("FibonacciRecursive(10):", FibonacciRecursive(10))
	fmt.Println("FibonacciRecursive(-3):", FibonacciRecursive(-3))

	fmt.Println("\n=== IsPrime ===")
	fmt.Println("IsPrime(0):", IsPrime(0))
	fmt.Println("IsPrime(1):", IsPrime(1))
	fmt.Println("IsPrime(2):", IsPrime(2))
	fmt.Println("IsPrime(3):", IsPrime(3))
	fmt.Println("IsPrime(4):", IsPrime(4))
	fmt.Println("IsPrime(15):", IsPrime(15))
	fmt.Println("IsPrime(29):", IsPrime(29))
	fmt.Println("IsPrime(97):", IsPrime(97))
	fmt.Println("IsPrime(-7):", IsPrime(-7))

	fmt.Println("\n=== IsBinaryPalindrome ===")
	fmt.Println("IsBinaryPalindrome(0):", IsBinaryPalindrome(0))
	fmt.Println("IsBinaryPalindrome(1):", IsBinaryPalindrome(1))
	fmt.Println("IsBinaryPalindrome(3):", IsBinaryPalindrome(3))
	fmt.Println("IsBinaryPalindrome(5):", IsBinaryPalindrome(5))
	fmt.Println("IsBinaryPalindrome(6):", IsBinaryPalindrome(6))
	fmt.Println("IsBinaryPalindrome(7):", IsBinaryPalindrome(7))
	fmt.Println("IsBinaryPalindrome(9):", IsBinaryPalindrome(9))
	fmt.Println("IsBinaryPalindrome(-1):", IsBinaryPalindrome(-1))

	fmt.Println("\n=== ValidParentheses ===")
	fmt.Println(`ValidParentheses(""):`, ValidParentheses(""))
	fmt.Println(`ValidParentheses("()"):`, ValidParentheses("()"))
	fmt.Println(`ValidParentheses("[]{}()"):`, ValidParentheses("[]{}()"))
	fmt.Println(`ValidParentheses("[{()}]"):`, ValidParentheses("[{()}]"))
	fmt.Println(`ValidParentheses("[{]}"):`, ValidParentheses("[{]}"))
	fmt.Println(`ValidParentheses("((())"):`, ValidParentheses("((())"))
	fmt.Println(`ValidParentheses("())"):`, ValidParentheses("())"))
	fmt.Println(`ValidParentheses("abc[def]ghi"):`, ValidParentheses("abc[def]ghi"))

	fmt.Println("\n=== Increment ===")
	fmt.Println(`Increment("0"):`, Increment("0"))
	fmt.Println(`Increment("1"):`, Increment("1"))
	fmt.Println(`Increment("101"):`, Increment("101"))
	fmt.Println(`Increment("111"):`, Increment("111"))
	fmt.Println(`Increment("1000"):`, Increment("1000"))
	fmt.Println(`Increment(""):`, Increment(""))
	fmt.Println(`Increment("102"):`, Increment("102"))
	fmt.Println(`Increment("abc"):`, Increment("abc"))
}
