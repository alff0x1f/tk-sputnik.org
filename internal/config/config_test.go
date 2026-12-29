package config

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadUsesDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{Addr: ":8000", DatabaseURL: "postgres://db", MediaDir: "media"}); cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Error("expected an error without DATABASE_URL")
	}
}
