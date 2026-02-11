package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/Quickaxe-Martina/GophKeeper/internal/client"
	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
	"golang.org/x/term"
)

func main() {
	serverURL := flag.String("server", "http://localhost:8080", "Server URL")
	flag.Parse()

	c := client.NewClient(*serverURL)
	ctx := context.Background()

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== GophKeeper ===")
	fmt.Println("Commands: register, login, add, list, get, update, delete, sync, exit")

	for {
		fmt.Print("> ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)

		switch cmd {
		case "register":
			handleRegister(ctx, c, reader)
		case "login":
			handleLogin(ctx, c, reader)
		case "add":
			handleAdd(ctx, c, reader)
		case "list":
			handleList(ctx, c)
		case "get":
			handleGet(ctx, c, reader)
		case "update":
			handleUpdate(ctx, c, reader)
		case "delete":
			handleDelete(ctx, c, reader)
		case "sync":
			handleSync(ctx, c)
		case "exit":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Unknown command")
		}
	}
}

func handleRegister(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password: ")
	passwordBytes, _ := term.ReadPassword(int(syscall.Stdin))
	password := string(passwordBytes)
	fmt.Println()

	if err := c.Register(ctx, username, password); err != nil {
		fmt.Printf("Registration failed: %v\n", err)
		return
	}
	fmt.Println("Registration successful!")
}

func handleLogin(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password: ")
	passwordBytes, _ := term.ReadPassword(int(syscall.Stdin))
	password := string(passwordBytes)
	fmt.Println()

	if err := c.Login(ctx, username, password); err != nil {
		fmt.Printf("Login failed: %v\n", err)
		return
	}
	fmt.Println("Login successful!")
}

func handleAdd(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Println("Data type: 1) Credentials 2) Text 3) Binary 4) Card")
	fmt.Print("Choice: ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	var dataType string
	switch choice {
	case "1":
		dataType = model.DataTypeCredentials
	case "2":
		dataType = model.DataTypeText
	case "3":
		dataType = model.DataTypeBinary
	case "4":
		dataType = model.DataTypeCard
	default:
		fmt.Println("Invalid choice")
		return
	}

	fmt.Print("Name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Data (JSON format): ")
	dataStr, _ := reader.ReadString('\n')
	dataStr = strings.TrimSpace(dataStr)

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		fmt.Printf("Invalid JSON: %v\n", err)
		return
	}

	fmt.Print("Metadata (optional): ")
	metadata, _ := reader.ReadString('\n')
	metadata = strings.TrimSpace(metadata)

	req := model.CreateDataRequest{
		DataType: dataType,
		Name:     name,
		Data:     data,
		Metadata: metadata,
	}

	if err := c.CreateData(ctx, req); err != nil {
		fmt.Printf("Failed to add data: %v\n", err)
		return
	}
	fmt.Println("Data added successfully!")
}

func handleList(ctx context.Context, c *client.Client) {
	items, err := c.ListData(ctx)
	if err != nil {
		fmt.Printf("Failed to list data: %v\n", err)
		return
	}

	if len(items) == 0 {
		fmt.Println("No data found")
		return
	}

	fmt.Println("\nYour data:")
	for _, item := range items {
		fmt.Printf("ID: %s | Type: %s | Name: %s | Updated: %s\n",
			item.ID, item.DataType, item.Name, item.UpdatedAt)
	}
}

func handleGet(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Print("Data ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	item, err := c.GetData(ctx, id)
	if err != nil {
		fmt.Printf("Failed to get data: %v\n", err)
		return
	}

	dataJSON, _ := json.MarshalIndent(item.Data, "", "  ")
	fmt.Printf("\nID: %s\n", item.ID)
	fmt.Printf("Type: %s\n", item.DataType)
	fmt.Printf("Name: %s\n", item.Name)
	fmt.Printf("Data: %s\n", string(dataJSON))
	fmt.Printf("Metadata: %s\n", item.Metadata)
}

func handleUpdate(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Print("Data ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	fmt.Print("New name (leave empty to skip): ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("New data JSON (leave empty to skip): ")
	dataStr, _ := reader.ReadString('\n')
	dataStr = strings.TrimSpace(dataStr)

	var data map[string]interface{}
	if dataStr != "" {
		if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
			fmt.Printf("Invalid JSON: %v\n", err)
			return
		}
	}

	fmt.Print("New metadata (leave empty to skip): ")
	metadata, _ := reader.ReadString('\n')
	metadata = strings.TrimSpace(metadata)

	req := model.UpdateDataRequest{
		Name:     name,
		Data:     data,
		Metadata: metadata,
	}

	if err := c.UpdateData(ctx, id, req); err != nil {
		fmt.Printf("Failed to update data: %v\n", err)
		return
	}
	fmt.Println("Data updated successfully!")
}

func handleDelete(ctx context.Context, c *client.Client, reader *bufio.Reader) {
	fmt.Print("Data ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	if err := c.DeleteData(ctx, id); err != nil {
		fmt.Printf("Failed to delete data: %v\n", err)
		return
	}
	fmt.Println("Data deleted successfully!")
}

func handleSync(ctx context.Context, c *client.Client) {
	if err := c.Sync(ctx); err != nil {
		fmt.Printf("Sync failed: %v\n", err)
		return
	}
	fmt.Println("Sync completed successfully!")
}
