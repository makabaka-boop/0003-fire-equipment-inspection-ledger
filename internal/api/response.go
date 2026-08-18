package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"fire-equipment-inspection-ledger/internal/model"
)

// 统一错误码。
const (
	CodeOK            = 0
	CodeParamInvalid  = 40001
	CodeNotFound      = 40401
	CodeConflict      = 40901
	CodeStateConflict = 40902
	CodeBusinessRule  = 42201
	CodeInternal      = 50000
)

// Response 统一 JSON 响应。
type Response struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	RequestID string `json:"request_id"`
}

// writeJSON 输出统一 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, code int, message string, data any, requestID string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Response{Code: code, Message: message, Data: data, RequestID: requestID})
}

// writeOK 输出成功响应。
func writeOK(w http.ResponseWriter, data any, requestID string) {
	writeJSON(w, http.StatusOK, CodeOK, "success", data, requestID)
}

// writeErr 将业务错误映射为统一错误码与 HTTP 状态。
func writeErr(w http.ResponseWriter, err error, requestID string) {
	code, status := mapError(err)
	writeJSON(w, status, code, err.Error(), nil, requestID)
}

func mapError(err error) (int, int) {
	switch {
	case err == nil:
		return CodeOK, http.StatusOK
	case errors.Is(err, model.ErrValidation):
		return CodeParamInvalid, http.StatusBadRequest
	case errors.Is(err, model.ErrNotFound):
		return CodeNotFound, http.StatusNotFound
	case errors.Is(err, model.ErrConflict):
		return CodeConflict, http.StatusConflict
	case errors.Is(err, model.ErrState):
		return CodeStateConflict, http.StatusConflict
	case errors.Is(err, model.ErrRule):
		return CodeBusinessRule, http.StatusUnprocessableEntity
	default:
		return CodeInternal, http.StatusInternalServerError
	}
}

// decodeJSON 解析请求体并捕获格式错误。
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.Join(model.ErrValidation, err)
	}
	return nil
}

func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
