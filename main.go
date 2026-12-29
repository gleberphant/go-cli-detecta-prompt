package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/textooculto"
)

// receber o arquivo por linhja de comando e chamar biblioteca de analisar o prompt
func main() {
	flag.Parse()
	argumentos := flag.Args()

	if len(argumentos) < 1 {
		fmt.Printf("\n\t Uso: textooculto <caminho_arquivo>")
		fmt.Printf("\n\t Busca texto oculto no pdf informado \n")
		fmt.Printf("\n\t Exemplos: \n\t textooculto documento.pdf \n ")
		fmt.Printf("\n\t Documentação completa http://github.com/gleberphant/go-pkg-texto-oculto-pdf/")
		fmt.Printf("\n\t Feito por Handerson Gleber\n")
		return

	}
	// pegar primeiro argumentto

	//chamar funcao de analise com o caminho

	fmt.Printf("%s\n", argumentos[0])

	cfg := textooculto.ParametrosPadrao()
	cfg.Debug = false
	cfg.GerarLog = true

	_, err := textooculto.BuscarTextoOcultoPDF(argumentos[0], cfg)
	if err != nil {
		log.Fatalf("erro ao analisar PDF: %v", err)
	}

	// debug=false exibe todos os alertas; debug=true filtra apenas tags [PI-XX]
	//textooculto.ImprimirAlertasTerminal(alertas, nil)

}
