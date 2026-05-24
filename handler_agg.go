package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	rss, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("error fetching rss feed: %w", err)
	}

	fmt.Println(rss.Channel.Title)
	fmt.Println(rss.Channel.Description)
	fmt.Println(rss.Channel.Link)
	fmt.Println("Items:")
	for i := range rss.Channel.Item {
		fmt.Printf("Item %d\n", i+1)
		fmt.Printf("- title: %s\n", rss.Channel.Item[i].Title)
		fmt.Printf("- description: %s\n", rss.Channel.Item[i].Description)
		fmt.Printf("- link: %s\n", rss.Channel.Item[i].Link)
		fmt.Printf("- pubdate: %s", rss.Channel.Item[i].PubDate)
	}

	return nil
}
