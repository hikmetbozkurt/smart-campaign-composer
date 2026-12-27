package evaluation

import "time"

// Recorder counts what the LLM did. It is for one request at a time.
type Recorder struct {
	invalidAnswers int
	inputTokens    int64
	outputTokens   int64
}

// RecordInvalidAnswer implements composer.AnswerRecorder.
func (r *Recorder) RecordInvalidAnswer(string) { r.invalidAnswers++ }

// RecordAnswer implements claude.UsageRecorder.
func (r *Recorder) RecordAnswer(_ string, _ time.Duration, inputTokens, outputTokens int64) {
	r.inputTokens += inputTokens
	r.outputTokens += outputTokens
}

// RecordFailure implements claude.UsageRecorder. The result of the case already shows a failure.
func (r *Recorder) RecordFailure(string, time.Duration) {}
