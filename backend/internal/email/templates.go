package email

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	texttemplate "text/template"
)

// ReminderData is the data rendered into the daily reminder email.
type ReminderData struct {
	DisplayName  string
	DayNumber    int
	TotalDays    int
	DateLabel    string
	Quote        string
	QuoteAuthor  string
	DSAFocus     string
	CoreFocus    string
	DashboardURL string
	SettingsURL  string
}

const reminderHTMLTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>CS Grind Year</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f1ea;color:#1c1917;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="background-color:#f4f1ea;padding:24px 12px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;background-color:#ffffff;border-radius:14px;padding:28px;border:1px solid #e7e5e4;">
          <tr><td style="font-size:12px;letter-spacing:0.22em;font-weight:700;color:#b45309;text-transform:uppercase;">CS Grind Year</td></tr>
          <tr><td style="padding-top:14px;font-size:24px;line-height:1.25;font-weight:700;color:#1c1917;">Day {{.DayNumber}} of {{.TotalDays}}</td></tr>
          <tr><td style="padding-top:4px;font-size:14px;color:#78716c;">{{.DateLabel}} · Asia/Kolkata</td></tr>
          <tr><td style="padding-top:18px;font-size:16px;line-height:1.6;color:#44403c;">Hi {{.DisplayName}}, your grind for today is waiting.</td></tr>
          {{if .Quote}}
          <tr><td style="padding-top:18px;">
            <div style="border-left:3px solid #d97706;padding:6px 0 6px 14px;font-size:16px;line-height:1.55;color:#292524;font-style:italic;">“{{.Quote}}”{{if .QuoteAuthor}}<div style="margin-top:6px;font-size:13px;font-style:normal;color:#78716c;">— {{.QuoteAuthor}}</div>{{end}}</div>
          </td></tr>
          {{end}}
          <tr><td style="padding-top:22px;">
            <div style="border:1px solid #e7e5e4;border-radius:10px;padding:14px 16px;margin-bottom:10px;">
              <div style="font-size:11px;font-weight:700;letter-spacing:0.14em;color:#78716c;text-transform:uppercase;">Today's DSA</div>
              <div style="padding-top:4px;font-size:15px;line-height:1.45;color:#1c1917;">{{if .DSAFocus}}{{.DSAFocus}}{{else}}Your daily DSA grind — curriculum topics are not loaded yet.{{end}}</div>
            </div>
            <div style="border:1px solid #e7e5e4;border-radius:10px;padding:14px 16px;">
              <div style="font-size:11px;font-weight:700;letter-spacing:0.14em;color:#78716c;text-transform:uppercase;">Today's Core CS</div>
              <div style="padding-top:4px;font-size:15px;line-height:1.45;color:#1c1917;">{{if .CoreFocus}}{{.CoreFocus}}{{else}}Your daily Core CS grind — curriculum topics are not loaded yet.{{end}}</div>
            </div>
          </td></tr>
          <tr><td style="padding-top:24px;" align="center">
            <a href="{{.DashboardURL}}" style="display:inline-block;background-color:#1c1917;color:#ffffff;text-decoration:none;font-size:15px;font-weight:600;padding:12px 22px;border-radius:9px;">Open today's dashboard</a>
          </td></tr>
          <tr><td style="padding-top:22px;font-size:12px;line-height:1.6;color:#a8a29e;">You are receiving this because daily reminders are enabled in CS Grind Year. You can turn them off anytime in <a href="{{.SettingsURL}}" style="color:#78716c;">settings</a>.</td></tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>
`

const reminderTextTemplate = `CS Grind Year — Day {{.DayNumber}} of {{.TotalDays}}
{{.DateLabel}} (Asia/Kolkata)

Hi {{.DisplayName}}, your grind for today is waiting.
{{if .Quote}}
"{{.Quote}}"{{if .QuoteAuthor}} — {{.QuoteAuthor}}{{end}}
{{end}}
Today's DSA: {{if .DSAFocus}}{{.DSAFocus}}{{else}}Your daily DSA grind — curriculum topics are not loaded yet.{{end}}
Today's Core CS: {{if .CoreFocus}}{{.CoreFocus}}{{else}}Your daily Core CS grind — curriculum topics are not loaded yet.{{end}}

Open your dashboard: {{.DashboardURL}}

You are receiving this because daily reminders are enabled in CS Grind Year.
Manage reminders: {{.SettingsURL}}
`

var (
	parsedReminderHTML = htmltemplate.Must(htmltemplate.New("reminder_html").Parse(reminderHTMLTemplate))
	parsedReminderText = texttemplate.Must(texttemplate.New("reminder_text").Parse(reminderTextTemplate))
)

// RenderReminder renders the daily reminder subject, HTML body, and text body.
func RenderReminder(data ReminderData) (subject, htmlBody, textBody string, err error) {
	if data.TotalDays <= 0 {
		data.TotalDays = 365
	}
	if data.DayNumber < 1 {
		return "", "", "", fmt.Errorf("reminder day number must be positive, got %d", data.DayNumber)
	}
	subject = fmt.Sprintf("Day %d of %d — keep your streak alive", data.DayNumber, data.TotalDays)

	var htmlBuf bytes.Buffer
	if err := parsedReminderHTML.Execute(&htmlBuf, data); err != nil {
		return "", "", "", fmt.Errorf("render reminder HTML: %w", err)
	}
	var textBuf bytes.Buffer
	if err := parsedReminderText.Execute(&textBuf, data); err != nil {
		return "", "", "", fmt.Errorf("render reminder text: %w", err)
	}
	return subject, htmlBuf.String(), textBuf.String(), nil
}

// FormatReminderDate renders the IST date used in reminder emails.
func FormatReminderDate(dayNumber int, dateLabel string) string {
	return fmt.Sprintf("Day %d — %s", dayNumber, dateLabel)
}
