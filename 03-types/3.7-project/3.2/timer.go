package main

const (
	StatusRunning = "running"
	StatusStopped = "stopped"
)

type Timer struct {
	Seconds int

	Running bool
}

func (t *Timer) Start() {

	t.Running = true

}

func (t *Timer) Stop() {

	t.Running = false

}

func Status(t *Timer) string {

	if t.Running == true {
		return StatusRunning
	}
	return StatusStopped

}
