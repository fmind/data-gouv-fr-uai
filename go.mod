module github.com/fmind/data-gouv-fr-uai

go 1.27

require (
	github.com/fmind/go-claims v0.6.0
	github.com/fmind/uai v0.0.0-20261228190520-e406c29558fe
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/jsonschema-go v0.4.4 // indirect
	github.com/modelcontextprotocol/go-sdk v1.9.1 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/urfave/cli/v3 v3.17.0 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/time v0.15.0 // indirect
)

tool (
	github.com/fmind/go-claims/cmd/go-claims
	github.com/fmind/uai/cmd/covcheck
)

ignore (
	claims
	dist
	tmp
)
