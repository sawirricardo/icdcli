package icdcli

import (
	"net/url"
	"strings"
	"testing"
)

func TestEntityEndpointConvertsHTTPURIToRawEndpoint(t *testing.T) {
	cfg := defaultConfig()
	got := entityEndpoint(cfg, false, false, "http://id.who.int/icd/entity/257068234")
	if got != "http://id.who.int/icd/entity/257068234" {
		t.Fatalf("unexpected endpoint: %s", got)
	}
}

func TestEntityEndpointBuildsLinearizationPath(t *testing.T) {
	cfg := defaultConfig()
	cfg.ReleaseID = "2026-01"
	cfg.Linearization = "mms"

	got := entityEndpoint(cfg, false, false, "1435254666")
	want := "/icd/release/11/2026-01/mms/1435254666"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCodeEndpointEscapesSlash(t *testing.T) {
	cfg := defaultConfig()
	got := linearizationEndpoint(cfg, "codeinfo", "1A00/XN62R")
	if !strings.Contains(got, "1A00%2FXN62R") {
		t.Fatalf("expected escaped code in %q", got)
	}
}

func TestBuildURLMergesQuery(t *testing.T) {
	client := NewClient(defaultConfig())
	values := url.Values{}
	values.Set("q", "type 2 diabetes")

	got, err := client.buildURL("/icd/entity/search?flatResults=true", values)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "https" || parsed.Host != "id.who.int" {
		t.Fatalf("unexpected URL: %s", got)
	}
	if parsed.Query().Get("flatResults") != "true" || parsed.Query().Get("q") != "type 2 diabetes" {
		t.Fatalf("unexpected query: %s", parsed.RawQuery)
	}
}

func TestBuildURLDoesNotDoubleEscapePath(t *testing.T) {
	client := NewClient(defaultConfig())
	got, err := client.buildURL("/icd/release/11/2026-01/mms/codeinfo/1A00%2FXN62R", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "%252F") {
		t.Fatalf("path was double escaped: %s", got)
	}
	if !strings.Contains(got, "1A00%2FXN62R") {
		t.Fatalf("expected escaped slash in URL: %s", got)
	}
}

func TestTextValueExtractsJSONLDValue(t *testing.T) {
	got := cleanText(textValue(map[string]any{
		"@value": "<em>Cholera</em>",
	}))
	if got != "Cholera" {
		t.Fatalf("got %q", got)
	}
}

func TestFirstTextSupportsAutoCodeFields(t *testing.T) {
	payload := map[string]any{
		"matchingText":     "Cholera",
		"linearizationURI": "http://id.who.int/icd/release/11/2026-01/mms/257068234",
	}
	if got := firstText(payload, "title", "label", "name", "matchingText"); got != "Cholera" {
		t.Fatalf("got %q", got)
	}
	if got := firstText(payload, "@id", "id", "linearizationURI", "foundationURI"); got != "http://id.who.int/icd/release/11/2026-01/mms/257068234" {
		t.Fatalf("got %q", got)
	}
}
