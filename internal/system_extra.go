package internal

import (
	"fmt"
	"runtime"
)

func InfoExtra() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Println("\n============================")
	fmt.Println("   RECURSOS DEL SISTEMA")
	fmt.Println("============================")

	fmt.Println("Memoria en uso:", m.Alloc/1024, "KB")
	fmt.Println("Memoria total:", m.Sys/1024, "KB")
	fmt.Println("Goroutines:", runtime.NumGoroutine())

	fmt.Println("============================\n")
}
