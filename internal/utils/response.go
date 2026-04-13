package utils

import "github.com/gofiber/fiber/v2"

type APIResponse struct {
	Success *bool       `json:"success,omitempty"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Fields  interface{} `json:"fields,omitempty"`
}

func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	success := true
	return c.Status(statusCode).JSON(APIResponse{
		Success: &success,
		Message: message,
		Data:    data,
	})
}

func Error(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(APIResponse{
		Error: message,
	})
}

func ValidationError(c *fiber.Ctx, message string, fields map[string]string) error {
	if message == "" {
		message = "validation failed"
	}
	return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
		Error:  message,
		Fields: fields,
	})
}
