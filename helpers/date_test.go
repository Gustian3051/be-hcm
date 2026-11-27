package helpers

import "testing"

func TestParseExcelDateToTimeAcceptsTemplateFormat(t *testing.T) {
	for _, value := range []string{"25/12/2026", "2026-12-25", "46381"} {
		parsed, err := ParseExcelDateToTime(value)
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if got := parsed.Format("2006-01-02"); got != "2026-12-25" {
			t.Fatalf("%q = %s, want 2026-12-25", value, got)
		}
	}
}
