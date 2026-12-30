package store

import (
	"context"
	"maps"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/iam/internal/cache/cachetest"
	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
)

func TestLiveTheLogIsSplitByWhoActed(t *testing.T) {
	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	admin := uuid.New()
	entries := []model.AuditLog{
		{AdminID: &admin, ActorEmail: "root@example.com", Action: "user.created", TargetType: "user", TargetID: "u1", IP: "10.0.0.1"},
		{AdminID: &admin, ActorEmail: "root@example.com", Action: "application.updated", TargetType: "application", TargetID: "a1", IP: "10.0.0.1"},
		{ActorEmail: "ada@example.com", Action: "user.login", TargetType: "user", TargetID: "u2", IP: "10.0.0.2"},
		{ActorEmail: "ada@example.com", Action: "user.login_failed", TargetType: "user", TargetID: "u2", IP: "10.0.0.2"},
		{Action: "application.logout_abandoned", TargetType: "application", TargetID: "a1"},
	}
	for i := range entries {
		if err := st.WriteAudit(ctx, &entries[i]); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		filter AuditFilter
		want   int
	}{
		{"by administrators", AuditFilter{ActorTypes: []string{ActorAdmin}}, 2},
		{"by people signing in", AuditFilter{ActorTypes: []string{ActorUser}}, 2},
		{"by the server itself", AuditFilter{ActorTypes: []string{ActorSystem}}, 1},
		{"by people or the server", AuditFilter{ActorTypes: []string{ActorUser, ActorSystem}}, 3},
		{"about applications", AuditFilter{TargetTypes: []string{"application"}}, 2},
		{"from one address", AuditFilter{IP: "10.0.0.2"}, 2},
		{"from part of an address", AuditFilter{IP: "10.0.0"}, 0},
		{"a fragment anywhere", AuditFilter{Search: "LOGIN"}, 2},
		{"a fragment of an address", AuditFilter{Search: "0.0.1"}, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.filter.Limit = 50
			events, _, err := st.AuditQuery(ctx, test.filter)
			if err != nil {
				t.Fatal(err)
			}
			if len(events) != test.want {
				t.Errorf("entries = %d, want %d", len(events), test.want)
			}

			count, capped, err := st.AuditCount(ctx, test.filter, 1000)
			if err != nil {
				t.Fatal(err)
			}
			if count != int64(test.want) || capped {
				t.Errorf("count = %d (capped %v), want %d", count, capped, test.want)
			}
		})
	}

	count, capped, err := st.AuditCount(ctx, AuditFilter{}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 || !capped {
		t.Errorf("a count stopped at 3 = %d (capped %v), want 3, capped", count, capped)
	}
}

