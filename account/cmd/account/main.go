package main

import (
	"log"
	"time"

	"github.com/KRAZYFLASH/microservice-golang-1/account"
	"github.com/kelseyhightower/envconfig"
	"github.com/tinrab/retry"
)


type Config struct {
	DatabaseURL string `env:"DATABASE_URL"`
}


func main(){
	var cfg Config

	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("failed to process env var: %v", err)
	}

	var r account.Repository
	retry.ForeverSleep(2 * time.Second, func(_ int) (err error) {
		r, err = account.NewPostgresRepository(cfg.DatabaseURL)
		if err != nil {
			log.Printf("failed to connect to db: %v", err)
		}
		return
	})
	defer r.Close()
	log.Println("connected and Listening to Port 8080")

	s := account.NewService(r)

	log.Fatal(account.ListenGRPC(s, 8080))

}