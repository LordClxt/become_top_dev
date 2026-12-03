package lab

// Base met en forme et enregistre des notifications.
// Une Base zéro est utilisable : elle met en forme avec Format.
type Base struct {
	sent   []string
	format func(string) string // fourni par le type qui embarque Base
}

// Format met en forme un message.
func (b *Base) Format(m string) string { return "[base] " + m }

// Notify met en forme puis enregistre le message.
func (b *Base) Notify(m string) {
	format := b.Format
	if b.format != nil {
		format = b.format
	}
	b.sent = append(b.sent, format(m))
}

// Sent renvoie les messages enregistrés.
func (b *Base) Sent() []string { return b.sent }

// Slack est un notificateur au format Slack.
type Slack struct {
	Base
}

// Format met en forme un message pour Slack.
func (s *Slack) Format(m string) string { return ":rocket: " + m }

// NewSlack crée un notificateur Slack : la base reçoit le format de Slack.
func NewSlack() *Slack {
	s := &Slack{}
	s.format = s.Format
	return s
}
