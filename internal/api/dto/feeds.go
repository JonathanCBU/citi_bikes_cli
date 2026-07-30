package dto

const FeedsUrl string = urlBase + "gbfs.json"

type FeedsResponse = GbfsResponse[FeedsData]

type FeedsData map[string]LanguageFeeds

type LanguageFeeds struct {
	Feeds []Feed `json:"feeds"`
}

type Feed struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
