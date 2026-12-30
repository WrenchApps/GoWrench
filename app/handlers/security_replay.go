package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"wrench/app/manifest/security"
	"wrench/app/startup/connections"
)

type nonceStore func(context.Context, string, string, time.Duration) (bool, error)

func claimNonce(ctx context.Context, id, key string, ttl time.Duration) (bool, error) {
	client, err := connections.GetRedisConnection(id)
	if err != nil {
		return false, err
	}
	return client.SetNX(ctx, key, "1", ttl).Result()
}

func checkReplay(r *http.Request, body []byte, p *security.Replay, now time.Time, store nonceStore) int {
	stamp := singleHeader(r.Header, "X-Timestamp")
	nonce := singleHeader(r.Header, "X-Nonce")
	sig, err := hex.DecodeString(singleHeader(r.Header, "X-Signature"))
	if err != nil || len(nonce) < 16 || len(nonce) > 128 {
		return 401
	}
	t, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || t < now.Unix()-p.Window || t > now.Unix()+p.Window {
		return 401
	}
	mac := hmac.New(sha256.New, []byte(p.Key))
	fmt.Fprintf(mac, "%s\n%s\n%s\n%s\n", stamp, nonce, r.Method, r.RequestURI)
	mac.Write(body)
	if !hmac.Equal(mac.Sum(nil), sig) {
		return 401
	}
	// A future-dated request is valid for up to two windows.
	key := fmt.Sprintf("gowrench:replay:%x", sha256.Sum256([]byte(p.Key+"\x00"+nonce)))
	ok, err := store(r.Context(), p.RedisID, key, time.Duration(2*p.Window+1)*time.Second)
	if err != nil {
		return 503
	}
	if !ok {
		return 409
	}
	return 0
}
