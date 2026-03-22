package adapter

import (
	"log"
	"net/http"

	"dana_map/pkg/dto"
)

type OSRMParseResult struct {
	Code    OSRMCode
	Data    map[string]any
	Message string
}

func (r OSRMParseResult) IsOK() bool {
	return r.Code == CodeOk
}

func ParseOSRMResponse(raw map[string]any) OSRMParseResult {
	codeStr, _ := raw["code"].(string)
	code := OSRMCode(codeStr)
	message, _ := raw["message"].(string)

	delete(raw, "code")
	delete(raw, "message")

	if code != CodeOk {
		log.Printf("[OSRM] code=%s message=%s", code, message)
	}

	return OSRMParseResult{
		Code:    code,
		Data:    raw,
		Message: message,
	}
}

func ToHTTPResponse(result OSRMParseResult) (dto.Response, int) {
	if result.IsOK() {
		return dto.Response{
			Success: true,
			Data:    result.Data,
		}, http.StatusOK
	}

	return dto.Response{
		Success: false,
		Message: result.Message,
	}, http.StatusBadRequest
}
