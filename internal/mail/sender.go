package mail

import (
	"fmt"
	"net/smtp"
	"strings"
)

type Sender interface {
	SendEmail(
		subject string,
		content string,
		to []string,
		cc []string,
		bcc []string,
		attachFiles []string,
	) error
}

type SMTPSender struct {
	name             string
	fromAddress      string
	password         string
	host             string
	port             int
	insecureSkipAuth bool
}

func NewSMTPSender(name, fromAddress, password, host string, port int, insecureSkipAuth bool) *SMTPSender {
	return &SMTPSender{
		name:             name,
		fromAddress:      fromAddress,
		password:         password,
		host:             host,
		port:             port,
		insecureSkipAuth: insecureSkipAuth,
	}
}

func (s *SMTPSender) SendEmail(
	subject string,
	content string,
	to []string,
	cc []string,
	bcc []string,
	attachFiles []string,
) error {
	_ = attachFiles // Attachments are deferred until MIME multipart templates are needed.

	recipients := make([]string, 0, len(to)+len(cc)+len(bcc))
	recipients = append(recipients, to...)
	recipients = append(recipients, cc...)
	recipients = append(recipients, bcc...)
	if len(recipients) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}

	headers := []string{
		fmt.Sprintf("From: %s <%s>", s.name, s.fromAddress),
		"To: " + strings.Join(to, ", "),
	}
	if len(cc) > 0 {
		headers = append(headers, "Cc: "+strings.Join(cc, ", "))
	}
	headers = append(
		headers,
		"Subject: "+subject,
		"MIME-Version: 1.0",
		`Content-Type: text/html; charset="UTF-8"`,
	)
	msg := []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + content + "\r\n")

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	var auth smtp.Auth
	if !s.insecureSkipAuth && s.password != "" {
		auth = smtp.PlainAuth("", s.fromAddress, s.password, s.host)
	}
	if err := smtp.SendMail(addr, auth, s.fromAddress, recipients, msg); err != nil {
		return fmt.Errorf("send mail via %s: %w", addr, err)
	}
	return nil
}
