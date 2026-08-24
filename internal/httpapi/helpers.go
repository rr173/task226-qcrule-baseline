package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"task226-qcrule/internal/model"
)

// jsonOrErr 写出 JSON 或错误映射。
func jsonOrErr(w http.ResponseWriter, v interface{}, err error) {
	if err != nil {
		code, msg := mapErr(err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(v)
}

// mapErr 将领域错误映射为 HTTP 状态码与消息。
func mapErr(err error) (int, string) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrSerialNumberConfict):
		return http.StatusConflict, err.Error()
	case errors.Is(err, model.ErrInvalidUnit):
		return http.StatusBadRequest, "invalid measurement unit"
	case errors.Is(err, model.ErrUnknownInstrument):
		return http.StatusBadRequest, "unknown instrument"
	case errors.Is(err, model.ErrSealed):
		return http.StatusForbidden, "operation rejected: resource sealed"
	case errors.Is(err, model.ErrInvalidState):
		return http.StatusConflict, "invalid state transition"
	case errors.Is(err, model.ErrBadRequest):
		return http.StatusBadRequest, "bad request"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

// bad 写出错误。
func bad(w http.ResponseWriter, err error) {
	code, msg := mapErr(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// decode 解析 JSON 请求体。
func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return model.WrapErr("httpapi.decode", err)
	}
	return nil
}

// idFromPath 从 /prefix/<id> 提取 ID。
func idFromPath(path, prefix string) (int64, error) {
	rest := strings.TrimPrefix(path, prefix)
	rest = strings.Trim(rest, "/")
	rest = strings.Split(rest, "/")[0]
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil {
		return 0, model.ErrBadRequest
	}
	return id, nil
}

// queryInt 解析 query 参数整型。
func queryInt(r *http.Request, key string) (int64, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, model.ErrBadRequest
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, model.ErrBadRequest
	}
	return id, nil
}

// methodNotAllowed 写出 405。
func methodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusMethodNotAllowed)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
}
