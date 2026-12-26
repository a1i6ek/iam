package http

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/a1i6ek/iam/internal/model"
)

func TestThePagesKnowThePasswordLengths(t *testing.T) {
	cases := []struct {
		file    string
		pattern string
		want    int
	}{
		{"../../web/auth/src/lib/constants.ts", `passwordMin: (\d+)`, model.MinUserPasswordLength},
		{"../../web/auth/src/lib/constants.ts", `passwordMax: (\d+)`, model.MaxPasswordLength},
		{"../../web/my/src/lib/constants.ts", `passwordMin: (\d+)`, model.MinUserPasswordLength},
		{"../../web/my/src/lib/constants.ts", `passwordMax: (\d+)`, model.MaxPasswordLength},
		{"../../web/admin/src/lib/constants.ts", `MIN_ADMIN_PASSWORD = (\d+)`, model.MinAdminPasswordLength},
		{"../../web/admin/src/lib/constants.ts", `MIN_USER_PASSWORD = (\d+)`, model.MinUserPasswordLength},
	}

	for _, c := range cases {
		t.Run(c.file+" "+c.pattern, func(t *testing.T) {
			found := regexp.MustCompile(c.pattern).FindStringSubmatch(read(t, c.file))
			if found == nil {
				t.Fatalf("%s says nothing matching %s", c.file, c.pattern)
			}
			if got, _ := strconv.Atoi(found[1]); got != c.want {
				t.Errorf("%s says %d, the server %d", c.file, got, c.want)
			}
		})
	}
}
