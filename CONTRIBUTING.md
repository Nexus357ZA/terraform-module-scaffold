# Contributing

## Development

```sh
go build ./...   # build all packages
go test ./...    # run all tests
go vet ./...     # static analysis
go mod tidy      # clean dependencies
```

## Adding a license

1. Create the license text file in `scaffold/licenses/`
2. The license name becomes available as a `-license` flag value

## Adding a template

1. Add the template string to `scaffold/templates.go`
2. Register the file path and template in the `files` slice in `scaffold/scaffold.go`

## Pull requests

- New flags must not break existing generated output
- Keep backward compatibility — existing users should get the same files they expect
- Run `go vet ./...` and `go test ./...` before opening a PR
