package external

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"worker/data"

	"github.com/redis/go-redis/v9"
)

func CacheRead(verStack *data.VerStack, ids []string, rdb *redis.Client, timeout int) error {
	Logger.Printf("Pulling %d IDs from cache", len(ids))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()
	cmds := make(map[string]*redis.StringCmd)
	pipe := rdb.Pipeline()

	for _, id := range ids {
		cmds[id] = pipe.Get(ctx, id)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return err
	}

	succeed := 0
	invalid := 0

	for k, v := range cmds {
		result, _ := v.Bytes()
		var version data.Version
		err := json.Unmarshal(result, &version)
		if err != nil {
			verStack.Invalid = append(verStack.Invalid, k)
			invalid += 1
		} else {
			verStack.Valid[k] = version
			succeed += 1
		}
	}
	Logger.Printf("%d valid. %d invalid. %d remaining.", succeed, invalid, len(ids)-invalid-succeed)
	return nil
}

func CacheWrite(data *data.VerStack, rdb *redis.Client, ttl int, timeout int) error {
	Logger.Printf("Pushing %d valid and %d invalid versions to cache", len(data.Valid), len(data.Invalid))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()
	pipe := rdb.Pipeline()

	for k, v := range data.Valid {
		data, err := json.Marshal(v)
		if err != nil {
			continue
		} else {
			pipe.Set(ctx, "version:"+k, data, time.Duration(ttl*int(time.Second)))
		}
	}
	for _, k := range data.Invalid {
		pipe.Set(ctx, "version:"+k, "", time.Duration(ttl*int(time.Second)))
	}
	cmd, err := pipe.Exec(ctx)
	if err != nil {
		Logger.Printf("Push error: %s", err)
		return err
	} else {
		Logger.Printf("%d versions pushed", len(cmd))
		return nil
	}
}
