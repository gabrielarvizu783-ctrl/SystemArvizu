package internal

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

const (
	green = "\033[32m"
	cyan  = "\033[36m"
	yellow = "\033[33m"
	reset = "\033[0m"
)

func InfoSistema() {
	fmt.Println("\n============================")
	fmt.Println(cyan + "  INFORMACIÓN DEL SISTEMA" + reset)
	fmt.Println("============================")

	host, _ := os.Hostname()

	fmt.Println(green + "Sistema:" + reset, runtime.GOOS)
	fmt.Println(green + "Arquitectura:" + reset, runtime.GOARCH)
	fmt.Println(green + "Hostname:" + reset, host)
	fmt.Println(green + "Hora:" + reset, time.Now().Format("15:04:05"))
	fmt.Println(yellow + "Proyecto: System Arvizu 🚀" + reset)

	fmt.Println("============================\n")
}
