package main

import (
	"os"
)

func atoi(s string) (int64, bool) {
	var n int64
	if s == "" {
		return 0, false
	}
	sign := int64(1)
	i := 0
	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		digit := int64(c - '0')
		if sign == 1 && n > (9223372036854775807-digit)/10 {
			return 0, false
		}
		if sign == -1 && -n < (-9223372036854775808+digit)/10 {
			return 0, false
		}
		n = n*10 + digit
	}
	return n * sign, true
}

func printInt(n int64) {
	if n == 0 {
		os.Stdout.Write([]byte{'0', '\n'})
		return
	}
	if n < 0 {
		os.Stdout.Write([]byte{'-'})
		n = -n
	}
	var digits [20]byte
	i := 0
	for n > 0 {
		digits[i] = byte(n%10 + '0')
		n /= 10
		i++
	}
	for j := i - 1; j >= 0; j-- {
		os.Stdout.Write([]byte{digits[j]})
	}
	os.Stdout.Write([]byte{'\n'})
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, okA := atoi(aStr)
	b, okB := atoi(bStr)
	if !okA || !okB {
		return
	}

	switch op {
	case "+":
		if (b > 0 && a > 9223372036854775807-b) || (b < 0 && a < -9223372036854775808-b) {
			return
		}
		printInt(a + b)
	case "-":
		if (b < 0 && a > 9223372036854775807+b) || (b > 0 && a < -9223372036854775808+b) {
			return
		}
		printInt(a - b)
	case "*":
		if a == 0 || b == 0 {
			printInt(0)
			return
		}
		if a == -9223372036854775808 && b == -1 {
			return
		}
		if b == -9223372036854775808 && a == -1 {
			return
		}
		if a > 9223372036854775807/b || a < -9223372036854775808/b {
			return
		}
		printInt(a * b)
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		printInt(a / b)
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		printInt(a % b)
	default:
		return
	}
}
