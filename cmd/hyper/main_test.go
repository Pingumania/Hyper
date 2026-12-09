package main

import "testing"

func TestLoadConfig(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	c, err := loadConfig(env(map[string]string{"HYPER_PUBLIC_URL": "https://hyper.example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != ":8080" || c.DataDir != "/data" {
		t.Errorf("defaults = %+v", c)
	}

	for name, m := range map[string]map[string]string{
		"no public URL":          {},
		"relative public URL":    {"HYPER_PUBLIC_URL": "hyper.example.com"},
		"admin without password": {"HYPER_PUBLIC_URL": "https://hyper.example.com", "HYPER_ADMIN_USERNAME": "admin"},
	} {
		if _, err := loadConfig(env(m)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
