package federation

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/iam/internal/model"
	"github.com/a1i6ek/iam/internal/store"
)

const dnsTimeout = 5 * time.Second

const domainMissing = "sso_connection.domain_missing"

var ErrSSODomainUnknown = errors.New("oidc: the connection does not list this domain")

func (s *Service) CheckSSODomain(ctx context.Context, connection uuid.UUID, domain string) (*model.SSODomainVerification, error) {
	verification, err := s.store.SSODomainVerification(ctx, connection, domain)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrSSODomainUnknown
	}
	if err != nil {
		return nil, err
	}

	if err := s.checkDomain(ctx, verification); err != nil {
		return nil, err
	}

	return verification, nil
}

// checkDomain looks a domain's record up and writes down what it found. A
// proved domain whose record is gone stays proved, and the activity log says
// so once.
func (s *Service) checkDomain(ctx context.Context, verification *model.SSODomainVerification) error {
	missing, err := s.store.CheckedSSODomain(ctx, verification, s.lookUpDomain(ctx, verification), s.now())
	if err != nil || !missing {
		return err
	}

	s.log.Warn("the TXT record that proved an SSO domain is gone", "domain", verification.Domain)
	entry := &model.AuditLog{
		Action:     domainMissing,
		TargetType: "sso_connection",
		TargetID:   verification.ConnectionID.String(),
		Metadata:   map[string]any{"domain": verification.Domain},
	}
	if err := s.store.WriteAudit(ctx, entry); err != nil {
		s.log.Error("writing the activity log failed", "error", err, "action", domainMissing)
	}

	return nil
}

func (s *Service) lookUpDomain(ctx context.Context, verification *model.SSODomainVerification) store.SSODomainLookup {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()

	records, err := s.lookupTXT(ctx, verification.RecordName())
	if slices.ContainsFunc(records, func(record string) bool {
		return strings.TrimSpace(record) == verification.RecordValue()
	}) {
		return store.SSODomainFound
	}

	// Only DNS saying there is no such record says it is gone: a server that
	// did not answer says nothing.
	if refused, ok := errors.AsType[*net.DNSError](err); err == nil || ok && refused.IsNotFound {
		return store.SSODomainAbsent
	}

	return store.SSODomainUnanswered
}

// RecheckDomains looks up again the records of the proved domains not looked up
// for a day.
func (s *Service) RecheckDomains(ctx context.Context) {
	due, err := s.store.SSODomainsDue(ctx, s.now().Add(-model.SSODomainRecheck))
	if err != nil {
		if ctx.Err() == nil {
			s.log.Error("listing SSO domains to look up again failed", "error", err)
		}
		return
	}

	for i := range due {
		if ctx.Err() != nil {
			return
		}
		claimed, err := s.store.ClaimDomainCheck(ctx, &due[i], s.now())
		if err == nil && claimed {
			err = s.checkDomain(ctx, &due[i])
		}
		if err != nil {
			s.log.Error("looking up an SSO domain again failed", "error", err, "domain", due[i].Domain)
		}
	}
}

func lookupTXT(ctx context.Context, name string) ([]string, error) {
	return net.DefaultResolver.LookupTXT(ctx, name)
}
