package store

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
)

func TestLiveTheActivityLogIsKeptByTheMonth(t *testing.T) {
	db, _ := databasetest.Open(t)
	s := New(db)
	ctx := context.Background()

	now := time.Now().UTC()
	month := func(from time.Time, add int) time.Time {
		return time.Date(from.Year(), from.Month()+time.Month(add), 1, 0, 0, 0, 0, time.UTC)
	}
	name := func(at time.Time) string { return "audit_logs_" + at.Format("2006_01") }
	parts := func() []string {
		t.Helper()
		var out []string
		if err := db.Raw(`SELECT inhrelid::regclass::text FROM pg_inherits WHERE inhparent = 'audit_logs'::regclass ORDER BY 1`).
			Scan(&out).Error; err != nil {
			t.Fatal(err)
		}
		return out
	}
	partOf := func(action string) string {
		t.Helper()
		var out string
		if err := db.Raw("SELECT tableoid::regclass::text FROM audit_logs WHERE action = ?", action).Scan(&out).Error; err != nil {
			t.Fatal(err)
		}
		return out
	}
	write := func(action string, at time.Time) {
		t.Helper()
		if err := db.Create(&model.AuditLog{Action: action, CreatedAt: at}).Error; err != nil {
			t.Fatal(err)
		}
	}

	want := []string{name(month(now, 0)), name(month(now, 1)), name(month(now, 2)), name(month(now, 3)), "audit_logs_rest"}
	if got := parts(); !slices.Equal(got, want) {
		t.Fatalf("a new installation's months = %v, want this one, the next three and the rest: %v", got, want)
	}

	// A server that slept through its months: the entries wait in the rest.
	if err := db.Exec("DROP TABLE " + name(month(now, 0)) + ", " + name(month(now, 1))).Error; err != nil {
		t.Fatal(err)
	}
	write("now", now)
	write("long ago", month(now, -14))
	if got := partOf("now"); got != "audit_logs_rest" {
		t.Fatalf("an entry of a month with no part went to %q, want the rest", got)
	}
	if _, err := s.Sweep(ctx, now, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if got := parts(); !slices.Equal(got, want) {
		t.Errorf("after a sweep the months = %v, want them made again: %v", got, want)
	}
	if got := partOf("now"); got != name(now) {
		t.Errorf("the waiting entry is in %q, want its month's part", got)
	}
	if got := partOf("long ago"); got != "audit_logs_rest" {
		t.Errorf("with no retention, the old entry is in %q, want it kept", got)
	}

	// Two old months: the one the retention ends in stays whole.
	for _, back := range []int{-13, -12} {
		if err := db.Exec("CREATE TABLE " + name(month(now, back)) + " PARTITION OF audit_logs FOR VALUES FROM ('" +
			month(now, back).Format(time.RFC3339) + "') TO ('" + month(now, back+1).Format(time.RFC3339) + "')").Error; err != nil {
			t.Fatal(err)
		}
	}
	write("ended before", month(now, -12).Add(-time.Second))
	write("in the month it ends in", month(now, -12))
	if _, err := s.Sweep(ctx, now, month(now, -12).Add(10*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := parts(); !slices.Equal(got, append([]string{name(month(now, -12))}, want...)) {
		t.Errorf("after the retention the months = %v, want the one before it gone alone", got)
	}
	for action, kept := range map[string]bool{"now": true, "in the month it ends in": true, "ended before": false, "long ago": false} {
		if got := partOf(action) != ""; got != kept {
			t.Errorf("the entry %q kept = %v, want %v", action, got, kept)
		}
	}

	// A clock far ahead, or a mistake, never takes the month in use.
	if _, err := s.Sweep(ctx, now, now.AddDate(5, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if got := parts(); !slices.Equal(got, want) {
		t.Errorf("a retention that ends in the future left %v, want this month and the next ones: %v", got, want)
	}
}
