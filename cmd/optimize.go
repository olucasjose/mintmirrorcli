package cmd

import (
	"fmt"
	"os"

	"mintmirrorcli/internal/apt"
	"mintmirrorcli/internal/config"
	"mintmirrorcli/internal/mirror"

	"github.com/spf13/cobra"
)

var optimizeCmd = &cobra.Command{
	Use:   "optimize",
	Short: "Encontra os mirrors mais rápidos e atualiza o APT",
	Long:  `Mede a latência e atualiza os arquivos de configuração do APT com os melhores mirrors do Mint e da base. Requer privilégios de root.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if os.Geteuid() != 0 {
			return fmt.Errorf("este comando exige privilégios de root. Tente rodar com sudo")
		}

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

		fmt.Println("=> Aplicando as configurações ao APT...")
		err = apt.ApplyMirrors(cfg.Codename, cfg.BaseCodename, bestMint, bestBase)
		if err != nil {
			return err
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
	rootCmd.AddCommand(optimizeCmd)
}
