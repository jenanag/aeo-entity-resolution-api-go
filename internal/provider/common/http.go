package common

import (
	"bytes"
	"io"
	"net/http"
)

func CaptureResponseBody(resp *http.Response, raw *string) (*http.Response, error) {
	if resp == nil || resp.Body == nil {
		return resp, nil
	}

	body, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if readErr != nil {
		return resp, readErr
	}
	if closeErr != nil {
		return resp, closeErr
	}
	if raw != nil {
		*raw = string(body)
	}
	return resp, nil
}
