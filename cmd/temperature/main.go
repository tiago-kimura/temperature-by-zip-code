package main

import (
	"fmt"
	"log"
	"os"

	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/gateway/viacep"
	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/gateway/weather"
	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/web"
	"github.com/tiago-kimura/temperature-by-zip-code/internal/infra/web/webserver"
	"github.com/tiago-kimura/temperature-by-zip-code/internal/usecase"
)

func main() {
	fmt.Println("starting server...")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiKey := os.Getenv("WEATHERAPI_KEY")
	if apiKey == "" {
		log.Println("WARNING: WEATHERAPI_KEY not set. Service will fail to query weather.")
	}

	viacepClient := viacep.NewClient()
	weatherClient := weather.NewClient(apiKey)

	usecase := usecase.NewGetTemperature(viacepClient, weatherClient)
	h := web.NewTemperatureHandler(usecase)

	webserver := webserver.NewWebServer(":" + port)
	webserver.AddHandler("/temperature/{cep}", h.GetWeather)
	log.Printf("listening on :%s\n", port)
	webserver.Start()

}
