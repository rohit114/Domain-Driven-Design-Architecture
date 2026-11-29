package app

// Name identifies the deployable being started.
type Name string

const (
	ServiceOrdering     Name = "ordering"
	ServiceBilling      Name = "billing"
	ServiceNotification Name = "notification"
	ServiceShipment     Name = "shipment"
	ServiceWebhooks     Name = "webhooks"
	ServiceAll          Name = "all"
)

// DefaultAddr is the listen address used when HTTP_ADDR is not set.
func (n Name) DefaultAddr() string {
	switch n {
	case ServiceOrdering:
		return ":8081"
	case ServiceBilling:
		return ":8082"
	case ServiceNotification:
		return ":8083"
	case ServiceShipment:
		return ":8084"
	case ServiceWebhooks:
		return ":8085"
	default:
		return ":8080"
	}
}
