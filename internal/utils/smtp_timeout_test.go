package utils

import (
	"net"
	"testing"
	"time"

	"humadify/config"
)

func TestSendEmailTimesOutOnSilentServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = conn.Close() }) // never answers
		}
	}()

	previousConfig, previousTimeout := config.Cfg, smtpTimeout
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	config.Cfg.SMTPHost, config.Cfg.SMTPPort, config.Cfg.SMTPUser, config.Cfg.SMTPPass = host, port, "a@example.com", "x"
	smtpTimeout = 200 * time.Millisecond
	t.Cleanup(func() { config.Cfg, smtpTimeout = previousConfig, previousTimeout })

	done := make(chan error, 1)
	go func() { done <- SendEmail("b@example.com", "s", "b") }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected an error")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("SendEmail hangs")
	}
}
