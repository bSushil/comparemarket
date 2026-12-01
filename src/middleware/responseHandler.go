package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type StandardResponse struct {
	Success bool `json:"success"`
	Message any  `json:"message,omitempty"`
	Data    any  `json:"data,omitempty"`
	Error   any  `json:"error,omitempty"`
}

type ResponseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *ResponseBodyWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
	// return w.ResponseWriter.Write(b)
}

func (w *ResponseBodyWriter) WriteString(s string) (int, error) {
	return w.body.WriteString(s)
}

func ResponseFormatterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initialize custom response writer and overwrite gin's default response writer
		w := &ResponseBodyWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = w

		// continue processing
		c.Next()

		// post handler phase: intercept the written response
		statusCode := c.Writer.Status()

		// only format for json response, skip others
		if statusCode >= 300 && statusCode < 400 || statusCode == http.StatusNoContent {
			return
		}

		var originalBody any

		if err := json.Unmarshal(w.body.Bytes(), &originalBody); err != nil {
			originalBody = w.body.String()
		}

		// create our response
		var formattedResponse StandardResponse
		if statusCode >= 200 && statusCode < 300 {
			formattedResponse = StandardResponse{
				Success: true,
				Data:    originalBody,
			}
		} else {
			var errMsg any = originalBody

			if len(c.Errors) > 0 {
				errMsg = c.Errors.Errors()
			}
			formattedResponse = StandardResponse{
				Success: false,
				Error:   errMsg,
			}
		}
		theWriter := w.ResponseWriter
		theWriter.Header().Set("Content-Type", "application/json; charset=utf-8")

		newBodyBytes, _ := json.Marshal(formattedResponse)

		theWriter.WriteHeader(statusCode)
		theWriter.Write(newBodyBytes)
		// clear the buffer
		w.body.Reset()

		// c.JSON(statusCode, formattedResponse)
	}
}
