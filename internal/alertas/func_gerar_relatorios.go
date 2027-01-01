/*
Pacote: go-pkg-texto-oculto-pdf (textooculto)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Função auxiliar CriarArquivoLog para criação de diretórios e arquivos .log de depuração e relatórios.
*/

package alertas

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/textooculto"
)

// GerarRelatorioAlertas serializa a lista de alertas em JSON identado e grava
// no diretório "logs" com o prefixo "RelatorioAlertas-".
func GerarRelatorioAlertas(alertas []textooculto.AlertaFormatacao, arquivo string) error {

	diretorio := "resultados"

	err := os.MkdirAll(diretorio, 0o755)
	if err != nil {
		return err
	}

	nome := "alertas-" + strings.TrimSuffix(filepath.Base(arquivo), filepath.Ext(arquivo)) + ".json"
	caminho := filepath.Join(diretorio, nome)

	logRelatorioAlertas, err := os.Create(caminho)

	if err != nil || logRelatorioAlertas == nil {
		return fmt.Errorf("Não foi possivel criar logRelatorioAlertas: %v", err)
	}

	defer logRelatorioAlertas.Close()

	encoder := json.NewEncoder(logRelatorioAlertas)

	encoder.SetIndent("", "\t")
	err = encoder.Encode(alertas)

	if err != nil {
		return fmt.Errorf("Não foi possivel criar logRelatorioAlertas: %v", err)
	}

	return nil
}
