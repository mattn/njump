package main

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"fiatjaf.com/nostr"
	"fiatjaf.com/nostr/sdk/hints/memoryh"
)

// hintsDump is how the hints are saved: a nostr.PubKey can't be the key of a
// JSON object, so they are written as hex.
type hintsDump struct {
	RelayBySerial         []string
	OrderedRelaysByPubKey map[string][]memoryh.RelayEntry
}

func loadHints(path string) (*memoryh.HintDB, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var dump hintsDump
	if err := json.Unmarshal(b, &dump); err != nil {
		return nil, err
	}

	hdb := memoryh.NewHintDB()
	hdb.RelayBySerial = append(hdb.RelayBySerial, dump.RelayBySerial...)
	for key, entries := range dump.OrderedRelaysByPubKey {
		pubkey, err := nostr.PubKeyFromHex(key)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.Relay < 0 || entry.Relay >= len(hdb.RelayBySerial) {
				return nil, os.ErrInvalid
			}
		}
		hdb.OrderedRelaysByPubKey[pubkey] = entries
	}
	return hdb, nil
}

func saveHints(hdb *memoryh.HintDB, path string) error {
	hdb.Lock()
	dump := hintsDump{
		RelayBySerial:         hdb.RelayBySerial,
		OrderedRelaysByPubKey: make(map[string][]memoryh.RelayEntry, len(hdb.OrderedRelaysByPubKey)),
	}
	for pubkey, entries := range hdb.OrderedRelaysByPubKey {
		dump.OrderedRelaysByPubKey[pubkey.Hex()] = entries
	}
	b, err := json.Marshal(dump)
	hdb.Unlock()
	if err != nil {
		return err
	}

	// in the same directory, as a rename doesn't work across filesystems
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// save these things to a file so we can reload them later
func outboxHintsFileLoaderSaver(ctx context.Context) {
	if hdb, err := loadHints(s.HintsMemoryDumpPath); err == nil {
		sys.Hints = hdb
	} else if !os.IsNotExist(err) {
		log.Warn().Err(err).Str("path", s.HintsMemoryDumpPath).Msg("failed to load outbox hints file")
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute * 5):
		}

		if err := saveHints(sys.Hints.(*memoryh.HintDB), s.HintsMemoryDumpPath); err != nil {
			log.Error().Err(err).Str("path", s.HintsMemoryDumpPath).Msg("failed to save outbox hints file")
			time.Sleep(time.Hour)
		}
	}
}
