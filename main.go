package main

import (
	"flag"
	"fmt"
	"log"

	gotextoocultopdf "github.com/gleberphant/go-texto-oculto-pdf"
)

// receber o arquivo por linhja de comando e chamar biblioteca de analisar o prompt
func main() {
	flag.Parse()
	argumentos := flag.Args()

	// pegar primeiro argumentto

	//chamar funcao de analise com o caminho

	fmt.Printf("%s\n", argumentos[0])

	alertas, err := gotextoocultopdf.BuscarTextoOcultoPDF(argumentos[0])
	if err != nil {
		log.Fatalf("erro ao analisar PDF: %v", err)
	}

	// debug=false exibe todos os alertas; debug=true filtra apenas tags [PI-XX]
	gotextoocultopdf.ImprimirAlertasTerminal(alertas, false)

}
