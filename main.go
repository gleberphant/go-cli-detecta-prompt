package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gleberphant/go-cli-detecta-prompt/internal/alertas"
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
	caminho := argumentos[0]

	log.Printf("Analisando arquivo: %s\n", caminho)

	cfg := textooculto.ParametrosPadrao()
	cfg.Debug = false

	resultados, err := textooculto.BuscarTextoOcultoPDF(caminho, cfg)
	if err != nil {
		log.Fatalf(" [BuscarTextoOcultoPDF] Erro na análise do arquivo: %v", err)
	}

	log.Printf("Análise concluida, gerando relatório. \n")

	alertas.GerarRelatorioAlertas(resultados, caminho)

	log.Printf("Relatório gerado. \n")
}
