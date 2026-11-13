package util

func ChunckSlice(ids []string, chunkSize int) [][]string {
	var chunked [][]string
	for i := 0; i < len(ids); i += chunkSize {
		var end int = i + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		chunked = append(chunked, (ids)[i:end])
	}
	return chunked
}
