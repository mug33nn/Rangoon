package protocol

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)








type coverEnvelope struct {
	LastModified string `json:"last_modified"`
	ETag         string `json:"etag"`
	CacheStatus  string `json:"cache_status"`
	TTL          int    `json:"ttl"`
	Vary         string `json:"vary"`
	Padding      string `json:"padding"`
}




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
