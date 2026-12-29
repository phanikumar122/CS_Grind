package email

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeSMTPServer struct {
	ln       net.Listener
	tlsCfg   *tls.Config
	implicit bool
	startTLS bool
	authErr  string
	dataErr  string

	mu       sync.Mutex
	mailFrom string
	rcptTo   string
	authOK   bool
	data     string
	sawTLS   bool
}

func newFakeSMTPServer(t *testing.T, implicit, startTLS bool, authErr, dataErr string) (*fakeSMTPServer, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
		MinVersion:   tls.VersionTLS12,
	}

	var ln net.Listener
	if implicit {
		ln, err = tls.Listen("tcp", "127.0.0.1:0", tlsCfg)
	} else {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s := &fakeSMTPServer{ln: ln, tlsCfg: tlsCfg, implicit: implicit, startTLS: startTLS, authErr: authErr, dataErr: dataErr}
	go s.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return s, pool
}

func (s *fakeSMTPServer) port(t *testing.T) int {
	t.Helper()
	_, p, err := net.SplitHostPort(s.ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	n, err := strconv.Atoi(p)
	if err != nil {
		t.Fatalf("atoi port: %v", err)
	}
	return n
}

func (s *fakeSMTPServer) serve() {
	conn, err := s.ln.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	if s.implicit {
		s.mu.Lock()
		s.sawTLS = true
		s.mu.Unlock()
	}

	r := bufio.NewReader(conn)
	write := func(line string) { _, _ = fmt.Fprintf(conn, "%s\r\n", line) }
	write("220 127.0.0.1 ESMTP fake")

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "EHLO "):
			write("250-127.0.0.1")
			if !s.implicit && s.startTLS && !s.sawTLS {
				write("250-STARTTLS")
			}
			write("250 AUTH PLAIN")
		case upper == "STARTTLS":
			write("220 Ready to start TLS")
			tc := tls.Server(conn, s.tlsCfg)
			if err := tc.Handshake(); err != nil {
				return
			}
			conn = tc
			r = bufio.NewReader(conn)
			s.mu.Lock()
			s.sawTLS = true
			s.mu.Unlock()
		case strings.HasPrefix(upper, "AUTH PLAIN "):
			if s.authErr != "" {
				write(s.authErr)
				return
			}
			encoded := strings.TrimSpace(line[len("AUTH PLAIN "):])
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err == nil && string(decoded) == "\x00sender@gmail.com\x00super-secret-app-pass" {
				s.mu.Lock()
				s.authOK = true
				s.mu.Unlock()
				write("235 2.7.0 Accepted")
			} else {
				write("535 5.7.8 Bad credentials")
			}
		case strings.HasPrefix(upper, "MAIL FROM:"):
			s.mu.Lock()
			s.mailFrom = strings.TrimSpace(line[len("MAIL FROM:"):])
			s.mu.Unlock()
			write("250 OK")
		case strings.HasPrefix(upper, "RCPT TO:"):
			s.mu.Lock()
			s.rcptTo = strings.TrimSpace(line[len("RCPT TO:"):])
			s.mu.Unlock()
			write("250 OK")
		case upper == "DATA":
			write("354 End data with <CR><LF>.<CR><LF>")
			var body strings.Builder
			for {
				dl, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if dl == ".\r\n" || dl == ".\n" {
					break
				}
				body.WriteString(dl)
			}
			if s.dataErr != "" {
				write(s.dataErr)
				return
			}
			s.mu.Lock()
			s.data = body.String()
			s.mu.Unlock()
			write("250 OK queued")
		case upper == "QUIT":
			write("221 Bye")
			return
		default:
			write("502 Unrecognized command")
		}
	}
}

