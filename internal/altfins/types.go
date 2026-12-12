package altfins

import (
	"encoding/json"
	"time"
)

type Paging struct {
	Page int
	Size int
	Sort []string
}

type OrderModel struct {
	Property     string `json:"property,omitempty"`
	Direction    string `json:"direction,omitempty"`
	IgnoreCase   *bool  `json:"ignoreCase,omitempty"`
	NullHandling string `json:"nullHandling,omitempty"`
}

type Page[T any] struct {
	Size             int          `json:"size"`
	Number           int          `json:"number"`
	Sort             []OrderModel `json:"sort"`
	Content          []T          `json:"content"`
	TotalElements    int64        `json:"totalElements"`
	TotalPages       int          `json:"totalPages"`
	NumberOfElements int          `json:"numberOfElements"`
	First            bool         `json:"first"`
	Last             bool         `json:"last"`
}

type AssetInfo struct {
	Symbol       string            `json:"symbol,omitempty"`
	AssetType    string            `json:"assetType,omitempty"`
	Platforms    map[string]string `json:"platforms,omitzero"`
	Name         string            `json:"name"`
	FriendlyName string            `json:"friendlyName"`
}

type ValueType struct {
	Name         string `json:"name,omitempty"`
	ID           string `json:"id"`
	FriendlyName string `json:"friendlyName"`
}

type AnalyticsType struct {
	Name         string `json:"name,omitempty"`
	ID           string `json:"id"`
	FriendlyName string `json:"friendlyName"`
	IsNumerical  *bool  `json:"isNumerical,omitempty"`
}

type SignalLabel struct {
	NameBullish    string `json:"nameBullish,omitempty"`
	NameBearish    string `json:"nameBearish,omitempty"`
	TrendSensitive bool   `json:"trendSensitive"`
	SignalType     string `json:"signalType,omitempty"`
	SignalKey      string `json:"signalKey,omitempty"`
}

type PermitsInfo struct {
	AvailablePermits                    *int64 `json:"availablePermits,omitempty"`
	MinuteAvailableRateLimitUnits       *int64 `json:"minuteAvailableRateLimitUnits,omitempty"`
	MonthlyAvailablePermits             *int64 `json:"monthlyAvailablePermits,omitempty"`
	MonthlyAvailableAiTradeSetupPrompts *int64 `json:"monthlyAvailableAiTradeSetupPrompts,omitempty"`
}

func (p *PermitsInfo) UnmarshalJSON(data []byte) error {
	type wire PermitsInfo
	var v wire
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if v.MinuteAvailableRateLimitUnits == nil {
		v.MinuteAvailableRateLimitUnits = v.AvailablePermits
	}
	v.AvailablePermits = v.MinuteAvailableRateLimitUnits
	*p = PermitsInfo(v)
	return nil
}

type ScreenerSearchResult struct {
	AssetType      string         `json:"assetType,omitempty"`
	Symbol         string         `json:"symbol"`
	Name           string         `json:"name"`
	LastPrice      string         `json:"lastPrice"`
	AdditionalData map[string]any `json:"additionalData"`
}

type SignalEvent struct {
	Kind        string        `json:"kind"`
	SignalPrice string        `json:"signalPrice,omitempty"`
	Levels      []SignalLevel `json:"levels,omitempty"`
}
type SignalLevel struct {
	Side  string `json:"side"`
	Price string `json:"price"`
}

type SignalFeedItem struct {
	EventDetails *SignalEvent `json:"eventDetails,omitempty"`
	AssetType    string       `json:"assetType,omitempty"`
	Timestamp    time.Time    `json:"timestamp"`
	Direction    string       `json:"direction,omitempty"`
	SignalKey    string       `json:"signalKey,omitempty"`
	SignalName   string       `json:"signalName,omitempty"`
	Symbol       string       `json:"symbol,omitempty"`
	LastPrice    string       `json:"lastPrice,omitempty"`
	MarketCap    string       `json:"marketCap,omitempty"`
	PriceChange  string       `json:"priceChange,omitempty"`
	Bullish      *bool        `json:"bullish,omitempty"`
	SymbolName   string       `json:"symbolName,omitempty"`
}

func (i SignalFeedItem) DirectionLabel() string {
	if i.Direction != "" {
		return i.Direction
	}
	if i.Bullish == nil {
		return ""
	}
	if *i.Bullish {
		return "BULLISH"
	}
	return "BEARISH"
}

func (i SignalFeedItem) BullishText() string {
	if i.Bullish == nil {
		return ""
	}
	if *i.Bullish {
		return "true"
	}
	return "false"
}

type NewsSummary struct {
	MessageID  int64     `json:"messageId"`
	SourceID   int64     `json:"sourceId"`
	Content    string    `json:"content,omitempty"`
	Title      string    `json:"title,omitempty"`
	URL        string    `json:"url,omitempty"`
	SourceName string    `json:"sourceName,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

type OHLCVData struct {
	AssetType string    `json:"assetType,omitempty"`
	Name      string    `json:"name,omitempty"`
	Symbol    string    `json:"symbol"`
	Time      time.Time `json:"time"`
	Open      string    `json:"open"`
	High      string    `json:"high"`
	Low       string    `json:"low"`
	Close     string    `json:"close"`
	Volume    string    `json:"volume"`
}

type SupportResistanceLevel struct {
	Slot  int     `json:"slot"`
	Price *string `json:"price"`
	Cross string  `json:"cross"`
}
type SupportResistance struct {
	CandleEnd   time.Time                `json:"candleEnd"`
	Supports    []SupportResistanceLevel `json:"supports"`
	Resistances []SupportResistanceLevel `json:"resistances"`
}
type AnalyticsEntry struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Value    string `json:"value,omitempty"`
	RawValue string `json:"rawValue,omitempty"`
	*SupportResistance
}

type AnalyticsHistoryData struct {
	Analytics         []AnalyticsEntry   `json:"analytics,omitempty"`
	AssetType         string             `json:"assetType,omitempty"`
	Name              string             `json:"name,omitempty"`
	SupportResistance *SupportResistance `json:"supportResistance,omitempty"`
	Symbol            string             `json:"symbol"`
	Time              time.Time          `json:"time"`
	Value             string             `json:"value,omitempty"`
	NonNumericalValue string             `json:"nonNumericalValue,omitempty"`
}

type TechnicalAnalysisSummary struct {
	Symbol          string    `json:"symbol,omitempty"`
	FriendlyName    string    `json:"friendlyName,omitempty"`
	UpdatedDate     time.Time `json:"updatedDate"`
	NearTermOutlook string    `json:"nearTermOutlook,omitempty"`
	PatternType     string    `json:"patternType,omitempty"`
	PatternStage    string    `json:"patternStage,omitempty"`
	Description     string    `json:"description,omitempty"`
	ImgChartURL     string    `json:"imgChartUrl,omitempty"`
	ImgChartURLDark string    `json:"imgChartUrlDark,omitempty"`
	LogoURL         string    `json:"logoUrl,omitempty"`
}

type RequestPreview struct {
	Discovery  *RequestPreview     `json:"discovery,omitempty"`
	Selection  string              `json:"selection,omitempty"`
	Method     string              `json:"method"`
	URL        string              `json:"url"`
	Query      map[string][]string `json:"query,omitempty"`
	Body       any                 `json:"body,omitempty"`
	Headers    map[string]string   `json:"headers,omitempty"`
	AuthSource string              `json:"authSource,omitempty"`
}
