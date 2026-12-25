package mailer

import (
	"cmp"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"
)

func Local() bool { return os.Getenv("SMTP_HOST") == "" }

func SendReset(to, token string) error {
	appURL := strings.TrimRight(cmp.Or(os.Getenv("APP_URL"), "http://localhost:5173"), "/")
	link := appURL + "/reset-password#token=" + token
	text := "Ссылка для смены пароля действует 15 минут.\r\n\r\n" + link + "\r\n"
	if Local() {
		const dir = ".local/outbox"
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		f, err := os.CreateTemp(dir, "reset-*.txt")
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(f, "To: %s\r\n\r\n%s", to, text); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}

	host := os.Getenv("SMTP_HOST")
	port := cmp.Or(os.Getenv("SMTP_PORT"), "587")
	user := os.Getenv("SMTP_USER")
	from := cmp.Or(os.Getenv("SMTP_FROM"), user)
	config := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	if port == "465" {
		conn = tls.Client(conn, config)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if port != "465" {
		if err := client.StartTLS(config); err != nil {
			return err
		}
	}
	if user != "" {
		if err := client.Auth(smtp.PlainAuth("", user, os.Getenv("SMTP_PASSWORD"), host)); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: Password reset\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s", from, to, text)
	if err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
