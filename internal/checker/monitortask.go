package checker

type monitorTask struct {
	id  int
	url string
}

func newMonitorTask(id int, url string) *monitorTask {
	p := monitorTask{id: id, url: url}
	return &p
}