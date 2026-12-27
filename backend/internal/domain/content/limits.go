package content

import (
	"slices"
	"unicode/utf8"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// LimitReport compares the personalized texts with the channel limits. A closed channel is nil.
type LimitReport struct {
	SMS          *LimitCheck `json:"sms,omitempty"`
	EmailSubject *LimitCheck `json:"emailSubject,omitempty"`
}

// LimitCheck is the result for one text over all of its recipients.
type LimitCheck struct {
	Limit     int `json:"limit"`
	Checked   int `json:"checked"`
	Exceeding int `json:"exceeding"`
	Longest   int `json:"longest"`
	// Excess is how many characters the longest text is over the limit, zero if it fits.
	Excess int `json:"excess"`
}

// CheckLimits personalizes the texts for every recipient, because one long name is enough to break a limit.
func (c Content) CheckLimits(channels []delivery.Channel, recipients []Recipient) LimitReport {
	var report LimitReport
	if slices.Contains(channels, delivery.ChannelSMS) {
		report.SMS = &LimitCheck{Limit: MaxSMSCharacters}
	}
	if slices.Contains(channels, delivery.ChannelEmail) {
		report.EmailSubject = &LimitCheck{Limit: MaxEmailSubjectCharacters}
	}
	for _, recipient := range recipients {
		personalized := c.Personalize(recipient)
		if report.SMS != nil && slices.Contains(recipient.Channels, delivery.ChannelSMS) {
			report.SMS.add(personalized.SMSBody)
		}
		if report.EmailSubject != nil && slices.Contains(recipient.Channels, delivery.ChannelEmail) {
			report.EmailSubject.add(personalized.EmailSubject)
		}
	}
	return report
}

// IsExceeded tells whether at least one recipient would get a text over a limit.
func (r LimitReport) IsExceeded() bool {
	return r.SMS != nil && r.SMS.Exceeding > 0 || r.EmailSubject != nil && r.EmailSubject.Exceeding > 0
}

func (l *LimitCheck) add(text string) {
	length := utf8.RuneCountInString(text)
	l.Checked++
	if length > l.Limit {
		l.Exceeding++
	}
	l.Longest = max(l.Longest, length)
	l.Excess = max(0, l.Longest-l.Limit)
}