func TestSMTPClientSendSTARTTLSSuccess(t *testing.T) {
	t.Parallel()
	srv, pool := newFakeSMTPServer(t, false, true, "", "")
	client := NewSMTPClient(SMTPConfig{
		Host:      "127.0.0.1",
		Port:      srv.port(t),
		Username:  "sender@gmail.com",
		Password:  "super-secret-app-pass",
		TLSConfig: &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"},
	})

	msgID, err := client.Send(context.Background(), Message{
		From:           "CS Grind Year <sender@gmail.com>",
		To:             "user@example.com",
		Subject:        "Day 1 — Keep Grinding",
		Text:           "Plain body",
		HTML:           "<p>HTML body</p>",
		IdempotencyKey: "csgrind-daily-2027-01-01-abc",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if msgID != "<csgrind-daily-2027-01-01-abc@gmail.com>" {
		t.Fatalf("msgID = %q", msgID)
	}

	srv.mu.Lock()
	defer srv.mu.Unlock()
	if !srv.sawTLS || !srv.authOK {
		t.Fatalf("sawTLS=%v authOK=%v, want both true", srv.sawTLS, srv.authOK)
	}
	if srv.mailFrom != "<sender@gmail.com>" || srv.rcptTo != "<user@example.com>" {
		t.Fatalf("envelope from=%q to=%q", srv.mailFrom, srv.rcptTo)
	}
	for _, want := range []string{
		"From: \"CS Grind Year\" <sender@gmail.com>",
		"To: <user@example.com>",
		"Message-ID: <csgrind-daily-2027-01-01-abc@gmail.com>",
		"multipart/alternative",
		"Plain body",
		"<p>HTML body</p>",
	} {
		if !strings.Contains(srv.data, want) {
			t.Errorf("MIME data missing %q:\n%s", want, srv.data)
		}
	}
}

func TestSMTPClientRejectsMissingSTARTTLS(t *testing.T) {
	t.Parallel()
	srv, pool := newFakeSMTPServer(t, false, false, "", "")
	client := NewSMTPClient(SMTPConfig{
		Host:      "127.0.0.1",
		Port:      srv.port(t),
		Username:  "sender@gmail.com",
		Password:  "super-secret-app-pass",
		TLSConfig: &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"},
	})
	_, err := client.Send(context.Background(), Message{From: "sender@gmail.com", To: "u@example.com", Subject: "Hi", Text: "hi"})
	if err == nil {
		t.Fatal("expected error when STARTTLS is unavailable")
	}
	var sendErr *SendError
	if !errors.As(err, &sendErr) || sendErr.Retryable {
		t.Fatalf("got %T (%v), want non-retryable *SendError", err, err)
	}
	if strings.Contains(err.Error(), "super-secret-app-pass") {
		t.Fatalf("error leaked password: %v", err)
	}
}

func TestSMTPClientErrorClassificationAndSecretScrubbing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		authErr   string
		dataErr   string
		wantCode  int
		wantRetry bool
	}{
		{name: "auth rejected 535", authErr: "535 5.7.8 Bad credentials super-secret-app-pass", wantCode: 535, wantRetry: false},
		{name: "temp throttle 454", dataErr: "454 4.7.0 Too many login attempts", wantCode: 454, wantRetry: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv, pool := newFakeSMTPServer(t, false, true, tt.authErr, tt.dataErr)
			client := NewSMTPClient(SMTPConfig{
				Host:      "127.0.0.1",
				Port:      srv.port(t),
				Username:  "sender@gmail.com",
				Password:  "super-secret-app-pass",
				TLSConfig: &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"},
			})
			_, err := client.Send(context.Background(), Message{From: "sender@gmail.com", To: "u@example.com", Subject: "Hi", Text: "hi"})
			if err == nil {
				t.Fatal("expected error")
			}
			var sendErr *SendError
			if !errors.As(err, &sendErr) {
				t.Fatalf("got %T (%v), want *SendError", err, err)
			}
			if sendErr.StatusCode != tt.wantCode || sendErr.Retryable != tt.wantRetry {
				t.Fatalf("SendError = %+v, want code=%d retryable=%v", sendErr, tt.wantCode, tt.wantRetry)
			}
			if strings.Contains(err.Error(), "super-secret-app-pass") {
				t.Fatalf("error leaked password: %v", err)
			}
		})
	}
}

func TestSMTPClientRejectsHeaderInjectionAndMissingConfig(t *testing.T) {
	t.Parallel()
	if _, err := NewSMTPClient(SMTPConfig{}).Send(context.Background(), Message{To: "u@example.com"}); err == nil {
		t.Error("expected missing credentials error")
	}
	client := NewSMTPClient(SMTPConfig{Username: "a@gmail.com", Password: "pw"})
	if _, err := client.Send(context.Background(), Message{From: "a@gmail.com", To: "u@example.com", Subject: "hi\r\nBcc: evil@example.com"}); err == nil {
		t.Error("expected header injection rejection")
	}
}
