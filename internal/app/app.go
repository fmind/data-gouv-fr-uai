// Package app wires the pure Go datagouv SDK onto a uai.App with embedded
// skills, prompts, and declared origin metadata.
package app

import (
	"errors"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

// Options customizes the wired UAI App (used by cmd/data-gouv-fr and tests).
type Options struct {
	Version     string
	DownloadDir string
	ClientOpts  datagouv.Options
}

// New constructs and validates the data-gouv-fr uai.App projecting Catalog,
// Tabular, and local-only confined resource downloads across UAI surfaces.
func New(opts Options) (*uai.App, error) {
	ver := opts.Version
	if ver == "" {
		ver = datagouv.Version
	}
	dlDir := opts.DownloadDir
	if dlDir == "" {
		dlDir = "."
	}
	client, err := datagouv.NewClient(opts.ClientOpts)
	if err != nil {
		return nil, err
	}

	a := uai.NewApp("data-gouv-fr", ver, "Universal Agent Interface for France's data.gouv.fr open-data platform")
	a.Title = "data.gouv.fr UAI"
	a.Homepage = "https://github.com/fmind/data-gouv-fr-uai"
	a.Repository = "https://github.com/fmind/data-gouv-fr-uai"
	a.License = "MIT"
	a.AuthorName = "Médéric Hurier (Fmind)"
	a.AuthorEmail = "github@fmind.dev"
	a.Keywords = []string{"data-gouv-fr", "opendata", "france", "uai", "mcp", "cli"}
	a.SkillFS = datagouv.SkillFS
	a.PromptFS = datagouv.PromptFS
	a.Origins = client.Origins()

	if err := errors.Join(
		registerDatasets(a, client),
		registerTabular(a, client),
		registerResources(a, client, dlDir),
	); err != nil {
		return nil, err
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	return a, nil
}
