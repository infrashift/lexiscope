// The spelling ruleset (ADR-0017). SPELL-01 reports each word of the
// misspellings list (misspellings.cue) and names the correct word.
//
// The ruleset sets no name, so a load with ste-100 keeps the name ste-100.
// Each value that a user can change is a default (*value). A user file adds
// an entry to the list with `misspellings: {key: "word"}`, and keeps a word
// from a finding with `rules: "SPELL-01": params: exceptions: {word: true}`.

rules: "SPELL-01": {
	severity: *"warning" | #Severity
	scope:    "token"
	check:    "misspellings"
	title:    "Spell each word correctly"
	message:  "\"{term}\" is a misspelling. Use \"{replacement}\"."
	params: {}
}
