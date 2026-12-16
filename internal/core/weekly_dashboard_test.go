package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWeekLabelSundayStart(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cases := []struct{ date, want string }{
		{"2026-12-16", "W651"}, // Wed, week of Sun 12-13
		{"2026-12-13", "W651"}, // Sunday itself starts the week
		{"2026-12-12", "W650"}, // Saturday belongs to previous week
		{"2026-12-19", "W651"},
		{"2026-12-20", "W652"},
		{"2026-01-01", "W601"}, // week containing Jan 1
		{"2025-12-28", "W601"}, // Sunday of that week
		{"2026-12-27", "W701"}, // week containing 2027-01-01
	}
	for _, c := range cases {
		d, _ := time.ParseInLocation("2006-01-02", c.date, loc)
		if got := weekLabel(d); got != c.want {
			t.Errorf("weekLabel(%s)=%s want %s", c.date, got, c.want)
		}
	}
}

func TestWeeklyDashboardFromPiLogs(t *testing.T) {
	sessDir := t.TempDir()
	t.Setenv("HERDINGCATS_PI_SESSIONS", sessDir)
	proj := filepath.Join(sessDir, "--Users-me-myproj--")
	os.MkdirAll(proj, 0o755)
	lines := []string{
		`{"type":"session","timestamp":"2026-12-14T10:00:00+08:00","cwd":"/Users/me/myproj"}`,
		`{"type":"message","timestamp":"2026-12-14T10:01:00+08:00","message":{"role":"user","content":"修登入 bug 並補測試"}}`,
		`{"type":"message","timestamp":"2026-12-14T10:02:00+08:00","message":{"role":"assistant","content":[{"type":"text","text":"好"}]}}`,
		`{"type":"message","timestamp":"2026-12-14T11:00:00+08:00","message":{"role":"user","content":"整理週報格式"}}`,
		`not json at all`,
	}
	os.WriteFile(filepath.Join(proj, "2026-12-14_abc.jsonl"), []byte(strings.Join(lines, "\n")), 0o644)
	// Previous week session.
	os.WriteFile(filepath.Join(proj, "2026-12-07_def.jsonl"), []byte(
		`{"type":"session","timestamp":"2026-12-07T09:00:00+08:00","cwd":"/Users/me/myproj"}`+"\n"+
			`{"type":"message","timestamp":"2026-12-07T09:01:00+08:00","message":{"role":"user","content":"上週任務"}}`), 0o644)

	a, _ := testApp(t)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))
	out, err := a.answerWeeklyDashboard(true, now)
	if err != nil {
		t.Fatal(err)
	}
	if out["sessions_found"] != 2 || out["space_id"] != weeklySpaceID {
		t.Fatalf("out=%v", out)
	}
	weeks := out["weeks"].([]weekReport)
	if len(weeks) != 4 || weeks[0].Label != "W651" || weeks[1].Label != "W650" {
		t.Fatalf("weeks=%+v", weeks)
	}
	if weeks[0].Sessions != 1 || len(weeks[0].Tasks) != 2 || weeks[0].Projects[0] != "myproj" {
		t.Fatalf("W651=%+v", weeks[0])
	}
	if weeks[1].Sessions != 1 || weeks[2].Sessions != 0 {
		t.Fatalf("prev weeks=%+v", weeks[1:])
	}
	// Space exists with 4 rows; schedule created; state persisted.
	found := false
	for _, s := range a.spaceList() {
		if s["id"] == weeklySpaceID && s["rows"] == 4 {
			found = true
		}
	}
	if !found {
		t.Fatal("weekly space not listed with 4 rows")
	}
	sched := false
	for _, s := range a.store.State.Schedules {
		if s.ID == "weekly-dashboard-refresh" && s.Cron == "0 9 * * 0" {
			sched = true
		}
	}
	if !sched || !a.onboardingState().WeeklyDashboardEnabled {
		t.Fatal("schedule/state missing")
	}
	// Decline path.
	out, err = a.answerWeeklyDashboard(false, now)
	if err != nil || out["enabled"] != false {
		t.Fatalf("decline=%v %v", out, err)
	}
}

func TestWeeklyDashboardNoLogsHonest(t *testing.T) {
	t.Setenv("HERDINGCATS_PI_SESSIONS", t.TempDir())
	a, _ := testApp(t)
	out, err := a.refreshWeeklyDashboard(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if out["sessions_found"] != 0 || !strings.Contains(out["note"].(string), "還沒找到") {
		t.Fatalf("out=%v", out)
	}
}
