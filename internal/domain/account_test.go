package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func valid() Registration {
	return Registration{
		Username: "momo", Email: "momo@example.com", FirstName: "Momo", LastName: "D’Angelo-Rossi",
		BirthDate: "2000-02-29", Password: "purple teapot moon",
	}
}

func nothingCommon(string) bool { return false }

func TestValidRegistration(t *testing.T) {
	r := valid()
	r.Username, r.FirstName = "  momo ", " José "
	a, err := r.Check(today, nothingCommon)
	if err != nil {
		t.Fatal(err)
	}
	if a.Username != "momo" || a.FirstName != "José" {
		t.Errorf("spaces around values should go: %+v", a)
	}
}

func TestRegistrationProblems(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Registration)
		field  string
	}{
		"short username":   {func(r *Registration) { r.Username = "mo" }, "username"},
		"markup username":  {func(r *Registration) { r.Username = "<b>momo" }, "username"},
		"no at":            {func(r *Registration) { r.Email = "momo.example.com" }, "email"},
		"no top domain":    {func(r *Registration) { r.Email = "momo@localhost" }, "email"},
		"header injection": {func(r *Registration) { r.Email = "momo@example.com\r\nBcc: a@example.com" }, "email"},
		"two addresses":    {func(r *Registration) { r.Email = "a@example.com,b@example.com" }, "email"},
		"no first name":    {func(r *Registration) { r.FirstName = " " }, "firstName"},
		"script name":      {func(r *Registration) { r.LastName = "<script>" }, "lastName"},
		"only dashes":      {func(r *Registration) { r.LastName = "--" }, "lastName"},
		"line in name":     {func(r *Registration) { r.LastName = "a\nb" }, "lastName"},
		"not a date":       {func(r *Registration) { r.BirthDate = "2001-02-29" }, "birthDate"},
		"future":           {func(r *Registration) { r.BirthDate = "2030-01-01" }, "birthDate"},
		"17, 18 tomorrow":  {func(r *Registration) { r.BirthDate = "2008-12-28" }, "birthDate"},
		"weak password":    {func(r *Registration) { r.Password = "short" }, "password"},
	} {
		r := valid()
		c.change(&r)
		_, err := r.Check(today, nothingCommon)
		var e *Error
		if !errors.As(err, &e) || len(e.Fields) != 1 || e.Fields[c.field] == "" {
			t.Errorf("%s: got %+v", name, e)
		}
	}
	r := valid()
	r.BirthDate = "2008-12-27"
	if _, err := r.Check(today, nothingCommon); err != nil {
		t.Errorf("an 18th birthday today is old enough: %v", err)
	}
}

func TestPasswordProblem(t *testing.T) {
	words := map[string]bool{"password": true, "sunshine": true, "perche": true, "letmein": true, "1q2w3e4r": true, "hello": true}
	common := func(w string) bool { return words[w] }
	owner := Account{Username: "momo_mochi", Email: "tarta.ruga@example.com", FirstName: "Beatrice", LastName: "Rossi"}
	for _, bad := range []string{
		"", "short", strings.Repeat("abcde", 26), "aaaaaaaaaa", "abababab", "\xff\xfe12345678",
		"password", "PASSWORD", "Password123!", "p4ssw0rd", "P@$$w0rd99", "$unshine", "$unshine12", "123sunshine",
		"perché2024", "1etmein!!", "1q2w3e4r", "1234567890", "!!12--34??", "he11o12345",
		"momo_mochi", "Momo_Mochi1", "beatrice", "Beatrice99", "beatricerossi", "tarta.ruga", "tarta.ruga@example.com",
	} {
		if PasswordProblem(bad, owner, common) == "" {
			t.Errorf("%q was accepted", bad)
		}
	}
	for _, good := range []string{"purple teapot moon", "sunshine password", "vK9#tq2LmZ", "ニャンコとおもちと月"} {
		if problem := PasswordProblem(good, owner, common); problem != "" {
			t.Errorf("%q was refused: %s", good, problem)
		}
	}
}
