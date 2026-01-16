package main

import (
	"errors"
	"fmt"
)

var (
	err4 = errors.New("error 4")
	err3 = fmt.Errorf("error 3 %w", err4)
	err2 = fmt.Errorf("error 2 %w", err3)
	err1 = fmt.Errorf("error 1 %w", err2)
)

func getErrorChain() error {
	return err1
}

func main() {

	err := getErrorChain()

	if errors.Is(err, err3) {
		fmt.Println("has error 4")
	}
	fmt.Println(err)

	err = errors.Unwrap(err)
	fmt.Println(err)
	err = errors.Unwrap(err)
	fmt.Println(err)
	err = errors.Unwrap(err)
	fmt.Println(err)
	err = errors.Unwrap(err)
	fmt.Println(err)

}
