package config

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

type Config struct{ DSN, Secret, Host, Port, DBHost, DBPort, DBName string }

func Load() (Config, error) {
	if f, e := os.Open(".env"); e == nil {
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(s.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if ok {
				k = strings.TrimSpace(k)
				if _, exists := os.LookupEnv(k); !exists {
					os.Setenv(k, strings.TrimSpace(v))
				}
			}
		}
		if e := s.Err(); e != nil {
			return Config{}, e
		}
	}
	get := func(k, d string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return d
	}
	c := Config{Secret: os.Getenv("JWT_SECRET"), Host: get("HOST", "127.0.0.1"), Port: get("PORT", "8080"), DBHost: get("DB_HOST", "127.0.0.1"), DBPort: get("DB_PORT", "5432"), DBName: get("POSTGRES_DB", "postgres")}
	pw := os.Getenv("POSTGRES_PASSWORD")
	if len(c.Secret) < 32 || pw == "" {
		return c, fmt.Errorf("set POSTGRES_PASSWORD and JWT_SECRET (at least 32 bytes) in .env")
	}
	c.DSN = (&url.URL{Scheme: "postgres", User: url.UserPassword(get("POSTGRES_USER", "postgres"), pw), Host: net.JoinHostPort(c.DBHost, c.DBPort), Path: "/" + c.DBName, RawQuery: "sslmode=disable"}).String()
	return c, nil
}
