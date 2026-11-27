package main

// config holds the settings that differ from one environment to another.
type config struct {
	Env    string // the name of the environment, such as "development" or "production"
	Addr   string // the address the server listens on, such as ":8080"
	DBPath string // the path of the database file
}

// loadConfig reads the configuration. Each setting has a default, which an
// environment variable can override, which a command-line flag can override
// in turn:
//
//	setting  default        environment variable          flag
//	Env      "development"  APP_ENV                       -env
//	Addr     ":8080"        PORT (Addr becomes ":"+PORT)  -addr
//	DBPath   "database.db"  DATABASE_PATH                 -db
//
// args are the command-line arguments without the program name, and getenv
// looks up an environment variable (main passes os.Getenv). An unknown flag
// is an error.
//
// Write this function.
func loadConfig(args []string, getenv func(string) string) (config, error) {
	return config{}, nil
}
