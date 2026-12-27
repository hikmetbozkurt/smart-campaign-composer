package composer

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

// partialContentReader collects a JSON answer and shows its texts before the JSON is complete.
type partialContentReader struct {
	listener ContentListener
	answer   []byte
	shown    map[content.Field]string
}

func newPartialContentReader(listener ContentListener) *partialContentReader {
	return &partialContentReader{listener: listener, shown: map[content.Field]string{}}
}

// read closes the unfinished JSON and reads it as a whole. An answer that stops inside a key or an
// escape sequence cannot be closed: its text waits for the next fragment.
// shortcut: every fragment reads the answer again, replace with a real tokenizer if texts grow beyond a few pages.
func (r *partialContentReader) read(fragment string) {
	r.answer = append(r.answer, fragment...)
	var current content.Texts
	if json.Unmarshal(r.answer, &current) != nil {
		current = content.Texts{}
		if json.Unmarshal([]byte(string(r.answer)+`"}`), &current) != nil {
			return
		}
	}
	for _, named := range current.List() {
		// Half of an emoji, or of a letter, is read as this character until the rest arrives.
		text := strings.TrimRight(named.Text, string(utf8.RuneError))
		// A repeated key can replace a text. The preview keeps the first one, the validated answer decides.
		if added, isLonger := strings.CutPrefix(text, r.shown[named.Field]); isLonger && added != "" {
			r.shown[named.Field] = text
			r.listener.AppendText(named.Field, added)
		}
	}
}
