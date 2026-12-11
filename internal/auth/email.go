package auth

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type EmailSender interface {
	SendAccountLink(context.Context, string, string, string, time.Duration) error
}

type SMTPConfig struct {
	Host     string
	Port     int
	From     mail.Address
	Username string
	Password string
	Origin   *url.URL
}

type SMTPMailer struct {
	config SMTPConfig
}

func SMTPConfigFromEnv(origin string) (*SMTPConfig, error) {
	host, portValue := strings.TrimSpace(os.Getenv("SMTP_HOST")), strings.TrimSpace(os.Getenv("SMTP_PORT"))
	fromValue := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	username, password := os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD")
	if host == "" && fromValue == "" && username == "" && password == "" {
		return nil, nil
	}
	if host == "" || portValue == "" || fromValue == "" || (username == "") != (password == "") {
		return nil, errors.New("SMTP_HOST, SMTP_PORT e SMTP_FROM são obrigatórios; SMTP_USERNAME e SMTP_PASSWORD devem ser informados juntos")
	}
	port, err := strconv.Atoi(portValue)
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("SMTP_PORT inválido")
	}
	from, err := mail.ParseAddress(fromValue)
	if err != nil || from.Address == "" {
		return nil, errors.New("SMTP_FROM inválido")
	}
	parsedOrigin, err := url.ParseRequestURI(origin)
	if err != nil || parsedOrigin.Host == "" || (parsedOrigin.Scheme != "https" && parsedOrigin.Scheme != "http") {
		return nil, errors.New("PUBLIC_ORIGIN inválida para links de conta")
	}
	return &SMTPConfig{Host: host, Port: port, From: *from, Username: username, Password: password, Origin: parsedOrigin}, nil
}

func NewSMTPMailer(config SMTPConfig) *SMTPMailer {
	return &SMTPMailer{config: config}
}

func (m *SMTPMailer) SendAccountLink(ctx context.Context, recipient, path, token string, lifetime time.Duration) error {
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient {
		return errors.New("invalid email recipient")
	}
	link := *m.config.Origin
	link.Path = path
	query := link.Query()
	query.Set("token", token)
	link.RawQuery = query.Encode()
	subject := "Link seguro para sua conta Pure ERP"
	body := fmt.Sprintf("\nUse o link de uso único abaixo para continuar. Ele expira em %s.\n\n%s\n\nSe você não pediu esta mensagem, ignore-a.\n", humanLifetime(lifetime), link.String())
	message := "From: " + m.config.From.String() + "\r\n" +
		"To: " + address.String() + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject) + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: 8bit\r\n\r\n" + body
	return m.send(ctx, address.Address, []byte(message))
}

func humanLifetime(lifetime time.Duration) string {
	if lifetime%time.Hour == 0 {
		return strconv.Itoa(int(lifetime/time.Hour)) + " hora(s)"
	}
	return strconv.Itoa(int(lifetime/time.Minute)) + " minuto(s)"
}

func (m *SMTPMailer) send(ctx context.Context, recipient string, message []byte) error {
	address := net.JoinHostPort(m.config.Host, strconv.Itoa(m.config.Port))
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect to smtp server: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, m.config.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); !ok {
		return errors.New("smtp server does not support required STARTTLS")
	}
	if err := client.StartTLS(&tls.Config{ServerName: m.config.Host, MinVersion: tls.VersionTLS12}); err != nil {
		return fmt.Errorf("start smtp tls: %w", err)
	}
	if m.config.Username != "" {
		if ok, _ := client.Extension("AUTH"); !ok {
			return errors.New("smtp server does not support authentication")
		}
		if err := client.Auth(smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)); err != nil {
			return fmt.Errorf("authenticate smtp client: %w", err)
		}
	}
	if err := client.Mail(m.config.From.Address); err != nil {
		return err
	}
	if err := client.Rcpt(recipient); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := io.WriteString(writer, string(message)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
