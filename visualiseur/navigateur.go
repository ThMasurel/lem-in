package visualiseur

import (
	"fmt"
	"os/exec"
	"runtime"
)

// ouvrirNavigateur ouvre le fichier HTML dans le navigateur par défaut
func ouvrirNavigateur(fichier string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", fichier)
	case "darwin": // macOS
		cmd = exec.Command("open", fichier)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", fichier)
	default:
		return fmt.Errorf("système d'exploitation non supporté: %s", runtime.GOOS)
	}

	return cmd.Start()
}
