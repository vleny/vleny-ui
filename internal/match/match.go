// Package match scores a query term against a piece of text. The gallery's
// sidebar and the kit's command palette both score through it, so the two
// searches accept the same loose queries in Chinese and English. It compares
// strings only: the callers own what is searchable and how results are ranked.
package match

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// substringScore is where an exact substring match starts.
	substringScore = 600
	// subsequenceScore is where an in-order match starts, well below any
	// substring, so a literal hit always ranks above a loose one.
	subsequenceScore = 200
	// runeScore rewards a longer term, which says more about the row.
	runeScore = 10
)

// Score scores how well a lowercased term matches a lowercased field. A field
// holding the term as a substring scores highest, more so at the start of the
// field, at the start of a word, and when the term is the whole field. Without
// a substring, the term still matches when its characters appear in one word of
// the field in order, which catches a skipped letter or two; that score falls
// with the gaps it skips, and a word too scattered to hold the term rejects it.
// A one-character term only ever matches literally, since any field would
// otherwise hold it.
//
// Both strings must already be lowercased: callers prepare their searchable
// text once, and a per-frame match should not fold case again.
func Score(field, term string) (int, bool) {
	if at := strings.Index(field, term); at >= 0 {
		score := substringScore + runeScore*utf8.RuneCountInString(term)
		switch {
		case at == 0 && len(term) == len(field):
			score += 400
		case at == 0:
			score += 200
		case atWordStart(field[:at]):
			score += 100
		}
		return score, true
	}
	if utf8.RuneCountInString(term) < 2 {
		return 0, false
	}
	// A loose match stays inside one word. Letting it cross a space would
	// stitch "date" out of "data metric" and turn every long note into a hit.
	best, found := 0, false
	for word := range strings.FieldsSeq(field) {
		if s, ok := subsequenceScoreOf(word, term); ok {
			found = true
			best = max(best, s)
		}
	}
	return best, found
}

// atWordStart reports whether a match after prefix begins a word: the
// character before it is a separator, or it is a Han character, which stands
// alone as a word. The prefix ends at a known match start, which sits on a rune
// boundary, so the last rune decodes cleanly.
func atWordStart(prefix string) bool {
	r, _ := utf8.DecodeLastRuneInString(prefix)
	return !unicode.IsLetter(r) || unicode.In(r, unicode.Han)
}

// subsequenceScoreOf scores term against word when its runes appear there in
// order. Unbroken runs earn more and skipped characters cost a little; a term
// that skips more characters than it has is too weak to be a match, which keeps
// the loose path from finding every row in a long note.
func subsequenceScoreOf(word, term string) (int, bool) {
	runes := []rune(word)
	wanted := []rune(term)
	score, gaps, run, at := subsequenceScore, 0, 0, 0
	for _, want := range wanted {
		found := -1
		for j := at; j < len(runes); j++ {
			if runes[j] == want {
				found = j
				break
			}
		}
		if found < 0 {
			return 0, false
		}
		if skipped := found - at; skipped == 0 {
			run++
			score += min(run, 6) * 20
		} else {
			run = 0
			gaps += skipped
			score += runeScore
		}
		at = found + 1
	}
	if gaps > 3*len(wanted)/2 {
		return 0, false
	}
	return score - 2*gaps, true
}
