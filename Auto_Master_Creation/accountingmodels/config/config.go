package config

type Config struct {
	AgentPort string
	TallyURL  string
}

func Load() *Config {
	return &Config{
		AgentPort: "0.0.0.0:8080", // ← binds to all interfaces, not just localhost
		TallyURL:  "http://localhost:9000",
	}
}
