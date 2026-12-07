package mailer

import (
	"bytes"
	"context"
	"dankmuzikk/app/models"
	"dankmuzikk/config"
	"fmt"
	"net/smtp"

	_ "github.com/a-h/templ"
)

type SmtpMailer struct {
}

func New() *SmtpMailer {
	return &SmtpMailer{}
}

func (m *SmtpMailer) SendOtpEmail(profile models.Profile, code string) error {
	buf := bytes.NewBuffer([]byte{})
	err := otpEmail(profile.Name, code).Render(context.Background(), buf)
	if err != nil {
		return err
	}

	return m.sendEmail("DankMuzikk Email Verification", profile.Account.Email, "Email verification", buf.String())
}

func (m *SmtpMailer) sendEmail(senderName, receiverEmail, subject, content string) error {
	// Every single header line MUST end with CRLF windows garbage
	// https://datatracker.ietf.org/doc/html/rfc2045
	separator := "\r\n"

	fromHeader := fmt.Sprintf("From: \"%s\" <%s>\r\n", senderName, config.Env().Smtp.Username)
	toHeader := fmt.Sprintf("To: %s\r\n", receiverEmail)
	subjectHeader := fmt.Sprintf("Subject: %s\r\n", subject)

	mimeHeader := "MIME-Version: 1.0\r\n"
	contentType := "Content-Type: text/html; charset=\"UTF-8\"\r\n"

	message := []byte(fromHeader + toHeader + subjectHeader + mimeHeader + contentType + separator + content)

	addr := config.Env().Smtp.Host + ":" + config.Env().Smtp.Port
	auth := smtp.PlainAuth("", config.Env().Smtp.Username, config.Env().Smtp.Password, config.Env().Smtp.Host)

	err := smtp.SendMail(addr, auth, config.Env().Smtp.Username, []string{receiverEmail}, message)
	if err != nil {
		return err
	}

	return nil
}
