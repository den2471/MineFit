package main

import (
	"encoding/json"
	"net/http"
	"worker/data"
	"worker/external"
	"worker/util"
)

func CalculateGameVersions(w http.ResponseWriter, r *http.Request) {
	var slugs []string
	if err := json.NewDecoder(r.Body).Decode(&slugs); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var ProjectIDs data.ProjectIDs
	ProjectIDs.Validate(slugs, w)
	if ProjectIDs.Valid == nil {
		http.Error(w, "All ids invalid", http.StatusBadRequest)
	}

	projects, err := external.ApiGetProjects(ProjectIDs.Valid, app.cfg.External.ApiProjectsEndpoint, &app.httpClient)
	if err != nil || len(projects.Valid) == 0 {
		http.Error(w, "Can't fetch or validate projects info", http.StatusInternalServerError)
	}

	var versions []string
	for _, project := range projects.Valid {
		versions = append(versions, project.Versions...)
	}

	verStack := data.VerStack{Valid: make(map[string]data.Version)}

	for _, slice := range util.ChunckSlice(versions, 20) {
		result, _ := external.ApiGetVersions(slice, app.cfg.External.ApiVersionsEndpoint, &app.httpClient)
		verStack.Merge(result)
	}
	if len(verStack.Valid) == 0 {
		http.Error(w, "Can't fetch or validate versions info. Try again later or contact supporrt", http.StatusInternalServerError)
	}

}
