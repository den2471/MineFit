package external

import (
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"worker/data"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var Logger *log.Logger

func init() {
}

func main() {
	Logger = log.New(os.Stdout, "[External module]", log.LstdFlags|log.Lmsgprefix)
}

func HarvestVersions(
	verStack *data.VerStack,
	ids_raw []string,
	redisClient *redis.Client,
	postgresClient *pgxpool.Pool,
	httpClient *http.Client,
	endpoint string) ([]error, map[string]struct{}) {
	Logger.Printf("Harvesting %d versions", len(ids_raw))
	ids := make(map[string]struct{})
	for _, id := range ids_raw {
		ids[id] = struct{}{}
	}
	var errors []error
	errors = append(errors, CacheRead(verStack, ids_raw, redisClient, 5))
	cleanIDs(ids, verStack)
	errors = append(errors, DbRead(verStack, slices.Collect(maps.Keys(ids)), postgresClient, 5))
	cleanIDs(ids, verStack)
	errors = append(errors, ApiGetVersions(verStack, slices.Collect(maps.Keys(ids)), endpoint, httpClient))
	Logger.Printf("%d errors. %d missed IDs", len(errors), len(ids))
	return errors, ids
}

func cleanIDs(ids map[string]struct{}, verStack *data.VerStack) {
	for id := range verStack.Valid {
		delete(ids, id)
	}
}
