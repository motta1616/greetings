package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {

	if name == "" {
		return "", errors.New("El nombre no puede ser vacío")
	}
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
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
		"¡Hola, %v! ¡Bienvenido!",
		"¡Saludos, %v! ¡Qué gusto verte!",
		"¡Hey, %v! ¡Bienvenido a bordo!",
		"¡Hola, %v! ¡Qué alegría verte por aquí!",
	}

	return formats[rand.Intn(len(formats))]
}
