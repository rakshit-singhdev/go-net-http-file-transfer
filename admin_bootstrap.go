package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"file-sharing-server/services"

	"golang.org/x/term"
)

func ensureAdminAccount(
	ctx context.Context,
	userService *services.UserService,
) error {
	hasAdmin, err := userService.HasAdmin(ctx)
	if err != nil {
		return fmt.Errorf("check for administrator account: %w", err)
	}
	if hasAdmin {
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("no administrator exists; start the application in an interactive terminal to create one")
	}

	fmt.Println("No administrator account exists. Create the initial admin account.")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Admin email: ")
		email, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read administrator email: %w", err)
		}
		email = strings.ToLower(strings.TrimSpace(email))

		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email {
			fmt.Println("Enter a valid email address.")
			continue
		}

		fmt.Print("Admin password (at least 8 characters): ")
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("read administrator password: %w", err)
		}
		if len(password) < 8 {
			fmt.Println("Password must be at least 8 characters.")
			continue
		}

		if err := userService.CreateAdmin(ctx, email, string(password)); err != nil {
			switch {
			case errors.Is(err, services.ErrAdminAlreadyExists):
				fmt.Println("An administrator was created while entering credentials; continuing startup.")
				return nil
			case errors.Is(err, services.ErrEmailAlreadyExists):
				fmt.Println("An account already uses that email. Enter another email.")
				continue
			case errors.Is(err, services.ErrInvalidAdminEmail):
				fmt.Println("Enter a valid email address.")
				continue
			case errors.Is(err, services.ErrAdminPasswordTooShort):
				fmt.Println("Password must be at least 8 characters.")
				continue
			default:
				return fmt.Errorf("create initial administrator: %w", err)
			}
		}

		fmt.Println("Administrator account created.")
		return nil
	}
}
