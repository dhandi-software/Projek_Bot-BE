package model

import "gorm.io/gorm"

// Customer represents a customer record in the database
type Customer struct {
	gorm.Model
	Name     string `gorm:"not null" json:"name"`
	Email    string `gorm:"uniqueIndex;not null" json:"email"`
	Phone    string `json:"phone"`
	Password string `gorm:"not null" json:"-"`
	Address  string `json:"address"`
	Bio      string `json:"bio"`
	Photo    string `gorm:"type:text" json:"photo"`

	DisplayName    string `json:"displayName"`
	Username       string `json:"username"`
	SecondaryEmail string `json:"secondaryEmail"`
	Country        string `json:"country"`
	State          string `json:"state"`
	ZipCode        string `json:"zipCode"`

	BillingFirstName   string `json:"billingFirstName"`
	BillingLastName    string `json:"billingLastName"`
	BillingCompanyName string `json:"billingCompanyName"`
	BillingAddress     string `json:"billingAddress"`
	BillingCountry     string `json:"billingCountry"`
	BillingState       string `json:"billingState"`
	BillingCity        string `json:"billingCity"`
	BillingZipCode     string `json:"billingZipCode"`
	BillingEmail       string `json:"billingEmail"`
	BillingPhone       string `json:"billingPhone"`

	ShippingFirstName   string `json:"shippingFirstName"`
	ShippingLastName    string `json:"shippingLastName"`
	ShippingCompanyName string `json:"shippingCompanyName"`
	ShippingAddress     string `json:"shippingAddress"`
	ShippingCountry     string `json:"shippingCountry"`
	ShippingState       string `json:"shippingState"`
	ShippingCity        string `json:"shippingCity"`
	ShippingZipCode     string `json:"shippingZipCode"`
	ShippingEmail       string `json:"shippingEmail"`
	ShippingPhone       string `json:"shippingPhone"`
}

