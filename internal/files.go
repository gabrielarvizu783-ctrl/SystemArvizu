package internal

import (
	"fmt"
	"os"
)

func Archivos() {
	fmt.Println("\n============================")
	fmt.Println("   ARCHIVOS DEL DIRECTORIO")
	fmt.Println("============================")

	files, err := os.ReadDir(".")
	if err != nil {
		fmt.Println("Error leyendo directorio")
		return
	}

	for _, f := range files {
		fmt.Println("-", f.Name())
	}

	fmt.Println("============================\n")
}
