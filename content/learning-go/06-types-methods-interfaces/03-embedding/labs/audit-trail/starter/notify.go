package lab

// Base met en forme et enregistre des notifications.
type Base struct {
	sent []string
}

// Format met en forme un message.
func (b *Base) Format(m string) string { return "[base] " + m }

// Notify met en forme puis enregistre le message.
func (b *Base) Notify(m string) { b.sent = append(b.sent, b.Format(m)) }

// Sent renvoie les messages enregistrés.
func (b *Base) Sent() []string { return b.sent }

// Slack est un notificateur au format Slack.
type Slack struct {
	Base
}

// Format met en forme un message pour Slack.
func (s *Slack) Format(m string) string { return ":rocket: " + m }

// NewSlack crée un notificateur Slack.
func NewSlack() *Slack {
	return &Slack{}
}
