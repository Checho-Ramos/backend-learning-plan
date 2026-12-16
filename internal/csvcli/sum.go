package csvcli

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

func Sum(r io.Reader, columnName string) (float64, error) {
	reader := csv.NewReader(r)

	// Leer la cabecera (primera línea)
	header, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return 0, fmt.Errorf("archivo CSV vacío")
		}
		return 0, err
	}

	// Buscar el índice de la columna solicitada
	colIndex := -1
	for i, col := range header {
		if col == columnName {
			colIndex = i
			break
		}
	}

	if colIndex == -1 {
		return 0, fmt.Errorf("columna %q no encontrada", columnName)
	}

	var total float64

	// Leer línea por línea (streaming, sin cargar todo en RAM)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}

		if len(record) <= colIndex {
			continue
		}

		val, err := strconv.ParseFloat(record[colIndex], 64)
		if err != nil {
			return 0, fmt.Errorf("valor no numérico %q: %w", record[colIndex], err)
		}

		total += val
	}

	return total, nil
}