package codec

import "testing"

// benchText approximates a realistic LLM request payload: prose mixed with
// code, punctuation, contractions, and some non-ASCII content, repeated to a
// size representative of a context-window token-counting call.
const benchTextUnit = `The quick brown fox jumps over the lazy dog. It's a classic pangram used
to test fonts and, occasionally, tokenizers. Consider the following snippet:

func formatAgentRequest(ctx context.Context, msgs []Message) (*Request, error) {
	// summarize.SummarizeMessagesForContextWindow trims history to fit the
	// model's context budget before we call GenerateStreamingOutput.
	if len(msgs) == 0 {
		return nil, errors.New("no messages to summarize")
	}
	return &Request{Messages: msgs}, nil
}

Café, naïve, résumé — accented Latin text shows up constantly in real user
input, as does mixed-script content like 你好世界 and emoji reactions 👍🎉.
`

func benchText(repeat int) string {
	s := ""
	for i := 0; i < repeat; i++ {
		s += benchTextUnit
	}
	return s
}

func BenchmarkTokenizeO200kBase(b *testing.B) {
	benchmarkTokenize(b, NewO200kBase())
}

func BenchmarkTokenizeCl100kBase(b *testing.B) {
	benchmarkTokenize(b, NewCl100kBase())
}

func BenchmarkTokenizeR50kBase(b *testing.B) {
	benchmarkTokenize(b, NewR50kBase())
}

func benchmarkTokenize(b *testing.B, c *Codec) {
	text := benchText(20)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Count(text); err != nil {
			b.Fatal(err)
		}
	}
}
