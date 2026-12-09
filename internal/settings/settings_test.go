package settings

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckKeepsSecretValuesOutOfErrors(t *testing.T) {
	old := Defs
	t.Cleanup(func() { Defs = old })
	echo := func(v string) error { return errors.New("bad " + v) }
	Defs = []Def{{Key: "token", Secret: true, Validate: echo}, {Key: "name", Validate: echo}}
	s := Store{Getenv: func(string) string { return "" }}

	secret := "hunter2"
	err := s.Check(map[string]*string{"token": &secret})
	if !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), secret) {
		t.Fatalf("secret: %v", err)
	}
	name := "x"
	if err := s.Check(map[string]*string{"name": &name}); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "bad x") {
		t.Fatalf("plain: %v", err)
	}
}
