package apt

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// PreserveOptionalComponents extrai componentes opcionais já configurados (ex: romeo) para não sobrescrevê-los
func PreserveOptionalComponents(currentFilePath, codename string) string {
	data, err := os.ReadFile(currentFilePath)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "deb ") && strings.Contains(line, " "+codename+" ") {
			parts := strings.Split(line, "backport")
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// backupFile cria uma cópia de segurança do arquivo antes de modificá-lo
func backupFile(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil // Se não existe, não há o que backupear
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("falha ao ler para backup %s: %v", path, err)
	}
	
	backupPath := path + ".bak"
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("falha ao gravar backup em %s: %v", backupPath, err)
	}
	
	return nil
}

// applyTemplate lê um template do Mint, processa as substituições e salva no destino
func applyTemplate(templateName, codename, baseCodename, mintMirror, baseMirror, optional string) error {
	templatePath := fmt.Sprintf("/usr/share/mintsources/%s/%s", codename, templateName)
	targetPath := fmt.Sprintf("/etc/apt/sources.list.d/%s", templateName)

	if templateName != "official-package-repositories.list" {
		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			return nil
		}
	}

	templateData, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("erro ao ler template %s: %v", templateName, err)
	}

	content := string(templateData)
	content = strings.ReplaceAll(content, "$codename", codename)
	content = strings.ReplaceAll(content, "$basecodename", baseCodename)
	
	if optional != "" {
		content = strings.ReplaceAll(content, "$optionalcomponents", optional)
	} else {
		content = strings.ReplaceAll(content, "$optionalcomponents", "")
	}
	
	content = strings.ReplaceAll(content, "$mirror", mintMirror)
	content = strings.ReplaceAll(content, "$basemirror", baseMirror)

	// Cria o backup antes de sobrescrever
	if err := backupFile(targetPath); err != nil {
		return err
	}

	err = os.WriteFile(targetPath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("erro ao salvar %s: %v", targetPath, err)
	}

	return nil
}

// ApplyMirrors processa os arquivos de configuração do APT com os novos mirrors
func ApplyMirrors(codename, baseCodename, mintMirror, baseMirror string) error {
	mainListPath := "/etc/apt/sources.list.d/official-package-repositories.list"
	optionalComponents := PreserveOptionalComponents(mainListPath, codename)

	templates := []string{
		"official-package-repositories.list",
		"official-source-repositories.list",
		"official-dbgsym-repositories.list",
	}

	for _, tpl := range templates {
		if err := applyTemplate(tpl, codename, baseCodename, mintMirror, baseMirror, optionalComponents); err != nil {
			return err
		}
	}

	return nil
}

// UpdateCache executa o apt-get update redirecionando o output para o terminal do usuário
func UpdateCache() error {
	cmd := exec.Command("apt-get", "update")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
