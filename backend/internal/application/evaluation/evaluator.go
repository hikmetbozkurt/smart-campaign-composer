package evaluation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

// modelFailures belong to the result of a case. Every other error stops the eval.
var modelFailures = []error{composer.ErrModelRefused, composer.ErrModelUnavailable, composer.ErrModelOutputInvalid,
	composer.ErrModelKeyRejected, composer.ErrModelRequestRejected, composer.ErrModelLimitReached}

// Evaluator runs every case through the same steps as the marketer, up to the approval.
type Evaluator struct {
	service   *composer.Service
	audiences composer.AudienceStore
	recorder  *Recorder
	now       time.Time
}

// NewEvaluator creates an Evaluator. The generators of service must report to recorder and keep no answers.
// now must be the time that service uses, so that both audiences come from the same moment.
func NewEvaluator(service *composer.Service, audiences composer.AudienceStore, recorder *Recorder, now time.Time) *Evaluator {
	return &Evaluator{service: service, audiences: audiences, recorder: recorder, now: now}
}

// Run evaluates the cases one after the other. A failure of the LLM does not stop it.
func (e *Evaluator) Run(ctx context.Context, cases []Case) ([]Result, error) {
	cities, err := e.audiences.ListCities(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]Result, len(cases))
	for i, evalCase := range cases {
		if results[i], err = e.runCase(ctx, evalCase, cities); err != nil {
			return nil, fmt.Errorf("eval case %q: %w", evalCase.Name, err)
		}
	}
	return results, nil
}

func (e *Evaluator) runCase(ctx context.Context, evalCase Case, cities []string) (Result, error) {
	expected, err := e.createExpected(ctx, evalCase, cities)
	if err != nil {
		return Result{}, err
	}
	result := Result{Case: evalCase}
	draft, err := e.service.CreateCampaign(ctx, evalCase.Brief)
	if err != nil {
		return Result{}, err
	}
	invalidBefore := e.recorder.invalidAnswers
	generated, err := e.service.GenerateSegment(ctx, draft.ID, draft.Version)
	result.Segment.InvalidAnswers = e.recorder.invalidAnswers - invalidBefore
	if result.Segment.Failure, err = describeModelFailure(err); err != nil {
		return Result{}, err
	}
	result.Audience = compareAudiences(expected, generated)
	if rule := generated.Segment; rule != nil {
		result.Segment.Outcome = rule.Outcome()
		result.Segment.Description = rule.Describe()
		result.Segment.Question = rule.ClarificationQuestion()
		result.Segment.UnsupportedRequests = rule.UnsupportedRequests()
	}
	if evalCase.Content != nil {
		result.Content, err = e.runContent(ctx, evalCase, expected)
	}
	return result, err
}

func (e *Evaluator) createExpected(ctx context.Context, evalCase Case, cities []string) (campaign.Campaign, error) {
	rule, err := evalCase.buildExpectedRule(cities)
	if err != nil {
		return campaign.Campaign{}, err
	}
	draft, err := e.service.CreateCampaign(ctx, evalCase.Brief)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return e.audiences.SaveSegment(ctx, draft.ID, draft.Version, rule, e.now)
}

// runContent writes for the expected audience, so that a wrong segment does not spoil the measure of the texts.
func (e *Evaluator) runContent(ctx context.Context, evalCase Case, expected campaign.Campaign) (*ContentResult, error) {
	invalidBefore := e.recorder.invalidAnswers
	written, err := e.service.GenerateContent(ctx, expected.ID, expected.Version, silentListener{})
	result := &ContentResult{InvalidAnswers: e.recorder.invalidAnswers - invalidBefore}
	if result.Failure, err = describeModelFailure(err); err != nil || result.Failure != "" {
		return result, err
	}
	result.Texts = written.Content.Texts()
	result.Limits = written.Content.CheckLimits(written.Channels, written.Recipients)
	result.Warnings = written.Content.FindWarnings(evalCase.Brief, written.Channels)
	result.HasWrongLanguage = !evalCase.Content.Language.isUsedIn(result.Texts)
	if discount := evalCase.Content.Discount; discount != nil {
		// A person may get only one of the two messages.
		result.LacksDiscount = !discount.isIn(result.Texts.SMSBody) || !discount.isIn(result.Texts.EmailBody)
	}
	return result, nil
}

// describeModelFailure returns the kind of failure without its details, or the error itself when it is not from the LLM.
func describeModelFailure(err error) (string, error) {
	for _, failure := range modelFailures {
		if errors.Is(err, failure) {
			return failure.Error(), nil
		}
	}
	return "", err
}

// silentListener is for texts that nobody watches.
type silentListener struct{}

func (silentListener) AppendText(content.Field, string) {}

func (silentListener) Restart(int) {}

// NoAnswers implements composer.AnswerStore without keeping anything: a saved answer would not measure the LLM.
type NoAnswers struct{}

// FindAnswer implements composer.AnswerStore.
func (NoAnswers) FindAnswer(context.Context, string) ([]byte, error) { return nil, nil }

// SaveAnswer implements composer.AnswerStore.
func (NoAnswers) SaveAnswer(context.Context, string, []byte) error { return nil }
