package shared

import (
	"strings"
	"testing"
)

type namedOrigin struct{ accepts bool }

func (o namedOrigin) Accepts(string) bool            { return o.accepts }
func (o namedOrigin) Fetch(string) (Checkout, error) { return Checkout{}, nil }

func TestRegistrySelectsTheOnlyOriginThatAccepts(t *testing.T) {
	registry := Registry{"a": namedOrigin{false}, "b": namedOrigin{true}}
	origin, err := registry.Select("x")
	if err != nil || origin != registry["b"] {
		t.Errorf("Select() = %v, %v", origin, err)
	}
}

func TestRegistrySelectFailsClosed(t *testing.T) {
	if _, err := (Registry{"a": namedOrigin{false}}).Select("x"); err == nil || !strings.Contains(err.Error(), "neither an existing directory") {
		t.Errorf("no origin: %v", err)
	}
	if _, err := (Registry{"b": namedOrigin{true}, "a": namedOrigin{true}}).Select("x"); err == nil || !strings.Contains(err.Error(), "a, b all accept") {
		t.Errorf("two origins: %v", err)
	}
}
