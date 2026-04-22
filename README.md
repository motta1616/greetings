Saludis en Go

Este paquete proporcina una forma simple de obtener saludos personales 

## Instalacioón
Ejecuta el siguiente comando para instalar el paquete:

~~~bash
go get -u github.com/motta1616/greetings
~~~

## Uso
Aquí tienes un ejemplo de cómo utilizar el paquete en ti código:

~~~go
package main

import (
	"fmt"
	"log"

	"github.com/motta1616/greetings"
)

func main() {
	message, err := greetings.Hello("Leonardo")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)
}
~~~
