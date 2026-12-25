package strings
import "unicode/utf8"

type TextStats struct {
	ByteLength int
	RuneCount  int
}

func AnalyzeText(s string) TextStats {
	// TODO: implement
	// Read README.md for the instructions
	bytelength := len(s)
	runecount := utf8.RuneCountInString(s)
	return TextStats{
		ByteLength: bytelength,
		RuneCount: runecount,
	}
}

func RuneFrequencies(s string) map[rune]int {
	// TODO: implement
	// Read README.md for the instructions
	counts := make(map[rune]int)
	for _, ch := range s{
		counts[ch]++
	}
	return counts
}

func FirstRunePosition(s string, target rune) int {
	// TODO: implement
	// Read README.md for the instructions
	for i, ch := range s{
		if ch == target {
			return i
		}
	}
	return -1
}

func ExtractRunes(s string) []rune {
	// TODO: implement
	// Read README.md for the instructions
	empty := []rune{}
	for _, ch := range s{
		empty = append(empty, ch)
	}
	return empty
}

func HasOnlyASCII(s string) bool {
	// TODO: implement
	// Read README.md for the instructions
	for _, ch := range s{
		if ch > 127{
			return false
		}
	}
	return true
}
