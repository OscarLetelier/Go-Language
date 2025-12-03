package main

import "fmt"

func types() {
	// 1. Demostración de Zero Values
	// Declaramos variables sin valores

	var (
		usuario string
		edad int
		activo bool
		presupuesto float64
	)


	fmt.Println("--- Zero Values ---")

	// %q es útil para strings porque meustra las comillas
	fmt.Println("Usuario: \n", usuario)
	fmt.Println("Edad: \n", edad)
	fmt.Println("Activo: \n", activo)
	fmt.Println("Presupuesto: \n", presupuesto)

	// 2. Tipos Estrictos y Conversiones
	fmt.Println("\n--- Conversiones de Tipo ---")

	entero := 42
	flotante := 42.5

	// ERROR: Esto no compila en Go (Desconecta para probar)
	// suma := entero + flotante

	// FORMA CORRECTA: Se debe convetrir explicitamente
	// Convertivos el entreno a float para poder sumar
	suma := float64(entero) + flotante


	fmt.Println("Suma correcta: \n", suma)
	fmt.Println("Tipo de 'Entero': \n", entero)
}