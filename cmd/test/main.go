package main

import "github.com/rs/zerolog/log"

func main() {
	//	gin.SetMode(gin.DebugMode)
	//	rClient, err := redis.NewClient("")
	//	if err != nil {
	//		panic(err)
	//	}
	//	urlStorage := repository.NewURLStorage(rClient)
	//	_, err = urlStorage.StoreURL(context.Background(), "test", "https://www.google.com", 604800*time.Second)
	//	if err != nil {
	//		panic(err)
	//	}
	//	url, err := urlStorage.GetURL(context.Background(), "test")
	//	if err != nil {
	//		panic(err)
	//	}
	//	log.Println(url)
	//

	log.Info().Msg("Hello World!")
	log.Info().Msg("Info message")
	log.Warn().Msg("Warn message")
	log.Error().Msg("Error message")
	log.Debug().Msg("Debug message")
}
