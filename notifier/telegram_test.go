package notifier

import (
	"testing"
	"time"
)

func TestFormatDowntime(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{45 * time.Second, "45с"},
		{90 * time.Second, "1м 30с"},
		{12*time.Minute + 34*time.Second, "12м 34с"},
		{2 * time.Minute, "2м"},
		{2*time.Hour + 5*time.Minute, "2ч 05м"},
		{3 * time.Hour, "3ч"},
		{26*time.Hour + 3*time.Minute, "1д 2ч"},
		{500 * time.Millisecond, "1с"},
	}

	for _, tt := range tests {
		if got := formatDowntime(tt.duration); got != tt.expected {
			t.Errorf("formatDowntime(%s) = %q, expected %q", tt.duration, got, tt.expected)
		}
	}
}

func TestBuildAlertText(t *testing.T) {
	now := time.Date(2026, 12, 4, 11, 40, 0, 0, time.Local)
	got := buildAlertText("Веб-сервер", "10.0.0.5", 443, "connection refused", now)

	expected := "🔴 <b>Веб-сервер</b>\n" +
		"<code>10.0.0.5:443</code> · TCP\n" +
		"⚠️ connection refused\n" +
		"🕒 04.12 11:40"

	if got != expected {
		t.Fatalf("Unexpected alert text:\n%s\n\nExpected:\n%s", got, expected)
	}
}

func TestBuildRecoveryText(t *testing.T) {
	now := time.Date(2026, 12, 4, 11, 53, 0, 0, time.Local)
	got := buildRecoveryText("Веб-сервер", "10.0.0.5", 443, 12*time.Minute+34*time.Second, now)

	expected := "🟢 <b>Веб-сервер</b> — снова в строю\n" +
		"<code>10.0.0.5:443</code> · TCP\n" +
		"⏱ простой 12м 34с\n" +
		"🕒 04.12 11:53"

	if got != expected {
		t.Fatalf("Unexpected recovery text:\n%s\n\nExpected:\n%s", got, expected)
	}
}

func TestBuildTextWithoutCustomName(t *testing.T) {
	now := time.Date(2026, 12, 4, 11, 40, 0, 0, time.Local)
	got := buildAlertText("10.0.0.5:443", "10.0.0.5", 443, "timeout", now)

	expected := "🔴 <b>10.0.0.5:443</b> · TCP\n" +
		"⚠️ timeout\n" +
		"🕒 04.12 11:40"

	if got != expected {
		t.Fatalf("Unexpected alert text:\n%s\n\nExpected:\n%s", got, expected)
	}
}
