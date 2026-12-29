package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"fiatjaf.com/nostr"
	"fiatjaf.com/nostr/sdk/hints"
	"fiatjaf.com/nostr/sdk/hints/memoryh"
)

func TestSaveAndLoadHints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hints.json")
	alice := nostr.Generate().Public()
	bob := nostr.Generate().Public()

	hdb := memoryh.NewHintDB()
	hdb.Save(alice, "wss://a.example.com", hints.LastFetchAttempt, 1000)
	hdb.Save(alice, "wss://b.example.com", hints.LastInRelayList, 1700000000)
	hdb.Save(bob, "wss://b.example.com", hints.LastInRelayList, 1700000000)
	if err := saveHints(hdb, path); err != nil {
		t.Fatal(err)
	}

	got, err := loadHints(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, pk := range []nostr.PubKey{alice, bob} {
		if g, w := got.TopN(pk, 5), hdb.TopN(pk, 5); len(w) == 0 || !slices.Equal(g, w) {
			t.Errorf("got %v, want %v", g, w)
		}
	}
	// it must be possible to go on with it
	got.Save(bob, "wss://c.example.com", hints.LastInRelayList, 1700000000)
}

func TestLoadBadHints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hints.json")
	for _, content := range []string{
		"", // what older versions wrote
		`{"OrderedRelaysByPubKey":{"xx":[]}}`,
		`{"RelayBySerial":[],"OrderedRelaysByPubKey":{"3bf0c63fcb93463407af97a5e5ee64fa883d107ef9e558472c4eb9aaaefa459d":[{"Relay":3}]}}`,
	} {
		os.WriteFile(path, []byte(content), 0644)
		if _, err := loadHints(path); err == nil {
			t.Errorf("%q must be an error", content)
		}
	}
}
