package publisher

import (
	"testing"

	"tools.jackssybin.cn/tools/internal/resource"
)

func TestHomeResourcesUsesCuratedTechnicalOrder(t *testing.T) {
	snapshot := resource.Snapshot{Resources: []resource.Resource{
		{Slug: "life"}, {Slug: "project-based-learning-guide"}, {Slug: "howtocook-quick-start", Featured: true},
		{Slug: "ai-video-tool-selection"}, {Slug: "javaguide-roadmap"}, {Slug: "technical-seo-geo-checklist"},
	}}
	featured, hasSelection := homeResources(snapshot)
	if !hasSelection || len(featured) != 3 {
		t.Fatalf("featured = %+v, selection = %t", featured, hasSelection)
	}
	want := []string{"technical-seo-geo-checklist", "ai-video-tool-selection", "javaguide-roadmap"}
	for index, slug := range want {
		if featured[index].Slug != slug {
			t.Fatalf("featured[%d] = %s, want %s", index, featured[index].Slug, slug)
		}
	}
}
