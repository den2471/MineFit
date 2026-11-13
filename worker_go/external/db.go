package external

import (
	"context"
	"time"
	"worker/data"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DbGet(ids []string, pdb *pgxpool.Pool, timeout int) (data.VerStack, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()
	verstack := data.VerStack{Valid: make(map[string]data.Version)}

	rows, err := pdb.Query(ctx, "SELECT * WHERE id = ANY($1)", ids)
	if err != nil {
		return verstack, err
	}

	versions, err := pgx.CollectRows(rows, pgx.RowToStructByName[data.Version])
	if err != nil {
		return verstack, err
	}

	for _, v := range versions {
		verstack.Valid[v.ID] = v
	}

	return verstack, nil
}
