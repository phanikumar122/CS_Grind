package email

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

const (
	// DefaultSMTPHost is Gmail's SMTP submission host.
	DefaultSMTPHost = "smtp.gmail.com"
	// DefaultSMTPPort is the STARTTLS submission port.
	DefaultSMTPPort = 587
	// DefaultSMTPTimeout bounds dialing and the SMTP exchange.
	DefaultSMTPTimeout = 20 * time.Second
)

// SMTPConfig configures an SMTPClient.
type SMTPConfig struct {
	Host      string
	Port      int
	Username  string
	Password  string
	TLSConfig *tls.Config
	Timeout   time.Duration
}

// SMTPClient sends transactional email over SMTP with mandatory TLS
// (STARTTLS on port 587 / non-465 ports, implicit TLS on port 465).
type SMTPClient struct {
	host      string
	port      int
	username  string
	password  string
	tlsConfig *tls.Config
	timeout   time.Duration
}

// NewSMTPClient creates an SMTPClient with safe defaults.
func NewSMTPClient(cfg SMTPConfig) *SMTPClient {
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		host = DefaultSMTPHost
	}
	port := cfg.Port
	if port <= 0 {
		port = DefaultSMTPPort
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultSMTPTimeout
	}
	return &SMTPClient{
		host:      host,
		port:      port,
		username:  strings.TrimSpace(cfg.Username),
		password:  strings.TrimSpace(cfg.Password),
		tlsConfig: cfg.TLSConfig,
		timeout:   timeout,
	}
}

// Send delivers a message over TLS-protected SMTP and returns the generated Message-ID.
// The SMTP password is never included in errors or logs.
func (c *SMTPClient) Send(ctx context.Context, msg Message) (string, error) {
	if c.username == "" || c.password == "" {
		return "", errors.New("smtp credentials are not configured")
	}
	if strings.TrimSpace(msg.To) == "" {
		return "", errors.New("recipient is required")
	}
	if err := rejectHeaderInjection(msg.From, msg.To, msg.Subject, msg.IdempotencyKey); err != nil {
		return "", &SendError{Retryable: false, Message: err.Error()}
	}

	fromStr := strings.TrimSpace(msg.From)
	if fromStr == "" {
		fromStr = c.username
	}
	fromAddr, err := mail.ParseAddress(fromStr)
	if err != nil {
		return "", &SendError{Retryable: false, Message: "invalid sender address"}
	}
	toAddr, err := mail.ParseAddress(strings.TrimSpace(msg.To))
	if err != nil {
		return "", &SendError{Retryable: false, Message: "invalid recipient address"}
	}

	messageID := buildMessageID(msg.IdempotencyKey, fromAddr.Address)
	raw, err := buildMIMEMessage(fromAddr, toAddr, msg.Subject, msg.Text, msg.HTML, messageID)
	if err != nil {
		return "", &SendError{Retryable: false, Message: truncate(err.Error())}
	}

	if err := c.deliver(ctx, fromAddr.Address, toAddr.Address, raw); err != nil {
		return "", c.classifyError(err)
	}
	return messageID, nil
}

