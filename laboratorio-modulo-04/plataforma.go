package laboratorio

import (
	"fmt"
	"strings"
)

// normalizarPlataforma padroniza nomes de SO para uso neste laboratório.
func normalizarPlataforma(entrada string) (string, error) {
	valor := strings.ToLower(strings.TrimSpace(entrada))

	switch valor {
	case "windows":
		return "windows", nil
	case "linux":
		return "linux", nil
	case "darwin", "macos":
		return "darwin", nil
	default:
		return "", fmt.Errorf("plataforma não suportada: %q", entrada)
	}
}
