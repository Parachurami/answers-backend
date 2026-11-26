package env

import "os"

var (
	PORT string = getEnvString("PORT", ":3000")
)

func getEnvString(variable, fallback string) string {
	value := os.Getenv(variable)
	if value == "" {
		return fallback
	}
	return value
}
