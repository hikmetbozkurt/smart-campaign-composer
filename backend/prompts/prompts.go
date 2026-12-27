// Package prompts embeds everything that is written to the LLM: instructions, message templates and answer schemas.
// Names in single braces, such as {brief}, are replaced before sending.
package prompts

import _ "embed"

var (
	//go:embed segment.system.txt
	SegmentSystem string
	//go:embed segment.user.txt
	SegmentUser string
	// SegmentSchema lists the known cities at {cities}.
	//go:embed segment.schema.json
	SegmentSchema string

	//go:embed content.system.txt
	ContentSystem string
	//go:embed content.user.txt
	ContentUser string
	//go:embed content.schema.json
	ContentSchema string

	// PreviousProblemsUser follows the user message when an earlier answer was rejected.
	//go:embed previousproblems.user.txt
	PreviousProblemsUser string
)
