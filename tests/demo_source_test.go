package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func TestDemoAdapter(t *testing.T) {
	adapter := source.NewDemoAdapter()
	sources, err := adapter.Sources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 3 {
		t.Fatalf("sources = %d, want 3", len(sources))
	}
	plan, err := adapter.Resolve(context.Background(), "demo-apple", "night", "demo-e01")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "hls" || !strings.Contains(plan.URL, ".m3u8") {
		t.Fatalf("plan = %+v", plan)
	}
	plan, err = adapter.Resolve(context.Background(), "demo-mp4", "night", "demo-e01")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "mp4" || !strings.Contains(plan.URL, ".mp4") {
		t.Fatalf("plan = %+v", plan)
	}
}
