package store

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/cache/cachetest"
	"github.com/a1i6ek/iam/internal/database/databasetest"
	"github.com/a1i6ek/iam/internal/model"
)

// An edit is read, changed and written back; a password or a secret replaced
// between the two must not come back with it.
func TestLiveAnEditKeepsWhatWasWrittenSinceItWasRead(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	user := model.User{Email: "ada@example.com", PasswordHash: "old", IsActive: true, Data: map[string]any{"plan": "free"}}
	admin := model.Admin{Email: "root@example.com", Username: "root", PasswordHash: "old", Status: model.StatusActive}
	app := model.NewApplication(model.ProfileWeb)
	app.Name, app.ClientID, app.ClientSecretHash = "Shop", "shop", "old"
	for _, err := range []error{st.CreateUser(ctx, &user), st.CreateAdmin(ctx, &admin), st.CreateApplication(ctx, &app)} {
		if err != nil {
			t.Fatal(err)
		}
	}

	replace := func(table, column string, id uuid.UUID) {
		t.Helper()
		if err := db.Table(table).Where("id = ?", id).Update(column, "new").Error; err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		column string
		edit   func(t *testing.T) error
		table  string
		id     uuid.UUID
		edited string
		want   string
	}{
		{"a user's password", "password_hash", func(t *testing.T) error {
			read, edited := user, user
			edited.FirstName = "Ada"
			_, _, err := st.UpdateUser(ctx, &read, &edited, false, time.Now())
			return err
		}, "users", user.ID, "first_name", "Ada"},
		{"an administrator's password", "password_hash", func(t *testing.T) error {
			read, edited := admin, admin
			edited.FirstName = "Root"
			return st.UpdateAdmin(ctx, &read, &edited, false, time.Now())
		}, "admins", admin.ID, "first_name", "Root"},
		{"an application's secret", "client_secret_hash", func(t *testing.T) error {
			read, edited := app, app
			edited.Name = "Store"
			return st.SaveApplication(ctx, &read, &edited)
		}, "applications", app.ID, "name", "Store"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replace(tt.table, tt.column, tt.id)
			if err := tt.edit(t); err != nil {
				t.Fatal(err)
			}

			var secret, edited string
			row := db.Table(tt.table).Where("id = ?", tt.id).Select(tt.column, tt.edited).Row()
			if err := row.Scan(&secret, &edited); err != nil {
				t.Fatal(err)
			}
			if secret != "new" || edited != tt.want {
				t.Errorf("%s = %q, %s = %q; want %q kept and %q written", tt.column, secret, tt.edited, edited, "new", tt.want)
			}
		})
	}
}

func TestLiveAnEditOfADeletedRowIsNotFound(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	flow := model.DefaultLoginFlow()
	flow.Name, flow.Slug, flow.IsDefault = "Passed over", "passed-over", false
	user := model.User{Email: "ada@example.com", IsActive: true, Data: map[string]any{}}
	if err := errors.Join(st.CreateLoginFlow(ctx, &flow), st.CreateUser(ctx, &user)); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(st.DeleteLoginFlow(ctx, &flow), db.Delete(&user).Error); err != nil {
		t.Fatal(err)
	}

	if err := st.SaveLoginFlow(ctx, &flow); !errors.Is(err, ErrNotFound) {
		t.Errorf("SaveLoginFlow = %v, want ErrNotFound, not the flow put back", err)
	}
	edited := user
	edited.FirstName = "Ada"
	if _, _, err := st.UpdateUser(ctx, &user, &edited, true, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateUser = %v, want ErrNotFound", err)
	}
}

func TestLiveANewPasswordEndsTheSessionsWithIt(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()
	now := time.Now().UTC()

	user := model.User{Email: "ada@example.com", PasswordHash: "old", IsActive: true, Data: map[string]any{}}
	if err := st.CreateUser(ctx, &user); err != nil {
		t.Fatal(err)
	}
	session := model.UserSession{UserID: user.ID, TokenHash: newHash(t), ExpiresAt: now.Add(time.Hour), AuthenticatedAt: now}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}

	edited := user
	edited.PasswordHash = "new"
	sessions, _, err := st.UpdateUser(ctx, &user, &edited, true, now)
	if err != nil || sessions != 1 {
		t.Fatalf("UpdateUser = %d sessions ended, %v; want 1", sessions, err)
	}

	var live int64
	if err := db.Model(&model.UserSession{}).Where("user_id = ? AND revoked_at IS NULL", user.ID).Count(&live).Error; err != nil || live != 0 {
		t.Errorf("%d sessions live after the new password, %v; want none", live, err)
	}
}

func TestLiveOneRowIsTheDefault(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	first := model.DefaultLoginFlow()
	first.Name, first.Slug, first.IsDefault = "First", "first", false
	second := first
	second.Name, second.Slug = "Second", "second"
	if err := errors.Join(st.CreateLoginFlow(ctx, &first), st.CreateLoginFlow(ctx, &second)); err != nil {
		t.Fatal(err)
	}

	var racing sync.WaitGroup
	for range 5 {
		for _, flow := range []model.LoginFlow{first, second} {
			racing.Go(func() {
				flow.IsDefault = true
				if err := st.SaveLoginFlow(ctx, &flow); err != nil {
					t.Errorf("making %s the default = %v", flow.Name, err)
				}
			})
		}
	}
	racing.Wait()

	var defaults []string
	if err := db.Model(&model.LoginFlow{}).Where("is_default").Pluck("name", &defaults).Error; err != nil {
		t.Fatal(err)
	}
	if len(defaults) != 1 || !slices.Contains([]string{"First", "Second"}, defaults[0]) {
		t.Errorf("the defaults are %v, want one of the two", defaults)
	}
}

