package main

import (
	"os"
	"strconv"
	"strings"
)

type button func(int) int

// [A]: 0 -> A, I -> IA
func add(a, i int) int {
	return (i * 10) + a
}

// [*A]:
func mul(a, i int) int {
	return i * a
}

// [/A]:
func div(a, i int) int {
	return i / a
}

// [A->B]:
func replace(a, b, i int) int {
	aStr := strconv.Itoa(a)
	bStr := strconv.Itoa(b)
	str := strconv.Itoa(i)
	str = strings.ReplaceAll(str, aStr, bStr)
	num, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return num
}

// [oct]:
func oct(i int) int {
	str := strconv.FormatInt(int64(i), 8)
	num, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return num
}

// [bksp]:
func bksp(i int) int {
	return i / 10
}

func parse(input string) ([]button, error) {
	trim := input[1 : len(input)-2]
	split := strings.Split(trim, "] [")
	buttons := make([]button, len(split))
	for i := range len(split) {
		buttons[i] = parseButton(split[i])
	}
	return buttons, nil
}

func parseButton(input string) button {
	switch {
	case input == "bksp":
		return bksp
	case input == "oct":
		return oct
	case strings.HasPrefix(input, "*"):
		return parseMul(input)
	case strings.HasPrefix(input, "/"):
		return parseDiv(input)
	case strings.Contains(input, "->"):
		return parseReplace(input)
	default:
		return parseAdd(input)
	}
}

func parseMul(input string) button {
	a, err := strconv.Atoi(input[1:])
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return mul(a, i)
	}
}

func parseDiv(input string) button {
	a, err := strconv.Atoi(input[1:])
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return div(a, i)
	}
}

func parseReplace(input string) button {
	x := strings.Split(input, "->")
	if len(x) != 2 {
		panic("expected len 2")
	}
	a, err := strconv.Atoi(x[0])
	if err != nil {
		panic(err)
	}
	b, err := strconv.Atoi(x[1])
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return replace(a, b, i)
	}
}

func parseAdd(input string) button {
	a, err := strconv.Atoi(input)
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return add(a, i)
	}
}

func main() {
	input, err := os.ReadFile("d05/p02/input.txt")
	if err != nil {
		panic(err)
	}

	out := run(string(input))

	print(out)
}

func sum(nums map[int]bool) int {
	out := 0
	for k := range nums {
		out += k
	}
	return out
}

func run(input string) int {
	buttons, err := parse(string(input))
	if err != nil {
		panic(err)
	}

	var nums map[int]bool = make(map[int]bool)
	nums[0] = true
	prevSum := sum(nums)

	for {
		for x := range nums {
			for y := range len(buttons) {
				i := buttons[y](x)
				if i > 9999 {
					continue
				}
				nums[i] = true
			}
		}

		nextSum := sum(nums)
		if prevSum == nextSum {
			break
		}

		prevSum = nextSum
	}

	return prevSum
}
