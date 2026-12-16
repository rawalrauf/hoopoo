package main

// hoopoo:summary=Succeed when Docker needs sudo, fail when it can be used directly.
// hoopoo:args=[--configured]
// hoopoo:examples=hoopoo sudo docker && echo "needs sudo" | hoopoo sudo docker --configured
// hoopoo:hidden=true

import (
	"os"
	"os/exec"
	"os/user"
	"strings"
	"syscall"
)

func main() {
	dockerSocket := os.Getenv("HOOPOO_DOCKER_SOCKET")
	if dockerSocket == "" {
		dockerSocket = "/var/run/docker.sock"
	}

	if len(os.Args) > 1 && os.Args[1] == "--configured" {
		// Check if user is in docker group (will not need sudo after next login)
		currentUser, err := user.Current()
		if err != nil {
			os.Exit(0) // Assume needs sudo
		}

		cmd := exec.Command("id", "-nG", currentUser.Username)
		output, err := cmd.Output()
		if err != nil {
			os.Exit(0) // Assume needs sudo
		}

		groups := strings.Fields(string(output))
		for _, group := range groups {
			if group == "docker" {
				os.Exit(1) // User in docker group, doesn't need sudo
			}
		}
		os.Exit(0) // Not in docker group, needs sudo
	}

	// Check if socket is writable (can use Docker without sudo)
	err := syscall.Access(dockerSocket, 0x2) // W_OK = 0x2
	if err == nil {
		os.Exit(1) // Socket writable, doesn't need sudo
	}

	// Socket not writable or missing, needs sudo
	os.Exit(0)
}
