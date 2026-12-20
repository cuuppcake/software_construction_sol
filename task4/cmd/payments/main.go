package main

import "vyshmarket/internal/app"

func main() {
	app.CheckHealth()
	app.NewPaymentsContainer(app.OpenDatabase()).Run()
}
