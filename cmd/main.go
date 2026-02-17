package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/felipepedrosa/gocep/internal"
)

func main() {
	cep := flag.String("cep", "", "CEP to search for")
	flag.Parse()

	cepService := internal.NewCepService(
		internal.NewDefaultBrazilApiHttpClient(
			&http.Client{
				Timeout: time.Second * 2,
			},
		),
	)

	data, err := cepService.GetCep(*cep)

	if err != nil {
		log.Fatal(err)
	}

	printCepData(data)

}

func printCepData(cep *internal.Cep) {
	data := [][]string{
		{"Campo", "Valor"},
		{"CEP", cep.Cep},
		{"State", cep.State},
		{"City", cep.City},
		{"Neighborhood", cep.Neighborhood},
		{"Street", cep.Street},
		{"Latitude", strconv.FormatFloat(cep.Location.Coordinates.Latitude, 'f', 6, 64)},
		{"Longitude", strconv.FormatFloat(cep.Location.Coordinates.Longitude, 'f', 6, 64)},
	}

	colWidth := make([]int, 2)
	for _, row := range data {
		for i, cell := range row {
			if len(cell) > colWidth[i] {
				colWidth[i] = len(cell)
			}
		}
	}

	for i, row := range data {
		fmt.Printf("%-*s | %-*s\n", colWidth[0], row[0], colWidth[1], row[1])
		if i == 0 {
			fmt.Printf("%s-+--%s\n", repeatChar("-", colWidth[0]), repeatChar("-", colWidth[1]))
		}
	}
}

func repeatChar(char string, count int) string {
	result := ""
	for range count {
		result += char
	}
	return result
}
