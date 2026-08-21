package tokenizer_test

import (
	"testing"

	"github.com/tiktoken-go/tokenizer"
)

type testCase struct {
	text string
	ids  []uint
}

func TestO200kBase(t *testing.T) {
	tok, err := tokenizer.Get(tokenizer.O200kBase)
	if err != nil {
		t.Fatalf("can't create tokenizer: %v", err)
	}

	tests := []testCase{
		{text: "'RE", ids: []uint{6, 1099}},
		{text: "hello world", ids: []uint{24912, 2375}},
		{text: "hello  world", ids: []uint{24912, 220, 2375}},
		{text: "hello   world", ids: []uint{24912, 256, 2375}},
		{text: "supercalifragilistic", ids: []uint{17789, 5842, 366, 17764, 311, 6207}},
		{text: "We know what we are, but know not what we may be.", ids: []uint{2167, 1761, 1412, 581, 553, 11, 889, 1761, 625, 1412, 581, 1340, 413, 13}},
		{text: "", ids: []uint{}},
		{text: "Hello 👋🌍 world! 😀😀", ids: []uint{13225, 61138, 233, 64364, 235, 2375, 0, 88038, 84083}},
		{text: "👨\u200d👩\u200d👧\u200d👦 family emoji with ZWJ", ids: []uint{28823, 101, 2524, 28823, 102, 2524, 28823, 100, 2524, 28823, 99, 3502, 74471, 483, 1489, 54, 41}},
		{text: "你好,世界!这是一个测试。", ids: []uint{177519, 11, 28428, 0, 135398, 22912, 82843, 788}},
		{text: "café\u0301", ids: []uint{66, 103112, 13430}},
		{text: "مرحبا بالعالم، هذا اختبار", ids: []uint{158894, 26537, 101462, 12773, 1368, 12254, 171597}},
		{text: "don't can't I'm we've they'll y'all it's isn't", ids: []uint{91418, 8535, 5477, 24716, 57956, 342, 70653, 4275, 12471}},
		{text: "𠀀𠀁𠀂 CJK extension B", ids: []uint{172, 62313, 222, 172, 62313, 223, 172, 62313, 224, 363, 54230, 15369, 418}},
	}

	runTests(t, tok, tests)
}

func TestCl100kBase(t *testing.T) {
	tok, err := tokenizer.Get(tokenizer.Cl100kBase)
	if err != nil {
		t.Fatalf("can't create tokenizer: %v", err)
	}

	tests := []testCase{
		{text: "'RE", ids: []uint{95253}},
		{text: "hello world", ids: []uint{15339, 1917}},
		{text: "hello  world", ids: []uint{15339, 220, 1917}},
		{text: "hello   world", ids: []uint{15339, 256, 1917}},
		{text: "supercalifragilistic", ids: []uint{13066, 3035, 278, 333, 4193, 321, 4633}},
		{text: "We know what we are, but know not what we may be.", ids: []uint{1687, 1440, 1148, 584, 527, 11, 719, 1440, 539, 1148, 584, 1253, 387, 13}},
		{text: "", ids: []uint{}},
		{text: "Hello 👋🌍 world! 😀😀", ids: []uint{9906, 62904, 233, 9468, 234, 235, 1917, 0, 91416, 76460, 222}},
		{text: "👨\u200d👩\u200d👧\u200d👦 family emoji with ZWJ", ids: []uint{9468, 239, 101, 378, 235, 9468, 239, 102, 378, 235, 9468, 239, 100, 378, 235, 9468, 239, 99, 3070, 43465, 449, 1901, 54, 41}},
		{text: "你好,世界!这是一个测试。", ids: []uint{57668, 53901, 11, 3574, 244, 98220, 0, 44388, 21043, 48044, 82805, 1811}},
		{text: "café\u0301", ids: []uint{936, 59958, 54939}},
		{text: "مرحبا بالعالم، هذا اختبار", ids: []uint{10386, 11318, 30925, 22071, 5821, 28946, 32482, 24102, 32482, 10386, 69885, 56991, 56434, 5821, 13258, 36344, 14628, 22071, 36138}},
		{text: "don't can't I'm we've they'll y'all it's isn't", ids: []uint{15357, 956, 649, 956, 358, 2846, 584, 3077, 814, 3358, 379, 65948, 433, 596, 4536, 956}},
		{text: "𠀀𠀁𠀂 CJK extension B", ids: []uint{172, 64319, 222, 172, 64319, 223, 172, 64319, 224, 356, 35170, 9070, 426}},
	}

	runTests(t, tok, tests)
}

func TestR50kBase(t *testing.T) {
	tok, err := tokenizer.Get(tokenizer.R50kBase)
	if err != nil {
		t.Fatalf("can't create tokenizer: %v", err)
	}

	tests := []testCase{
		{text: "hello world", ids: []uint{31373, 995}},
		{text: "hello  world", ids: []uint{31373, 220, 995}},
		{text: "hello   world", ids: []uint{31373, 220, 220, 995}},
		{text: "supercalifragilistic", ids: []uint{16668, 9948, 361, 22562, 346, 2569}},
		{text: "We know what we are, but know not what we may be.", ids: []uint{1135, 760, 644, 356, 389, 11, 475, 760, 407, 644, 356, 743, 307, 13}},
	}

	runTests(t, tok, tests)
}

func TestP50kBase(t *testing.T) {
	tok, err := tokenizer.Get(tokenizer.P50kBase)
	if err != nil {
		t.Fatalf("can't create tokenizer: %v", err)
	}

	tests := []testCase{
		{text: "hello world", ids: []uint{31373, 995}},
		{text: "hello  world", ids: []uint{31373, 220, 995}},
		{text: "hello   world", ids: []uint{31373, 50257, 995}},
		{text: "supercalifragilistic", ids: []uint{16668, 9948, 361, 22562, 346, 2569}},
		{text: "We know what we are, but know not what we may be.", ids: []uint{1135, 760, 644, 356, 389, 11, 475, 760, 407, 644, 356, 743, 307, 13}},
	}

	runTests(t, tok, tests)
}

func runTests(t *testing.T, tok tokenizer.Codec, tests []testCase) {
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			ids, _, err := tok.Encode(test.text)
			if err != nil {
				t.Fatalf("error encoding: %v", err)
			}
			if !sliceEqual(ids, test.ids) {
				t.Errorf("encoding mismatch - want: %v got: %v", test.ids, ids)
			}

			text, err := tok.Decode(ids)
			if err != nil {
				t.Fatalf("error decoding: %v", err)
			}
			if text != test.text {
				t.Errorf("decoding mismatch - want: %s got: %s", test.text, text)
			}

			count, err := tok.Count(test.text)
			if err != nil {
				t.Fatalf("error counting: %v", err)
			}
			if count != len(test.ids) {
				t.Errorf("count mismatch - want: %d got: %d", len(test.ids), count)
			}
		})
	}
}

func sliceEqual(a, b []uint) bool {
	if len(a) != len(b) {
		return false
	}
	for i, elem := range a {
		if elem != b[i] {
			return false
		}
	}
	return true
}
