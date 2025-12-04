package config

import (
	"bufio"
	"os"
	"strings"
)

func LoadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty line or comment
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue // invalid line
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		os.Setenv(key, val)
	}

	return scanner.Err()
}

type Config struct {
	PORT  string
	Hello string
}

func GetEnv() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}
	APP_CONFIG := Config{
		PORT:  ":" + port,
		Hello: "Hello",
	}
	return APP_CONFIG
}
