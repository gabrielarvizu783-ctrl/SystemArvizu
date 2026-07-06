package main

import (
	"fmt"
	"os"
	"os/exec"

	"systemarvizu/internal"
)

func main() {
	var opcion int

	for {
		fmt.Println("========================================")
		fmt.Println("        SYSTEM ARVIZU 🚀 PRO")
		fmt.Println("========================================")
		fmt.Println("1. Sistema")
		fmt.Println("2. Red")
		fmt.Println("3. Archivos")
		fmt.Println("4. Limpiar pantalla")
		fmt.Println("5. Recursos del sistema")
		fmt.Println("0. Salir")
		fmt.Println("========================================")

		fmt.Print("Selecciona: ")
		fmt.Scanln(&opcion)

		switch opcion {
		case 1:
			internal.InfoSistema()
		case 2:
			internal.InfoRed()
		case 3:
			internal.Archivos()
		case 4:
			limpiar()
		case 5:
			internal.InfoExtra()
		case 0:
			fmt.Println("Saliendo de System Arvizu... 👋")
			os.Exit(0)
		default:
			fmt.Println("Opción inválida ❌")
		}

		fmt.Println()
	}
}

func limpiar() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}
