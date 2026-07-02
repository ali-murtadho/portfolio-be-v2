package notify

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
)

// Notifier is the Contact_Notifier abstraction. Implementations attempt to send
// an admin email notification for a persisted Message. The send is best-effort:
// the service layer invokes Notify after the Message is committed and treats any
// returned error as a notification failure to record, never failing the request
// (Req 12.4, 12.5).
//
// The interface is intentionally narrow so it can be replaced with a spy in
// tests.
type Notifier interface {
	// Notify attempts to send an admin notification for the given Message,
	// returning a non-nil error when the notification could not be sent.
	Notify(ctx context.Context, msg domain.Message) error
}

// SMTPConfig holds the transport settings the SMTPNotifier needs to connect to
// the SMTP server and address the notification. It mirrors the SMTP fields of
// config.Config.
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	// AdminEmail is the destination address for new-message notifications
	// (ADMIN_NOTIFY_EMAIL).
	AdminEmail string
}

// SMTPNotifier is the SMTP-backed Contact_Notifier. It sends a plain-text email
// to the configured admin address using Go's standard net/smtp (Req 12.4).
type SMTPNotifier struct {
	cfg      SMTPConfig
	sendMail sendMailFunc
}

// sendMailFunc matches the signature of smtp.SendMail. It is a field so tests
// can substitute the transport without a live SMTP server.
type sendMailFunc func(addr string, a smtp.Auth, from string, to []string, msg []byte) error

// NewSMTPNotifier constructs an SMTPNotifier from the given SMTP configuration.
func NewSMTPNotifier(cfg SMTPConfig) *SMTPNotifier {
	return &SMTPNotifier{cfg: cfg, sendMail: smtp.SendMail}
}

// Notify sends a notification email describing the submitted Message to the
// configured admin address. PLAIN auth is used only when a username is
// configured (Req 12.4).
func (n *SMTPNotifier) Notify(_ context.Context, msg domain.Message) error {
	addr := fmt.Sprintf("%s:%d", n.cfg.Host, n.cfg.Port)

	var auth smtp.Auth
	if n.cfg.Username != "" {
		auth = smtp.PlainAuth("", n.cfg.Username, n.cfg.Password, n.cfg.Host)
	}

	body := n.buildMessage(msg)
	return n.sendMail(addr, auth, n.cfg.From, []string{n.cfg.AdminEmail}, body)
}

// buildMessage constructs a simple RFC 5322 message carrying the sender name,
// email, and body in the content.
func (n *SMTPNotifier) buildMessage(msg domain.Message) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", n.cfg.From)
	fmt.Fprintf(&b, "To: %s\r\n", n.cfg.AdminEmail)
	fmt.Fprintf(&b, "Subject: New contact message from %s\r\n", msg.SenderName)
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	b.WriteString("\r\n")
	fmt.Fprintf(&b, "Name: %s\r\n", msg.SenderName)
	fmt.Fprintf(&b, "Email: %s\r\n", msg.SenderEmail)
	b.WriteString("\r\n")
	b.WriteString(msg.Body)
	b.WriteString("\r\n")
	return []byte(b.String())
}

// Compile-time assertion that SMTPNotifier satisfies Notifier.
var _ Notifier = (*SMTPNotifier)(nil)
