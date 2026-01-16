package main

import (
	"errors"
	"fmt"
)

var (
	timeoutError = errors.New("timeout error")
	anotherError = errors.New("another error")
)

type SomeServiceConnectionError struct {
	Headers  []string
	httpCode string
	Message  string
	Err      []error
}

func (e SomeServiceConnectionError) Unwrap() []error {
	return e.Err
}

func (e SomeServiceConnectionError) Error() string {
	return e.Message
}

func callHttpService() (string, error) {

	return "", &SomeServiceConnectionError{Headers: []string{"header: value"}, httpCode: "404", Message: "not found", Err: []error{timeoutError, anotherError}}
}

func getSomeRemoteData() (string, error) {
	_, err := callHttpService()
	return "", fmt.Errorf("get remote data error : %w", err)
}

func main() {

	_, err := getSomeRemoteData()
	if err != nil {
		var s *SomeServiceConnectionError
		if errors.As(err, &s) {
			fmt.Println(s.Headers)
			fmt.Println(s.httpCode)
		}
		if errors.Is(err, timeoutError) {
			fmt.Println("timeout error")
		}
		if errors.Is(err, anotherError) {
			fmt.Println("have another error")
		}
		fmt.Println(err)
	}

}
