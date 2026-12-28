package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"wrench/app"
	contexts "wrench/app/contexts"
	"wrench/app/cross_funcs"
	"wrench/app/manifest/api_settings"
	"wrench/app/manifest/connection_settings"
	"wrench/app/manifest/idemp_settings"
	"wrench/app/manifest_cross_funcs"
	"wrench/app/startup/connections"

	"github.com/go-redsync/redsync/v4"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const idempLockTTL = 20 * time.Second

type IdempHandler struct {
	Next             Handler
	EndpointSettings *api_settings.EndpointSettings
	IdempSettings    *idemp_settings.IdempSettings
	RedisSettings    *connection_settings.RedisConnectionSettings
}

type idempBodyContext struct {
	CurrentBodyByteArray []byte
	HttpStatusCode       int
	ContentType          string
	Headers              map[string]string
}

func (handler *IdempHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	var redisKeyData string
	var failed bool
	var mutex *redsync.Mutex
	uClient, _ := connections.GetRedisConnection(handler.IdempSettings.RedisConnectionId)

	spanDisplay := fmt.Sprintf("idemp.%v", handler.EndpointSettings.IdempId)
	ctxSpan, span := wrenchContext.GetSpan2(ctx, spanDisplay)
	ctx = ctxSpan
	defer span.End()
	start := time.Now()

	var hashValue string
	scoped := handler.IdempSettings.Scope != nil
	if !wrenchContext.HasError && !wrenchContext.Unauthorized {
		var err error
		hashValue, err = handler.requestHash(wrenchContext, bodyContext)
		if err != nil {
			bodyContext.ContentType = "text/plain"
			handler.setHasError(span, err.Error(), err, http.StatusBadRequest, wrenchContext, bodyContext)
			failed = true
		}
	}
	if hashValue != "" {
		redisKeyLock := handler.getRedisKeyLock(handler.EndpointSettings.Route, hashValue)
		redisKeyData = handler.getRedisKeyData(handler.EndpointSettings.Route, hashValue)

		rd := cross_funcs.GetRedsyncInstance(handler.IdempSettings.RedisConnectionId)

		mutex = rd.NewMutex(redisKeyLock,
			redsync.WithTries(5),
			redsync.WithRetryDelay(500*time.Millisecond),
			redsync.WithExpiry(idempLockTTL),
		)

		if err := mutex.Lock(); err != nil {
			mutex = nil
			msg := "the distributed lock block request"
			handler.setHasError(span, msg, err, 409, wrenchContext, bodyContext)
			failed = true
		} else {

			val, err := uClient.Get(ctx, redisKeyData).Result()
			if err == redis.Nil {
				// do nothing yet
			} else if err != nil {
				msg := fmt.Sprintf("redis client generic error to get key %v", redisKeyData)
				handler.setHasError(span, msg, err, 500, wrenchContext, bodyContext)
				failed = true
			} else {
				var idempBody idempBodyContext
				jsonErr := json.Unmarshal([]byte(val), &idempBody)

				if jsonErr != nil {
					msg := "idemp error to parse redis body"
					handler.setHasError(span, msg, jsonErr, 500, wrenchContext, bodyContext)
					failed = true
				} else {

					bodyContext.CurrentBodyByteArray = idempBody.CurrentBodyByteArray
					bodyContext.Headers = idempBody.Headers
					bodyContext.ContentType = idempBody.ContentType
					bodyContext.HttpStatusCode = idempBody.HttpStatusCode

					wrenchContext.SetHasCache()
				}
			}
		}
	}

	if scoped && (failed || wrenchContext.HasError || wrenchContext.Unauthorized) {
		// Recovery actions must never bypass a rejected scoped request.
		new(HttpLastHandler).Do(ctx, wrenchContext, bodyContext)
	} else if handler.Next != nil {
		if mutex != nil && !failed && !wrenchContext.HasCache {
			err := runWithRenewal(ctx, idempLockTTL/3, mutex.ExtendContext, func() {
				handler.Next.Do(ctx, wrenchContext, bodyContext)
			})
			if err != nil {
				failed = true
				app.LogError2("could not renew idempotency lock", err)
			}
		} else {
			handler.Next.Do(ctx, wrenchContext, bodyContext)
		}
	}

	unknown := wrenchContext.HTTPResultUnknown
	saveConflict := unknown && handler.IdempSettings.UnknownResultTtlInSeconds > 0
	release := !unknown
	if mutex != nil && !failed && !wrenchContext.HasCache && (saveConflict || (!unknown && !wrenchContext.HasError)) {

		idempBody := idempBodyContext{
			CurrentBodyByteArray: bodyContext.CurrentBodyByteArray,
			Headers:              bodyContext.Headers,
			ContentType:          bodyContext.ContentType,
			HttpStatusCode:       bodyContext.HttpStatusCode,
		}

		ttl := time.Duration(handler.IdempSettings.TtlInSeconds) * time.Second
		if saveConflict {
			idempBody = idempBodyContext{
				HttpStatusCode:       http.StatusConflict,
				ContentType:          "text/plain",
				CurrentBodyByteArray: []byte("Upstream result unknown"),
			}
			ttl = time.Duration(handler.IdempSettings.UnknownResultTtlInSeconds) * time.Second
		}

		redisValue, err := json.Marshal(idempBody)
		if err == nil {
			err = storeOwnedResponse(ctx, uClient, mutex, redisKeyData, redisValue, ttl)
		}
		if err != nil {
			failed = true
			app.LogError2("could not cache idempotent response", err)
		} else {
			release = true
		}
	}

	// Keep the remaining lock window if no conflict receipt was saved.
	if mutex != nil && release {
		if ok, err := mutex.Unlock(); !ok || err != nil {
			app.LogError2(fmt.Sprintf("could not release lock, redis key %v", redisKeyData), err)
		}
	}

	handler.setTraceSpanAttributes(span, redisKeyData, handler.IdempSettings.Id, handler.IdempSettings.RedisConnectionId)
	duration := time.Since(start).Seconds() * 1000
	handler.metricRecord(ctx, duration, failed)
}

