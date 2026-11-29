package config

import "os"

type Config struct {
	ServiceName string
	HTTPAddr    string
}

// Load reads env vars; every cmd passes its own default port.
func Load(service, defaultAddr string) Config {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	return Config{ServiceName: service, HTTPAddr: addr}
}
