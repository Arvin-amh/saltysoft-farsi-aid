package main

var splitters = map[rune]struct{}{
	' ': {}, '\u200c': {}, '\u2009': {}, '\n': {}, '\t': {}, '.': {}, ',': {}, ';': {}, '?': {}, '!': {}, '،': {},
	'؛': {}, '؟': {}, '(': {}, ')': {}, '0': {}, '1': {}, '2': {}, '3': {}, '4': {}, '5': {}, '6': {}, '7': {},
	'8': {}, '9': {}, '۰': {}, '۱': {}, '۲': {}, '۳': {}, '۴': {}, '۵': {}, '۶': {}, '۷': {}, '۸': {}, '۹': {},
	'#': {}, '-': {}, '_': {},
}

// List of Persian prepositions to filter out.
// You can expand this set with additional common prepositions.
var persianPrepositions = map[string]struct{}{
	"از":     {},
	"به":     {},
	"در":     {},
	"با":     {},
	"برای":   {},
	"تا":     {},
	"بود":    {},
	"شد":     {},
	"هست":    {},
	"بدون":   {},
	"کرد":    {},
	"نزد":    {},
	"بجز":    {},
	"علیرغم": {},
	"است":    {},
}

// Token holds positional information about a tokenized word.
type Token struct {
	Start int
	End   int
	Word  string
}

// PositionalTokenizer tokenizes text into positions and words.
type PositionalTokenizer struct{}

// Tokenize splits text into tokens, ignoring defined splitters.
func Tokenize(text string) []Token {
	if len(text) == 0 {
		return nil
	}
	var result []Token
	var start *int
	for i, r := range text {
		if _, ok := splitters[r]; ok {
			if start != nil {
				word := text[*start:i]
				result = append(result, Token{*start, i - 1, word})
				start = nil
			}
		} else {
			if start == nil {
				temp := i
				start = &temp
			}
		}
	}
	if start != nil {
		word := text[*start:len(text)]
		result = append(result, Token{*start, len(text), word})
	}
	return result
}

// FilterPersianPrepositions removes tokens that match known Persian prepositions.
func FilterPersianPrepositions(tokens []Token) []Token {
	var filtered []Token
	for _, token := range tokens {
		if _, isPreposition := persianPrepositions[token.Word]; !isPreposition {
			filtered = append(filtered, token)
		}
	}
	return filtered
}

func processText(text string) []TokenMeaning {
	// Tokenize the text
	tokens := Tokenize(text)
	//fmt.Print(text)
	// Filter out Persian prepositions
	tokens = FilterPersianPrepositions(tokens)
	//fmt.Printf("Tokens: %s", tokens[0].Word)
	// Prepare the result
	var tokenMeanings []TokenMeaning
	for _, token := range tokens {
		// Use the token.Word field for Trie search
		if meanings, found := globalTrie.Search(token.Word); found {
			tokenMeanings = append(tokenMeanings, TokenMeaning{
				Token:   token.Word,
				Meaning: meanings["meanings"],
			})
		}
	}
	return tokenMeanings
}

//func main() {
//	tokenizer := &PositionalTokenizer{}
//	text := "این متن از چند کلمه تشکیل شده است. به همین سادگی."
//	tokens := tokenizer.Tokenize(text)
//	fmt.Println("All Tokens:")
//	for _, t := range tokens {
//		fmt.Printf("%+v\n", t)
//	}
//
//	filteredTokens := FilterPersianPrepositions(tokens)
//	fmt.Println("\nFiltered Tokens (prepositions removed):")
//	for _, t := range filteredTokens {
//		fmt.Printf("%+v\n", t)
//	}
//}
