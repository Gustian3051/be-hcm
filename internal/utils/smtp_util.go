package utils

import (
	"crypto/tls"
	"net"
	"net/smtp"
	"time"
)

// smtpTimeout bounds a whole delivery; smtp.SendMail would wait forever.
var smtpTimeout = 15 * time.Second

func deliverMail(host, port, user, password, to string, message []byte) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), smtpTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(smtpTimeout)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if ok, _ := client.Extension("AUTH"); ok {
		// PlainAuth refuses to send the password over an unencrypted connection.
		if err := client.Auth(smtp.PlainAuth("", user, password, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(user); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(message); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
