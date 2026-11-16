package httpinput

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"io"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
)

func Bind(c *gin.Context, v any) bool {
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		apiresponse.Fail(c, apperror.BadRequest("JSON tidak valid atau mengandung field terlarang"))
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		apiresponse.Fail(c, apperror.BadRequest("Body harus satu objek JSON"))
		return false
	}
	return true
}
