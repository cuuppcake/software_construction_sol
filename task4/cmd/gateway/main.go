package main

import "vyshmarket/internal/app"

func main() {
	app.CheckHealth()
	app.NewGatewayContainer().Run()
}
