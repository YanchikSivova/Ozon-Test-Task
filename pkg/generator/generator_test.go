package generator

import "testing"

func TestGenerate_Length(t *testing.T) {
	for i := 0; i < 100; i++ {
		got, err := Generate()
		if err != nil {
			t.Fatalf("Generate() returned error: %v", err)
		}
		if len(got) != codeLength {
			t.Fatalf("Generate() returned length %d, want %d", len(got), codeLength)
		}
	}
}

func TestGenerate_Alphabet(t *testing.T) {
	alphabetSet := make(map[rune]struct{})
	for _, c := range alphabet {
		alphabetSet[c] = struct{}{}
	}

	for i := 0; i < 100; i++ {
		got, err := Generate()
		if err != nil {
			t.Fatalf("Generate() returned error: %v", err)
		}
		for _, c := range got {
			if _, ok := alphabetSet[c]; !ok {
				t.Fatalf("invalid character %q in result %s", c, got)
			}
		}
	}
}
