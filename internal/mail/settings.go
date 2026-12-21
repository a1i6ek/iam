package mail

import (
	"context"
	"fmt"
	"net/mail"

	"github.com/a1i6ek/iam/internal/config"
	"github.com/a1i6ek/iam/internal/crypto/jose"
	"github.com/a1i6ek/iam/internal/model"
)

type Store interface {
	MailSettings(ctx context.Context) (*model.MailSettings, error)
	Organization(ctx context.Context) (*model.Organization, error)
}

type Opener interface {
	OpenFor(where jose.Context, sealed []byte) ([]byte, error)
}

// FromStore reads the settings for each message: the Mail page's, and the
// organisation's name and logo to head it, the logo addressed under
// signInURL. The organisation is a cached read.
func FromStore(st Store, opener Opener, signInURL string) Source {
	return func(ctx context.Context) (Settings, error) {
		stored, err := st.MailSettings(ctx)
		if err != nil {
			return Settings{}, err
		}

		password := ""
		if len(stored.Password) > 0 {
			plain, err := opener.OpenFor(stored.PasswordWhere(), stored.Password)
			if err != nil {
				return Settings{}, fmt.Errorf("unseal the mail password: %w", err)
			}
			password = string(plain)
		}

		settings := Of(*stored, password)
		if organization, err := st.Organization(ctx); err == nil {
			settings.Brand = BrandOf(organization, signInURL)
			// No name of its own: mail is from the organisation.
			if settings.FromName == "" {
				settings.FromName = organization.Name
			}
		}

		return settings, nil
	}
}

func Of(stored model.MailSettings, password string) Settings {
	return Settings{
		Enabled:     stored.IsEnabled,
		Host:        stored.Host,
		Port:        stored.Port,
		Encryption:  Encryption(stored.Encryption),
		Username:    stored.Username,
		Password:    password,
		FromAddress: stored.FromAddress,
		FromName:    stored.FromName,
	}
}

const implicitTLSPort = 465

func Seed(cfg config.Mail) (model.MailSettings, string) {
	settings := model.DefaultMailSettings()
	settings.IsEnabled = cfg.Host != ""
	settings.Host = cfg.Host
	settings.Username = cfg.Username

	if cfg.Port > 0 {
		settings.Port = cfg.Port
	}
	if settings.Port == implicitTLSPort {
		settings.Encryption = model.MailTLS
	}

	if parsed, err := mail.ParseAddress(cfg.From); err == nil {
		settings.FromAddress = parsed.Address
		settings.FromName = parsed.Name
	}

	return settings, cfg.Password
}