func (c *SMTPClient) deliver(ctx context.Context, from, to string, raw []byte) error {
	sendCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	addr := net.JoinHostPort(c.host, fmt.Sprintf("%d", c.port))
	tlsCfg := c.clientTLSConfig()
	dialer := &net.Dialer{Timeout: c.timeout}

	var conn net.Conn
	var err error
	if c.port == 465 {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = tlsDialer.DialContext(sendCtx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(sendCtx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	if deadline, ok := sendCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, c.host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if c.port != 465 {
		ok, _ := client.Extension("STARTTLS")
		if !ok {
			return &SendError{Retryable: false, Message: "smtp server does not support STARTTLS"}
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return err
		}
	}

	if err := client.Auth(smtp.PlainAuth("", c.username, c.password, c.host)); err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(raw); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	// QUIT errors happen after the server already accepted DATA, so ignore them
	// to avoid triggering a duplicate resend.
	_ = client.Quit()
	return nil
}

func (c *SMTPClient) clientTLSConfig() *tls.Config {
	var cfg *tls.Config
	if c.tlsConfig != nil {
		cfg = c.tlsConfig.Clone()
	} else {
		cfg = &tls.Config{}
	}
	if cfg.ServerName == "" {
		cfg.ServerName = c.host
	}
	if cfg.MinVersion < tls.VersionTLS12 {
		cfg.MinVersion = tls.VersionTLS12
	}
	return cfg
}

func (c *SMTPClient) classifyError(err error) error {
	var sendErr *SendError
	if errors.As(err, &sendErr) {
		sendErr.Message = c.scrub(sendErr.Message)
		return sendErr
	}
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		retryable := protoErr.Code >= 400 && protoErr.Code < 500
		return &SendError{
			StatusCode: protoErr.Code,
			Retryable:  retryable,
			Message:    truncate(fmt.Sprintf("SMTP %d: %s", protoErr.Code, c.scrub(protoErr.Msg))),
		}
	}
	return &SendError{
		Retryable: true,
		Message:   truncate(c.scrub(err.Error())),
	}
}

func (c *SMTPClient) scrub(s string) string {
	if c.password != "" {
		s = strings.ReplaceAll(s, c.password, "[redacted]")
	}
	return s
}

func rejectHeaderInjection(values ...string) error {
	for _, v := range values {
		if strings.ContainsAny(v, "\r\n") {
			return errors.New("email header must not contain CR or LF")
		}
	}
	return nil
}

func buildMessageID(idempotencyKey, fromAddr string) string {
	domain := "csgrind.local"
	if _, after, ok := strings.Cut(fromAddr, "@"); ok && after != "" {
		domain = sanitizeToken(after)
	}
	local := sanitizeToken(idempotencyKey)
	if local == "" {
		var buf [12]byte
		_, _ = rand.Read(buf[:])
		local = "msg-" + hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("<%s@%s>", local, domain)
}

func sanitizeToken(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), ".")
}

func buildMIMEMessage(from, to *mail.Address, subject, textBody, htmlBody, messageID string) ([]byte, error) {
	var buf bytes.Buffer
	writeHeader := func(key, value string) {
		fmt.Fprintf(&buf, "%s: %s\r\n", key, value)
	}
	writeHeader("From", from.String())
	writeHeader("To", to.String())
	writeHeader("Subject", mime.QEncoding.Encode("utf-8", subject))
	writeHeader("Date", time.Now().UTC().Format(time.RFC1123Z))
	writeHeader("Message-ID", messageID)
	writeHeader("MIME-Version", "1.0")

	switch {
	case textBody != "" && htmlBody != "":
		var randBytes [12]byte
		if _, err := rand.Read(randBytes[:]); err != nil {
			return nil, err
		}
		boundary := "csgrind_" + hex.EncodeToString(randBytes[:])
		writeHeader("Content-Type", fmt.Sprintf(`multipart/alternative; boundary="%s"`, boundary))
		buf.WriteString("\r\n")

		if err := writeQuotedPrintablePart(&buf, boundary, "text/plain", textBody); err != nil {
			return nil, err
		}
		if err := writeQuotedPrintablePart(&buf, boundary, "text/html", htmlBody); err != nil {
			return nil, err
		}
		fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	case htmlBody != "":
		writeHeader("Content-Type", `text/html; charset="utf-8"`)
		writeHeader("Content-Transfer-Encoding", "quoted-printable")
		buf.WriteString("\r\n")
		if err := writeQuotedPrintable(&buf, htmlBody); err != nil {
			return nil, err
		}
	default:
		writeHeader("Content-Type", `text/plain; charset="utf-8"`)
		writeHeader("Content-Transfer-Encoding", "quoted-printable")
		buf.WriteString("\r\n")
		if err := writeQuotedPrintable(&buf, textBody); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func writeQuotedPrintablePart(buf *bytes.Buffer, boundary, contentType, body string) error {
	fmt.Fprintf(buf, "--%s\r\n", boundary)
	fmt.Fprintf(buf, "Content-Type: %s; charset=\"utf-8\"\r\n", contentType)
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	if err := writeQuotedPrintable(buf, body); err != nil {
		return err
	}
	buf.WriteString("\r\n")
	return nil
}

func writeQuotedPrintable(buf *bytes.Buffer, body string) error {
	w := quotedprintable.NewWriter(buf)
	if _, err := w.Write([]byte(body)); err != nil {
		return err
	}
	return w.Close()
}
