package greetings

import (
	"errors"
	"fmt"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name, motherfucker!")
	}
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	return message, nil // no error
}
