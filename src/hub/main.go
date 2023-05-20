// package main

// import (
// 	"context"
// 	"net/http"
// 	"os"

// 	"github.com/go-chi/chi/v5"
// 	"github.com/go-chi/chi/v5/middleware"
// 	"github.com/joho/godotenv"
// 	"github.com/rs/zerolog"
// 	"github.com/rs/zerolog/log"
// 	"github.com/sethvargo/go-envconfig"
// )

// type AppConfig struct {
// 	Port string `env:"PORT"`
// }

// func main() {
// 	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
// 	log.Logger = log.Logger.Level(zerolog.DebugLevel)

// 	if err := godotenv.Load(".env.development"); err != nil {
// 		log.Fatal().Err(err).Send()
// 	}

// 	ctx := context.Background()

// 	var c AppConfig
// 	if err := envconfig.Process(ctx, &c); err != nil {
// 		log.Fatal().Err(err).Send()
// 	}

// 	r := chi.NewRouter()
// 	r.Use(
// 		middleware.Logger,
// 		middleware.Recoverer,
// 		middleware.Heartbeat("/ping"),
// 	)

// 	log.Info().Msg("Server starting on localhost:" + c.Port)
// 	if err := http.ListenAndServe(":"+c.Port, r); err != nil {
// 		log.Err(err).Send()
// 	}
// }

package main

func main() {
}
