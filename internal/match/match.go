// Package match scores a query term against a piece of text. The gallery's
// sidebar and the kit's command palette both score through it, so the two
// searches accept the same loose queries in Chinese and English. It compares
// strings only: the callers own what is searchable and how results are ranked.
package match

import (
	"slices"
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

// Range is a run of runes in a field, from Start up to End, end exclusive.
type Range struct {
	Start, End int
}

// Occurrences returns the runs of field where term appears literally, in
// order and without overlap. Both strings must already be lowercased, as for
// Score.
func Occurrences(field, term string) []Range {
	if term == "" {
		return nil
	}
	runes, want := []rune(field), []rune(term)
	var out []Range
	for at := 0; at+len(want) <= len(runes); {
		if !slices.Equal(runes[at:at+len(want)], want) {
			at++
			continue
		}
		out = append(out, Range{Start: at, End: at + len(want)})
		at += len(want)
	}
	return out
}

// Ranges returns the rune runs of field that term matches, following Score:
// every occurrence of a literal substring, otherwise the characters of the
// word whose loose match scores highest. Both strings must already be
// lowercased, as for Score.
func Ranges(field, term string) []Range {
	if term == "" {
		return nil
	}
	if found := Occurrences(field, term); len(found) > 0 {
		return found
	}
	if utf8.RuneCountInString(term) < 2 {
		return nil
	}
	runes, want := []rune(field), []rune(term)
	var best []Range
	bestScore := 0
	for at := 0; at < len(runes); {
		for at < len(runes) && unicode.IsSpace(runes[at]) {
			at++
		}
		end := at
		for end < len(runes) && !unicode.IsSpace(runes[end]) {
			end++
		}
		if end > at {
			if score, hits, ok := subsequenceScoreRunes(runes[at:end], want); ok &&
				(best == nil || score > bestScore) {
				bestScore = score
				best = make([]Range, len(hits))
				for i, hit := range hits {
					best[i] = Range{Start: at + hit, End: at + hit + 1}
				}
			}
		}
		at = end
	}
	return best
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
	score, _, ok := subsequenceScoreRunes([]rune(word), []rune(term))
	return score, ok
}

// subsequenceScoreRunes is subsequenceScoreOf over runes, also reporting where
// each wanted rune landed so a caller can mark the match.
func subsequenceScoreRunes(runes, wanted []rune) (int, []int, bool) {
	score, gaps, run, at := subsequenceScore, 0, 0, 0
	hits := make([]int, 0, len(wanted))
	for _, want := range wanted {
		found := -1
		for j := at; j < len(runes); j++ {
			if runes[j] == want {
				found = j
				break
			}
		}
		if found < 0 {
			return 0, nil, false
		}
		hits = append(hits, found)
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
		return 0, nil, false
	}
	return score - 2*gaps, hits, true
}
