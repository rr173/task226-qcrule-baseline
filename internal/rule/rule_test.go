package rule_test

import (
	"path/filepath"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

func TestRuleEffectiveAtSurvivesLookup(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "rules.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rules := store.NewRuleStore(db)
	original := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	updated := original.Add(30 * time.Minute)
	r := &model.RuleVersion{ProjectID: 1, Name: "westgard", NSigma: 3, MinSigma: 0.1, EffectiveAt: original}
	if err := rules.Create(r); err != nil {
		t.Fatal(err)
	}
	if err := rules.UpdateEffectiveAt(r.ID, updated); err != nil {
		t.Fatal(err)
	}
	got, err := rules.Get(r.ID)
	if err != nil || !got.EffectiveAt.Equal(updated) {
		t.Fatalf("effective time not persisted: got=%v err=%v", got.EffectiveAt, err)
	}
}

func TestActiveAtRequiresPublishedState(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "rules.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rules := store.NewRuleStore(db)
	r := &model.RuleVersion{ProjectID: 1, Name: "draft", NSigma: 3, MinSigma: 0.1, EffectiveAt: time.Now().Add(-time.Hour)}
	if err := rules.Create(r); err != nil {
		t.Fatal(err)
	}
	if _, err := rules.ActiveAt(1, time.Now()); err == nil {
		t.Fatal("draft rule should not be active")
	}
}
