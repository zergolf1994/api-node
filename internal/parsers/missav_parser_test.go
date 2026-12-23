package parsers

import "testing"

func TestMissAVProbeURLs(t *testing.T) {
	p := NewMissAVParser()
	for _, tt := range []struct{ input, url, slug string }{
		{"https://missav.ai/dm2/th/demo-001#watch", "https://missav.ai/en/demo-001", "demo-001"},
		{"https://missav.ws/ja/TEST-123/?trial=2&v=a%2Fb#watch", "https://missav.ws/en/TEST-123?trial=2&v=a%2Fb", "TEST-123"},
		{"https://WWW.MISSAV.AI/test-002", "https://www.missav.ai/en/test-002", "test-002"},
	} {
		if !p.CanHandle(tt.input) {
			t.Errorf("rejected %s", tt.input)
		}
		if got, slug := p.NormalizeURL(tt.input); got != tt.url || slug != tt.slug {
			t.Errorf("NormalizeURL(%q) = (%q, %q), want (%q, %q)", tt.input, got, slug, tt.url, tt.slug)
		}
	}
}

func TestMissAVRejectsInvalidHostsAndPages(t *testing.T) {
	p := NewMissAVParser()
	for _, input := range []string{
		"https://example.invalid/?url=missav.ai",
		"https://missav.ai.example.invalid/en/demo-001",
		"https://missav.ai@example.invalid/en/demo-001",
		"https://missav.ai:8080/en/demo-001",
		"https://missav.ai/en/",
	} {
		if p.CanHandle(input) {
			t.Errorf("unexpected match for %q", input)
		}
	}
}
