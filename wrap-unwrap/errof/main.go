package main

import (
	"errors"
	"fmt"
)

type User struct {
	Id   int
	Name string
	Age  int
}

var (
	ErrUserNotFound = errors.New("user not found")
	ErrNilUser      = errors.New("user is nil")
)

func getUserFromDb(id int) (*User, error) {
	if id == 1 {
		return &User{
			Id:   1,
			Name: "some name",
			Age:  30,
		}, nil
	}

	return nil, ErrUserNotFound
}

func userPresenter(user *User) error {
	if user == nil {
		return ErrNilUser
	}
	fmt.Println("---- user card ----")
	fmt.Println("Name: ", user.Name)
	fmt.Println("Age: ", user.Age)
	fmt.Println("-------------------")

	return nil
}

func displayProfile(id int) error {
	user, err := getUserFromDb(id)
	if err != nil {
		return fmt.Errorf("error getting user from db: %w", err)
	}
	user = nil
	err = userPresenter(user)
	if err != nil {
		return fmt.Errorf("error presenting user: %w", err)
	}
	return nil
}

func SentMetrics(err error) {
	if errors.Is(err, ErrUserNotFound) {
		fmt.Println("count user not found error")

	}
	if errors.Is(err, ErrNilUser) {
		fmt.Println("count user is nil error")
	}
}

func main() {
	err := displayProfile(2)
	if err != nil {
		SentMetrics(err)
		fmt.Println(err)
	}
}
