package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name")
	}
	message := fmt.Sprintf(randomFormat(), name)
	// message := fmt.Sprintf(randomFormat())

	return message, nil
}

func HelloMany(names []string) (map[string]string, error) {
	// if len(names) == 0 {
	// 	return nil, errors.New("empty names slice")
	// }
	messages := make(map[string]string)
	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}

func randomFormat() string {
	formats := []string{
		"hi, %v. Welcome!",
		"great to see you, %v!",
		"welcome, %v. Have a nice day!",
	}
	return formats[rand.Intn(len(formats))]
}
