package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "Leonardo"
	want := regexp.MustCompile(`\b` + name + `\b`) // regex para verificar que el nombre esté presente en el mensaje, .\b indica un límite de palabra para evitar coincidencias parciales .MustCompile compila la expresión regular y devuelve un objeto que se puede usar para hacer coincidir cadenas. `\b` es un límite de palabra que asegura que el nombre se encuentre como una palabra completa en el mensaje.
	msg, err := Hello(name)
	if !want.MatchString(msg) || err != nil {
		t.Fatalf(`Hello("Leonardo) = %q, %v, quiere concordancia para %#q, nil`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Fatalf(`Hello("") = %q, %v, quiere un string vacío, error`, msg, err)
	}
}
