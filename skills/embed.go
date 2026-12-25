package skills

import "embed"

// BailiDeskVersion is the version of the embedded bailidesk skill package.
const BailiDeskVersion = "1.0.0"

// BailiDeskFS embeds the bailidesk skill definition and its query script.
//
//go:embed bailidesk/SKILL.md bailidesk/scripts/bailidesk_query.py
var BailiDeskFS embed.FS
