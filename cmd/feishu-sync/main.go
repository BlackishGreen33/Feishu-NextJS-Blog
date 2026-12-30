package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"feishu-nextjs-blog/internal/publish"
)

func main() {
	optional := flag.Bool("optional", false, "skip sync when Feishu is unavailable")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, err := publish.Sync(ctx, *optional)
	if err != nil {
		if *optional {
			fmt.Fprintln(os.Stderr, "[feishu-sync] skipped optional sync", err)
			return
		}
		fmt.Fprintln(os.Stderr, "[feishu-sync] failed", err)
		os.Exit(1)
	}
	if result["skipped"] == true {
		fmt.Println("[feishu-sync] skipped:", result["reason"])
		return
	}
	fmt.Printf("[feishu-sync] synced %v/%v docs to %v (changed=%v reused=%v retained=%v assets_downloaded=%v assets_reused=%v assets_deleted=%v assets_delete_failed=%v)\n", result["totalArticles"], result["totalDocuments"], result["storage"], result["changedArticles"], result["reusedArticles"], result["fallbackArticles"], result["downloadedAssets"], result["reusedAssets"], result["deletedAssets"], result["failedAssetDeletes"])
}
