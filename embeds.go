// Package datagouv provides a pure, zero-transport-bloat Go SDK for France's
// open-data platform (www.data.gouv.fr Catalog API v1 and tabular-api.data.gouv.fr),
// plus embedded Agent Skill and Prompt assets projected via UAI.
package datagouv

import "embed"

// SkillFS embeds the single canonical Agent Skill under skills/data-gouv-fr/.
//
//go:embed skills
var SkillFS embed.FS

// PromptsFS embeds curated reusable prompt templates under prompts/.
//
//go:embed prompts
var PromptsFS embed.FS
