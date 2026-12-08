package tests

import (
	"context"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func TestSourceRegistry(t *testing.T) {
	ctx := context.Background()
	reg := source.NewRegistry()
	if err := reg.Add(ctx, source.NewMockAdapter()); err != nil {
		t.Fatal(err)
	}
	list, err := reg.Sources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 4 {
		t.Fatalf("sources = %d, want 4", len(list))
	}
	if err := reg.Probe(ctx); err != nil {
		t.Fatal(err)
	}
	plan, err := reg.Resolve(ctx, "jellyfin", "night", "night-e08")
	if err != nil {
		t.Fatal(err)
	}
	if plan.SourceID != "jellyfin" {
		t.Fatalf("source = %q", plan.SourceID)
	}
}

func TestSourceRegistryOverride(t *testing.T) {
	ctx := context.Background()
	reg := source.NewRegistry()
	if err := reg.Add(ctx, source.NewMockAdapter()); err != nil {
		t.Fatal(err)
	}
	if err := reg.Add(ctx, source.NewLocal(t.TempDir())); err != nil {
		t.Fatal(err)
	}
	list, err := reg.Sources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range list {
		if src.ID == "local" && src.Kind != "local" {
			t.Fatalf("local source not overridden: %+v", src)
		}
	}
}
