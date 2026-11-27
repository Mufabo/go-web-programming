package main

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	valid := Registration{Name: "Ada Lovelace", Address: "1 Analytical Way", Email: "ada@example.com"}
	if errs := valid.Validate(); len(errs) != 0 {
		t.Fatalf("%+v is valid, but Validate returned %v", valid, errs)
	}

	cases := []struct {
		name  string
		edit  func(*Registration)
		field string
	}{
		{"name too short", func(r *Registration) { r.Name = "Bob" }, "name"},
		{"name of three letters with an accent", func(r *Registration) { r.Name = "Åsa" }, "name"},
		{"name too long", func(r *Registration) { r.Name = strings.Repeat("x", 51) }, "name"},
		{"address too short", func(r *Registration) { r.Address = "Rd" }, "address"},
		{"address too long", func(r *Registration) { r.Address = strings.Repeat("y", 51) }, "address"},
		{"email without @", func(r *Registration) { r.Email = "ada.example.com" }, "email"},
		{"email with two @", func(r *Registration) { r.Email = "ada@foo@example.com" }, "email"},
		{"email with a display name", func(r *Registration) { r.Email = "Ada <ada@example.com>" }, "email"},
		{"empty email", func(r *Registration) { r.Email = "" }, "email"},
	}
	for _, c := range cases {
		r := valid
		c.edit(&r)
		errs := r.Validate()
		if errs[c.field] == "" {
			t.Errorf("%s: Validate should report an error for %q", c.name, c.field)
		}
		if len(errs) != 1 {
			t.Errorf("%s: only %q is invalid, but Validate reported %v", c.name, c.field, errs)
		}
	}

	edge := Registration{Name: "Åsaa", Address: strings.Repeat("ä", 50), Email: "a@b.fi"}
	if errs := edge.Validate(); len(errs) != 0 {
		t.Errorf("lengths count characters, not bytes: %+v is valid, but Validate returned %v", edge, errs)
	}
}
