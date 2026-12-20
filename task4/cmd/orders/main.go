package main

import "vyshmarket/internal/app"

func main() {
	app.CheckHealth()
	app.NewOrdersContainer(app.OpenDatabase()).Run()
}
