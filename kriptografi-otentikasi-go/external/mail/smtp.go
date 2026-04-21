package mail

import (
	"fmt"
	"net/smtp"

	"github.com/ajiistwn/kriptografi-otentikasi-go/config"
)

type Mailer struct {
	cfg config.EmailConfig
}

func NewMailer(cfg config.EmailConfig) *Mailer {
	return &Mailer{cfg: cfg}
}

type ContentType string

const (
	ContentTypeText ContentType = "text/plain"
	ContentTypeHTML ContentType = "text/html"
)

func (m *Mailer) Send(
	to string,
	subject string,
	body string,
	contentType ContentType,
) error {

	auth := smtp.PlainAuth(
		"",
		m.cfg.Username,
		m.cfg.Password,
		m.cfg.Host,
	)

	msg := []byte(
		"From: " + m.cfg.From + "\r\n" +
			"To: " + to + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: " + string(contentType) + "; charset=\"UTF-8\"\r\n\r\n" +
			body,
	)

	addr := fmt.Sprintf("%s:%s", m.cfg.Host, m.cfg.Port)
	return smtp.SendMail(addr, auth, m.cfg.From, []string{to}, msg)
}
