package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

type Config struct {
	ResendAPIKey string
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPass     string
	From         string
}

type Mailer struct {
	cfg        Config
	httpClient *http.Client
}

func New(cfg Config) *Mailer {
	return &Mailer{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (m *Mailer) IsConfigured() bool {
	if m.cfg.ResendAPIKey != "" && m.cfg.From != "" {
		return true
	}
	return m.cfg.SMTPHost != "" && m.cfg.SMTPPort != "" && m.cfg.SMTPUser != "" && m.cfg.SMTPPass != ""
}

func (m *Mailer) SendResetPassword(toEmail, resetLink string) error {
	subject := "รีเซ็ตรหัสผ่านของคุณ - Kindee Vocab"
	htmlBody := buildResetPasswordHTML(resetLink)

	if m.cfg.ResendAPIKey != "" {
		return m.sendViaResend(toEmail, subject, htmlBody)
	}
	return m.sendViaSMTP(toEmail, subject, htmlBody)
}

func (m *Mailer) sendViaResend(toEmail, subject, htmlBody string) error {
	from := m.cfg.From
	if from == "" {
		from = "Kindee Vocab <onboarding@resend.dev>"
	}

	payload := map[string]interface{}{
		"from":    from,
		"to":      []string{toEmail},
		"subject": subject,
		"html":    htmlBody,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.cfg.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("resend api error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (m *Mailer) sendViaSMTP(toEmail, subject, htmlBody string) error {
	fromHeader := m.cfg.From
	if fromHeader == "" {
		fromHeader = m.cfg.SMTPUser
	}

	// Extract bare email address for SMTP MAIL FROM envelope
	envelopeFrom := m.cfg.SMTPUser
	if idx1 := strings.Index(fromHeader, "<"); idx1 != -1 {
		if idx2 := strings.Index(fromHeader, ">"); idx2 > idx1 {
			envelopeFrom = strings.TrimSpace(fromHeader[idx1+1 : idx2])
		}
	}

	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", fromHeader),
		fmt.Sprintf("To: %s", toEmail),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=\"UTF-8\"",
		"",
		htmlBody,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%s", m.cfg.SMTPHost, m.cfg.SMTPPort)
	auth := smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)

	return smtp.SendMail(addr, auth, envelopeFrom, []string{toEmail}, []byte(msg))
}

func buildResetPasswordHTML(resetLink string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="th">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>รีเซ็ตรหัสผ่าน - Kindee Vocab</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
  <table width="100%%" cellpadding="0" cellspacing="0" style="padding:32px 16px;">
    <tr>
      <td align="center">
        <table width="100%%" cellpadding="0" cellspacing="0" style="max-width:520px;background:#ffffff;border-radius:16px;overflow:hidden;border:1px solid #e4e4e7;">
          <tr>
            <td style="padding:28px 32px;background:linear-gradient(135deg,#f59e0b,#ea580c);text-align:center;">
              <h1 style="margin:0;color:#ffffff;font-size:24px;font-weight:800;">Kindee Vocab</h1>
              <p style="margin:6px 0 0;color:#fef3c7;font-size:13px;">คำขอรีเซ็ตรหัสผ่าน / Password Reset</p>
            </td>
          </tr>
          <tr>
            <td style="padding:32px;">
              <p style="margin:0 0 16px;color:#18181b;font-size:16px;font-weight:600;">สวัสดีครับ,</p>
              <p style="margin:0 0 24px;color:#52525b;font-size:14px;line-height:1.6;">
                เราได้รับคำขอตั้งรหัสผ่านใหม่สำหรับบัญชี <strong>Kindee Vocab</strong> ของคุณ กดปุ่มด้านล่างเพื่อตั้งรหัสผ่านใหม่ได้เลยครับ:
              </p>
              <div style="text-align:center;margin:28px 0;">
                <a href="%s" style="display:inline-block;padding:14px 28px;background-color:#f59e0b;color:#ffffff;text-decoration:none;font-weight:700;font-size:15px;border-radius:9999px;">
                  ตั้งรหัสผ่านใหม่ (Reset Password)
                </a>
              </div>
              <p style="margin:24px 0 8px;color:#71717a;font-size:12px;line-height:1.5;">
                หากปุ่มด้านบนกดไม่ได้ สามารถคัดลอกลิงก์นี้ไปเปิดในเบราว์เซอร์ได้ครับ:
              </p>
              <p style="margin:0 0 24px;word-break:break-all;font-size:12px;color:#d97706;">%s</p>
              <hr style="border:none;border-top:1px solid #e4e4e7;margin:24px 0;" />
              <p style="margin:0;color:#a1a1aa;font-size:12px;line-height:1.5;">
                หากคุณไม่ได้เป็นผู้ส่งคำขอนี้ สามารถละเว้นอีเมลฉบับนี้ได้ทันที รหัสผ่านของคุณจะไม่ถูกเปลี่ยนแปลง
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, resetLink, resetLink)
}
