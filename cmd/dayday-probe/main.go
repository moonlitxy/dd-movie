package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func main() {
	kind := flag.String("kind", "emby", "emby, jellyfin, webdav or local")
	base := flag.String("url", "", "server URL or local directory")
	token := flag.String("token", "", "API token or password")
	user := flag.String("user", "", "user id or username")
	media := flag.String("media", "night", "media id / directory name")
	flag.Parse()

	var adapter source.Adapter
	switch *kind {
	case "emby":
		adapter = source.NewEmby(*base, *token, *user)
	case "jellyfin":
		adapter = source.NewJellyfin(*base, *token, *user)
	case "webdav":
		adapter = source.NewWebDAV(*base, *user, *token)
	case "local":
		adapter = source.NewLocal(*base)
	default:
		log.Fatalf("unknown kind %q", *kind)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := adapter.Probe(ctx); err != nil {
		log.Fatalf("probe: %v", err)
	}
	episodes, err := adapter.Episodes(ctx, *media)
	if err != nil {
		log.Fatalf("episodes: %v", err)
	}
	fmt.Printf("%s: %d episodes\n", adapter.Name(), len(episodes))
	for i, ep := range episodes {
		if i >= 5 {
			fmt.Printf("... %d more\n", len(episodes)-i)
			break
		}
		fmt.Printf("  %02d  %s  %s\n", ep.Number, ep.Title, ep.ID)
	}
	if len(episodes) > 0 {
		plan, err := adapter.Resolve(ctx, adapter.ID(), *media, episodes[0].ID)
		if err != nil {
			log.Fatalf("resolve: %v", err)
		}
		fmt.Printf("first stream: %s (%s)\n", plan.URL, plan.Protocol)
	}
}
