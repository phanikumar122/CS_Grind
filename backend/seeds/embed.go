// Package seeds embeds the seed directory so the seed command is independent
// of the process working directory. Production curriculum files are added in
// Phase 5; until then the embedded set contains documentation only and the
// seed command reports a validation error instead of loading anything.
package seeds

import "embed"

// FS contains the seed documentation, quotes, and every curriculum file.
//
//go:embed README.md quotes.yaml curriculum
var FS embed.FS