func (h *IdempHandler) requestHash(w *contexts.WrenchContext, b *contexts.BodyContext) (string, error) {
	s := h.IdempSettings
	key := contexts.GetCalculatedValue(s.Key, w, b, nil)
	route := h.EndpointSettings.Route
	if s.Scope == nil {
		return cross_funcs.GetHash(route, sha256.New, []byte(fmt.Sprint(key))), nil
	}
	for _, expr := range []string{*s.Scope, s.Key} {
		if name, ok := strings.CutPrefix(expr, "{{wrenchContext.request.headers."); ok && !strings.Contains(expr, "??") {
			if len(w.Request.Header.Values(strings.TrimSuffix(name, "}}"))) > 1 {
				return "", errors.New("Ambiguous idempotency scope or key")
			}
		}
	}
	scope, _ := contexts.GetCalculatedValue(*s.Scope, w, b, nil).(string)
	order, ok := key.(string)
	if !ok || strings.TrimSpace(order) == "" || strings.TrimSpace(scope) == "" {
		return "", errors.New("Missing idempotency scope or key")
	}
	// Frame the scope by byte length. Keep scoped locks and receipts out of the legacy namespace.
	value := fmt.Sprintf("%s:%d:%s%s", h.EndpointSettings.Method, len(scope), scope, order)
	return "scoped:" + cross_funcs.GetHash(route, sha256.New, []byte(value)), nil
}

func runWithRenewal(ctx context.Context, interval time.Duration, extend func(context.Context) (bool, error), run func()) (err error) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- renewIdempLock(ctx, interval, extend)
	}()
	// Join before unlocking. On panic, stop renewing but let the lock expire
	// naturally because the upstream outcome is unknown.
	defer func() {
		cancel()
		err = <-done
	}()
	run()
	return nil
}

func renewIdempLock(ctx context.Context, interval time.Duration, extend func(context.Context) (bool, error)) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			attempt, stop := context.WithTimeout(ctx, interval)
			ok, err := extend(attempt)
			stop()
			if ctx.Err() != nil {
				return nil
			}
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("idempotency lock lost")
			}
		}
	}
}

var cacheIfOwner = redis.NewScript(`
if redis.call("GET", KEYS[1]) ~= ARGV[1] then return 0 end
if redis.call("SET", KEYS[2], ARGV[2], "PX", ARGV[3], "NX") then return 1 end
return 0`)

func storeOwnedResponse(ctx context.Context, client redis.UniversalClient, mutex *redsync.Mutex, key string, value []byte, ttl time.Duration) error {
	var stored bool
	var err error
	if _, clustered := client.(*redis.ClusterClient); clustered {
		// Legacy lock and response keys may occupy different slots. Refresh
		// ownership immediately before SET NX so a newer receipt cannot be overwritten.
		stored, err = mutex.ExtendContext(ctx)
		if err == nil && stored {
			stored, err = client.SetNX(ctx, key, value, ttl).Result()
		}
	} else {
		stored, err = cacheIfOwner.Run(ctx, client, []string{mutex.Name(), key}, mutex.Value(), value, ttl.Milliseconds()).Bool()
	}
	if err != nil {
		return err
	}
	if !stored {
		return errors.New("idempotency lock lost or response already stored")
	}
	return nil
}

func (handler *IdempHandler) SetNext(next Handler) {
	handler.Next = next
}

func (handler *IdempHandler) setTraceSpanAttributes(span trace.Span, key string, idempId string, redisConnectionId string) {
	span.SetAttributes(
		attribute.String("idemp_key", key),
		attribute.String("idemp_id", idempId),
		attribute.String("idemp_redis_connection_id", redisConnectionId),
	)
}

func (handler *IdempHandler) metricRecord(ctx context.Context, duration float64, failed bool) {
	app.IdempDuration.Record(ctx, duration,
		metric.WithAttributes(
			attribute.Bool("failed", failed),
			attribute.String("instance", app.GetInstanceID()),
		),
	)
}

func (handler *IdempHandler) getRedisKeyLock(route string, hashValue string) string {
	service := manifest_cross_funcs.GetService()
	return fmt.Sprintf("%v:%v:%v:lock", service.Name, route, hashValue)
}

func (handler *IdempHandler) getRedisKeyData(route string, hashValue string) string {
	service := manifest_cross_funcs.GetService()
	return fmt.Sprintf("%v:%v:%v:data", service.Name, route, hashValue)
}

func (handler *IdempHandler) setHasError(span trace.Span, msg string, err error, httpStatusCode int, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {
	wrenchContext.SetHasError(span, msg, err)
	bodyContext.HttpStatusCode = httpStatusCode
	bodyContext.SetBody([]byte(msg))
}
