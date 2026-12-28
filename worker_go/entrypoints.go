package main

import (
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"slices"
	"worker/data"
	"worker/external"
)

func CalculateGameVersions(w http.ResponseWriter, r *http.Request) {
	var ProjIDs []string
	if err := json.NewDecoder(r.Body).Decode(&ProjIDs); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var ProjectIDs data.ProjectIDs
	ProjectIDs.Validate(ProjIDs, w)
	if ProjectIDs.Valid == nil {
		http.Error(w, "no valid id found", http.StatusBadRequest)
		return
	}

	projects, err := external.ApiGetProjects(ProjectIDs.Valid, app.cfg.External.ApiProjectsEndpoint, &app.httpClient)
	if err != nil || len(projects.Valid) == 0 {
		http.Error(w, "Can't fetch or validate projects info", http.StatusInternalServerError)
		return
	}

	var VerIDs []string
	for _, project := range projects.Valid {
		VerIDs = append(VerIDs, project.Versions...)
	}

	verStack := data.VerStack{Valid: make(map[string]data.Version)}

	errors, missedIds := external.HarvestVersions(&verStack, VerIDs, app.rdb, app.pdb, &app.httpClient, app.cfg.External.ApiVersionsEndpoint)

	if len(errors) != 0 {
		for _, err := range errors {
			log.Printf("Error durning versions harvesting: %s", err)
		}
	}
	log.Printf("Missed ids %d/%d", len(missedIds), len(VerIDs))

	if len(verStack.Valid) == 0 {
		err := "Can't fetch or validate any versions info."
		log.Printf(err+" IDs: %s", VerIDs)
		http.Error(w, err, http.StatusInternalServerError)
	}

	var depsToCollect map[string]struct{}
	var depsCollected map[string]struct{}

	depsCollected = gatherCollectedDeps(&verStack)
	depsToCollect = collectDeps(&verStack)
	cleanDepList(depsCollected, depsToCollect)

	for len(depsToCollect) != 0 {
		errors, missedIds := external.HarvestVersions(&verStack, slices.Collect(maps.Keys(depsToCollect)), app.rdb, app.pdb, &app.httpClient, app.cfg.External.ApiVersionsEndpoint)
		if len(errors) != 0 {
			for _, err := range errors {
				log.Printf("Error durning dependencies harvesting: %s", err)
			}
		}
		log.Printf("Missed ids %d/%d", len(missedIds), len(VerIDs))
		depsCollected = gatherCollectedDeps(&verStack)
		depsToCollect = collectDeps(&verStack)
		cleanDepList(depsCollected, depsToCollect)
	}
}

func buildDepMap(verStack data.VerStack) map[string][]string {
	depMap := make(map[string][]string)
	for _, ver := range verStack.Valid {
		for _, dep := range ver.Dependencies {
			depMap[*dep.Id] = append(depMap[*dep.Id], ver.Id)
		}
	}
	return depMap
}

func cleanInvalidDepsVersions(verStack data.VerStack) {
	for _, ver := range verStack.Valid {
		for _, dep := range ver.Dependencies {
			if dep.Id == nil {
				delete(verStack.Valid, ver.Id)
				verStack.Invalid[ver.Id] = struct{}{}
				continue
			}
			if _, ok := verStack.Invalid[*dep.Id]; ok {
				delete(verStack.Valid, ver.Id)
				verStack.Invalid[ver.Id] = struct{}{}
				continue
			}
		}
	}
}

func gatherCollectedDeps(verStack *data.VerStack) map[string]struct{} {
	result := make(map[string]struct{})
	for id := range verStack.Valid {
		result[id] = struct{}{}
	}
	return result
}

func collectDeps(verStack *data.VerStack) map[string]struct{} {
	result := make(map[string]struct{})
	for _, ver := range verStack.Valid {
		for _, dep := range ver.Dependencies {
			if dep.Id == nil || *dep.Id == "" {
				continue
			} else {
				result[*dep.Id] = struct{}{}
			}
		}
	}
	return result
}

func cleanDepList(collectedDeps map[string]struct{}, depsToCollect map[string]struct{}) {
	for id := range collectedDeps {
		delete(depsToCollect, id)
	}
}
