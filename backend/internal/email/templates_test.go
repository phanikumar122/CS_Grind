package email

import (
	"strings"
	"testing"
)

func TestRenderReminder(t *testing.T) {
	t.Parallel()

	subject, html, text, err := RenderReminder(ReminderData{
		DisplayName:  `<script>alert("x")</script> Asha`,
		DayNumber:    73,
		DateLabel:    "Sun, 14 Mar 2027",
		Quote:        `Consistency > intensity & "luck"`,
		QuoteAuthor:  `A. Tester`,
		DSAFocus:     `Arrays — Traversal (Data Structures & Algorithms)`,
		CoreFocus:    `Processes — Scheduling (Operating Systems)`,
		DashboardURL: "https://grind.example.com/dashboard",
		SettingsURL:  "https://grind.example.com/settings",
	})
	if err != nil {
		t.Fatalf("RenderReminder() error = %v", err)
	}
	if subject != "Day 73 of 365 — keep your streak alive" {
		t.Errorf("subject = %q", subject)
	}
	if strings.Contains(html, `<script>alert("x")</script>`) {
		t.Fatal("HTML output did not escape the display name")
	}
	if !strings.Contains(html, `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`) {
		t.Errorf("HTML missing escaped display name")
	}
	for _, want := range []string{
		"Day 73 of 365", "Sun, 14 Mar 2027", "Consistency &gt; intensity", "A. Tester",
		"Arrays — Traversal", "Processes — Scheduling",
		"https://grind.example.com/dashboard", "https://grind.example.com/settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, want := range []string{
		"Day 73 of 365", "Sun, 14 Mar 2027", "Consistency > intensity", "A. Tester",
		"Today's DSA: Arrays — Traversal", "Today's Core CS: Processes — Scheduling",
		"https://grind.example.com/dashboard", "https://grind.example.com/settings",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text missing %q", want)
		}
	}
}

func TestRenderReminderFallbacksWithoutCurriculumOrQuote(t *testing.T) {
	t.Parallel()

	_, html, text, err := RenderReminder(ReminderData{
		DisplayName:  "Asha",
		DayNumber:    1,
		DateLabel:    "Fri, 1 Jan 2027",
		DashboardURL: "https://grind.example.com/dashboard",
		SettingsURL:  "https://grind.example.com/settings",
	})
	if err != nil {
		t.Fatalf("RenderReminder() error = %v", err)
	}
	for _, body := range []string{html, text} {
		if !strings.Contains(body, "curriculum topics are not loaded yet") {
			t.Errorf("body missing generic task fallback")
		}
	}
	if strings.Contains(html, "Today's DSA</div>\n              <div style=\"padding-top:4px;font-size:15px;line-height:1.45;color:#1c1917;\">Arrays") {
		t.Error("unexpected content")
	}
}

func TestRenderReminderRejectsInvalidDay(t *testing.T) {
	t.Parallel()
	if _, _, _, err := RenderReminder(ReminderData{DayNumber: 0}); err == nil {
		t.Fatal("day number 0 accepted")
	}
}
