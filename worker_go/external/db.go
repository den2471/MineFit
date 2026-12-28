package external

import (
	"context"
	"maps"
	"slices"
	"time"
	"worker/data"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DbRead(verStack *data.VerStack, ids []string, pdb *pgxpool.Pool, timeout int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()

	rows, err := pdb.Query(ctx, "SELECT * WHERE id = ANY($1)", ids)
	if err != nil {
		return err
	}

	versions, err := pgx.CollectRows(rows, pgx.RowToStructByName[data.Version])
	if err != nil {
		return err
	}

	for _, v := range versions {
		verStack.Valid[v.Id] = v
	}

	return nil
}

func DbWrite(verStack *data.VerStack, pdb *pgxpool.Pool, timeout int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(timeout))
	defer cancel()

	toWrite := slices.Collect(maps.Values(verStack.Valid))

	_, err := pdb.CopyFrom(
		ctx, pgx.Identifier{"valid"},
		[]string{"id", "name", "dependencies", "game_versions", "version_type", "loaders", "status", "date_published", "project_id", "files"},
		pgx.CopyFromSlice(
			len(toWrite),
			func(i int) ([]any, error) {
				return []any{
					toWrite[i].Id,
					toWrite[i].Name,
					toWrite[i].Dependencies,
					toWrite[i].GameVersions,
					toWrite[i].VersionType,
					toWrite[i].Loaders,
					toWrite[i].Status,
					toWrite[i].DatePublished,
					toWrite[i].ProjectID,
					toWrite[i].Files}, nil
			},
		),
	)

	return err
}
