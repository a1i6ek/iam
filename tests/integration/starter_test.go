package integration

import (
	"net/http"
	"testing"
)

// The panel's quick setup makes a website, a mobile app and the API they
// call, both allowed every scope of it, all together or not at all, and only
// for an administrator who could make each of them alone.
func TestLiveTheQuickSetupMakesAWebsiteAMobileAppAndTheirAPI(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	request := func(identifier string) map[string]any {
		return map[string]any{
			"name":                 "Avtotet",
			"website_callback_url": "https://avtotet.example/auth/callback",
			"mobile_callback_url":  "kg.avtotet.app:/callback",
			"api_identifier":       identifier,
		}
	}
	count := func() int64 {
		var page struct {
			Total int64 `json:"total"`
		}
		f.super.must(http.StatusOK, http.MethodGet, "/applications", nil, &page)
		return page.Total
	}

	type app struct {
		ID                     string   `json:"id"`
		Name                   string   `json:"name"`
		Profile                string   `json:"profile"`
		RedirectURIs           []string `json:"redirect_uris"`
		PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
		GrantTypes             []string `json:"grant_types"`
	}
	var made struct {
		API struct {
			ID         string `json:"id"`
			Identifier string `json:"identifier"`
		} `json:"api"`
		Website       app    `json:"website"`
		Mobile        app    `json:"mobile"`
		WebsiteSecret string `json:"website_client_secret"`
	}
	before := count()
	f.super.must(http.StatusCreated, http.MethodPost, "/applications/starter", request("https://api.avtotet.example"), &made)

	switch {
	case made.Website.Profile != "web" || made.Website.Name != "Avtotet website" || made.WebsiteSecret == "":
		t.Errorf("the website = %+v with secret %q, want a web application with its secret shown once", made.Website, made.WebsiteSecret)
	case len(made.Website.PostLogoutRedirectURIs) != 1 || made.Website.PostLogoutRedirectURIs[0] != "https://avtotet.example/":
		t.Errorf("the website returns after signing out to %v, want its home page", made.Website.PostLogoutRedirectURIs)
	case made.Mobile.Profile != "native" || len(made.Mobile.RedirectURIs) != 1 || made.Mobile.RedirectURIs[0] != "kg.avtotet.app:/callback":
		t.Errorf("the mobile app = %+v", made.Mobile)
	case made.API.Identifier != "https://api.avtotet.example":
		t.Errorf("the API = %+v", made.API)
	}
	if got := count(); got != before+2 {
		t.Errorf("applications went from %d to %d, want two more", before, got)
	}

	// Both may ask for tokens for it, with every scope it has.
	for _, one := range []app{made.Website, made.Mobile} {
		var access struct {
			APIs []struct {
				ID         string `json:"id"`
				Authorized bool   `json:"authorized"`
				Scopes     []struct {
					Name    string `json:"name"`
					Allowed bool   `json:"allowed"`
				} `json:"scopes"`
			} `json:"apis"`
		}
		f.super.must(http.StatusOK, http.MethodGet, "/applications/"+one.ID+"/apis", nil, &access)
		allowed := 0
		for _, api := range access.APIs {
			if api.ID != made.API.ID {
				continue
			}
			if !api.Authorized {
				t.Errorf("%s may not ask for the API it was made with", one.Name)
			}
			for _, scope := range api.Scopes {
				if scope.Allowed {
					allowed++
				}
			}
		}
		if allowed != 2 {
			t.Errorf("%s is allowed %d of the API's scopes, want read and write", one.Name, allowed)
		}
	}

	t.Run("a taken address makes nothing", func(t *testing.T) {
		before := count()
		var refused problemBody
		if status := f.super.do(http.MethodPost, "/applications/starter", request("https://api.avtotet.example"), &refused); status != http.StatusConflict || refused.Code != "starter_api_taken" {
			t.Errorf("a second set at the same address = %d %+v, want 409 starter_api_taken", status, refused)
		}
		if got := count(); got != before {
			t.Errorf("a refused setup left %d applications behind", got-before)
		}
	})

	t.Run("a callback that is no address makes nothing", func(t *testing.T) {
		before := count()
		body := request("https://api.other.example")
		body["website_callback_url"] = "avtotet website"
		if status := f.super.do(http.MethodPost, "/applications/starter", body, nil); status != http.StatusBadRequest {
			t.Errorf("a website callback that is no address = %d, want 400", status)
		}
		if got := count(); got != before {
			t.Errorf("a refused setup left %d applications behind", got-before)
		}
	})

	t.Run("an administrator who may not make APIs may not use it", func(t *testing.T) {
		manager := f.s.appManager(f.super, f.appID)
		if status := manager.do(http.MethodPost, "/applications/starter", request("https://api.third.example"), nil); status != http.StatusForbidden {
			t.Errorf("the quick setup by one application's manager = %d, want 403", status)
		}
	})
}
