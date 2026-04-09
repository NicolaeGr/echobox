package musicbrainz

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	client *http.Client
}

func NewClient() *Client {
	return &Client{
		client: &http.Client{},
	}
}

type ReleaseGroup struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"primary-type"`
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Recording struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Releases []struct {
		ReleaseGroup ReleaseGroup `json:"release-group"`
	} `json:"releases"`
	ArtistCredit []struct {
		Artist Artist `json:"artist"`
	} `json:"artist-credit"`
}

type SearchResponse struct {
	Recordings []Recording `json:"recordings"`
}

func (c *Client) SearchRecording(title string, artist string, album string) (*Recording, error) {
	// Constructing an advanced search query in lucene syntax
	// To prevent URL escape issues, we wrap queries in quotes
	query := fmt.Sprintf(`recording:"%s" AND artist:"%s"`, title, artist)
	if album != "" {
		query += fmt.Sprintf(` AND release:"%s"`, album)
	}

	reqURL := fmt.Sprintf("https://musicbrainz.org/ws/2/recording?query=%s&fmt=json", url.QueryEscape(query))

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Echobox/1.0.0 (https://github.com/nicolaegr/echobox)")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("musicbrainz returned status: %d", resp.StatusCode)
	}

	var searchResp SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	if len(searchResp.Recordings) > 0 {
		return &searchResp.Recordings[0], nil
	}

	return nil, fmt.Errorf("no recordings found")
}
