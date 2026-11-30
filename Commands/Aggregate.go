package Commands

import (
	InternalRss "GatorRss/internal"
	"fmt"
	"time"
)

const (
	feedUrl = "https://www.wagslane.dev/index.xml"
)

func aggregateHandler(s *InternalRss.State, cmd InternalRss.Command) error {
	if len(cmd.Arguments) != 1 {
		return fmt.Errorf("Invalid argument provided. Aggregate expects update frequency argument")
	}

	duration, err := time.ParseDuration(cmd.Arguments[0] + "s")
	if err != nil {
		return err
	}

	fmt.Printf("Collecting Feeds Every %dm%ds\n", int(duration.Minutes()), int(duration.Seconds())%60)

	ticker := time.NewTicker(duration)
	for ; ; <-ticker.C {
		InternalRss.ScrapeFeeds(s)
	}
}
