package cli

// "flag"
type Config struct {
	PathToFile     string
	StartStation   string
	EndStation     string
	NumberOfTrains int
}

func Check() (Config, error) {
	cfg := Config{}
	return cfg, nil
}
