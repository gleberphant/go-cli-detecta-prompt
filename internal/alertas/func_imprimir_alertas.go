/*
Pacote: go-pkg-texto-oculto-pdf (textooculto)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Funções para exportação de alertas em JSON (GerarRelatorioAlertas) e exibição formatada no terminal.
*/

package alertas

import (
	"fmt"
	"regexp"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/textooculto"
)

// ImprimirAlertasTerminal formata e imprime os alertas encontrados no terminal.
// O parâmetro variádico opcional testeArg, quando true, filtra a saída para exibir
// apenas alertas cuja descrição contenha marcadores no formato "[PI-XX]".
func ImprimirAlertasTerminal(alertas []textooculto.AlertaFormatacao, testeArg ...bool) {
	var regexDebug = regexp.MustCompile(`\[PI-[0-9][0-9]\]`)
	var teste bool

	if len(testeArg) > 0 {
		teste = testeArg[0]
	}

	fmt.Println("\n ===================================================== ")
	fmt.Printf("| ALERTAS IDENTIFICADOS [%d]", len(alertas))
	for _, alerta := range alertas {
		if teste && !regexDebug.Match([]byte(alerta.Descricao)) {
			continue
		}

		fmt.Printf("\n| [Pagina:%-3d][Linha:%-3d][Tecnica:%s][Trecho:%s] |",
			alerta.Pagina,
			alerta.Linha,
			alerta.Descricao,
			alerta.TrechoLinha,
		)
	}

	fmt.Println("\n ========================================================")
}
