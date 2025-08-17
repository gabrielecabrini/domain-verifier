package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

type captureWriter struct {
	http.ResponseWriter
	status int
	body   *bytes.Buffer
}

func (w *captureWriter) WriteHeader(status int) {
	w.status = status
}

func (w *captureWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

func ResponseWrapper(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cw := &captureWriter{ResponseWriter: w, body: &bytes.Buffer{}}
		cw.status = http.StatusOK // default

		next.ServeHTTP(cw, r)

		var resp APIResponse
		if cw.status >= 400 {
			resp = APIResponse{
				Message: http.StatusText(cw.status),
				Error:   cw.body.String(),
			}
		} else {
			var data interface{}
			if err := json.Unmarshal(cw.body.Bytes(), &data); err != nil {
				data = cw.body.String()
			}
			resp = APIResponse{
				Message: "success",
				Data:    data,
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cw.status)
		json.NewEncoder(w).Encode(resp)
	})
}
