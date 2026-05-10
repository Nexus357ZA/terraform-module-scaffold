# Terraform Module Scaffolding

I got fed up with engineers not following a single standard for writing Terraform modules. Every repo had a different layout, missing files, or inconsistent conventions. This tool enforces the [Terraform standard module structure](https://developer.hashicorp.com/terraform/language/modules/develop/structure) so every module starts the same way.

## What it does

Generates a complete Terraform module directory with all the boilerplate files:

- `main.tf`, `variables.tf`, `outputs.tf`, `terraform.tf`
- `README.md` — description and usage
- `LICENSE` — MPL-2.0 or your choice
- `main.tftest.hcl` — Terraform test with assertions
- `.gitignore`, `.terraformignore`
- `examples/complete/` — runnable example
- CI/CD pipeline — GitHub Actions or GitLab CI

## Installation

```sh
go install github.com/Nexus357ZA/terraform-module-scaffold@latest
```

Or clone and build:

```sh
git clone https://github.com/Nexus357ZA/terraform-module-scaffold
cd terraform-module-scaffold
go build -o terraform-module-scaffold .
```

## Usage

```sh
terraform-module-scaffold -dir ../my-module -name my-module
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-dir` | `.` | Target directory for the generated module |
| `-name` | `my-module` | Terraform module name |
| `-tf-version` | `>= 1.0.0` | Terraform version constraint |
| `-provider` | (none) | Repeatable: `name` or `name:source:version` |
| `-ci` | `github` | CI pipeline (`github` or `gitlab`) |
| `-license` | `MPL-2.0` | License type: `off`, `custom`, `MPL-2.0`, `MIT`, `BSD-2-Clause`, `BSD-3-Clause`, `Apache-2.0`, `GPL-3.0` |
| `-license-file` | `""` | Path to custom license file (required when `-license=custom`) |

### Examples

Minimal module:

```sh
terraform-module-scaffold -dir ../my-vpc -name vpc
```

Module with providers:

```sh
terraform-module-scaffold -dir ../infra -name network \
  -provider aws \
  -provider "random:hashicorp/random:~> 3.6"
```

Module with GitLab CI and MIT license:

```sh
terraform-module-scaffold -dir ../app -name app \
  -provider azurerm \
  -ci gitlab \
  -license MIT
```

## Generated structure

```
my-module/
├── main.tf
├── terraform.tf
├── variables.tf
├── outputs.tf
├── README.md
├── LICENSE
├── main.tftest.hcl
├── .gitignore
├── .terraformignore
├── .github/workflows/terraform.yml  (or .gitlab-ci.yml)
└── examples/complete/
    ├── main.tf
    ├── outputs.tf
    └── README.md
```
