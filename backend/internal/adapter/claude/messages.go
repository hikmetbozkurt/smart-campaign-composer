package claude

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/prompts"
)

const (
	citiesPlaceholder   = `["{cities}"]`
	promptVersionLength = 12
)

// tagEscaper keeps untrusted text inside its tag.
var tagEscaper = strings.NewReplacer("<", "&lt;", ">", "&gt;")

func (m *Model) newSegmentMessage(request composer.SegmentRequest) (anthropic.MessageNewParams, error) {
	citiesJSON, err := json.Marshal(request.Cities)
	if err != nil {
		return anthropic.MessageNewParams{}, fmt.Errorf("write the cities of the schema: %w", err)
	}
	schema := strings.Replace(prompts.SegmentSchema, citiesPlaceholder, string(citiesJSON), 1)
	userText := fill(prompts.SegmentUser, "{brief}", request.Brief)
	return m.newMessage(prompts.SegmentSystem, userText, request.PreviousProblems, schema, m.settings.SegmentEffort)
}

func (m *Model) newContentMessage(request composer.ContentRequest) (anthropic.MessageNewParams, error) {
	systemText := fill(prompts.ContentSystem,
		"{smsLimit}", strconv.Itoa(content.MaxSMSCharacters),
		"{subjectLimit}", strconv.Itoa(content.MaxEmailSubjectCharacters),
		"{emailBodyLimit}", strconv.Itoa(content.MaxEmailBodyCharacters))
	variables := make([]string, len(request.Variables))
	for i, length := range request.Variables {
		variables[i] = fmt.Sprintf("%s: longest value %d characters", length.Variable, length.Longest)
	}
	userText := fill(prompts.ContentUser, "{brief}", request.Brief, "{audience}", request.Segment.Describe(),
		"{variables}", strings.Join(variables, "\n"))
	return m.newMessage(systemText, userText, request.PreviousProblems, prompts.ContentSchema, m.settings.ContentEffort)
}

func (m *Model) newMessage(systemText, userText, previousProblems, schemaJSON, effort string) (anthropic.MessageNewParams, error) {
	schema, err := readSchema(schemaJSON)
	if err != nil {
		return anthropic.MessageNewParams{}, err
	}
	if previousProblems != "" {
		userText += fill(prompts.PreviousProblemsUser, "{previousProblems}", previousProblems)
	}
	return anthropic.MessageNewParams{
		Model:     m.settings.Model,
		MaxTokens: int64(m.settings.MaxTokens),
		System:    []anthropic.TextBlockParam{{Text: systemText}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(userText))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffort(effort),
			Format: anthropic.JSONOutputFormatParam{Schema: schema},
		},
	}, nil
}

// readSchema keeps the properties in the order of the file. Claude writes its answer in that order, and a Go map
// would sort them by name: "days" before "field" makes Claude choose a condition before it has named one.
func readSchema(schemaJSON string) (map[string]any, error) {
	var keywords map[string]json.RawMessage
	if err := json.Unmarshal([]byte(schemaJSON), &keywords); err != nil {
		return nil, fmt.Errorf("read the answer schema: %w", err)
	}
	schema := make(map[string]any, len(keywords))
	for keyword, value := range keywords {
		schema[keyword] = value
	}
	return schema, nil
}

// fill replaces placeholders with escaped values, in one pass: a brief that contains {audience} stays as it is.
func fill(template string, placeholdersAndValues ...string) string {
	for i := 1; i < len(placeholdersAndValues); i += 2 {
		placeholdersAndValues[i] = tagEscaper.Replace(placeholdersAndValues[i])
	}
	return strings.NewReplacer(placeholdersAndValues...).Replace(template)
}

// identifyPrompt names the instructions and the schema in the log, so that a change of quality can be traced to them.
func identifyPrompt(params anthropic.MessageNewParams) string {
	schemaJSON, err := json.Marshal(params.OutputConfig.Format)
	if err != nil {
		return ""
	}
	return hashText(params.System[0].Text + string(schemaJSON))[:promptVersionLength]
}
