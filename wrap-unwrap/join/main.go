package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
)

var (
	ServiceLevelError   = errors.New("Service Level Error")
	pkgLevelError       = errors.New("pkg level error")
	transportLevelError = errors.New("transport level error")
)

func transportLevel() (int, error) {
	c := rand.Intn(100)
	if c > 50 {
		return 0, transportLevelError
	} else {
		return 1, nil
	}

}

func pkgLevel() (int, error) {
	data, err := transportLevel()
	if err != nil {
		return 0, errors.Join(pkgLevelError, err)
	}

	if rand.Intn(100) > 50 {
		return 0, pkgLevelError
	}

	return data, nil
}

func ServiceLevel() error {
	// getting data using pkg and transport
	data, err := pkgLevel()
	if err != nil {
		return errors.Join(ServiceLevelError, err)
	}

	if rand.Intn(100) > 50 {
		return ServiceLevelError
	}

	fmt.Println("service successful : ", data)
	return nil
}

func main() {
	err := ServiceLevel()
	if err != nil {
		if errors.Is(err, transportLevelError) {
			log.Printf("transport level problem log with message %s", transportLevelError)
			fmt.Println("sending metrics with transport level")
		}
		if errors.Is(err, pkgLevelError) {
			log.Printf("pkg level problem log with message %s", pkgLevelError)
			fmt.Println("sending metrics with pkg level")
		}
		if errors.Is(err, ServiceLevelError) {
			log.Printf("Service level problem log with message %s", ServiceLevelError)
			fmt.Println("sending metrics with service level")
		}
	}
}
