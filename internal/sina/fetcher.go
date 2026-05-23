// Package sina fetches A-share index data from Sina Finance API.
package sina

import (
	"context"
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

// DefaultClient with 10s timeout.
var DefaultClient = &http.Client{Timeout: 10 * time.Second}

// buildURL is a package-level variable for testing (allows mock server injection).
var buildURL = func(code string) string {
	return fmt.Sprintf("https://hq.sinajs.cn/list=%s", code)
}

// Fetch retrieves one index using the given HTTP client.
// Pass http.DefaultClient or sina.DefaultClient for production.
func Fetch(client *http.Client, code string) (*model.IndexData, error) {
	req, err := http.NewRequest("GET", buildURL(code), nil)
	if err != nil {
		return nil, fmt.Errorf("create request for %s: %w", code, err)
	}
	req.Header.Set("Referer", "https://finance.sina.com.cn")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http get %s: %w", code, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http get %s: status %d", code, resp.StatusCode)
	}

	utf8Reader := transform.NewReader(resp.Body, simplifiedchinese.GBK.NewDecoder())
	body, err := io.ReadAll(utf8Reader)
	if err != nil {
		return nil, fmt.Errorf("read %s response: %w", code, err)
	}

	return ParseResponse(string(body), code)
}

// FetchDefault is a convenience wrapper using DefaultClient.
func FetchDefault(code string) (*model.IndexData, error) {
	return Fetch(DefaultClient, code)
}

// FetchMany retrieves multiple indices concurrently with a shared context.
// If ctx is nil, uses a 15-second default timeout.
// Returns results in arbitrary order, with per-index errors collected.
func FetchMany(ctx context.Context, client *http.Client, codes []string) ([]model.IndexData, []error) {
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
	}

	type item struct {
		data *model.IndexData
		err  error
	}

	ch := make(chan item, len(codes))
	for _, code := range codes {
		code := code // capture
		go func() {
			select {
			case <-ctx.Done():
				ch <- item{err: fmt.Errorf("context cancelled before fetch %s: %w", code, ctx.Err())}
			default:
				d, err := Fetch(client, code)
				ch <- item{d, err}
			}
		}()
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

// ParseResponse parses the Sina JS callback format.
// Exported for testing.
func ParseResponse(raw, code string) (*model.IndexData, error) {
	start := strings.Index(raw, "\"")
	end := strings.LastIndex(raw, "\"")
	if start == -1 || end == -1 {
		return nil, fmt.Errorf("no quoted data in response for %s", code)
	}

	fields := strings.Split(raw[start+1:end], ",")
	if len(fields) < 32 {
		return nil, fmt.Errorf("expected >=32 fields for %s, got %d", code, len(fields))
	}

	d := &model.IndexData{
		Code: code,
		Name: model.ResolveName(code),
		Date: fields[30],
		Time: fields[31],
	}

	// Use raw name from API if not in known map
	if _, ok := model.KnownIndexNames[code]; !ok {
		d.Name = fields[0]
	}

	var errs []string
	errs = append(errs, parseFloatField(&d.Open, fields[1], "open")...)
	errs = append(errs, parseFloatField(&d.PrevClose, fields[2], "prev_close")...)
	errs = append(errs, parseFloatField(&d.Price, fields[3], "price")...)
	errs = append(errs, parseFloatField(&d.High, fields[4], "high")...)
	errs = append(errs, parseFloatField(&d.Low, fields[5], "low")...)
	errs = append(errs, parseFloatField(&d.Volume, fields[8], "volume")...)
	errs = append(errs, parseFloatField(&d.Amount, fields[9], "amount")...)

	if len(errs) > 0 {
		return nil, fmt.Errorf("parse %s: %s", code, strings.Join(errs, "; "))
	}

	d.ComputeChange()
	return d, nil
}

// parseFloatField parses a float from a string field.
// Returns a non-nil slice with error messages on failure.
func parseFloatField(target *float64, s, fieldName string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil // empty field, leave at zero
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return []string{fmt.Sprintf("%s=%q: %v", fieldName, s, err)}
	}
	*target = v
	return nil
}
