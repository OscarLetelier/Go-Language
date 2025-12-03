package main

import "fmt"

// 1. Declaración a nivel de paquete (Global para este paquete)
var languageName string = "go"
const version = 1.24


func main() {
	// 2. Declaración explícita (Clasica)
	var description string
	description = "Es un lenguaje tipado y compilado"

	// 3. Declaración Corta con [ := ]
	// Forma utilizada para crear las variables y asignando el tipo de dato de forma automatica
	// Solo se permite dentro de funciones.
	features := 25
	isAwesome := true
	
	// Mostrar todo lo declarado
	fmt.Println("Bienvenido a", languageName, version)
	fmt.Println("Descripción ", description)

	// Podemos utilizar Printf para formatear nuestro texto
	// %d para digitos, %t para booleanos
	fmt.Printf("Tiene %d palabras clave. ¿Es genial? %t\n", features, isAwesome)

	// const pi = 3.1459
	// pi = 3.14 (Error: cannot assing to pi)
}