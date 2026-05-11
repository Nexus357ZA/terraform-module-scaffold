package scaffold

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"text/template"
	"time"
)

type Config struct {
	Dir         string
	ModuleName  string
	TFVersion   string
	Providers   []ProviderDef
	CIType      string
	LicenseType string
	LicenseFile string
}

func Run(cfg Config) error {
	data := Data{
		ModuleName: cfg.ModuleName,
		TFVersion:  cfg.TFVersion,
		Providers:  cfg.Providers,
	}
	if len(cfg.Providers) > 0 {
		data.Provider = cfg.Providers[0].Name
	}


	files := []struct {
		path     string
		template *template.Template
	}{
		{"main.tf", mainTF},
		{"terraform.tf", terraformTF},
		{"variables.tf", variablesTF},
		{"outputs.tf", outputsTF},
		{"README.md", readmeMD},
		{".gitignore", gitignore},
		{".terraformignore", terraformIgnore},
		{"main.tftest.hcl", tftestHCL},
		{"examples/complete/main.tf", exampleMainTF},
		{"examples/complete/outputs.tf", exampleOutputsTF},
		{"examples/complete/README.md", exampleReadme},
	}

	for _, f := range files {
		if err := writeFile(cfg.Dir, f.path, f.template, data); err != nil {
			return fmt.Errorf("writing %s: %w", f.path, err)
		}
	}

	if err := writeLicense(cfg); err != nil {
		return err
	}

	switch cfg.CIType {
	case "github":
		p := filepath.Join(".github", "workflows", "terraform.yml")
		if err := writeFile(cfg.Dir, p, githubWorkflow, data); err != nil {
			return fmt.Errorf("writing %s: %w", p, err)
		}
	case "gitlab":
		if err := writeFile(cfg.Dir, ".gitlab-ci.yml", gitlabCI, data); err != nil {
			return fmt.Errorf("writing .gitlab-ci.yml: %w", err)
		}
	default:
		return fmt.Errorf("unsupported CI type %q (use github or gitlab)", cfg.CIType)
	}

	return nil
}

func writeFile(dir, relPath string, tmpl *template.Template, data Data) error {
	full := filepath.Join(dir, relPath)

	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	return os.WriteFile(full, buf.Bytes(), 0o644)
}

func writeLicense(cfg Config) error {
	switch cfg.LicenseType {
	case "off":
		return nil
	case "custom":
		if cfg.LicenseFile == "" {
			return fmt.Errorf("license flag is custom but no license-file path provided")
		}
		content, err := os.ReadFile(cfg.LicenseFile)
		if err != nil {
			return fmt.Errorf("reading custom license file: %w", err)
		}
		return os.WriteFile(filepath.Join(cfg.Dir, "LICENSE"), content, 0o644)
	default:
		content, err := licenseFS.ReadFile("licenses/" + cfg.LicenseType)
		if err == nil {
			return os.WriteFile(filepath.Join(cfg.Dir, "LICENSE"), content, 0o644)
		}
		return fetchSPDXLicense(cfg.Dir, cfg.LicenseType)
	}
}

func fetchSPDXLicense(dir, id string) error {
	url := fmt.Sprintf("https://raw.githubusercontent.com/spdx/license-list-data/main/text/%s.txt", id)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("fetching SPDX license %q: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unsupported license type %q (not in embedded licenses or SPDX list)", id)
	}
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading SPDX license %q: %w", id, err)
	}
	return os.WriteFile(filepath.Join(dir, "LICENSE"), content, 0o644)
}
