package endpoints

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

var blobVariables = map[string]string{
	"atlas":     "ATLAS_BLOB",
	"sentryone": "SENTRYONE_BLOB",
	"sentrytwo": "SENTRYTWO_BLOB",
}

// Blob returns the encrypted passphrase of a client, which only that client can decrypt
func Blob(fiber *fiber.Ctx) error {
	blob := os.Getenv(blobVariables[fiber.Params("client")])
	if blob == "" {
		return fiber.SendStatus(404)
	}

	return fiber.SendString(blob)
}
