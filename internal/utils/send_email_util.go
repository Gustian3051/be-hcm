package utils

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"humadify/config"
	"humadify/internal/models"

	"github.com/redis/go-redis/v9"
)

const otpTTL = 10 * time.Minute

func SendEmail(to, subject, body string) error {
	if _, err := mail.ParseAddress(to); err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}
	if strings.ContainsAny(subject, "\r\n") {
		return errors.New("email subject contains invalid characters")
	}

	host := config.Cfg.SMTPHost
	port := config.Cfg.SMTPPort
	user := config.Cfg.SMTPUser
	pass := config.Cfg.SMTPPass
	if host == "" || port == "" || user == "" || pass == "" {
		return errors.New("SMTP configuration is missing")
	}

	message := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		user,
		to,
		subject,
		body,
	)
	address := host + ":" + port
	if err := smtp.SendMail(address, smtp.PlainAuth("", user, pass, host), user, []string{to}, []byte(message)); err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	return nil
}

func GenerateEmployeeEmail(fullName, email, password string) string {
	return fmt.Sprintf(
		"<p>Hello %s,</p><p>Akun Anda telah dibuat.</p><p>Email: <strong>%s</strong><br>Password sementara: <strong>%s</strong></p><p>Silakan login dan segera ubah password Anda.</p><p>Terima kasih.</p>",
		template.HTMLEscapeString(fullName),
		template.HTMLEscapeString(email),
		template.HTMLEscapeString(password),
	)
}

func GenerateOTP(length int) (string, error) {
	if length < 4 || length > 10 {
		return "", errors.New("OTP length must be between 4 and 10 digits")
	}

	const digits = "0123456789"
	otp := make([]byte, length)
	for index := range otp {
		number, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", fmt.Errorf("generate OTP digit: %w", err)
		}
		otp[index] = digits[number.Int64()]
	}
	return string(otp), nil
}

// SendOTPToEmail generates and sends an authentication OTP. Persistence is
// deliberately handled by the caller so this function has no Redis/global state.
func SendOTPToEmail(email string) (string, error) {
	otp, err := GenerateOTP(6)
	if err != nil {
		return "", err
	}

	tmpl, err := template.ParseFiles("internal/template/otp.html")
	if err != nil {
		return "", fmt.Errorf("parse OTP template: %w", err)
	}

	data := struct {
		OTP  string
		TTL  int
		Year int
	}{
		OTP:  otp,
		TTL:  int(otpTTL.Minutes()),
		Year: time.Now().Year(),
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return "", fmt.Errorf("render OTP template: %w", err)
	}
	if err := SendEmail(email, "Kode OTP Verifikasi Anda", body.String()); err != nil {
		return "", fmt.Errorf("send OTP email: %w", err)
	}
	return otp, nil
}

func SendResetPasswordOTP(ctx context.Context, client *redis.Client, email string) (string, error) {
	if client == nil {
		return "", errors.New("redis client is not initialized")
	}

	otp, err := GenerateOTP(6)
	if err != nil {
		return "", err
	}

	key := "otp:reset-password:" + strings.ToLower(strings.TrimSpace(email))
	if err := client.Set(ctx, key, otp, otpTTL).Err(); err != nil {
		return "", fmt.Errorf("store reset OTP: %w", err)
	}

	body := fmt.Sprintf(
		"<p>Kode OTP untuk reset password Anda: <strong>%s</strong></p><p>Kode berlaku selama %d menit.</p>",
		otp,
		int(otpTTL.Minutes()),
	)
	if err := SendEmail(email, "Reset Password OTP", body); err != nil {
		if deleteErr := client.Del(ctx, key).Err(); deleteErr != nil {
			return "", fmt.Errorf("send reset OTP email: %w (cleanup failed: %v)", err, deleteErr)
		}
		return "", fmt.Errorf("send reset OTP email: %w", err)
	}
	return otp, nil
}

func VerifyResetPasswordOTP(ctx context.Context, client *redis.Client, email, otp string) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}

	key := "otp:reset-password:" + strings.ToLower(strings.TrimSpace(email))
	stored, err := client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return errors.New("otp not found or expired")
	}
	if err != nil {
		return fmt.Errorf("read reset OTP: %w", err)
	}

	if len(stored) != len(otp) || subtle.ConstantTimeCompare([]byte(stored), []byte(otp)) != 1 {
		return errors.New("invalid otp")
	}
	if err := client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("delete verified OTP: %w", err)
	}
	return nil
}

func SendCompanyNotificationEmail(to string, company *models.CompanyProfile, availablePackages []models.Package) error {
	if to == "" {
		return errors.New("recipient email is empty")
	}

	var activeHistory *models.CompanyPackageHistory
	for index := range company.CompanyPackageHistory {
		if company.CompanyPackageHistory[index].IsActive {
			activeHistory = &company.CompanyPackageHistory[index]
			break
		}
	}

	trialEnd := "N/A"
	if activeHistory != nil && activeHistory.EndDate != nil {
		trialEnd = activeHistory.EndDate.Format("02 January 2006")
	}

	activePackageName := "Tidak ada"
	if company.CurrentPackage != nil {
		activePackageName = company.CurrentPackage.Name
	}

	data := struct {
		CompanyName       string
		ActivePackage     string
		TrialEnd          string
		AvailablePackages []models.Package
		Year              int
	}{
		CompanyName:       company.Name,
		ActivePackage:     activePackageName,
		TrialEnd:          trialEnd,
		AvailablePackages: availablePackages,
		Year:              time.Now().Year(),
	}

	tmpl, err := template.ParseFiles("internal/template/companyNotification.html")
	if err != nil {
		return fmt.Errorf("load company notification template: %w", err)
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return fmt.Errorf("render company notification template: %w", err)
	}

	subject := fmt.Sprintf("Perusahaan '%s' Berhasil Dibuat", company.Name)
	if err := SendEmail(to, subject, body.String()); err != nil {
		return fmt.Errorf("send company notification email: %w", err)
	}
	return nil
}
