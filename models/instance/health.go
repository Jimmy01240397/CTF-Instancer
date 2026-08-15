package instance

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/Jimmy01240397/CTF-Instancer/utils/config"
)

const (
	readyProbeTimeout  = 3 * time.Second
	readyProbeInterval = 500 * time.Millisecond
)

func checkPort(port uint16, check string) error {
	address := fmt.Sprintf("127.0.0.1:%d", port)
	switch check {
	case "http":
		client := &http.Client{
			Timeout: readyProbeTimeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		response, err := client.Get("http://" + address + "/")
		if err != nil {
			return err
		}
		_ = response.Body.Close()
		return nil
	case "tcp":
		connection, err := net.DialTimeout("tcp", address, readyProbeTimeout)
		if err != nil {
			return err
		}
		return connection.Close()
	default:
		return nil
	}
}

func (c *instance) checkReady() error {
	for i, port := range c.Ports {
		check := config.GetHealthCheck(i)
		if err := checkPort(port, check); err != nil {
			return fmt.Errorf("port %d %s check failed: %w", port, check, err)
		}
	}
	return nil
}

func (c *instance) waitReady() error {
	deadline := time.Now().Add(config.ReadyTimeout)
	var lastErr error
	for {
		if err := c.checkReady(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("instance %s did not become ready within %s: %w", c.ID, config.ReadyTimeout, lastErr)
		}
		time.Sleep(readyProbeInterval)
	}
}
