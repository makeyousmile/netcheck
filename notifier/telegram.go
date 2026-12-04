package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"
)

type Notifier interface {
	SendAlert(name, host string, port int, lastError string, duration time.Duration) error
	SendRecovery(name, host string, port int, downtime time.Duration) error
	SendTest(token, chatID string) error
}

type TelegramNotifier struct {
	tokenGetter  func() string
	chatIDGetter func() string
	client       *http.Client
}

func NewTelegramNotifier(tokenGetter, chatIDGetter func() string) *TelegramNotifier {
	return &TelegramNotifier{
		tokenGetter:  tokenGetter,
		chatIDGetter: chatIDGetter,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type telegramPayload struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

type telegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

func (t *TelegramNotifier) send(token, chatID, text string) error {
	token = strings.TrimSpace(token)
	chatID = strings.TrimSpace(chatID)

	if token == "" || chatID == "" {
		return fmt.Errorf("telegram token or chat ID is empty")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	payload := telegramPayload{
		ChatID:    chatID,
		Text:      text,
		ParseMode: "HTML",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := t.client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to send telegram request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read telegram response: %w", err)
	}

	var tgResp telegramResponse
	if err := json.Unmarshal(respBytes, &tgResp); err != nil {
		return fmt.Errorf("failed to parse telegram response: %s", string(respBytes))
	}

	if !tgResp.OK {
		return fmt.Errorf("telegram API error: %s", tgResp.Description)
	}

	return nil
}

const telegramTimeFormat = "02.01 15:04"

// targetDisplay returns the title to show in a message, plus the address and
// protocol label. When the target has no custom name (or it just repeats the
// address), the title is empty and only the address is rendered.
func targetDisplay(name, host string, port int) (title, addr, proto string) {
	if port > 0 {
		addr = fmt.Sprintf("%s:%d", host, port)
		proto = "TCP"
	} else {
		addr = host
		proto = "ICMP"
	}

	title = strings.TrimSpace(name)
	if title == addr {
		title = ""
	}
	return title, addr, proto
}

func targetHeader(icon, title, addr, proto, suffix string) string {
	var b strings.Builder

	if title != "" {
		b.WriteString(fmt.Sprintf("%s <b>%s</b>", icon, html.EscapeString(title)))
		if suffix != "" {
			b.WriteString(" ")
			b.WriteString(suffix)
		}
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("<code>%s</code> · %s\n", html.EscapeString(addr), proto))
	} else {
		b.WriteString(fmt.Sprintf("%s <b>%s</b> · %s", icon, html.EscapeString(addr), proto))
		if suffix != "" {
			b.WriteString(" ")
			b.WriteString(suffix)
		}
		b.WriteString("\n")
	}

	return b.String()
}

// formatDowntime renders a duration compactly in Russian, e.g. "12м 34с".
func formatDowntime(d time.Duration) string {
	if d < time.Second {
		d = time.Second
	}
	d = d.Round(time.Second)

	total := int64(d / time.Second)
	days := total / 86400
	hours := (total % 86400) / 3600
	mins := (total % 3600) / 60
	secs := total % 60

	switch {
	case days > 0:
		if hours > 0 {
			return fmt.Sprintf("%dд %dч", days, hours)
		}
		return fmt.Sprintf("%dд", days)
	case hours > 0:
		if mins > 0 {
			return fmt.Sprintf("%dч %02dм", hours, mins)
		}
		return fmt.Sprintf("%dч", hours)
	case mins > 0:
		if secs > 0 {
			return fmt.Sprintf("%dм %02dс", mins, secs)
		}
		return fmt.Sprintf("%dм", mins)
	default:
		return fmt.Sprintf("%dс", secs)
	}
}

func buildAlertText(name, host string, port int, lastError string, now time.Time) string {
	title, addr, proto := targetDisplay(name, host, port)

	var b strings.Builder
	b.WriteString(targetHeader("🔴", title, addr, proto, ""))
	b.WriteString(fmt.Sprintf("⚠️ %s\n", html.EscapeString(lastError)))
	b.WriteString(fmt.Sprintf("🕒 %s", now.Format(telegramTimeFormat)))
	return b.String()
}

func buildRecoveryText(name, host string, port int, downtime time.Duration, now time.Time) string {
	title, addr, proto := targetDisplay(name, host, port)

	var b strings.Builder
	b.WriteString(targetHeader("🟢", title, addr, proto, "— снова в строю"))
	if downtime > 0 {
		b.WriteString(fmt.Sprintf("⏱ простой %s\n", formatDowntime(downtime)))
	}
	b.WriteString(fmt.Sprintf("🕒 %s", now.Format(telegramTimeFormat)))
	return b.String()
}

func (t *TelegramNotifier) SendAlert(name, host string, port int, lastError string, duration time.Duration) error {
	text := buildAlertText(name, host, port, lastError, time.Now())
	return t.send(t.tokenGetter(), t.chatIDGetter(), text)
}

func (t *TelegramNotifier) SendRecovery(name, host string, port int, downtime time.Duration) error {
	text := buildRecoveryText(name, host, port, downtime, time.Now())
	return t.send(t.tokenGetter(), t.chatIDGetter(), text)
}

func (t *TelegramNotifier) SendTest(token, chatID string) error {
	text := fmt.Sprintf(
		"🔔 <b>Тестовое уведомление NetCheck</b>\n"+
			"Интеграция с Telegram настроена успешно\n"+
			"🕒 %s",
		time.Now().Format(telegramTimeFormat),
	)
	return t.send(token, chatID, text)
}
