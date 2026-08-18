package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/club-expense/reimbursement/internal/errcode"
)

// decodeJSON parses a JSON body into v, returning 400 on malformed input.
func decodeJSON(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		fail(w, errcode.BadRequest("请求体格式非法"))
		return false
	}
	return true
}

// pathID extracts an int64 path parameter by name.
func pathID(r *http.Request, name string) (int64, *errcode.CodeError) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, errcode.BadRequest("路径参数 " + name + " 非法")
	}
	return id, nil
}

// queryInt reads an integer query parameter with a default.
func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func queryInt64(r *http.Request, key string, def int64) int64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
