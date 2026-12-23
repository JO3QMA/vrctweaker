package wailsapp

import (
	"context"
	"errors"
	"testing"
)

func TestUpdateSelfProfile_savedOutcome(t *testing.T) {
	idUC := newAppPresenceIdentity(t, true)
	a := NewApp()
	a.identity = idUC.uc
	a.setInitReadyForTest(context.Background())

	res, err := a.UpdateSelfProfile(SelfProfileUpdateDTO{
		Bio:      "updated bio",
		BioLinks: []string{"HTTP://Example.COM/profile"},
		Pronouns: "they/them",
	})
	if err != nil {
		t.Fatalf("UpdateSelfProfile: %v", err)
	}
	if res.Outcome != SelfProfileUpdateOutcomeSaved {
		t.Fatalf("outcome = %q, want %q", res.Outcome, SelfProfileUpdateOutcomeSaved)
	}
	if res.User == nil || res.User.Bio != "updated bio" || res.User.Pronouns != "they/them" {
		t.Fatalf("user = %+v", res.User)
	}
}

func TestUpdateSelfProfile_partialBioSavedReturnsStructuredOutcome(t *testing.T) {
	idUC := newAppPresenceIdentity(t, true)
	idUC.api.updatePronounsErr = errors.New("pronouns api failed")
	a := NewApp()
	a.identity = idUC.uc
	a.setInitReadyForTest(context.Background())

	res, err := a.UpdateSelfProfile(SelfProfileUpdateDTO{
		Bio:      "bio saved",
		BioLinks: []string{"https://example.com"},
		Pronouns: "she/her",
	})
	if err != nil {
		t.Fatalf("partial save must return structured DTO without error so Wails delivers User; got err=%v", err)
	}
	if res.Outcome != SelfProfileUpdateOutcomePartialBioSaved {
		t.Fatalf("outcome = %q, want %q", res.Outcome, SelfProfileUpdateOutcomePartialBioSaved)
	}
	if res.User == nil || res.User.Bio != "bio saved" {
		t.Fatalf("expected updated user cache in partial result, got %+v", res.User)
	}
}

func TestUpdateSelfProfile_profileFailureReturnsError(t *testing.T) {
	wantErr := errors.New("profile api failed")
	idUC := newAppPresenceIdentity(t, true)
	idUC.api.updateProfileErr = wantErr
	a := NewApp()
	a.identity = idUC.uc
	a.setInitReadyForTest(context.Background())

	if _, err := a.UpdateSelfProfile(SelfProfileUpdateDTO{Bio: "x"}); !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}
