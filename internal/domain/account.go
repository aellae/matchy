package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MinimumAge is the age at which people may join.
const MinimumAge = 18

// Account is what a person signs in with. The public profile is separate.
type Account struct {
	ID           string
	Username     string
	Email        string
	FirstName    string
	LastName     string
	BirthDate    time.Time
	PasswordHash string
	Confirmed    bool
}

// Registration is a filled-in registration form.
type Registration struct {
	Username, Email, FirstName, LastName, BirthDate, Password string
}

var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)
	// Simple on purpose: only the confirmation email proves that an address
	// works. This catches typos and anything that could break a mail header.
	emailPattern = regexp.MustCompile(`^[A-Za-z0-9.!#$%&'*+/=?^_{|}~-]{1,64}@([A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,63}$`)
)

// Check validates the form and returns the account it describes, still without
// a password hash.
func (r Registration) Check(now time.Time, common func(string) bool) (Account, error) {
	a := Account{
		Username:  strings.TrimSpace(r.Username),
		Email:     strings.TrimSpace(r.Email),
		FirstName: strings.TrimSpace(r.FirstName),
		LastName:  strings.TrimSpace(r.LastName),
	}
	p := Problems{}
	if !ValidUsername(a.Username) {
		p.Add("username", "Use 3 to 20 letters, numbers, dashes or underscores.")
	}
	if !ValidEmail(a.Email) {
		p.Add("email", "This doesn't look like an email address.")
	}
	checkName(p, "firstName", a.FirstName)
	checkName(p, "lastName", a.LastName)

	birth, err := time.Parse(time.DateOnly, r.BirthDate)
	switch {
	case err != nil || birth.After(now) || Age(birth, now) > 120:
		p.Add("birthDate", "Enter your real date of birth.")
	case Age(birth, now) < MinimumAge:
		p.Add("birthDate", "You must be 18 or older to join Matchy.")
	}
	a.BirthDate = birth

	if problem := PasswordProblem(r.Password, a, common); problem != "" {
		p.Add("password", problem)
	}
	return a, p.Err()
}

// ValidUsername reports whether a username has the allowed form.
func ValidUsername(username string) bool { return usernamePattern.MatchString(username) }

// ValidEmail reports whether an address has the usual form.
func ValidEmail(email string) bool {
	return len(email) <= 254 && emailPattern.MatchString(email) &&
		!strings.Contains(email, "..") && !strings.HasPrefix(email, ".") && !strings.Contains(email, ".@")
}

func checkName(p Problems, field, name string) {
	if n := utf8.RuneCountInString(name); n < 1 || n > 50 {
		p.Add(field, "Use 1 to 50 letters.")
		return
	}
	hasLetter := false
	for _, r := range name {
		letter := unicode.IsLetter(r)
		hasLetter = hasLetter || letter
		if !letter && !unicode.IsMark(r) && !strings.ContainsRune(" '’-.", r) {
			p.Add(field, "Use only letters, spaces, apostrophes, dashes and dots.")
			return
		}
	}
	if !hasLetter {
		p.Add(field, "Use at least one letter.")
	}
}

// Age returns the number of birthdays between birth and today.
func Age(birth, today time.Time) int {
	age := today.Year() - birth.Year()
	if today.Month() < birth.Month() || (today.Month() == birth.Month() && today.Day() < birth.Day()) {
		age--
	}
	return age
}
