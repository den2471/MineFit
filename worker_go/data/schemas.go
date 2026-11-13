package data

import "maps"

type ProjectIDs struct {
	Valid   []string
	Invalid []string
}

type Project struct {
	ID               string   `json:"id" validate:"required"`
	Slug             string   `json:"slug" validate:"required"`
	Title            string   `json:"title" validate:"required"`
	Description      string   `json:"description" validate:"required"`
	ClientSide       string   `json:"client_side" validate:"required"`
	ServerSide       string   `json:"server_side" validate:"required"`
	ProjectType      string   `json:"project_type" validate:"required"`
	GameVersions     []string `json:"game_versions" validate:"required"`
	Loaders          []string `json:"loaders" validate:"required"`
	Versions         []string `json:"versions" validate:"required"`
	_InvalidVersions []string `json:"-"`
	_Updated         string   `json:"-"`
}

type Version struct {
	ID            string             `json:"id" db:"id" validate:"required"`
	Name          string             `json:"name" db:"name" validate:"required"`
	Dependencies  map[string]string  `json:"dependencies" db:"dependencies" validate:"required"`
	_ParsedDeps   map[string]Version `json:"-"`
	GameVersions  []string           `json:"game_versions" db:"game_versions" validate:"required"`
	VersionType   string             `json:"version_type" db:"version_type" validate:"required"`
	Loaders       []string           `json:"loaders" db:"loaders" validate:"required"`
	Status        string             `json:"status" db:"status" validate:"required"`
	DatePublished string             `json:"date_published" db:"date_published" validate:"required"`
	ProjectID     string             `json:"project_id" db:"project_id" validate:"required"`
	Files         map[string]string  `json:"files" db:"files" validate:"required"`
}

type VerStack struct {
	Valid   map[string]Version
	Invalid []string
}

func (S *VerStack) Merge(toMerge VerStack) {
	maps.Copy(S.Valid, toMerge.Valid)
	S.Invalid = append(S.Invalid, toMerge.Invalid...)
}

type ProjectStack struct {
	Valid   map[string]Project
	Invalid []string
}

type Request struct {
	status   string
	err      error
	tryCount string
	args     []string
	responce []any
}
