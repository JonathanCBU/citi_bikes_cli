package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
)

func main() {
	url := "https://api-endpoint.mta.info/Dataservice/mtagtfsfeeds/nyct%2Fgtfs-g"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}
	// req.Header.Set("x-api-key", "YOUR_API_KEY") // required by MTA now

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	feed := &gtfs.FeedMessage{}
	if err := proto.Unmarshal(body, feed); err != nil {
		log.Fatal("failed to parse feed:", err)
	}

	for _, entity := range feed.Entity {
		if tu := entity.GetTripUpdate(); tu != nil {
			trip := tu.GetTrip()
			fmt.Printf("Trip %s on route %s\n", trip.GetTripId(), trip.GetRouteId())

			for _, stu := range tu.GetStopTimeUpdate() {
				var arrival string
				if a := stu.GetArrival(); a != nil {
					arrival = time.Unix(a.GetTime(), 0).Format("15:04:05")
				} else {
					arrival = "N/A"
				}
				fmt.Printf("  Stop %s -> arrival %s (%s)\n", stu.GetStopId(), arrival, stu.String())
			}
		}
	}
}