func TestLiveTheLogSearchCanUseItsIndex(t *testing.T) {
	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	for i := range 50 {
		entry := model.AuditLog{ActorEmail: "someone@example.com", Action: "user.updated",
			TargetType: "user", TargetID: uuid.NewString(), IP: "10.0.0.1", CreatedAt: time.Now().Add(-time.Duration(i) * time.Minute)}
		if err := st.WriteAudit(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}

	tx := db.Begin()
	defer tx.Rollback()
	if err := tx.Exec("SET LOCAL enable_seqscan = off").Error; err != nil {
		t.Fatal(err)
	}

	dry := New(tx).filtered(ctx, AuditFilter{Search: "someone"}).Select("id").
		Session(&gorm.Session{DryRun: true}).Find(&[]model.AuditLog{}).Statement

	var lines []string
	if err := tx.Raw("EXPLAIN "+dry.SQL.String(), dry.Vars...).Scan(&lines).Error; err != nil {
		t.Fatal(err)
	}
	// Each month's part has an index of its own, named by Postgres.
	if text := strings.Join(lines, "\n"); !strings.Contains(text, "actor_email_action_ip_target_id_idx") || strings.Contains(text, "Seq Scan") {
		t.Errorf("the search does not use idx_audit_logs_search:\n%s", text)
	}
}

func TestLiveTheOverviewCountsTwoPeriods(t *testing.T) {
	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()
	now := time.Now()

	at := func(daysAgo int) time.Time { return now.Add(-time.Duration(daysAgo)*24*time.Hour + time.Hour) }
	for _, entry := range []model.AuditLog{
		{Action: "user.login", TargetType: "user", CreatedAt: at(1)},
		{Action: "user.login_failed", TargetType: "user", CreatedAt: at(2)},
		{Action: "user.login", TargetType: "user", CreatedAt: at(9)},
		{Action: "admin.login_blocked", CreatedAt: at(10)},
		{Action: "user.login", TargetType: "user", CreatedAt: at(20)},
	} {
		if err := st.WriteAudit(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}
	for i, daysAgo := range []int{1, 3, 8} {
		user := model.User{Email: "person" + strconv.Itoa(i) + "@example.com", Username: "person" + strconv.Itoa(i), IsActive: true}
		user.CreatedAt = at(daysAgo)
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
	}

	numbers, err := st.OverviewNumbers(ctx, now, 7, 5)
	if err != nil {
		t.Fatal(err)
	}

	if got := numbers.SignIns; got.Succeeded != 1 || got.Failed != 1 || got.Blocked != 0 {
		t.Errorf("this week = %+v, want 1 succeeded and 1 failed", got)
	}
	if got := numbers.Previous.SignIns; got.Succeeded != 1 || got.Failed != 0 || got.Blocked != 1 {
		t.Errorf("the week before = %+v, want 1 succeeded and 1 blocked", got)
	}
	if numbers.Counts.NewUsers != 2 || numbers.Previous.NewUsers != 1 {
		t.Errorf("new users = %d, then %d before; want 2, then 1", numbers.Counts.NewUsers, numbers.Previous.NewUsers)
	}
	if first, err := time.Parse("2006-01-02", numbers.Daily[0].Day); err != nil ||
		numbers.SignIns.Since.Format("2006-01-02") != first.Format("2006-01-02") {
		t.Errorf("sign-ins counted since %v, want the chart's first day %s", numbers.SignIns.Since, numbers.Daily[0].Day)
	}
	if !numbers.Previous.SignIns.Since.Equal(numbers.Previous.Since) {
		t.Errorf("the period before starts %v, its sign-ins %v", numbers.Previous.Since, numbers.Previous.SignIns.Since)
	}
	if len(numbers.Daily) != 7 {
		t.Errorf("days = %d, want 7", len(numbers.Daily))
	}
}

func TestLiveTheOverviewSaysHowPeopleSignInAndWhoIsIn(t *testing.T) {
	t.Parallel()
	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()
	now := time.Now()
	today := now.Add(-time.Minute)

	signIn := func(methods ...string) model.AuditLog {
		return model.AuditLog{
			Action: "user.login", TargetType: "user", CreatedAt: today, Metadata: model.SignInRecord(methods),
		}
	}
	for _, entry := range []model.AuditLog{
		signIn(model.AMRPassword),
		signIn(model.AMRPassword),
		signIn(model.WithSecondFactor([]string{model.AMRPassword}, model.AMROneTimeCode)...),
		signIn(model.AMROneTimeCode),
		signIn(model.SocialMethod("vk")),
		// Recorded before sign-ins kept their way in.
		{Action: "user.login", TargetType: "user", CreatedAt: today},
		{Action: "user.login_failed", TargetType: "user", CreatedAt: today},
		// An administrator's sign-in is a sign-in, but not a person's way in.
		{Action: "admin.login", CreatedAt: today},
	} {
		if err := st.WriteAudit(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}

	people := make([]model.User, 3)
	for i := range people {
		people[i] = model.User{Email: "in" + strconv.Itoa(i) + "@example.com", Username: "in" + strconv.Itoa(i), IsActive: true}
		if err := db.Create(&people[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i, session := range []struct {
		user    int
		expires time.Time
		revoked bool
	}{
		{0, now.Add(time.Hour), false},
		{0, now.Add(time.Hour), false},
		{1, now.Add(time.Hour), false},
		{1, now.Add(-time.Hour), false},
		{2, now.Add(time.Hour), true},
	} {
		record := model.UserSession{
			TokenHash: strconv.Itoa(i) + strings.Repeat("0", 63), UserID: people[session.user].ID,
			AuthenticatedAt: now, ExpiresAt: session.expires,
		}
		if session.revoked {
			revokedAt := now
			record.RevokedAt = &revokedAt
		}
		if err := db.Create(&record).Error; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.SetUserBlocked(ctx, people[2].ID, true, now); err != nil {
		t.Fatal(err)
	}
	if err := st.ScheduleUserDeletion(ctx, &people[1], now.Add(model.AccountDeletionWait)); err != nil {
		t.Fatal(err)
	}

	numbers, err := st.OverviewNumbers(ctx, now, 7, 5)
	if err != nil {
		t.Fatal(err)
	}

	counts := numbers.Counts
	for _, check := range []struct {
		what      string
		got, want int64
	}{
		{"people signed in", counts.SignedIn, 2},
		{"live sessions", counts.LiveSessions, 3},
		{"blocked accounts", counts.BlockedUsers, 1},
		{"accounts waiting to be deleted", counts.DeletingUsers, 1},
		{"sign-ins today", numbers.Daily[len(numbers.Daily)-1].SignIns, 7},
		{"refused today", numbers.Daily[len(numbers.Daily)-1].Failures, 1},
		{"new accounts today", numbers.Daily[len(numbers.Daily)-1].NewUsers, 3},
		{"sign-ins with a second factor", numbers.Methods.TwoStep, 1},
	} {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.what, check.got, check.want)
		}
	}

	ways := map[string]int64{}
	for _, way := range numbers.Methods.Ways {
		ways[way.Method+":"+way.Provider] = way.SignIns
	}
	want := map[string]int64{"password:": 3, "code:": 1, "social:vk": 1, ":": 1}
	if !maps.Equal(ways, want) {
		t.Errorf("ways in = %v, want %v", ways, want)
	}
}

func TestLiveTheOverviewIsCachedBriefly(t *testing.T) {
	redis := cachetest.Open(t)
	if redis == nil {
		t.Skip("set " + cachetest.Env + " to run against Redis")
	}

	db, _ := databasetest.Open(t)
	ctx := context.Background()

	for _, test := range []struct {
		name   string
		store  *Store
		cached bool
	}{
		{"with Redis", New(db).WithCache(redis), true},
		{"without Redis", New(db), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			first, err := test.store.OverviewNumbers(ctx, time.Now(), 14, 5)
			if err != nil {
				t.Fatal(err)
			}

			if err := test.store.WriteAudit(ctx, &model.AuditLog{Action: "user.login", TargetType: "user"}); err != nil {
				t.Fatal(err)
			}

			second, err := test.store.OverviewNumbers(ctx, time.Now(), 14, 5)
			if err != nil {
				t.Fatal(err)
			}

			grew := second.SignIns.Succeeded == first.SignIns.Succeeded+1
			if grew == test.cached {
				t.Errorf("sign-ins %d, then %d: cached = %v, want %v",
					first.SignIns.Succeeded, second.SignIns.Succeeded, !grew, test.cached)
			}
		})
	}
}
