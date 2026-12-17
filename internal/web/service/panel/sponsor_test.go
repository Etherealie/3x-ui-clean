package panel

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCleanSponsorsEmpty(t *testing.T) {
	list, err := (&PanelService{}).GetSponsors()
	if err != nil || list == nil || list.Contact != "" || list.Sponsors == nil || len(list.Sponsors) != 0 {
		t.Fatalf("expected empty sponsor list, got %+v, %v", list, err)
	}
	body, err := json.Marshal(list)
	if err != nil || string(body) != `{"sponsors":[]}` {
		t.Fatalf("unexpected sponsor response: %s, %v", body, err)
	}
}

func TestCleanSponsorLogoDisabled(t *testing.T) {
	for _, name := range []string{"ad.png", "../ad.png", ""} {
		body, mime, err := (&PanelService{}).GetSponsorLogo(name)
		if body != nil || mime != "" || !errors.Is(err, ErrSponsorLogoUnknown) {
			t.Fatalf("logo should be disabled: %q, %q, %v", body, mime, err)
		}
	}
}
