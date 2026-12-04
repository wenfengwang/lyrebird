package client

import (
	"os"
	"path/filepath"
)

func HomeDir() string {
	if value := os.Getenv("LYREBIRD_HOME"); value != "" {
		return value
	}
	if value := os.Getenv("XDG_CONFIG_HOME"); value != "" {
		return filepath.Join(value, "lyrebird")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".lyrebird"
	}
	return filepath.Join(home, ".lyrebird")
}

func ServerStorePath() string {
	return filepath.Join(HomeDir(), "server", "credentials.json")
}

func BinDir() string {
	return filepath.Join(HomeDir(), "bin")
}

func CAPath() string {
	return filepath.Join(HomeDir(), "server", "ca.pem")
}

func CAKeyPath() string {
	return filepath.Join(HomeDir(), "server", "ca-key.pem")
}

func SessionTokenPath() string {
	return filepath.Join(HomeDir(), "client", "session-token")
}
