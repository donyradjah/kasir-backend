package dto

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ============================================================
// VALIDATOR INSTANCE (Singleton Pattern)
// ============================================================

var validate *validator.Validate

func init() {
	validate = validator.New()

	// Register custom tag name untuk field name yang lebih user-friendly
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		// Ambil dari json tag sebagai field name
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validations
	registerCustomValidations()
}

// ============================================================
// ERROR RESPONSE STRUCTURES
// ============================================================

type ValidationError struct {
	Field   string `json:"field"`           // Field name (dari json tag)
	Tag     string `json:"tag"`             // Validation rule yang gagal
	Value   string `json:"value,omitempty"` // Nilai yang di-input (optional)
	Message string `json:"message"`         // Pesan error
}

type ErrorResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

// ============================================================
// VALIDATION FUNCTION
// ============================================================

// Validate - Generic validation dengan error response lengkap
func Validate(data interface{}) *ErrorResponse {
	err := validate.Struct(data)

	if err == nil {
		return nil // Validation success
	}

	var validationErrors []ValidationError

	for _, err := range err.(validator.ValidationErrors) {
		validationErrors = append(validationErrors, ValidationError{
			Field:   err.Field(),
			Tag:     err.Tag(),
			Value:   fmt.Sprintf("%v", err.Value()),
			Message: getErrorMessage(err),
		})
	}

	return &ErrorResponse{
		Success: false,
		Message: "Validasi gagal, periksa input Anda",
		Errors:  validationErrors,
	}
}

// ValidateVar - Validate single variable
func ValidateVar(field interface{}, tag string) error {
	return validate.Var(field, tag)
}

// ============================================================
// ERROR MESSAGE MAPPING (Bahasa Indonesia)
// ============================================================

