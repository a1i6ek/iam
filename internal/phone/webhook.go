package phone

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/a1i6ek/iam/internal/crypto/jose"
)

func WebhookVerifyToken(sealer *jose.Sealer) string {
	return base64.RawURLEncoding.EncodeToString(sealer.Tag("whatsapp_webhook_verify", nil))
}

// ValidSignature says whether header (X-Hub-Signature-256, "sha256=<hex>")
// is the HMAC-SHA256 of body under the app's secret, compared in constant
// time.
func ValidSignature(secret, body []byte, header string) bool {
	digest, found := strings.CutPrefix(header, "sha256=")
	if !found || len(secret) == 0 {
		return false
	}
	got, err := hex.DecodeString(digest)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write(body)

	return hmac.Equal(got, mac.Sum(nil))
}

type Report struct {
	Status string
	At     time.Time
	// Failure is Meta's error code and title for a failed message, such as
	// "131026 Message undeliverable"; "" otherwise.
	Failure string
}

var ReportStatuses = []string{"sent", "delivered", "read", "failed", "other"}

func ReadWebhook(body []byte, phoneNumberID string) ([]Report, error) {
	var hook struct {
		Entry []struct {
			Changes []struct {
				Field string `json:"field"`
				Value struct {
					Metadata struct {
						PhoneNumberID string `json:"phone_number_id"`
					} `json:"metadata"`
					Statuses []struct {
						Status    string `json:"status"`
						Timestamp string `json:"timestamp"`
						Errors    []struct {
							Code  int    `json:"code"`
							Title string `json:"title"`
						} `json:"errors"`
					} `json:"statuses"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(body, &hook); err != nil {
		return nil, fmt.Errorf("a webhook that is not Meta's JSON: %w", err)
	}

	var reports []Report
	for _, entry := range hook.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" || phoneNumberID == "" || change.Value.Metadata.PhoneNumberID != phoneNumberID {
				continue
			}
			for _, status := range change.Value.Statuses {
				report := Report{Status: "other", At: unixTime(status.Timestamp)}
				for _, known := range ReportStatuses {
					if status.Status == known {
						report.Status = known
					}
				}
				if report.Status == "failed" {
					report.Failure = "failed"
					if len(status.Errors) > 0 {
						report.Failure = strings.TrimSpace(fmt.Sprintf("%d %s", status.Errors[0].Code, status.Errors[0].Title))
					}
				}
				reports = append(reports, report)
			}
		}
	}

	return reports, nil
}

func unixTime(seconds string) time.Time {
	parsed, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil || parsed <= 0 {
		return time.Time{}
	}
	return time.Unix(parsed, 0).UTC()
}
