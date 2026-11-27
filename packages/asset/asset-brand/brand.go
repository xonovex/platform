// Package brand holds the files of the Xonovex design system that mirror.json
// copies from drodan-platform, so a binary can embed them.
package brand

import "embed"

// DesignSystem holds the design-system directory: the stylesheets, and the
// fonts with their licences.
//
//go:embed design-system
var DesignSystem embed.FS
