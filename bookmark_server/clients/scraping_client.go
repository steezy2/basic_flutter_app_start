package clients

import (
	"fmt"

	"bookmark-server/models"
	parser "github.com/ammit/go-metaparser"
)

// ScrapingClient is a client for scraping metadata from URLs.
type ScrapingClient struct{}

// NewScrapingClient creates a new ScrapingClient.
func NewScrapingClient() *ScrapingClient {
	return &ScrapingClient{}
}

// Scrape scrapes the given URL and returns the extracted metadata.
func (c *ScrapingClient) Scrape(url string) (*models.BookmarkMetadata, error) {
	p := parser.New()
	buffer, err := p.FetchHTML(url)
	if err != nil {
		return nil, err
	}
	defer buffer.Close()

	err = p.ParseHTML(buffer)
	if err != nil {
		return nil, err
	}
	fmt.Printf("p: %+v\n", p)

	metadata := &models.BookmarkMetadata{
		Title:          p.Result.Title,
		Description:    p.Result.Description,
		SiteName:       p.Result.OpenGraph.SiteName,
		OpenGraphOther: p.Result.OpenGraph,
		Fullresult:     p.Result,
	}

	for _, img := range p.Result.Images {
		metadata.Images = append(metadata.Images, img.URL)
	}

	for _, vid := range p.Result.Videos {
		metadata.Videos = append(metadata.Videos, vid.URL)
	}

	for _, favicon := range p.Result.Favicons {
		metadata.Favicons = append(metadata.Favicons, favicon.URL)
	}

	return metadata, nil
}

var _ models.Scraper = (*ScrapingClient)(nil)
