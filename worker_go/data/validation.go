package data

import (
	"net/http"
	"regexp"
)

var idSlug = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,64}$`)

func (p *ProjectIDs) Validate(slugs []string, w http.ResponseWriter) {

	if len(slugs) > 200 {
		http.Error(w, "too many projects", http.StatusBadRequest)
	} else if len(slugs) <= 1 {
		http.Error(w, "0 projects", http.StatusBadRequest)
	}

	for _, id := range slugs {
		if idSlug.MatchString(id) {
			p.Valid = append(p.Valid, id)
		} else {
			p.Invalid = append(p.Invalid, id)
		}
	}

	if len(p.Valid) == 0 {
		http.Error(w, "no valid projects found", http.StatusBadRequest)
	}
}
