package main

import (
	"fmt"
	"os"

	"github.com/Checho-Ramos/backend-learning-plan/internal/csvcli"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: go run ./cmd/csvcli/main.go <archivo.csv> <columna>")
		os.Exit(1)
	}

	filePath := os.Args[1]
	colName := os.Args[2]

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al abrir el archivo: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	total, err := csvcli.Sum(file, colName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total = %g\n", total)
}



