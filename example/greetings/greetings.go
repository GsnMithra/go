package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hellos(names []string) (map[string]string, error) {
	if len(names) == 0 {
		return nil, errors.New("Names list cannot be empty!")
	}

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

func Hello(name string) (string, error) {
	if len([]rune(name)) == 0 {
		return "", errors.New("Name must not be empty!")
	}

	var messages []string
	messages = append(messages,
		"Hi %v, how are you!",
		"Hello %v, how you doing?",
		"Heya %v!",
	)

	ix := rand.Intn(len(messages))
	message := fmt.Sprintf(messages[ix], name)
	return message, nil
}
