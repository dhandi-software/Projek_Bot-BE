package handler

import (
	"strings"

	"bot_be/internal/model"
	"bot_be/internal/service"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type CustomerHandler struct {
	customerService service.CustomerService
	DB              *gorm.DB
}

func NewCustomerHandler(customerService service.CustomerService, db *gorm.DB) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
		DB:              db,
	}
}

type CustomerRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Address  string `json:"address"`
	Bio      string `json:"bio"`
	Photo    string `json:"photo"`
}

type CustomerUpdateRequest struct {
	Name                string `json:"name"`
	Email               string `json:"email"`
	Phone               string `json:"phone"`
	Address             string `json:"address"`
	Bio                 string `json:"bio"`
	Photo               string `json:"photo"`
	DisplayName         string `json:"displayName"`
	Username            string `json:"username"`
	SecondaryEmail      string `json:"secondaryEmail"`
	Country             string `json:"country"`
	State               string `json:"state"`
	ZipCode             string `json:"zipCode"`
	BillingFirstName    string `json:"billingFirstName"`
	BillingLastName     string `json:"billingLastName"`
	BillingCompanyName  string `json:"billingCompanyName"`
	BillingAddress      string `json:"billingAddress"`
	BillingCountry      string `json:"billingCountry"`
	BillingState        string `json:"billingState"`
	BillingCity         string `json:"billingCity"`
	BillingZipCode      string `json:"billingZipCode"`
	BillingEmail        string `json:"billingEmail"`
	BillingPhone        string `json:"billingPhone"`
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

type CustomerLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterCustomer memproses pendaftaran customer baru
func (h *CustomerHandler) RegisterCustomer(c *fiber.Ctx) error {
	var req CustomerRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format request tidak valid",
		})
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Nama, email, dan password wajib diisi",
		})
	}

	customer := model.Customer{
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Address: req.Address,
		Bio:     req.Bio,
		Photo:   req.Photo,
	}

	if err := h.customerService.RegisterCustomer(&customer, req.Password); err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Pendaftaran akun customer berhasil",
		"token":   "customer-jwt-token-demo",
		"user": fiber.Map{
			"id":      customer.ID,
			"name":    customer.Name,
			"email":   customer.Email,
			"phone":   customer.Phone,
			"address": customer.Address,
			"bio":     customer.Bio,
			"photo":   customer.Photo,
			"role":    "customer",
		},
	})
}

// LoginCustomer memproses login customer
func (h *CustomerHandler) LoginCustomer(c *fiber.Ctx) error {
	var req CustomerLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format request tidak valid",
		})
	}

	email := strings.TrimSpace(req.Email)
	password := req.Password

	if email == "" || password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email/Nomor HP dan password wajib diisi",
		})
	}

	customer, err := h.customerService.GetCustomerByEmail(email)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email/Nomor HP atau password salah",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Email/Nomor HP atau password salah",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Login customer berhasil",
		"token":   "customer-jwt-token-demo",
		"user": fiber.Map{
			"id":      customer.ID,
			"name":    customer.Name,
			"email":   customer.Email,
			"phone":   customer.Phone,
			"address": customer.Address,
			"bio":     customer.Bio,
			"photo":   customer.Photo,
			"role":    "customer",
		},
	})
}

func customerToMap(customer *model.Customer) fiber.Map {
	return fiber.Map{
		"id":                  customer.ID,
		"name":                customer.Name,
		"email":               customer.Email,
		"phone":               customer.Phone,
		"address":             customer.Address,
		"bio":                 customer.Bio,
		"photo":               customer.Photo,
		"role":                "customer",
		"displayName":         customer.DisplayName,
		"username":            customer.Username,
		"secondaryEmail":      customer.SecondaryEmail,
		"country":             customer.Country,
		"state":               customer.State,
		"zipCode":             customer.ZipCode,
		"billingFirstName":    customer.BillingFirstName,
		"billingLastName":     customer.BillingLastName,
		"billingCompanyName":  customer.BillingCompanyName,
		"billingAddress":      customer.BillingAddress,
		"billingCountry":      customer.BillingCountry,
		"billingState":        customer.BillingState,
		"billingCity":         customer.BillingCity,
		"billingZipCode":      customer.BillingZipCode,
		"billingEmail":        customer.BillingEmail,
		"billingPhone":        customer.BillingPhone,
		"shippingFirstName":   customer.ShippingFirstName,
		"shippingLastName":    customer.ShippingLastName,
		"shippingCompanyName": customer.ShippingCompanyName,
		"shippingAddress":     customer.ShippingAddress,
		"shippingCountry":     customer.ShippingCountry,
		"shippingState":       customer.ShippingState,
		"shippingCity":        customer.ShippingCity,
		"shippingZipCode":     customer.ShippingZipCode,
		"shippingEmail":       customer.ShippingEmail,
		"shippingPhone":       customer.ShippingPhone,
	}
}