func TestLiveSavingAnAPINeverTakesAnothersScope(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	orders := model.API{Name: "Orders", Identifier: "https://orders.example", SigningAlgorithm: model.AlgRS256, Scopes: []model.APIScope{{Name: "read"}}}
	stock := model.API{Name: "Stock", Identifier: "https://stock.example", SigningAlgorithm: model.AlgRS256, Scopes: []model.APIScope{{Name: "count"}}}
	if err := errors.Join(st.CreateAPI(ctx, &orders), st.CreateAPI(ctx, &stock)); err != nil {
		t.Fatal(err)
	}

	taken := stock.Scopes[0]
	orders.Scopes = append(orders.Scopes, model.APIScope{Base: model.Base{ID: taken.ID}, Name: "count"})
	_ = st.SaveAPI(ctx, &orders)

	var owner uuid.UUID
	if err := db.Raw("SELECT api_id FROM api_scopes WHERE id = ?", taken.ID).Row().Scan(&owner); err != nil || owner != stock.ID {
		t.Errorf("the scope belongs to %s, %v; want its own API still", owner, err)
	}
}

func TestLiveAttemptsAtOnceAreEachCounted(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()
	now := time.Now().UTC()

	const attempts = 8
	keys := []model.ThrottleKey{{Key: "ip:b", Free: 100}, {Key: "email:a", Free: 100}, {Key: "ip:b", Free: 100}}
	reversed := slices.Clone(keys)
	slices.Reverse(reversed)

	var racing sync.WaitGroup
	for i := range attempts {
		order := keys
		if i%2 == 1 {
			order = reversed
		}
		racing.Go(func() {
			if ok, err := st.ReserveSignIn(ctx, order, now); err != nil || !ok {
				t.Errorf("ReserveSignIn = %v, %v; want allowed", ok, err)
			}
		})
	}
	racing.Wait()

	var counted []int
	if err := db.Model(&model.SignInThrottle{}).Order("key").Pluck("failures", &counted).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(counted, []int{attempts, attempts}) {
		t.Errorf("counted %v, want each attempt once against each key", counted)
	}
}

func TestLiveAValueIsUniqueAcrossAccounts(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	user := model.User{Email: "ada@example.com", IsActive: true, Data: map[string]any{"badge": 42.5, "code": "42", "vip": true}}
	if err := st.CreateUser(ctx, &user); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		field  string
		value  any
		except uuid.UUID
		taken  bool
	}{
		{"the same number", "badge", 42.5, uuid.Nil, true},
		{"another number", "badge", 42.0, uuid.Nil, false},
		{"a number kept as text", "code", 42.0, uuid.Nil, true},
		{"the same flag", "vip", true, uuid.Nil, true},
		{"another field's value", "code", 42.5, uuid.Nil, false},
		{"the account's own", "badge", 42.5, user.ID, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taken, err := st.FieldValueTaken(ctx, tt.field, tt.value, tt.except)
			if err != nil || taken != tt.taken {
				t.Errorf("FieldValueTaken = %v, %v; want %v", taken, err, tt.taken)
			}
		})
	}
}

func TestLiveOneMissIsLoadedOnce(t *testing.T) {
	t.Parallel()

	redis := cachetest.Require(t)
	st := New(nil).WithCache(redis)
	const group, requests = "languages", 20

	var mu sync.Mutex
	loads := 0
	release := make(chan struct{})
	load := func() ([]string, error) {
		mu.Lock()
		loads++
		mu.Unlock()
		<-release
		return []string{"en"}, nil
	}

	var racing sync.WaitGroup
	for range requests {
		racing.Go(func() {
			got, err := cached(t.Context(), st, group, "all", load)
			if err != nil || !slices.Equal(got, []string{"en"}) {
				t.Errorf("cached = %v, %v", got, err)
				return
			}
			got[0] = "changed by one request"
		})
	}
	time.Sleep(200 * time.Millisecond)
	close(release)
	racing.Wait()

	if loads != 1 {
		t.Errorf("%d requests loaded it %d times, want once", requests, loads)
	}
}

func TestLiveARequestThatGaveUpFailsNobodyElse(t *testing.T) {
	t.Parallel()

	st := New(nil).WithCache(cachetest.Require(t))
	leaving, leave := context.WithCancel(context.Background())
	loading := make(chan struct{})

	var racing sync.WaitGroup
	racing.Go(func() {
		_, err := cached(leaving, st, "languages", "all", func() (string, error) {
			close(loading)
			<-leaving.Done()
			time.Sleep(100 * time.Millisecond)
			return "", leaving.Err()
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("the request that gave up = %v", err)
		}
	})
	<-loading
	racing.Go(func() {
		got, err := cached(context.Background(), st, "languages", "all", func() (string, error) { return "en", nil })
		if err != nil || got != "en" {
			t.Errorf("the request that stayed = %q, %v; want its own load", got, err)
		}
	})
	time.Sleep(50 * time.Millisecond)
	leave()
	racing.Wait()
}
