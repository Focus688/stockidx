package sina

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestParseResponse covers the response parsing logic.
func TestParseResponse(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		raw := `var hq_str_sh000001="上证指数,4096.17,4077.28,4112.90,4120.09,4067.75,0,0,589459644,1285847521737,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2026-05-22,15:30:39,00,"`
		d, err := ParseResponse(raw, "sh000001")
		if err != nil {
			t.Fatalf("ParseResponse error: %v", err)
		}
		assertEq(t, "price", 4112.90, d.Price)
		assertNear(t, "change", 35.62, d.Change, 0.01)
		assertEq(t, "volume", 589459644.0, d.Volume)
		assertEq(t, "amount", 1285847521737.0, d.Amount)
		assertEq(t, "date", "2026-05-22", d.Date)
		assertEq(t, "time", "15:30:39", d.Time)
	})

	t.Run("invalid_response", func(t *testing.T) {
		_, err := ParseResponse("garbage", "sh000001")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("short_response", func(t *testing.T) {
		_, err := ParseResponse(`var x=""`, "sh000001")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("flat_market", func(t *testing.T) {
		raw := `var x="上证指数,4000,4000,4000,4000,4000,0,0,100000,5000000000,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2026-05-22,15:00:00,00,"`
		d, err := ParseResponse(raw, "sh000001")
		if err != nil {
			t.Fatalf("ParseResponse error: %v", err)
		}
		if d.Change != 0 || d.ChangePct != 0 {
			t.Errorf("flat market: change=%f pct=%f, want 0", d.Change, d.ChangePct)
		}
	})

	t.Run("bad_float_fields", func(t *testing.T) {
		// Non-numeric field values
		raw := `var x="指数,n/a,昨天,abc,def,ghi,0,0,很多,大量,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2026-05-22,15:00:00,00,"`
		_, err := ParseResponse(raw, "sh000001")
		if err == nil {
			t.Fatal("expected error for non-numeric fields")
		}
	})

	t.Run("parseError_message", func(t *testing.T) {
		raw := `var x="指数,nie,,4096,4120,4067,0,0,589459644,1285847521737,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2026-05-22,15:00:00,00,"`
		_, err := ParseResponse(raw, "sh000001")
		if err == nil {
			t.Fatal("expected error for bad open field")
		}
	})
}

// TestFetchMock tests the full HTTP fetch + parse pipeline via a mock server.
func TestFetchMock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=gbk")
		// GBK-encoded: 上证指数,4096.17,4077.28,4112.90,4120.09,4067.75,...
		raw := buildMockGBK()
		w.Write(raw)
	}))
	defer server.Close()

	// Override BuildURL to point to our mock server
	origBuildURL := buildURL
	buildURL = func(code string) string {
		return server.URL // all requests go to mock
	}
	defer func() { buildURL = origBuildURL }()

	client := server.Client()
	d, err := Fetch(client, "sh000001")
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if d.Name != "上证指数" {
		t.Errorf("name = %q, want 上证指数", d.Name)
	}
	assertNear(t, "price", 4112.90, d.Price, 0.01)
	assertNear(t, "change", 35.62, d.Change, 0.01)
}

// TestFetchManyMock tests concurrent fetching with mock.
func TestFetchManyMock(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/javascript; charset=gbk")
		w.Write(buildMockGBK())
	}))
	defer server.Close()

	origBuildURL := buildURL
	buildURL = func(code string) string {
		return server.URL
	}
	defer func() { buildURL = origBuildURL }()

	client := server.Client()
	indices, errs := FetchMany(context.Background(), client, []string{"sh000001", "sz399001"})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(indices) != 2 {
		t.Errorf("got %d indices, want 2", len(indices))
	}
	if callCount != 2 {
		t.Errorf("server called %d times, want 2", callCount)
	}
}

// TestFetchManyContextCancelled verifies cancellation propagation.
func TestFetchManyContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // immediately cancelled

	indices, errs := FetchMany(ctx, http.DefaultClient, []string{"sh000001"})
	if len(indices) > 0 {
		t.Error("expected 0 indices with cancelled context")
	}
	if len(errs) == 0 {
		t.Error("expected errors with cancelled context")
	}
}

// Helper: assertEq checks exact float64 equality.
func assertEq[T comparable](t *testing.T, name string, want, got T) {
	t.Helper()
	if want != got {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// Helper: assertNear checks float64 within tolerance.
func assertNear(t *testing.T, name string, want, got, tol float64) {
	t.Helper()
	diff := want - got
	if diff < 0 {
		diff = -diff
	}
	if diff > tol {
		t.Errorf("%s = %f, want ~%f (diff %f > %f)", name, got, want, diff, tol)
	}
}

// buildMockGBK returns a GBK-encoded Sina response.
func buildMockGBK() []byte {
	// "上证指数" in GBK
	name := []byte{0xc9, 0xcf, 0xd6, 0xa4, 0xd6, 0xb8, 0xca, 0xfd}
	var b []byte
	b = append(b, []byte("var hq_str_sh000001=\"")...)
	b = append(b, name...)
	b = append(b, []byte(",4096.17,4077.28,4112.90,4120.09,4067.75,0,0,589459644,1285847521737,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2026-05-22,15:30:39,00,\"")...)
	return b
}
