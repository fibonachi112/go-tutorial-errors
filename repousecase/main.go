package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID          int
	Name        string
	Age         int
	FraudStatus bool
}

type Storage struct {
	data map[int]User
}

var (
	userNotFound = errors.New("user not found")
	userFraud    = errors.New("User is fraudulent")
	storage      = Storage{data: make(map[int]User)}
)

func init() {
	storage.data[1] = User{ID: 1, Name: "John", Age: 25, FraudStatus: true}
	storage.data[2] = User{ID: 2, Name: "Jane", Age: 24, FraudStatus: false}
	storage.data[3] = User{ID: 3, Name: "Bob", Age: 23, FraudStatus: false}
}

func userRepoGetUser(id int) (*User, error) {
	user, ok := storage.data[id]
	if !ok {
		return &user, userNotFound
	}
	if user.FraudStatus {
		return nil, userFraud
	}
	return &user, nil
}

func formatedUserPrint(user *User) {
	fmt.Printf("User id: %d\n", user.ID)
	fmt.Printf("User Age: %d\n", user.Age)
	fmt.Printf("User Name: %s\n", user.Name)
}

func main() {
	user, err := userRepoGetUser(2)
	if err != nil {
		if errors.Is(err, userNotFound) {
			fmt.Println("user not found")
			return
		}
		if errors.Is(err, userFraud) {
			fmt.Println("user is fraudulent")
			return
		}
	}
	formatedUserPrint(user)
}
