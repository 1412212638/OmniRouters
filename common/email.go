package common

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrEmailDeliveryUncertain means resending could generate a duplicate.
var ErrEmailDeliveryUncertain = errors.New("email provider did not confirm submission")

type smtpEmailConfig struct {
	server, account, from, token, name          string
	port                                        int
	implicitTLS, startTLS, insecure, forceLogin bool
}

// The caller holds OptionMapRWMutex while taking this snapshot.
func smtpEmailSettings() smtpEmailConfig {
	from := SMTPFrom
	if from == "" {
		from = SMTPAccount
	}
	return smtpEmailConfig{
		server: SMTPServer, port: SMTPPort, account: SMTPAccount, from: from, token: SMTPToken, name: SystemName,
		implicitTLS: SMTPSSLEnabled, startTLS: SMTPStartTLSEnabled, insecure: SMTPInsecureSkipVerify, forceLogin: SMTPForceAuthLogin,
	}
}

func generateMessageID(from string) (string, error) {
	_, domain, ok := strings.Cut(from, "@")
	if !ok || domain == "" {
		return "", fmt.Errorf("invalid SMTP account")
	}
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), GetRandomString(12), domain), nil
}

func shouldUseSMTPLoginAuth(server, account string) bool {
	return isOutlookServer(account) || slices.Contains(EmailLoginAuthServerList, server)
}

func newSMTPClient(ctx context.Context, addr string, config smtpEmailConfig) (*smtp.Client, func(), error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	closeConn := func() {
		stop()
		_ = conn.Close()
	}
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			closeConn()
			return nil, nil, err
		}
	}
	tlsConfig := &tls.Config{
		ServerName:         config.server,
		InsecureSkipVerify: config.insecure, // #nosec G402 -- admin-controlled SMTP compatibility option.
	}
	implicitTLS := config.implicitTLS || (config.port == 465 && !config.startTLS)
	var protocolConn net.Conn = conn
	if implicitTLS {
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			closeConn()
			return nil, nil, err
		}
		protocolConn = tlsConn
	}
	client, err := smtp.NewClient(protocolConn, config.server)
	if err != nil {
		closeConn()
		return nil, nil, err
	}
	if config.startTLS && !implicitTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			closeConn()
			return nil, nil, fmt.Errorf("SMTP server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			closeConn()
			return nil, nil, err
		}
	}
	return client, closeConn, nil
}

func (config smtpEmailConfig) auth() smtp.Auth {
	return &smtpAutoAuth{
		username: config.account, password: config.token, host: config.server,
		forceLogin: config.forceLogin, preferLogin: shouldUseSMTPLoginAuth(config.server, config.account),
	}
}

func SendEmail(subject string, receiver string, content string) error {
	return SendEmailContext(context.Background(), subject, receiver, content)
}

func SendEmailContext(ctx context.Context, subject, receiver, content string) error {
	OptionMapRWMutex.RLock()
	provider := Interface2String(OptionMap["EmailProvider"])
	resendKey := Interface2String(OptionMap["ResendApiKey"])
	resendFrom := Interface2String(OptionMap["ResendFrom"])
	config, systemName := smtpEmailSettings(), SystemName
	OptionMapRWMutex.RUnlock()
	switch provider {
	case "resend":
		return sendResendEmail(ctx, resendKey, resendFrom, systemName, subject, receiver, content)
	case "", "smtp":
		return config.send(ctx, subject, receiver, content)
	default:
		return fmt.Errorf("Email sending method must be SMTP or Resend")
	}
}

func (config smtpEmailConfig) send(ctx context.Context, subject, receiver, content string) error {
	if config.server == "" && config.account == "" {
		return fmt.Errorf("SMTP 服务器未配置")
	}
	id, err := generateMessageID(config.from)
	if err != nil {
		return err
	}
	to := strings.Split(receiver, ";")
	sender := (&mail.Address{Name: config.name, Address: config.from}).String()
	encodedSubject := fmt.Sprintf("=?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte(subject)))
	message := []byte(fmt.Sprintf("To: %s\r\nFrom: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: %s\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n",
		strings.Join(to, ", "), sender, encodedSubject, time.Now().Format(time.RFC1123Z), id, content))
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	addr := net.JoinHostPort(config.server, strconv.Itoa(config.port))
	client, closeConn, err := newSMTPClient(ctx, addr, config)
	if err != nil {
		return err
	}
	defer closeConn()
	if config.account != "" && config.token != "" {
		if err := client.Auth(config.auth()); err != nil {
			return err
		}
	}
	if err := client.Mail(config.from); err != nil {
		return err
	}
	for _, address := range to {
		if err := client.Rcpt(address); err != nil {
			return err
		}
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := data.Write(message); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		var reply *textproto.Error
		if errors.As(err, &reply) && reply.Code >= 400 && reply.Code < 600 {
			return err
		}
		return ErrEmailDeliveryUncertain
	}
	// The final DATA reply acknowledges submission. QUIT only closes the session.
	_ = client.Quit()
	return nil
}
