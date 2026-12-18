package checker

type monitorResponse struct {
	id     int
	url    string
	status string
	code   int
	rt     int64
	err    error
}

func newMonitorResponse(id int, url string, status string, code int, rt int64, err error) *monitorResponse {
	if err != nil {
		mr := monitorResponse{id, url, "", 0, 0, err}
		return &mr
	}

	mr := monitorResponse{
		id:     id,
		url:    url,
		status: status,
		code:   code,
		rt:     rt,
		err:    nil,
	}
	return &mr
}
