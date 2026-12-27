package delivery

// Message is the final text for one person on one channel.
type Message struct {
	UserID  int64
	Channel Channel
	// Subject is empty for a channel without a subject.
	Subject string
	Body    string
}
