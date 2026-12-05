package brc_test

import (
	"os"
	"path/filepath"
	"testing"

	"brc-go"
)

func TestProcessFile(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
	}{
		{
			name: "round means to tenths",
			input: "NegativeTie;-0.1\nNegativeTie;0.0\n" +
				"NegativeZero;-0.1\nNegativeZero;0.0\nNegativeZero;0.0\n" +
				"PositiveTie;0.2\nPositiveTie;0.3\n",
			want: "{NegativeTie=-0.1/0.0/0.0, NegativeZero=-0.1/0.0/0.0, PositiveTie=0.2/0.3/0.3}\n",
		},
		{
			name:  "sort station names in UTF-16 order",
			input: "\ue000;1.0\n\U00010000;2.0",
			want:  "{\U00010000=2.0/2.0/2.0, \ue000=1.0/1.0/1.0}\n",
		},
		{name: "empty input", want: "{}\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			input, output := filepath.Join(dir, "measurements"), filepath.Join(dir, "result")
			if err := os.WriteFile(input, []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}
			if err := brc.ProcessFile(input, output, 3); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProcessFilePreservesOutputOnParseError(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "measurements"), filepath.Join(dir, "result")
	if err := os.WriteFile(input, []byte("Alpha;1.0\nBravo;invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const previous = "previous result\n"
	if err := os.WriteFile(output, []byte(previous), 0600); err != nil {
		t.Fatal(err)
	}
	if err := brc.ProcessFile(input, output, 2); err == nil {
		t.Fatal("expected a parse error")
	}
	got, err := os.ReadFile(output)
	if err != nil || string(got) != previous {
		t.Fatalf("output = %q, error = %v", got, err)
	}
}
