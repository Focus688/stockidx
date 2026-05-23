// Package model defines data types for A-share index data.
package model

import "fmt"

// IndexData represents a stock market index snapshot.
type IndexData struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Open      float64 `json:"open"`
	PrevClose float64 `json:"prev_close"`
	Price     float64 `json:"price"`
	Change    float64 `json:"change"`
	ChangePct float64 `json:"change_pct"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"` // 成交量(手)
	Amount    float64 `json:"amount"` // 成交额(元)
	Date      string  `json:"date"`
	Time      string  `json:"time"`
}

// ComputeChange calculates price change fields from current and previous close.
func (d *IndexData) ComputeChange() {
	d.Change = d.Price - d.PrevClose
	if d.PrevClose > 0 {
		d.ChangePct = d.Change / d.PrevClose * 100
	}
}

// Direction returns an emoji indicator for the price movement.
func (d *IndexData) Direction() string {
	switch {
	case d.Change > 0:
		return "📈"
	case d.Change < 0:
		return "📉"
	default:
		return "➡️"
	}
}

// DirectionText returns a Chinese string for the price movement.
func (d *IndexData) DirectionText() string {
	switch {
	case d.Change > 0:
		return "上涨"
	case d.Change < 0:
		return "下跌"
	default:
		return "持平"
	}
}

// KnownIndexNames maps Sina API codes to human-readable names.
var KnownIndexNames = map[string]string{
	"sh000001": "上证指数",
	"sz399001": "深证成指",
	"sz399006": "创业板指",
	"sh000688": "科创50",
	"sh000300": "沪深300",
}

// ShortCodes maps short command-line identifiers to full Sina codes.
var ShortCodes = map[string]string{
	"sh": "sh000001",
	"sz": "sz399001",
	"cy": "sz399006",
	"kc": "sh000688",
	"hs": "sh000300",
}

// ResolveName returns the display name for a given code.
func ResolveName(code string) string {
	if name, ok := KnownIndexNames[code]; ok {
		return name
	}
	return code
}

// Summary computes aggregate stats across multiple indices.
type Summary struct {
	TotalUp   int     `json:"up"`
	TotalDown int     `json:"down"`
	TotalFlat int     `json:"flat"`
	TotalAmt  float64 `json:"total_amount"` // 亿元
}

// NewSummary creates a Summary from a slice of IndexData.
func NewSummary(indices []IndexData) Summary {
	s := Summary{}
	for _, d := range indices {
		switch {
		case d.Change > 0:
			s.TotalUp++
		case d.Change < 0:
			s.TotalDown++
		default:
			s.TotalFlat++
		}
		s.TotalAmt += d.Amount / 1e8
	}
	return s
}

func (s Summary) String() string {
	return fmt.Sprintf("%d涨%d跌%d平 · 合计成交 %.0f亿", s.TotalUp, s.TotalDown, s.TotalFlat, s.TotalAmt)
}
