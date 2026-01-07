package runner

type Project struct {
    Tasks []Task
}

func (p *Project) Run() error {
    // Loop through tasks and call Run()
    return nil
}

