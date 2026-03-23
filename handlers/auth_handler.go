package handlers

import (
	"strings"
	"time"

	"basic-crud-golang-with-fiber-framework/config"
	"basic-crud-golang-with-fiber-framework/database"
	"basic-crud-golang-with-fiber-framework/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	Config      config.Config
	TokenExpiry time.Duration
}

type SignUpRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewAuthHandler(cfg config.Config) *AuthHandler {
	expiry, err := time.ParseDuration(cfg.TokenExpiry)
	if err != nil {
		expiry = 24 * time.Hour
	}

	return &AuthHandler{
		Config:      cfg,
		TokenExpiry: expiry,
	}
}

func (h *AuthHandler) SignUp(c *fiber.Ctx) error {
	var req SignUpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request body"})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "name, email and password are required"})
	}

	var existing models.User
	err := database.DB.Where("email = ?", req.Email).First(&existing).Error
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": "email already exists"})
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to check email"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to hash password"})
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to create user"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "signup successful",
		"user": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request body"})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "email and password are required"})
	}

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid credentials"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid credentials"})
	}

	token, err := h.generateToken(user.ID, user.Email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to generate token"})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    token,
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Expires:  time.Now().Add(h.TokenExpiry),
	})

	return c.JSON(fiber.Map{
		"message": "login successful",
		"token":   token,
		"user": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    "",
		HTTPOnly: true,
		Expires:  time.Now().Add(-1 * time.Hour),
	})

	return c.JSON(fiber.Map{"message": "logout successful"})
}

func (h *AuthHandler) generateToken(userID uint, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(h.TokenExpiry).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.Config.JWTSecret))
}

// HTML helpers

func SignupPage(c *fiber.Ctx) error {
	return c.Render("signup", fiber.Map{
		"Title": "Signup",
		"Form":  fiber.Map{},
	}, "layout")
}

func SignupPageSubmit(h *AuthHandler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		form := fiber.Map{
			"Name":  c.FormValue("name"),
			"Email": c.FormValue("email"),
		}

		req := SignUpRequest{
			Name:     form["Name"].(string),
			Email:    form["Email"].(string),
			Password: c.FormValue("password"),
		}

		if req.Name == "" || req.Email == "" || req.Password == "" {
			return c.Render("signup", fiber.Map{
				"Title": "Signup",
				"Form":  form,
				"Error": "All fields are required",
			}, "layout")
		}

		// Reuse JSON logic
		body := fiber.Map{
			"name":     req.Name,
			"email":    req.Email,
			"password": req.Password,
		}
		c.Request().SetBody([]byte{})
		if err := c.BodyParser(&body); err == nil {
		}

		// Call JSON handler directly
		if err := h.SignUp(c); err != nil {
			return c.Render("signup", fiber.Map{
				"Title": "Signup",
				"Form":  form,
				"Error": "Could not create user (maybe email already used)",
			}, "layout")
		}

		return c.Render("login", fiber.Map{
			"Title":   "Login",
			"Form":    fiber.Map{"Email": req.Email},
			"Success": "Account created. Please login.",
		}, "layout")
	}
}

func LoginPage(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{
		"Title": "Login",
		"Form":  fiber.Map{},
	}, "layout")
}

func LoginPageSubmit(h *AuthHandler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		form := fiber.Map{
			"Email": c.FormValue("email"),
		}

		req := LoginRequest{
			Email:    form["Email"].(string),
			Password: c.FormValue("password"),
		}
		if req.Email == "" || req.Password == "" {
			return c.Render("login", fiber.Map{
				"Title": "Login",
				"Form":  form,
				"Error": "Email and password are required",
			}, "layout")
		}

		// Direct DB check (simpler than reusing JSON handler for HTML)
		var user models.User
		if err := database.DB.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
			return c.Render("login", fiber.Map{
				"Title": "Login",
				"Form":  form,
				"Error": "Invalid credentials",
			}, "layout")
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			return c.Render("login", fiber.Map{
				"Title": "Login",
				"Form":  form,
				"Error": "Invalid credentials",
			}, "layout")
		}

		token, err := h.generateToken(user.ID, user.Email)
		if err != nil {
			return c.Render("login", fiber.Map{
				"Title": "Login",
				"Form":  form,
				"Error": "Failed to generate token",
			}, "layout")
		}

		c.Cookie(&fiber.Cookie{
			Name:     "token",
			Value:    token,
			HTTPOnly: true,
			Secure:   false,
			SameSite: "Lax",
			Expires:  time.Now().Add(h.TokenExpiry),
		})

		return c.Redirect("/dashboard")
	}
}

func LogoutPage(h *AuthHandler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		_ = h.Logout(c)
		return c.Redirect("/login")
	}
}
