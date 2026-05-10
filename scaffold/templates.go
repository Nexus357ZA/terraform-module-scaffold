package scaffold

import (
	"embed"
	"text/template"
)

//go:embed licenses/*
var licenseFS embed.FS

type ProviderDef struct {
	Name    string
	Source  string
	Version string
}

type Data struct {
	ModuleName string
	Provider   string
	Providers  []ProviderDef
	TFVersion  string
}

var (
	mainTF = template.Must(template.New("main.tf").Parse(
		`resource "resource" "main" {
  # resource configuration
}
`))

	terraformTF = template.Must(template.New("terraform.tf").Parse(
		`terraform {
  required_version = "{{.TFVersion}}"

  required_providers {
{{- range .Providers}}
    {{.Name}} = {
      source  = "{{.Source}}"
      version = "{{.Version}}"
    }
{{- end}}
  }
}
`))

	variablesTF = template.Must(template.New("variables.tf").Parse(
		`variable "name" {
  description = "Name of the resource"
  type        = string
}

variable "location" {
  description = "Azure region"
  type        = string
}

variable "tags" {
  description = "Tags to apply to resources"
  type        = map(string)
  default     = {}
}
`))

	outputsTF = template.Must(template.New("outputs.tf").Parse(
		`output "id" {
  description = "The ID of the resource"
  value       = resource.resource.main.id
}

output "name" {
  description = "The name of the resource"
  value       = resource.resource.main.name
}
`))

	readmeMD = template.Must(template.New("README.md").Parse(
		`# {{.ModuleName}}

Terraform module for {{.Provider}} resources.

## Description

<!-- Describe what this module does and how to use it. -->

## Usage

    module "{{.ModuleName}}" {
      source = "./modules/{{.ModuleName}}"

      name     = var.name
      location = var.location
      tags     = var.tags
    }

## Examples

See the [examples](./examples) directory for complete usage examples.
`))

	exampleMainTF = template.Must(template.New("examples/complete/main.tf").Parse(
		`module "{{.ModuleName}}" {
  source  = "your-org/{{.ModuleName}}/{{.Provider}}"
  version = "~> 1.0"

  name     = "example"
  location = "West Europe"
  tags = {
    environment = "example"
    managed_by  = "terraform"
  }
}
`))

	exampleOutputsTF = template.Must(template.New("examples/complete/outputs.tf").Parse(
		`output "id" {
  description = "The ID of the created resource"
  value       = module.{{.ModuleName}}.id
}

output "name" {
  description = "The name of the created resource"
  value       = module.{{.ModuleName}}.name
}
`))

	exampleReadme = template.Must(template.New("examples/complete/README.md").Parse(
		`# {{.ModuleName}} example

This example demonstrates how to use the {{.ModuleName}} module.

## Usage

1. Replace the source and version in main.tf with your module address.
2. Run terraform init to download the module.
3. Run terraform plan to review resources.
4. Run terraform apply to create the resources.
`))

	gitignore = template.Must(template.New(".gitignore").Parse(
		`# Terraform
**/.terraform/*
*.tfstate
*.tfstate.*
crash.log
crash.*.log

# override files
override.tf
override.tf.json
*_override.tf
*_override.tf.json

# plan files
*.plan

# CLI config
.terraformrc
terraform.rc
`))

	terraformIgnore = template.Must(template.New(".terraformignore").Parse(
		`# exclude git and CI files
.git/
.gitignore
.gitattributes
.github/
.gitlab-ci.yml

# exclude development files
*.md
*.txt
!README.md
`))

	tftestHCL = template.Must(template.New("main.tftest.hcl").Parse(
		`provider "{{.Provider}}" {
  features {}
}

run "setup" {
  command = plan

  variables {
    name     = "test-{{.ModuleName}}"
    location = "West Europe"
    tags = {
      environment = "test"
    }
  }

  assert {
    condition     = resource.resource.main.name == "test-{{.ModuleName}}"
    error_message = "Name does not match"
  }
}
`))

	githubWorkflow = template.Must(template.New("terraform.yml").Parse(
		`name: Terraform

on:
  push:
    branches: [main]
  pull_request:

jobs:
  validate:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: .

    steps:
      - uses: actions/checkout@v4

      - uses: hashicorp/setup-terraform@v3
        with:
          terraform_version: 1.6.0

      - name: terraform fmt
        run: terraform fmt -check -recursive
        continue-on-error: false

      - name: terraform init
        run: terraform init

      - name: terraform validate
        run: terraform validate
`))

	gitlabCI = template.Must(template.New(".gitlab-ci.yml").Parse(
		`image: hashicorp/terraform:1.6

stages:
  - validate

before_script:
  - terraform --version

validate:
  stage: validate
  script:
    - terraform fmt -check -recursive
    - terraform init
    - terraform validate
`))
)
