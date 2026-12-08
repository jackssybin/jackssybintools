package analytics

import "testing"

func TestAttributionValidation(t *testing.T) {
	attribution, err := NewAttribution("", "")
	if err != nil || attribution.Entry != "direct" || attribution.Channel != "" {
		t.Fatalf("default attribution = %+v, %v", attribution, err)
	}
	if _, err := NewAttribution("bilibili", "video_20261122_papermorph"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewAttribution("invalid entry", ""); err == nil {
		t.Fatal("invalid attribution entry accepted")
	}
}
