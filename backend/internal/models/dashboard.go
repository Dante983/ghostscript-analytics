package models

import "time"

// DashboardData represents the complete dashboard data structure
type DashboardData struct {
	Overview    AnalyticsOverview `json:"overview"`
	TimeRange   DateRange         `json:"time_range"`
	Charts      ChartData         `json:"charts"`
	LastUpdated time.Time         `json:"last_updated"`
}

// ChartData contains all chart-related data
type ChartData struct {
	HourlyData       []HourlyStats   `json:"hourly_data"`
	DailyData        []DailyStats    `json:"daily_data"`
	TopPages         []PageStats     `json:"top_pages"`
	TopCountries     []CountryStats  `json:"top_countries"`
	TopReferrers     []ReferrerStats `json:"top_referrers"`
	DeviceBreakdown  []DeviceStats   `json:"device_breakdown"`
	BrowserBreakdown []BrowserStats  `json:"browser_breakdown"`
}

// TimeSeriesData represents time-series analytics data
type TimeSeriesData struct {
	Label string       `json:"label"`
	Data  []ChartPoint `json:"data"`
	Color string       `json:"color,omitempty"`
	Fill  bool         `json:"fill,omitempty"`
}

// PeriodComparison represents data comparison between periods
type PeriodComparison struct {
	Current       AnalyticsOverview  `json:"current"`
	Previous      AnalyticsOverview  `json:"previous"`
	ChangePercent map[string]float64 `json:"change_percent"`
	Trend         string             `json:"trend"` // "up", "down", "stable"
}
