package app

import (
	"net/http"
	"testing"
	"time"
)

func TestAServerBoundsEveryPartOfAConnection(t *testing.T) {
	server := newServer(":8080", http.NewServeMux())

	timeouts := []struct {
		name  string
		value time.Duration
	}{
		{"ReadHeaderTimeout", server.ReadHeaderTimeout},
		{"ReadTimeout", server.ReadTimeout},
		{"WriteTimeout", server.WriteTimeout},
		{"IdleTimeout", server.IdleTimeout},
	}

	for _, timeout := range timeouts {
		if timeout.value <= 0 {
			t.Errorf("%s is %v, want a deadline", timeout.name, timeout.value)
		}
	}

	if server.WriteTimeout <= server.ReadTimeout {
		t.Errorf("WriteTimeout %v is not longer than ReadTimeout %v", server.WriteTimeout, server.ReadTimeout)
	}
}
