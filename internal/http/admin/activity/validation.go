package activity

import (
	"net/http"
	"regexp"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/store"
)

var filterInvalid = respond.Define(http.StatusBadRequest, "logs_filter_invalid", respond.Admin)

var actionPattern = regexp.MustCompile(`^[a-z_]{1,64}\.[a-z_]{1,64}$`)

var targetTypePattern = regexp.MustCompile(`^[a-z_]{1,64}$`)

const (
	maxActions     = 200
	maxTargetTypes = 20
	maxIPLength    = 45

	// countLimit is as far as a page's total is counted; past it the panel
	// says "more than".
	countLimit = 1000
)

var actorTypes = map[string]bool{store.ActorAdmin: true, store.ActorUser: true, store.ActorSystem: true}
