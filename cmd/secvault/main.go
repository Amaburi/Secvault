package main

import (
	"fmt"
	"os"
	"secvault/internal/crypto"
	"secvault/internal/vault"
	"syscall"

	"golang.org/x/term"
)

const vaultPath = "vault.bin"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "init":
		handleInit()
	case "add":
		handleAdd()
	case "get":
		handleGet()
	case "list":
		handleList()
	case "delete":
		handleDelete()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("SecVault - Secure Password Manager")
	fmt.Println("\nUsage:")
	fmt.Println("  init   - Initialize a new vault")
	fmt.Println("  add    - Add a new account and password")
	fmt.Println("  get    - Retrieve a password for an account")
	fmt.Println("  list   - List all saved accounts")
	fmt.Println("  delete - Delete an account")
}

func readPassword(prompt string) string {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Println("\nError reading password")
		os.Exit(1)
	}
	fmt.Println() // Add newline after password input
	return string(bytePassword)
}

func handleInit() {
	if _, err := os.Stat(vaultPath); err == nil {
		fmt.Println("Vault already exists.")
		return
	}

	password := readPassword("Set Master Password: ")
	confirmPassword := readPassword("Confirm Master Password: ")

	if password != confirmPassword {
		fmt.Println("Passwords do not match.")
		return
	}

	v := vault.NewVault()
	plaintext, _ := v.Serialize()
	key := crypto.DeriveKey(password)

	ciphertext, err := crypto.Encrypt(plaintext, key)
	if err != nil {
		fmt.Printf("Failed to encrypt vault: %v\n", err)
		return
	}

	err = vault.Save(vaultPath, ciphertext)
	if err != nil {
		fmt.Printf("Failed to save vault: %v\n", err)
		return
	}

	fmt.Println("Vault initialized successfully.")
}

func loadVault() (*vault.Vault, []byte) {
	password := readPassword("Enter Master Password: ")
	key := crypto.DeriveKey(password)

	ciphertext, err := vault.Load(vaultPath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	plaintext, err := crypto.Decrypt(ciphertext, key)
	if err != nil {
		fmt.Println("Authentication failed: Incorrect Master Password or corrupted data.")
		os.Exit(1)
	}

	v := vault.NewVault()
	err = v.Deserialize(plaintext)
	if err != nil {
		fmt.Printf("Failed to parse vault data: %v\n", err)
		os.Exit(1)
	}

	return v, key
}

func handleAdd() {
	v, key := loadVault()

	var account string
	fmt.Print("Enter Account Name: ")
	fmt.Scanln(&account)

	password := readPassword("Enter Password for " + account + ": ")

	v.Entries = append(v.Entries, vault.Entry{
		Account:  account,
		Password: password,
	})

	saveVault(v, key)
	fmt.Println("Account added successfully.")
}

func handleGet() {
	v, _ := loadVault()

	var account string
	fmt.Print("Enter Account Name to retrieve: ")
	fmt.Scanln(&account)

	for _, entry := range v.Entries {
		if entry.Account == account {
			fmt.Printf("Password for %s: %s\n", account, entry.Password)
			return
		}
	}

	fmt.Printf("Account %s not found.\n", account)
}

func handleList() {
	v, _ := loadVault()

	if len(v.Entries) == 0 {
		fmt.Println("Vault is empty.")
		return
	}

	fmt.Println("Saved Accounts:")
	for _, entry := range v.Entries {
		fmt.Printf("- %s\n", entry.Account)
	}
}

func handleDelete() {
	v, key := loadVault()

	var account string
	fmt.Print("Enter Account Name to delete: ")
	fmt.Scanln(&account)

	found := false
	for i, entry := range v.Entries {
		if entry.Account == account {
			v.Entries = append(v.Entries[:i], v.Entries[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Account %s not found.\n", account)
		return
	}

	saveVault(v, key)
	fmt.Println("Account deleted successfully.")
}

func saveVault(v *vault.Vault, key []byte) {
	plaintext, _ := v.Serialize()
	ciphertext, err := crypto.Encrypt(plaintext, key)
	if err != nil {
		fmt.Printf("Failed to encrypt vault: %v\n", err)
		os.Exit(1)
	}

	err = vault.Save(vaultPath, ciphertext)
	if err != nil {
		fmt.Printf("Failed to save vault: %v\n", err)
		os.Exit(1)
	}
}
