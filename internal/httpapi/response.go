package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/club-expense/reimbursement/internal/errcode"
)

// Response is the unified success/error envelope.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func writeJSON(w http.ResponseWriter, status int, body Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write json: %v", err)
	}
}

func ok(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, Response{Code: errcode.CodeOK, Message: "ok", Data: data})
}

func fail(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case *errcode.CodeError:
		writeJSON(w, e.HTTPStatus, Response{Code: e.Code, Message: e.Message, Data: nil})
	default:
		writeJSON(w, http.StatusInternalServerError, Response{Code: errcode.CodeInternal, Message: "内部错误", Data: nil})
	}
}
