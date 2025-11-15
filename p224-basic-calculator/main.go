package p224basiccalculator

import (
	"fmt"
	"strconv"
	"strings"
)

func calculate(s string) int {
	toks := rpn(s)
	stack := make([]int, 0)
	for _, tok := range toks {
		switch e := tok.(type) {
		case int:
			stack = append(stack, e)
		case rune:
			switch e {
			case '+':
				t1, t2 := stack[len(stack)-2], stack[len(stack)-1]
				stack = stack[:len(stack)-2]
				stack = append(stack, t1+t2)
			case '-':
				t1, t2 := stack[len(stack)-2], stack[len(stack)-1]
				stack = stack[:len(stack)-2]
				stack = append(stack, t1-t2)
			case 'n':
				t1 := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				stack = append(stack, -t1)
			default:
				panic("unreachable!")
			}
		default:
			panic("unreachable!")
		}
	}

	return stack[len(stack)-1]
}

func rpn(input string) []any {
	s := []rune(input)

	unaryNext := true
	stack := make([]rune, 0)
	out := make([]any, 0)
	cur := 0
	for cur < len(s) {
		if isDigit(s[cur]) {
			lit := string(s[cur])
			for cur+1 < len(s) && isDigit(s[cur+1]) {
				lit += string(s[cur+1])
				cur++
			}
			num, err := strconv.Atoi(lit)
			if err != nil {
				panic(err)
			}
			out = append(out, num)
			fmt.Println("[debug] out:", num)
			unaryNext = false
		} else if s[cur] == '+' || s[cur] == '-' {
			// 1 * 2 + 3 * 4
			// 1 2 * 3 4 * +
			if unaryNext {
				if s[cur] == '-' {
					stack = append(stack, 'n') // 'n' for negative
				}
				unaryNext = false
			} else {
				if len(stack) > 0 {
					for cur2 := len(stack) - 1; cur2 >= 0 && stack[cur2] != '('; cur2-- {
						out = append(out, stack[cur2])
						fmt.Println("[debug] out:", string(stack[cur2]))
						stack = stack[:cur2]
					}
				}
				stack = append(stack, s[cur])
				unaryNext = true
			}
		} else if s[cur] == '(' {
			stack = append(stack, s[cur])
			unaryNext = true
		} else if s[cur] == ')' {
			cur2 := len(stack) - 1
			for ; stack[cur2] != '('; cur2-- {
				out = append(out, stack[cur2])
				fmt.Println("[debug] out:", string(stack[cur2]))
			}
			stack = stack[:cur2]
			if len(stack) > 0 && stack[len(stack)-1] == 'n' {
				out = append(out, 'n')
				stack = stack[:len(stack)-1]
			}
			unaryNext = false
		}
		cur++
	}

	for _, e := range stack {
		out = append(out, e)
		fmt.Println("[debug] out:", string(e))
	}

	parts := make([]string, 0, len(out))
	for _, e := range out {
		switch e := e.(type) {
		case int:
			parts = append(parts, fmt.Sprintf("%d", e))
		case rune:
			parts = append(parts, fmt.Sprintf("%c", e))
		}
	}
	fmt.Println("[debug] return:", strings.Join(parts, " "))

	return out
}

func isDigit(c rune) bool {
	return '0' <= c && c <= '9'
}
