package app

import "vyshmarket/internal/gateway"

func NewGatewayContainer() *Container {
	return &Container{handler: gateway.NewProxy("orders:8080", "payments:8080")}
}
