package cross_funcs

import (
	"sync"

	"wrench/app/startup/connections"

	"github.com/go-redsync/redsync/v4"
	redisync "github.com/go-redsync/redsync/v4/redis/goredis/v9"
)

var (
	redsyncMu sync.Mutex
	redsyncs  = make(map[string]*redsync.Redsync)
)

func GetRedsyncInstance(redisConnectionId string) *redsync.Redsync {
	redsyncMu.Lock()
	defer redsyncMu.Unlock()

	if rs := redsyncs[redisConnectionId]; rs != nil {
		return rs
	}

	redisClient, _ := connections.GetRedisConnection(redisConnectionId)
	rs := redsync.New(redisync.NewPool(redisClient))
	redsyncs[redisConnectionId] = rs
	return rs
}
