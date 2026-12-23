// Package reportreason enumerates why something was reported.
package reportreason

const (
	Harassment = "harassment"
	Hate       = "hate"
	Sexual     = "sexual"
	SelfHarm   = "self_harm"
	Violence   = "violence"
	Spam       = "spam"
	// HarmfulAdvice and Inaccurate are offered for AI replies.
	HarmfulAdvice = "harmful_advice"
	Inaccurate    = "inaccurate"
	Other         = "other"
)

func Values() []string {
	return []string{Harassment, Hate, Sexual, SelfHarm, Violence, Spam, HarmfulAdvice, Inaccurate, Other}
}
