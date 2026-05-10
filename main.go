package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Nexus357ZA/terraform-module-scaffold/scaffold"
)

type providerFlags []string

func (p *providerFlags) String() string {
	return strings.Join(*p, ", ")
}

func (p *providerFlags) Set(value string) error {
	*p = append(*p, value)
	return nil
}

func parseProvider(s string) scaffold.ProviderDef {
	parts := strings.SplitN(s, ":", 3)
	def := scaffold.ProviderDef{Name: parts[0]}
	if len(parts) > 1 {
		def.Source = parts[1]
	} else {
		def.Source = "hashicorp/" + parts[0]
	}
	if len(parts) > 2 {
		def.Version = parts[2]
	} else {
		def.Version = "~> 3.0"
	}
	return def
}

func main() {
	dir := flag.String("dir", ".", "target directory for the generated module")
	moduleName := flag.String("name", "my-module", "name of the terraform module")
	tfVersion := flag.String("tf-version", ">= 1.0.0", "terraform version constraint")
	var providers providerFlags
	flag.Var(&providers, "provider", "terraform provider (name, or name:source:version)")
	ciType := flag.String("ci", "github", "ci pipeline type (github or gitlab)")
	licenseType := flag.String("license", "MPL-2.0", "license type (off, custom, MPL-2.0, MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, GPL-3.0)")
	licenseFile := flag.String("license-file", "", "path to custom license file (required when -license=custom)")

	flag.Parse()

	parsedProviders := make([]scaffold.ProviderDef, len(providers))
	for i, p := range providers {
		parsedProviders[i] = parseProvider(p)
	}

	cfg := scaffold.Config{
		Dir:         *dir,
		ModuleName:  *moduleName,
		TFVersion:   *tfVersion,
		Providers:   parsedProviders,
		CIType:      *ciType,
		LicenseType: *licenseType,
		LicenseFile: *licenseFile,
	}

	if err := scaffold.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("scaffolding generated successfully")
}
