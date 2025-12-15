package main

import (
	"fmt"
	"os"
	"strconv"
	"tergram/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Load Telegram credentials from environment
	// apiIDStr := os.Getenv("TELEGRAM_API_ID")
	// apiHash := os.Getenv("TELEGRAM_API_HASH")
	// phone := os.Getenv("TELEGRAM_PHONE")

	apiIDStr := "32900283"
	apiHash := "c67b383b22fd9b1078fa1ba0f36032cb"
	phone := "+84343892050"

	if apiIDStr == "" || apiHash == "" || phone == "" {
		fmt.Println("Error: Missing Telegram credentials")
		fmt.Println("Please set:")
		fmt.Println("  export TELEGRAM_API_ID=your_api_id")
		fmt.Println("  export TELEGRAM_API_HASH=your_api_hash")
		fmt.Println("  export TELEGRAM_PHONE=your_phone_number")
		os.Exit(1)
	}

	apiID, err := strconv.Atoi(apiIDStr)
	if err != nil {
		fmt.Printf("Error: Invalid TELEGRAM_API_ID: %v\n", err)
		os.Exit(1)
	}

	var p *tea.Program
	send := func(msg tea.Msg) {
		if p != nil {
			p.Send(msg)
		}
	}

	p = tea.NewProgram(
		app.NewWithTelegram(apiID, apiHash, phone, send),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
