package req

import (
	"io"
	"net/http"
)

func (r *Request) Do() ([]byte, *http.Response, error) {
	request, err := http.NewRequest(r.method, r.url, r.body)
	if err != nil {
		return nil, nil, &RequestError{Stage: StageBuildRequest, Method: r.method, Url: r.url, Err: err}
	}
	for key, value := range r.headers {
		request.Header.Set(key, value)
	}
	response, err := Client.Do(request)
	if err != nil {
		return nil, nil, &RequestError{Stage: StageSendRequest, Method: r.method, Url: r.url, Err: err}
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, response, &RequestError{Stage: StageReadBody, Method: r.method, Url: r.url, Err: err}
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return body, response, &RequestError{Stage: StageStatus, Method: r.method, Url: r.url, Err: &StatusError{StatusCode: response.StatusCode, Body: body}}
	}
	return body, response, nil
}
