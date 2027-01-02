package datagouv

import "embed"

// SkillFS embeds the single canonical Agent Skill under skills/data-gouv-fr/.
//
//go:embed skills
var SkillFS embed.FS

// PromptFS embeds curated reusable prompt templates under prompts/.
//
//go:embed prompts
var PromptFS embed.FS
