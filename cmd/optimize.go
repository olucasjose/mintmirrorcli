package cmd

import (
	"fmt"
	"os"
	"strings"

	"mintmirrorcli/internal/apt"
	"mintmirrorcli/internal/config"
	"mintmirrorcli/internal/geo"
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
		scope = strings.ToLower(scope)
		if scope != "country" && scope != "continent" && scope != "all" {
			return fmt.Errorf("escopo inválido. Use: country, continent ou all")
		}

		if !dryRun && os.Geteuid() != 0 {
			return fmt.Errorf("a alteração de arquivos exige root. Use sudo ou a flag --dry-run")
		}

		if dryRun {
			fmt.Println("=> MODO DRY-RUN ATIVADO: Nenhuma configuração será alterada.")
		}
		fmt.Printf("=> Escopo de busca: %s\n\n", scope)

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

		fmt.Println("=> Determinando geolocalização...")
		userCountry := geo.GetUserCountry()
		fmt.Printf("País detectado: %s\n\n", userCountry)

		var validCodes []string
		if scope == "continent" {
			validCodes = geo.GetCountriesInSameRegion(userCountry)
		} else if scope == "country" {
			validCodes = []string{userCountry}
		}

		mintFilteredUrls := filterMirrors(cfg.MintMirrors, scope, validCodes)
		baseFilteredUrls := filterMirrors(cfg.BaseMirrors, scope, validCodes)

		fmt.Printf("=> Analisando %d espelhos do Mint...\n", len(mintFilteredUrls))
		mintDefaultTSUrl := fmt.Sprintf("%s/db/version", cfg.MintDefault)
		mintDefTime, mintHasTime := mirror.GetLastModified(mintDefaultTSUrl)

		mintTester := mirror.NewHTTPTester(cfg.Codename, false, mintDefTime, mintHasTime)
		mintRanking := mirror.RunPool(mintFilteredUrls, mintTester, 80)

		bestMint := cfg.MintDefault
		if len(mintRanking) > 0 && mintRanking[0].Valid {
			bestMint = mintRanking[0].URL
		}
		printTop3(mintRanking)
		fmt.Printf("Melhor mirror Mint: %s\n\n", bestMint)

		fmt.Printf("=> Analisando %d espelhos da Base...\n", len(baseFilteredUrls))
		baseDefaultTSUrl := fmt.Sprintf("%s/ls-lR.gz", cfg.BaseDefault)
		baseDefTime, baseHasTime := mirror.GetLastModified(baseDefaultTSUrl)

		baseTester := mirror.NewHTTPTester(cfg.BaseCodename, true, baseDefTime, baseHasTime)
		baseRanking := mirror.RunPool(baseFilteredUrls, baseTester, 80)

		bestBase := cfg.BaseDefault
		if len(baseRanking) > 0 && baseRanking[0].Valid {
			bestBase = baseRanking[0].URL
		}
		printTop3(baseRanking)
		fmt.Printf("Melhor mirror Base: %s\n\n", bestBase)

		if dryRun {
			fmt.Println("=> Dry-run finalizado. APT não foi alterado.")
			return nil
		}

		fmt.Println("=> Aplicando as configurações ao APT...")
		err = apt.ApplyMirrors(cfg.Codename, cfg.BaseCodename, bestMint, bestBase)
		if err != nil {
			return err
		}

		if noUpdate {
			fmt.Println("=> Cache APT não será atualizada (--no-update).")
			return nil
		}

		fmt.Println("=> Atualizando a cache do APT...")
		if err := apt.UpdateCache(); err != nil {
			return fmt.Errorf("falha ao atualizar a cache: %v", err)
		}

		fmt.Println("=> Otimização concluída!")
		return nil
	},
}

func filterMirrors(mirrors []config.Mirror, scope string, validCodes []string) []string {
	var urls []string
	codeMap := make(map[string]bool)
	for _, code := range validCodes {
		codeMap[code] = true
	}

	for _, m := range mirrors {
		if scope == "all" || codeMap[m.CountryCode] {
			urls = append(urls, m.URL)
		}
	}
	return urls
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
