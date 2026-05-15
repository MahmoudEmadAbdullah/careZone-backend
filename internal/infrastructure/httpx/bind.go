package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// BindJSON decodes the request body into dst and rejects unknown fields,
// matching the strictness of Nest's `whitelist + forbidNonWhitelisted`.
func BindJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return BadRequest("الجسم فارغ")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return BadRequest("الجسم فارغ")
		}
		return BadRequest("صيغة JSON غير صالحة")
	}
	return nil
}
