package req

import "encoding/json"

func (r *Request) Into(v any) error {
	body, _, err := r.Do()
	if err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}
