package helpers

import (
	"crypto/tls"
	"fmt"
	"time"

	simpleMail "github.com/xhit/go-simple-mail/v2"
)

type EmailSender struct {
	server *simpleMail.SMTPServer
}

func NewEmailSender(consts Constants) *EmailSender {
	var server = simpleMail.NewSMTPClient()

	server.Host = consts.SMTP.Host
	server.Port = consts.SMTP.Port
	server.Username = consts.SMTP.Username
	server.Password = consts.SMTP.Password

	server.Encryption = simpleMail.EncryptionSSLTLS
	server.KeepAlive = false
	server.ConnectTimeout = 120 * time.Second
	server.SendTimeout = 10 * time.Second

	var emailSender = &EmailSender{
		server: server,
	}
	return emailSender
}

func (emailSender *EmailSender) SendEmail(addressee, subject, htmlBody string) error {
	emailSender.server.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	// SMTP client
	smtpClient, err := emailSender.server.Connect()

	if err != nil {
		fmt.Printf("Error to connect to smtp server: %v", err)
		return err
	}

	email := simpleMail.NewMSG()
	email.SetFrom("Artesanias Tlaxco <soporte@artesaniastlaxco.com>").
		AddTo(addressee).
		SetSubject(subject).
		//SetListUnsubscribe("<mailto:unsubscribe@example.com?subject=https://example.com/unsubscribe>")
		SetBody(simpleMail.TextHTML, htmlBody)
		//Attach(&mail.File{FilePath: "/path/to/image.png", Name:"Gopher.png", Inline: true})

	/* add dkim signature
	if privateKey != "" {
		options := dkim.NewSigOptions()
		options.PrivateKey = []byte(privateKey)
		options.Domain = "example.com"
		options.Selector = "default"
		options.SignatureExpireIn = 3600
		options.Headers = []string{"from", "date", "mime-version", "received", "received"}
		options.AddSignatureTimestamp = true
		options.Canonicalization = "relaxed/relaxed"

		email.SetDkim(options)
	}
	*/

	// always check error after send
	if email.Error != nil {
		return email.Error
	}

	// Call Send and pass the client
	err = email.Send(smtpClient)
	if err != nil {
		return err
	}

	return nil

}
