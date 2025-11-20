package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		return
	}

	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "migration":
		migrateCommand()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {}

func migrateCommand() {
	command := os.Args[2]

	migrateFlags := flag.NewFlagSet(
		"migration",
		flag.ExitOnError,
	)

	dir := migrateFlags.String(
		"dir",
		"internal/database/migrations",
		"Migrations directory",
	)

	err := migrateFlags.Parse(os.Args[2:])
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	switch command {
	case "create":
		fmt.Println("Creating migration...")

		name := os.Args[3]
		cmd := exec.Command("goose", "-dir", *dir, "create", name, "sql")

		cmdOutput(cmd)
	case "up":
		fmt.Println("Running migrations...")

		dsn := upDownDsn()
		cmd := exec.Command(
			"goose",
			"-dir", *dir,
			"postgres", dsn,
			"up",
		)

		cmdOutput(cmd)
	case "down":
		fmt.Println("Rolling back migration...")

		dsn := upDownDsn()
		cmd := exec.Command(
			"goose",
			"-dir", *dir,
			"postgres", dsn,
			"down",
		)

		cmdOutput(cmd)
	default:
		fmt.Printf("unknown action: %s\n", *dir)
	}
}

func cmdOutput(cmd *exec.Cmd) {
	output, err := cmd.CombinedOutput()
	fmt.Print(string(output))
	if err != nil {
		log.Fatalf("Command execution failed: %v", err)
	}
}

func upDownDsn() string {
	return fmt.Sprintf(`
		host=%s
		user=%s
		password=%s
		dbname=%s
		port=%s
		sslmode=disable`,
		"localhost",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
}
