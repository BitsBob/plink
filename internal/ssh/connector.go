package ssh

import (
	"os"
	"os/exec"

	"plink/internal/config"
)

type Connector struct{}

func NewConnector() *Connector {
	return &Connector{}
}

func (c *Connector) Connect(host config.Host) error {
	cmd := exec.Command("ssh", host.ConnectTarget())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