// GetCustomerProfile returns customer profile details
func (h *CustomerHandler) GetCustomerProfile(c *fiber.Ctx) error {
	email := strings.TrimSpace(c.Query("email"))
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Parameter email wajib disertakan",
		})
	}

	customer, err := h.customerService.GetCustomerByEmail(email)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Customer dengan email tersebut tidak ditemukan",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mendapatkan profil customer",
		"user":    customerToMap(customer),
	})
}

// UpdateCustomerProfile updates customer profile, settings, and addresses
func (h *CustomerHandler) UpdateCustomerProfile(c *fiber.Ctx) error {
	var req CustomerUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format data profil tidak valid",
		})
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email customer wajib diisi",
		})
	}

	customer, err := h.customerService.GetCustomerByEmail(email)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Customer tidak ditemukan. Pastikan Anda sudah terdaftar.",
		})
	}

	if req.Name != "" {
		customer.Name = req.Name
	}
		if req.Phone != "" {
			customer.Phone = req.Phone
		}
		if req.Address != "" {
			customer.Address = req.Address
		}
		if req.Bio != "" {
			customer.Bio = req.Bio
		}
		if req.Photo != "" {
			customer.Photo = req.Photo
		}
		if req.DisplayName != "" {
			customer.DisplayName = req.DisplayName
		}
		if req.Username != "" {
			customer.Username = req.Username
		}
		if req.SecondaryEmail != "" {
			customer.SecondaryEmail = req.SecondaryEmail
		}
		if req.Country != "" {
			customer.Country = req.Country
		}
		if req.State != "" {
			customer.State = req.State
		}
		if req.ZipCode != "" {
			customer.ZipCode = req.ZipCode
		}

		if req.BillingFirstName != "" {
			customer.BillingFirstName = req.BillingFirstName
		}
		if req.BillingLastName != "" {
			customer.BillingLastName = req.BillingLastName
		}
		if req.BillingCompanyName != "" {
			customer.BillingCompanyName = req.BillingCompanyName
		}
		if req.BillingAddress != "" {
			customer.BillingAddress = req.BillingAddress
		}
		if req.BillingCountry != "" {
			customer.BillingCountry = req.BillingCountry
		}
		if req.BillingState != "" {
			customer.BillingState = req.BillingState
		}
		if req.BillingCity != "" {
			customer.BillingCity = req.BillingCity
		}
		if req.BillingZipCode != "" {
			customer.BillingZipCode = req.BillingZipCode
		}
		if req.BillingEmail != "" {
			customer.BillingEmail = req.BillingEmail
		}
		if req.BillingPhone != "" {
			customer.BillingPhone = req.BillingPhone
		}

		if req.ShippingFirstName != "" {
			customer.ShippingFirstName = req.ShippingFirstName
		}
		if req.ShippingLastName != "" {
			customer.ShippingLastName = req.ShippingLastName
		}
		if req.ShippingCompanyName != "" {
			customer.ShippingCompanyName = req.ShippingCompanyName
		}
		if req.ShippingAddress != "" {
			customer.ShippingAddress = req.ShippingAddress
		}
		if req.ShippingCountry != "" {
			customer.ShippingCountry = req.ShippingCountry
		}
		if req.ShippingState != "" {
			customer.ShippingState = req.ShippingState
		}
		if req.ShippingCity != "" {
			customer.ShippingCity = req.ShippingCity
		}
		if req.ShippingZipCode != "" {
			customer.ShippingZipCode = req.ShippingZipCode
		}
		if req.ShippingEmail != "" {
			customer.ShippingEmail = req.ShippingEmail
		}
		if req.ShippingPhone != "" {
			customer.ShippingPhone = req.ShippingPhone
		}

	if err := h.customerService.UpdateCustomer(customer); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengupdate profil customer",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Profil customer berhasil diperbarui",
		"user":    customerToMap(customer),
	})
}

// GetAdminCustomers mengembalikan daftar customer untuk admin
func (h *CustomerHandler) GetAdminCustomers(c *fiber.Ctx) error {
	customers, err := h.customerService.GetAllCustomers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil data customer",
		})
	}

	return c.JSON(fiber.Map{
		"data": customers,
	})
}

// GetDashboardStats mengdelegasikan statistik ke DashboardHandler untuk pemisahan kode yang bersih
func (h *CustomerHandler) GetDashboardStats(c *fiber.Ctx) error {
	dh := NewDashboardHandler(h.DB)
	return dh.GetDashboardStats(c)
}
