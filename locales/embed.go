package locales

import "embed"

// FS embeds all localized message catalogs, prompt fragments, templates,
// system prompts, and user prompts into the compiled binary.
//
//go:embed all:en-US all:pt-BR
var FS embed.FS
