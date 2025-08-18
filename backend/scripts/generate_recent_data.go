package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

type TrackingRequest struct {
	TrackingID   string `json:"tracking_id"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	Referrer     string `json:"referrer"`
	UserAgent    string `json:"user_agent"`
	Language     string `json:"language"`
	ScreenWidth  int    `json:"screen_width"`
	ScreenHeight int    `json:"screen_height"`
}

func main() {
	baseURL := "http://localhost:8000"
	trackingID := "gs_demo_website_123"

	// URLs to generate traffic for
	urls := []string{
		"http://localhost:5173/",
		"http://localhost:5173/about",
		"http://localhost:5173/pricing",
		"http://localhost:5173/contact",
		"http://localhost:5173/features",
		"http://localhost:5173/blog",
		"http://localhost:5173/help",
		"http://localhost:5173/dashboard",
	}

	titles := []string{
		"Home - Ghostscript Analytics",
		"About Us - Ghostscript Analytics",
		"Pricing - Ghostscript Analytics",
		"Contact - Ghostscript Analytics",
		"Features - Ghostscript Analytics",
		"Blog - Ghostscript Analytics",
		"Help - Ghostscript Analytics",
		"Dashboard - Ghostscript Analytics",
	}

	referrers := []string{
		"https://google.com/search",
		"https://twitter.com",
		"https://reddit.com",
		"https://github.com",
		"",
		"https://news.ycombinator.com",
		"https://linkedin.com",
	}

	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:89.0) Gecko/20100101 Firefox/89.0",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
	}

	languages := []string{"en-US", "en-GB", "de-DE", "fr-FR", "es-ES", "ja-JP", "zh-CN"}

	screenSizes := [][]int{
		{1920, 1080}, {1366, 768}, {1536, 864}, {1440, 900},
		{375, 667}, {414, 896}, {390, 844}, // Mobile
		{768, 1024}, {820, 1180}, // Tablet
	}

	fmt.Println("Generating recent tracking data...")

	// Generate tracking data for the last 6 hours
	// startTime := time.Now().Add(-6 * time.Hour)

	totalRequests := 150 // Generate 150 page views over 6 hours

	for i := 0; i < totalRequests; i++ {
		// Random time within the last 6 hours
		// randomOffset := time.Duration(rand.Intn(6*60*60)) * time.Second
		// We don't actually use this for the API call, but it simulates realistic timing

		// Random data
		urlIndex := rand.Intn(len(urls))
		url := urls[urlIndex]
		title := titles[urlIndex]
		referrer := referrers[rand.Intn(len(referrers))]
		userAgent := userAgents[rand.Intn(len(userAgents))]
		language := languages[rand.Intn(len(languages))]
		screenSize := screenSizes[rand.Intn(len(screenSizes))]

		request := TrackingRequest{
			TrackingID:   trackingID,
			URL:          url,
			Title:        title,
			Referrer:     referrer,
			UserAgent:    userAgent,
			Language:     language,
			ScreenWidth:  screenSize[0],
			ScreenHeight: screenSize[1],
		}

		// Send tracking request
		err := sendTrackingRequest(baseURL, request)
		if err != nil {
			log.Printf("Error sending request %d: %v", i+1, err)
		} else if (i+1)%10 == 0 {
			fmt.Printf("Sent %d/%d requests\n", i+1, totalRequests)
		}

		// Small delay to avoid overwhelming the server
		time.Sleep(50 * time.Millisecond)
	}

	fmt.Printf("\n✅ Generated %d recent page views!\n", totalRequests)
	fmt.Println("🔄 Refresh your dashboard to see the updated charts!")
}

func sendTrackingRequest(baseURL string, request TrackingRequest) error {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return err
	}

	resp, err := http.Post(
		baseURL+"/api/v1/track/pageview",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received status code: %d", resp.StatusCode)
	}

	return nil
}
