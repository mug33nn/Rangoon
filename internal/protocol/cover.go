package protocol

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// Cover-wrapping hides the Envelope wire format inside plausible CDN
// cache-management JSON and pads every message to a size bucket, so the
// carrier no longer exposes the raw {"sid","type","nonce","ct"} shape or
// length-correlated tasking patterns. Applied on all transports; legacy
// raw envelopes remain accepted for compatibility.

// coverEnvelope masquerades as cache-control metadata from a CDN/api edge.
type coverEnvelope struct {
	LastModified string `json:"last_modified"` // RFC1123 timestamp
	ETag         string `json:"etag"`          // base64(Envelope JSON)
	CacheStatus  string `json:"cache_status"`  // HIT / MISS / EXPIRED
	TTL          int    `json:"ttl"`           // plausible cache ttl
	Vary         string `json:"vary"`          // short hex token
	Padding      string `json:"padding"`       // hex noise to reach bucket size
}

// coverBuckets are the padded target sizes (bytes). The bucket containing
// the payload and (randomly) the next one up are both used, so identical
// payloads do not always produce identical sizes.
var coverBuckets = []int{512, 1024, 2048, 4096, 8192, 16384, 32768, 65536}

func randIntn(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

const hexDigits = "0123456789abcdef"

func randHex(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = hexDigits[randIntn(16)]
	}
	return string(b)
}

// WrapEnvelope renders env as padded cover JSON.
func WrapEnvelope(env *Envelope) ([]byte, error) {
	raw, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}

	statuses := []string{"HIT", "MISS", "EXPIRED"}
	cover := coverEnvelope{
		LastModified: time.Now().UTC().Format(time.RFC1123),
		ETag:         base64.StdEncoding.EncodeToString(raw),
		CacheStatus:  statuses[randIntn(len(statuses))],
		TTL:          []int{60, 120, 300, 600, 3600}[randIntn(5)],
		Vary:         randHex(8 + randIntn(8)),
		Padding:      "",
	}

	// measure without padding, then pad to a chosen bucket
	base, err := json.Marshal(cover)
	if err != nil {
		return nil, err
	}
	target := bucketFor(len(base), randIntn(2) == 0)
	padLen := target - len(base)
	if padLen < 0 {
		padLen = 0
	}
	cover.Padding = randHex(padLen)

	return json.Marshal(cover)
}

// bucketFor picks the containing bucket, or the next one up when
// allowNext is set (randomized two-size behavior per payload class).
func bucketFor(size int, allowNext bool) int {
	chosen := coverBuckets[len(coverBuckets)-1]
	for i, b := range coverBuckets {
		if size <= b {
			chosen = b
			if allowNext && i+1 < len(coverBuckets) {
				chosen = coverBuckets[i+1]
			}
			break
		}
	}
	return chosen
}

// UnwrapEnvelope decodes either format. wasCover reports whether the
// input was cover-wrapped (callers respond in kind).
func UnwrapEnvelope(data []byte) (env *Envelope, wasCover bool, err error) {
	var marker struct {
		ETag string `json:"etag"`
	}
	if json.Unmarshal(data, &marker) == nil && marker.ETag != "" {
		var cover coverEnvelope
		if err := json.Unmarshal(data, &cover); err != nil {
			return nil, true, err
		}
		raw, err := base64.StdEncoding.DecodeString(cover.ETag)
		if err != nil {
			return nil, true, fmt.Errorf("cover etag: %w", err)
		}
		var out Envelope
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, true, fmt.Errorf("cover payload: %w", err)
		}
		return &out, true, nil
	}

	var out Envelope
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, false, err
	}
	return &out, false, nil
}
