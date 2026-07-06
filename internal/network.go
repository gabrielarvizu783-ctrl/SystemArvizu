package internal

import (
	"fmt"
	"os/exec"
)

func InfoRed() {
	fmt.Println("\n============================")
	fmt.Println("      INFORMACIÓN DE RED")
	fmt.Println("============================")

	out, err := exec.Command("hostname", "-I").Output()

	if err != nil {
		fmt.Println("Error al obtener IP ❌")
		return
	}

	fmt.Println("IP Local:", string(out))
	fmt.Println("============================\n")
}
