package req

type Stage string

const (
	StageBuildRequest Stage = "build request"
	StageSendRequest  Stage = "send request"
	StageReadBody     Stage = "read body"
	StageStatus       Stage = "status"
)

type RequestError struct {
	Stage  Stage
	Method string
	Url    string
	Err    error
}

type StatusError struct {
	StatusCode int
	Body       []byte
}
