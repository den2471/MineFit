package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
	"worker/data"
	"worker/util"
)

func ApiGetProjects(ids []string, endpoint string, client *http.Client) (data.ProjectStack, error) {

	projStack := data.ProjectStack{Valid: make(map[string]data.Project)}

	data_map, err := wrapper(ids, endpoint, func(p data.Project) string {
		return p.ID
	}, client)

	if err != nil {
		return projStack, err
	}

	for _, id := range ids {
		if proj, flag := data_map[id]; flag {
			projStack.Valid[id] = proj
		} else {
			projStack.Invalid = append(projStack.Invalid, id)
		}
	}
	return projStack, nil
}

func ApiGetVersions(ids []string, endpoint string, client *http.Client) (data.VerStack, error) {

	verStack := data.VerStack{Valid: make(map[string]data.Version)}

	data_map, err := wrapper(ids, endpoint, func(p data.Version) string {
		return p.ID
	}, client)

	if err != nil {
		return verStack, err
	}

	for _, id := range ids {
		if ver, flag := data_map[id]; flag {
			verStack.Valid[id] = ver
		} else {
			verStack.Invalid = append(verStack.Invalid, id)
		}
	}
	return verStack, nil
}

func wrapper[T data.Project | data.Version](ids []string, endpoint string, getID func(T) string, client *http.Client) (map[string]T, error) {

	var wg sync.WaitGroup
	var mu sync.Mutex

	data_map := make(map[string]T)

	var idsSliced = util.ChunckSlice(ids, 20)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var g_err error

	for _, slice := range idsSliced {
		wg.Add(1)
		go func(ids []string, ctx context.Context, cancel context.CancelFunc) {
			defer wg.Done()
			responce_data, err := genericSingleRequest[T](ids, endpoint, ctx, client)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				cancel()
				g_err = err
				return
			}
			for _, ver := range responce_data {
				data_map[getID(ver)] = ver
			}
		}(slice, ctx, cancel)
	}
	wg.Wait()
	if g_err != nil {
		return nil, g_err
	}
	return data_map, nil
}

func genericSingleRequest[T data.Project | data.Version](idSlice []string, endpoint string, ctx context.Context, client *http.Client) ([]T, error) {

	var fullUrl string

	jsonIds, jerr := json.Marshal(idSlice)
	if jerr != nil {
		return nil, jerr
	}
	params := url.Values{}
	params.Set("ids", string(jsonIds))
	fullUrl = endpoint + "?" + params.Encode()

	var err error
	var request *http.Request
	var response *http.Response

	retry_count := 2

	for attempt := 0; attempt < retry_count; attempt += 1 {
		request, err = http.NewRequestWithContext(ctx, http.MethodGet, fullUrl, nil)
		response, err = client.Do(request)
		if err == nil {
			switch response.StatusCode {
			case 200:
				var responseData []T
				defer response.Body.Close()
				json.NewDecoder(response.Body).Decode(&responseData)
				return responseData, nil
			default:
				err = fmt.Errorf("GET %s | unexpected response %d", fullUrl, response.StatusCode)
			}
			response.Body.Close()
		}
		if attempt < retry_count {
			time.Sleep(time.Second)
		}
	}
	return nil, fmt.Errorf("GET %s | can't reach | %w", fullUrl, err)
}