func getErrorMessage(err validator.FieldError) string {
	field := err.Field()
	param := err.Param()
	value := fmt.Sprintf("%v", err.Value())

	// Truncate value jika terlalu panjang
	if len(value) > 50 {
		value = value[:50] + "..."
	}

	switch err.Tag() {
	// Required & Optional
	case "required":
		return fmt.Sprintf("%s wajib diisi", field)
	case "required_if":
		return fmt.Sprintf("%s wajib diisi jika %s", field, param)
	case "required_unless":
		return fmt.Sprintf("%s wajib diisi kecuali %s", field, param)
	case "required_with":
		return fmt.Sprintf("%s wajib diisi bersamaan dengan %s", field, param)
	case "omitempty":
		return fmt.Sprintf("%s bersifat opsional", field)

	// String Length
	case "min":
		if err.Type().Kind() == reflect.String {
			return fmt.Sprintf("%s minimal %s karakter", field, param)
		}
		return fmt.Sprintf("%s minimal %s", field, param)
	case "max":
		if err.Type().Kind() == reflect.String {
			return fmt.Sprintf("%s maksimal %s karakter", field, param)
		}
		return fmt.Sprintf("%s maksimal %s", field, param)
	case "len":
		return fmt.Sprintf("%s harus tepat %s karakter", field, param)

	// Numeric
	case "gt":
		return fmt.Sprintf("%s harus lebih besar dari %s", field, param)
	case "gte":
		return fmt.Sprintf("%s harus lebih besar atau sama dengan %s", field, param)
	case "lt":
		return fmt.Sprintf("%s harus lebih kecil dari %s", field, param)
	case "lte":
		return fmt.Sprintf("%s harus lebih kecil atau sama dengan %s", field, param)
	case "eq":
		return fmt.Sprintf("%s harus sama dengan %s", field, param)
	case "ne":
		return fmt.Sprintf("%s tidak boleh sama dengan %s", field, param)

	// Format Validation
	case "email":
		return fmt.Sprintf("%s harus berupa alamat email yang valid (contoh: user@example.com)", field)
	case "url":
		return fmt.Sprintf("%s harus berupa URL yang valid (contoh: https://example.com)", field)
	case "uri":
		return fmt.Sprintf("%s harus berupa URI yang valid", field)
	case "alpha":
		return fmt.Sprintf("%s hanya boleh berisi huruf (A-Z, a-z)", field)
	case "alphanum":
		return fmt.Sprintf("%s hanya boleh berisi huruf dan angka", field)
	case "alphanumunicode":
		return fmt.Sprintf("%s hanya boleh berisi huruf, angka, dan karakter unicode", field)
	case "numeric":
		return fmt.Sprintf("%s hanya boleh berisi angka", field)
	case "number":
		return fmt.Sprintf("%s harus berupa angka yang valid", field)
	case "hexadecimal":
		return fmt.Sprintf("%s harus berupa hexadecimal yang valid", field)
	case "hexcolor":
		return fmt.Sprintf("%s harus berupa kode warna hex yang valid (contoh: #FF0000)", field)
	case "rgb":
		return fmt.Sprintf("%s harus berupa format RGB yang valid (contoh: rgb(255,0,0))", field)
	case "rgba":
		return fmt.Sprintf("%s harus berupa format RGBA yang valid", field)
	case "hsl":
		return fmt.Sprintf("%s harus berupa format HSL yang valid", field)
	case "hsla":
		return fmt.Sprintf("%s harus berupa format HSLA yang valid", field)

	// String Patterns
	case "uuid":
		return fmt.Sprintf("%s harus berupa UUID yang valid", field)
	case "uuid3":
		return fmt.Sprintf("%s harus berupa UUID v3 yang valid", field)
	case "uuid4":
		return fmt.Sprintf("%s harus berupa UUID v4 yang valid", field)
	case "uuid5":
		return fmt.Sprintf("%s harus berupa UUID v5 yang valid", field)
	case "ascii":
		return fmt.Sprintf("%s hanya boleh berisi karakter ASCII", field)
	case "lowercase":
		return fmt.Sprintf("%s harus huruf kecil semua", field)
	case "uppercase":
		return fmt.Sprintf("%s harus huruf besar semua", field)

	// Date & Time
	case "datetime":
		return fmt.Sprintf("%s harus berupa tanggal/waktu dengan format %s", field, param)

	// Network
	case "ip":
		return fmt.Sprintf("%s harus berupa alamat IP yang valid", field)
	case "ipv4":
		return fmt.Sprintf("%s harus berupa alamat IPv4 yang valid", field)
	case "ipv6":
		return fmt.Sprintf("%s harus berupa alamat IPv6 yang valid", field)
	case "mac":
		return fmt.Sprintf("%s harus berupa alamat MAC yang valid", field)
	case "hostname":
		return fmt.Sprintf("%s harus berupa hostname yang valid", field)

	// File & MIME
	case "file":
		return fmt.Sprintf("%s harus berupa file yang valid", field)
	case "image":
		return fmt.Sprintf("%s harus berupa file gambar yang valid", field)

	// Comparison
	case "eqfield":
		return fmt.Sprintf("%s harus sama dengan %s", field, param)
	case "nefield":
		return fmt.Sprintf("%s tidak boleh sama dengan %s", field, param)
	case "gtfield":
		return fmt.Sprintf("%s harus lebih besar dari %s", field, param)
	case "gtefield":
		return fmt.Sprintf("%s harus lebih besar atau sama dengan %s", field, param)
	case "ltfield":
		return fmt.Sprintf("%s harus lebih kecil dari %s", field, param)
	case "ltefield":
		return fmt.Sprintf("%s harus lebih kecil atau sama dengan %s", field, param)

	// Collections
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", field, strings.ReplaceAll(param, " ", ", "))
	case "unique":
		return fmt.Sprintf("%s tidak boleh memiliki nilai duplikat", field)
	case "dive":
		return fmt.Sprintf("Validasi array/slice %s gagal", field)

	// Custom
	case "indonesian_phone":
		return fmt.Sprintf("%s harus nomor telepon Indonesia yang valid (contoh: 081234567890)", field)
	case "strong_password":
		return fmt.Sprintf("%s harus mengandung minimal 1 huruf besar, 1 huruf kecil, 1 angka, dan 1 karakter spesial", field)
	case "username_format":
		return fmt.Sprintf("%s hanya boleh huruf kecil, angka, underscore, dan titik", field)

	default:
		return fmt.Sprintf("%s tidak valid", field)
	}
}

// ============================================================
// CUSTOM VALIDATIONS
// ============================================================

func registerCustomValidations() {
	// Indonesian phone number validation
	validate.RegisterValidation("indonesian_phone", func(fl validator.FieldLevel) bool {
		phone := fl.Field().String()
		// Format: 08xx-xxxx-xxxx atau +62xxx
		if len(phone) < 10 || len(phone) > 15 {
			return false
		}
		if strings.HasPrefix(phone, "08") || strings.HasPrefix(phone, "628") {
			return true
		}
		return false
	})

	// Strong password validation
	validate.RegisterValidation("strong_password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		var (
			hasUpper   = false
			hasLower   = false
			hasNumber  = false
			hasSpecial = false
		)

		for _, char := range password {
			switch {
			case char >= 'A' && char <= 'Z':
				hasUpper = true
			case char >= 'a' && char <= 'z':
				hasLower = true
			case char >= '0' && char <= '9':
				hasNumber = true
			case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
				hasSpecial = true
			}
		}

		return hasUpper && hasLower && hasNumber && hasSpecial
	})

	// Username format validation (lowercase, number, underscore, dot)
	validate.RegisterValidation("username_format", func(fl validator.FieldLevel) bool {
		username := fl.Field().String()
		for _, char := range username {
			if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_' || char == '.') {
				return false
			}
		}
		return true
	})
}
