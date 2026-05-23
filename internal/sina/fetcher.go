// Package sina fetches A-share index data from Sina Finance API.
package sina

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Focus688/stockidx/internal/model"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// DefaultClient is the default HTTP client with 10s timeout.
var DefaultClient = &http.Client{Timeout: 10 * time.Second}

// Fetch retrieves one index by its Sina code (e.g. "sh000001").
// Returns parsed IndexData or an error.
func Fetch(code string) (*model.IndexData, error) {
	url := fmt.Sprintf("https://hq.sinajs.cn/list=%s", code)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Referer", "https://finance.sina.com.cn")

	resp, err := DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http get %s: %w", code, err)
	}
	defer resp.Body.Close()

	utf8Reader := transform.NewReader(resp.Body, simplifiedchinese.GBK.NewDecoder())
	body, err := io.ReadAll(utf8Reader)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return parseResponse(string(body), code)
}

// FetchMany retrieves multiple indices concurrently.
// Returns results in the same order as codes, with errors collected.
func FetchMany(codes []string) ([]model.IndexData, []error) {
	type result struct {
		data *model.IndexData
		err  error
	}

	ch := make(chan result, len(codes))
	for _, code := range codes {
		go func(c string) {
			d, err := Fetch(c)
			ch <- result{d, err}
		}(code)
	}

	indices := make([]model.IndexData, 0, len(codes))
	var errs []error
	for range codes {
		r := <-ch
		if r.err != nil {
			errs = append(errs, r.err)
			continue
		}
		indices = append(indices, *r.data)
	}
	close(ch)
	return indices, errs
}

// parseResponse parses the Sina JS callback format.
// Example: var hq_str_sh000001="上证指数,4096.17,4077.28,4112.90,4120.09,4067.75,..."
func parseResponse(raw, code string) (*model.IndexData, error) {
	start := strings.Index(raw, "\"")
	end := strings.LastIndex(raw, "\"")
	if start == -1 || end == -1 {
		return nil, fmt.Errorf("no quoted data in response")
	}
	fields := strings.Split(raw[start+1:end], ",")
	if len(fields) < 32 {
		return nil, fmt.Errorf("expected >=32 fields, got %d", len(fields))
	}

	d := &model.IndexData{
		Code: code,
		Name: model.ResolveName(code),
		Date: fields[30],
		Time: fields[31],
	}

	// Field index: 0=name,1=open,2=prevClose,3=price,4=high,5=low,
	// 8=volume(手),9=amount(元),30=date,31=time
	if name, ok := model.KnownIndexNames[code]; ok {
		d.Name = name
	} else {
		d.Name = fields[0] // raw name from API for unknown codes
	}
	parseFloat(&d.Open, fields[1])
	parseFloat(&d.PrevClose, fields[2])
	parseFloat(&d.Price, fields[3])
	parseFloat(&d.High, fields[4])
	parseFloat(&d.Low, fields[5])
	parseFloat(&d.Volume, fields[8])
	parseFloat(&d.Amount, fields[9])

	d.ComputeChange()
	return d, nil
}

func parseFloat(target *float64, s string) {
	if s == "" {
		return
	}
	v, err := strconv.ParseFloat(s, 64)
	if err == nil {
		*target = v
	}
}
