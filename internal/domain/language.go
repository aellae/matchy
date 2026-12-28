package domain

// Language is a language the site speaks.
type Language string

// The texts in the code are English. The others are translations of them.
const (
	English Language = "en"
	Italian Language = "it"
)
