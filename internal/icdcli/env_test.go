package icdcli

import "testing"

func TestParseEnvLine(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantKey   string
		wantValue string
		wantOK    bool
	}{
		{
			name:      "plain",
			line:      "WHO_ICD_CLIENT_ID=abc123",
			wantKey:   "WHO_ICD_CLIENT_ID",
			wantValue: "abc123",
			wantOK:    true,
		},
		{
			name:      "export quoted",
			line:      `export WHO_ICD_CLIENT_SECRET="a b c"`,
			wantKey:   "WHO_ICD_CLIENT_SECRET",
			wantValue: "a b c",
			wantOK:    true,
		},
		{
			name:      "inline comment",
			line:      "ICD_CLIENT_ID=abc # local credential",
			wantKey:   "ICD_CLIENT_ID",
			wantValue: "abc",
			wantOK:    true,
		},
		{
			name:      "hash inside quotes",
			line:      `ICD_CLIENT_SECRET="abc#123"`,
			wantKey:   "ICD_CLIENT_SECRET",
			wantValue: "abc#123",
			wantOK:    true,
		},
		{
			name:   "comment",
			line:   "# ignored",
			wantOK: false,
		},
		{
			name:   "invalid",
			line:   "WHO ICD CLIENT ID=abc",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotKey, gotValue, gotOK := parseEnvLine(tt.line)
			if gotOK != tt.wantOK {
				t.Fatalf("ok=%v, want %v", gotOK, tt.wantOK)
			}
			if gotKey != tt.wantKey || gotValue != tt.wantValue {
				t.Fatalf("got %q=%q, want %q=%q", gotKey, gotValue, tt.wantKey, tt.wantValue)
			}
		})
	}
}

func TestNormalizeEnvValue(t *testing.T) {
	if got := normalizeEnvValue(`"abc123"`); got != "abc123" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeEnvValue("abc123"); got != "abc123" {
		t.Fatalf("got %q", got)
	}
}
