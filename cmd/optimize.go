package cmd

import (
	"fmt"
	"os"
	"strings"

	"mintmirrorcli/internal/apt"
	"mintmirrorcli/internal/config"
	"mintmirrorcli/internal/mirror"

	"github.com/spf13/cobra"
)

var (
	dryRun   bool
	noUpdate bool
	scope    string
)

var optimizeCmd = &cobra.Command{
	Use:   "optimize",
	Short: "Encontra os mirrors mais rápidos e atualiza o APT",
	Long:  `Mede a latência e atualiza os arquivos de configuração do APT com os melhores mirrors do Mint e da base.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validação de privilégios e flags
		scope = strings.ToLower(scope)
		if scope != "country" && scope != "continent" && scope != "all" {
			return fmt.Errorf("escopo inválido. Use: country, continent ou all")
		}

		if !dryRun && os.Geteuid() != 0 {
			return fmt.Errorf("a alteração de arquivos do sistema exige privilégios de root. Tente rodar com sudo ou use a flag --dry-run")
		}

		if dryRun {
			fmt.Println("=> MODO DRY-RUN ATIVADO: Nenhuma configuração do sistema será alterada.")
		}
		fmt.Printf("=> Escopo de busca definido para: %s\n\n", scope)

		// Leitura de OS e Configuração
		osReleaseFile, err := os.Open("/etc/os-release")
		if err != nil {
			return fmt.Errorf("falha ao abrir /etc/os-release: %v", err)
		}
		codename, err := config.GetOSCodename(osReleaseFile)
		osReleaseFile.Close()
		if err != nil {
			return err
		}

		mintConfPath := fmt.Sprintf("/usr/share/mintsources/%s/mintsources.conf", codename)
		mintConfFile, err := os.Open(mintConfPath)
		if err != nil {
			return fmt.Errorf("falha ao abrir %s: %v", mintConfPath, err)
		}
		cfg, err := config.ParseMintConfig(mintConfFile)
		mintConfFile.Close()
		if err != nil {
			return fmt.Errorf("falha ao parsear mintsources.conf: %v", err)
		}

		// TODO (Fase 2): Filtragem de geolocalização com base na variável `scope` e `cfg.MintMirrors`/`cfg.BaseMirrors`.

		// TODO (Fase 3): Refatoração do Motor de Testes. Atualmente mantemos o Pool antigo com 80 workers para não quebrar a compilação, será reescrito na Fase 3.
		fmt.Println("=> Testando Mirrors do Mint...")
		mintDefaultTSUrl := fmt.Sprintf("%s/db/version", cfg.MintDefault)
		mintDefTime, mintHasTime := mirror.GetLastModified(mintDefaultTSUrl)

		mintTester := mirror.NewHTTPTester(cfg.Codename, false, mintDefTime, mintHasTime)
		mintRanking := mirror.RunPool(cfg.MintMirrors, mintTester, 80)

		bestMint := cfg.MintDefault
		if len(mintRanking) > 0 && mintRanking[0].Valid {
			bestMint = mintRanking[0].URL
		}
		printTop3(mintRanking)
		fmt.Printf("Melhor mirror Mint: %s\n\n", bestMint)

		fmt.Println("=> Testando Mirrors Base (Ubuntu/Debian)...")
		baseDefaultTSUrl := fmt.Sprintf("%s/ls-lR.gz", cfg.BaseDefault)
		baseDefTime, baseHasTime := mirror.GetLastModified(baseDefaultTSUrl)

		baseTester := mirror.NewHTTPTester(cfg.BaseCodename, true, baseDefTime, baseHasTime)
		baseRanking := mirror.RunPool(cfg.BaseMirrors, baseTester, 80)

		bestBase := cfg.BaseDefault
		if len(baseRanking) > 0 && baseRanking[0].Valid {
			bestBase = baseRanking[0].URL
		}
		printTop3(baseRanking)
		fmt.Printf("Melhor mirror Base: %s\n\n", bestBase)

		// Aplicação Condicional
		if dryRun {
			fmt.Println("=> Dry-run finalizado. Nenhuma alteração foi feita no APT.")
			return nil
		}

		fmt.Println("=> Aplicando as configurações ao APT...")
		err = apt.ApplyMirrors(cfg.Codename, cfg.BaseCodename, bestMint, bestBase)
		if err != nil {
			return err
		}

		if noUpdate {
			fmt.Println("=> Atualização de cache ignorada (--no-update). Execute 'sudo apt-get update' manualmente.")
			return nil
		}

		fmt.Println("=> Atualizando a cache do APT...")
		if err := apt.UpdateCache(); err != nil {
			return fmt.Errorf("falha ao atualizar a cache: %v", err)
		}

		fmt.Println("=> Otimização concluída com sucesso!")
		return nil
	},
}

func printTop3(ranking []mirror.Result) {
	count := 0
	for _, res := range ranking {
		if res.Valid {
			fmt.Printf("   %s (Velocidade: %.2f MB/s)\n", res.URL, res.Speed/1024/1024)
			count++
			if count == 3 {
				break
			}
		}
	}
}

func init() {
	optimizeCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Executa o benchmark e exibe os resultados sem alterar arquivos do sistema")
	optimizeCmd.Flags().BoolVar(&noUpdate, "no-update", false, "Atualiza os arquivos do APT, mas pula a execução do apt-get update")
	optimizeCmd.Flags().StringVar(&scope, "scope", "country", "Define o raio do teste: country (país), continent (continente) ou all (todos)")
	rootCmd.AddCommand(optimizeCmd)
}
