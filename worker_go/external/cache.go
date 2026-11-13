package external

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"worker/data"

	"github.com/redis/go-redis/v9"
)

func CacheRead(ids []string, rdb *redis.Client, timeout int) (data.VerStack, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()
	cmds := make(map[string]*redis.StringCmd)
	pipe := rdb.Pipeline()
	verstack := data.VerStack{Valid: make(map[string]data.Version)}

	for _, id := range ids {
		cmds[id] = pipe.Get(ctx, id)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return verstack, err
	}

	for k, v := range cmds {
		result, _ := v.Bytes()
		var version data.Version
		err := json.Unmarshal(result, &version)
		if err != nil {
			verstack.Invalid = append(verstack.Invalid, k)
		} else {
			verstack.Valid[k] = version
		}
	}
	return verstack, nil
}

func CacheWrite(data *data.VerStack, rdb *redis.Client, ttl int, timeout int) error {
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
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	} else {
		return nil
	}
}
