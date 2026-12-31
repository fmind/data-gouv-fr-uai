module github.com/fmind/data-gouv-fr-uai

go 1.27

require (
	github.com/fmind/go-claims v0.7.0
	github.com/fmind/uai v0.2.0
	github.com/fmind/uai/surfaces v0.2.0
)

require (
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/jsonschema-go v0.4.4 // indirect
	github.com/modelcontextprotocol/go-sdk v1.9.1 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/urfave/cli/v3 v3.17.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/time v0.16.0 // indirect
)

tool github.com/fmind/go-claims/cmd/go-claims

ignore (
	claims
	dist
	tmp
)
