package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	APISecretKey     string   `mapstructure:"API_SECRET_KEY"`
	Port             string   `mapstructure:"PORT"`
	CoinGeckoURL     string   `mapstructure:"COINGECKO_API_URL"`
	BinanceURL       string   `mapstructure:"BINANCE_API_URL"`
	CoinMarketCapKey string   `mapstructure:"COINMARKETCAP_API_KEY"`
	LogLevel         string   `mapstructure:"LOG_LEVEL"`
	EnableCORS       bool     `mapstructure:"ENABLE_CORS"`
	AllowedOrigins   []string `mapstructure:"ALLOWED_ORIGINS"`
	RateLimitPerMin  int      `mapstructure:"RATE_LIMIT_REQUESTS_PER_MINUTE"`
	CacheTTLSeconds  int      `mapstructure:"CACHE_TTL_SECONDS"`
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("COINGECKO_API_URL", "https://api.coingecko.com/api/v3")
	viper.SetDefault("BINANCE_API_URL", "https://api.binance.com/api/v3")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("ENABLE_CORS", true)
	viper.SetDefault("ALLOWED_ORIGINS", "https://cre.chain.link,http://localhost:3000")
	viper.SetDefault("RATE_LIMIT_REQUESTS_PER_MINUTE", 60)
	viper.SetDefault("CACHE_TTL_SECONDS", 30)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if desired
			log.Println("No .env file found, using system environment variables")
		} else {
			// Config file was found but another error was produced
			log.Printf("Error reading config file: %v", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Unable to decode into struct: %v", err)
	}

	// Handle manual splitting for string slice if viper doesn't autosplit env var string
	// Viper auto-env doesn't automatically split comma-separated strings into slices unless configured
	// For simplicity, we can just grab the raw string and split it if the slice is empty or single element
	// But mapstructure has robust handling. Let's trust it for now or add a small fix if needed.
	// Actually, viper env vars are strings. To parse as slice, we might need a decode hook or just split manually.
	// Let's stick closer to the original logic for the slice to be safe.

	// Override slice from env manually because viper.Unmarshal with Env vars into slice is tricky without extra config
	origins := viper.GetString("ALLOWED_ORIGINS")
	if origins != "" {
		cfg.AllowedOrigins = strings.Split(origins, ",")
	}

	return &cfg
}
