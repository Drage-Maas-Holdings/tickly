package main

import (
	"maps"
	"testing"
)

// TestLoadConfigRefusesEmptyAPIURLAndToken covers the done-when rule that the server does not
// start without API_URL or STAFF_TOKEN.
func TestLoadConfigRefusesEmptyAPIURLAndToken(t *testing.T) {
	base := map[string]string{"LISTEN": ":9000", "API_URL": "http://api", "STAFF_TOKEN": "secret"}
	getenv := func(env map[string]string) func(string) string {
		return func(key string) string { return env[key] }
	}

	config, err := loadConfig(getenv(base))
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if config.listen != ":9000" || config.apiURL != "http://api" || config.staffToken != "secret" {
		t.Errorf("config is %+v, want the values from the environment", config)
	}

	for _, key := range []string{"API_URL", "STAFF_TOKEN"} {
		env := maps.Clone(base)
		delete(env, key)
		if _, err := loadConfig(getenv(env)); err == nil {
			t.Errorf("loadConfig accepts an empty %s", key)
		}
	}
}
