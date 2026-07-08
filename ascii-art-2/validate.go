package main

import "fmt"

func ValidateInput(text string) (rune, error) {
	for _, i := range text {
		if i < ' ' || i > '~' {
			return i, fmt.Errorf("invalid character : %v", i)

		}
	}
	return 0, nil
}
