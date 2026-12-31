package federation

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/a1i6ek/iam/internal/model"
)

func TestLiveADomainIsProvedByItsTXTRecordAlone(t *testing.T) {
	cases := []struct {
		name    string
		records func(name, value string) map[string][]string
		want    bool
	}{
		{"the record carries the challenge", func(name, value string) map[string][]string {
			return map[string][]string{name: {"v=spf1 -all", value}}
		}, true},
		{"the record carries another value", func(name, value string) map[string][]string {
			return map[string][]string{name: {value + "-but-another"}}
		}, false},
		{"the challenge at the bare domain, not the record name", func(_, value string) map[string][]string {
			return map[string][]string{"acme.test": {value}}
		}, false},
		{"no record at all", func(string, string) map[string][]string { return nil }, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			st := testStore(t)

			connection := &model.SSOConnection{
				Slug: "acme", Name: "Acme", Protocol: model.SSOProtocolOIDC, Issuer: "https://idp.acme.test",
				ClientID: "client", Domains: model.StringList{"acme.test"}, Matching: model.SSOMatchLink,
				Scopes: model.StringList{}, RoleMappings: model.SSORoleMappings{},
			}
			if err := st.CreateSSOConnection(ctx, connection); err != nil {
				t.Fatal(err)
			}
			challenge, err := st.SSODomainVerification(ctx, connection.ID, "acme.test")
			if err != nil {
				t.Fatal(err)
			}

			published := c.records(challenge.RecordName(), challenge.RecordValue())
			s := &Service{
				store: st, log: slog.New(slog.NewTextHandler(io.Discard, nil)), now: time.Now,
				lookupTXT: func(_ context.Context, name string) ([]string, error) {
					if records, ok := published[name]; ok {
						return records, nil
					}
					return nil, errors.New("no such host")
				},
			}

			checked, err := s.CheckSSODomain(ctx, connection.ID, "acme.test")
			if err != nil {
				t.Fatal(err)
			}
			proved, err := st.SSODomainProved(ctx, connection.ID, "acme.test")
			if err != nil {
				t.Fatal(err)
			}
			if checked.Proved() != c.want || proved != c.want || checked.CheckedAt == nil {
				t.Errorf("proved = %v (stored %v), want %v, and the check recorded", checked.Proved(), proved, c.want)
			}
		})
	}
}

func TestLiveADomainNotListedIsNotChecked(t *testing.T) {
	ctx := context.Background()
	st := testStore(t)
	s := &Service{store: st, now: time.Now, lookupTXT: func(context.Context, string) ([]string, error) {
		t.Fatal("looked up a domain the connection does not list")
		return nil, nil
	}}

	connection := &model.SSOConnection{
		Slug: "acme", Name: "Acme", Protocol: model.SSOProtocolOIDC, Issuer: "https://idp.acme.test",
		ClientID: "client", Domains: model.StringList{"acme.test"}, Matching: model.SSOMatchLink,
		Scopes: model.StringList{}, RoleMappings: model.SSORoleMappings{},
	}
	if err := st.CreateSSOConnection(ctx, connection); err != nil {
		t.Fatal(err)
	}

	if _, err := s.CheckSSODomain(ctx, connection.ID, "evil.test"); !errors.Is(err, ErrSSODomainUnknown) {
		t.Errorf("checking a domain the connection does not list = %v, want ErrSSODomainUnknown", err)
	}
}

func TestLiveAProvedDomainIsLookedUpEveryDay(t *testing.T) {
	ctx := context.Background()
	st := testStore(t)
	at := &clock{at: time.Now()}
	answer := func() ([]string, error) { return nil, nil }
	looked := 0
	s := &Service{store: st, log: slog.New(slog.NewTextHandler(io.Discard, nil)), now: at.now,
		lookupTXT: func(context.Context, string) ([]string, error) { looked++; return answer() }}

	connection := &model.SSOConnection{
		Slug: "acme", Name: "Acme", Protocol: model.SSOProtocolOIDC, Issuer: "https://idp.acme.test",
		ClientID: "client", Domains: model.StringList{"acme.test", "unproved.test"}, Matching: model.SSOMatchLink,
		Scopes: model.StringList{}, RoleMappings: model.SSORoleMappings{},
	}
	if err := st.CreateSSOConnection(ctx, connection); err != nil {
		t.Fatal(err)
	}
	challenge, err := st.SSODomainVerification(ctx, connection.ID, "acme.test")
	if err != nil {
		t.Fatal(err)
	}
	there := func() ([]string, error) { return []string{challenge.RecordValue()}, nil }
	gone := func() ([]string, error) { return nil, &net.DNSError{Err: "no such host", IsNotFound: true} }
	silent := func() ([]string, error) { return nil, &net.DNSError{Err: "timeout", IsTimeout: true} }

	answer = there
	if _, err := s.CheckSSODomain(ctx, connection.ID, "acme.test"); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		name    string
		after   time.Duration
		answer  func() ([]string, error)
		looks   int
		missing bool
		warned  int64
	}{
		{"within the day it is not", time.Hour, gone, 0, false, 0},
		{"a DNS that does not answer says nothing", 25 * time.Hour, silent, 1, false, 0},
		{"the record gone is marked and written down", 25 * time.Hour, gone, 1, true, 1},
		{"once", 25 * time.Hour, gone, 1, true, 1},
		{"still marked while DNS is silent", 25 * time.Hour, silent, 1, true, 1},
		{"and found again it is not", 25 * time.Hour, there, 1, false, 1},
		{"another value there is as good as none", 25 * time.Hour, func() ([]string, error) { return []string{"v=spf1 -all"}, nil }, 1, true, 2},
	} {
		at.advance(step.after)
		answer, looked = step.answer, 0
		s.RecheckDomains(ctx)

		row, err := st.SSODomainVerification(ctx, connection.ID, "acme.test")
		if err != nil {
			t.Fatal(err)
		}
		entries, err := st.AuditLog(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		logs := slices.DeleteFunc(entries, func(e model.AuditLog) bool { return e.Action != "sso_connection.domain_missing" })
		if looked != step.looks || (row.MissingSince != nil) != step.missing || int64(len(logs)) != step.warned {
			t.Errorf("%s: %d lookups, missing %v, %d warnings; want %d, %v, %d",
				step.name, looked, row.MissingSince, len(logs), step.looks, step.missing, step.warned)
		}
		if proved, err := st.SSODomainProved(ctx, connection.ID, "acme.test"); err != nil || !proved {
			t.Errorf("%s: the domain is proved %v (%v), want kept: a record removed by mistake locks nobody out", step.name, proved, err)
		}
	}
}
