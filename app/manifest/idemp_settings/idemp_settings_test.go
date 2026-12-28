package idemp_settings

import (
	"strings"
	"testing"
)

func TestUnknownResultTTL(t *testing.T) {
	for _, ttl := range []int32{-1, 0, 1, 60} {
		s := IdempSettings{Id: "orders", RedisConnectionId: "cache", Key: "order", TtlInSeconds: 60, UnknownResultTtlInSeconds: ttl}
		errs := s.Valid().GetErrors()
		if ttl < 0 {
			if len(errs) != 1 || !strings.Contains(errs[0], "unknownResultTtlInSeconds") || !strings.Contains(errs[0], s.Id) {
				t.Errorf("negative TTL errors %v", errs)
			}
		} else if len(errs) != 0 {
			t.Errorf("TTL %d errors %v", ttl, errs)
		}
	}
}
