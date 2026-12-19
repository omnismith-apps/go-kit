package omni

// The names of the environment variables that hold the connection settings.
const (
	// EnvToken holds the access token of the project.
	EnvToken = "OMNISMITH_ACCESS_TOKEN"
	// EnvProjectID holds the id of the project.
	EnvProjectID = "OMNISMITH_PROJECT_ID"
	// EnvBaseURL holds the base URL of the API. When it is empty, New uses DefaultBaseURL.
	EnvBaseURL = "OMNISMITH_BASE_URL"
)

// SettingsFromEnv returns Settings with Token, ProjectID, and BaseURL read
// through getenv, for example os.Getenv. It sets no other field.
func SettingsFromEnv(getenv func(string) string) Settings {
	return Settings{
		Token:     getenv(EnvToken),
		ProjectID: getenv(EnvProjectID),
		BaseURL:   getenv(EnvBaseURL),
	}
}
