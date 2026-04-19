# 🔐 SecVault (Secret Vault CLI)

**SecVault** is a production-grade password manager built with Go, prioritizing local security and total privacy. It transforms your credentials into "Binary Junk" that can only be resurrected by your Master Password.

---

## 🏛️ Security Architecture

- **The Encryption Engine**: Powered by **AES-256 GCM** (Galois/Counter Mode). Every block of data is authenticated, meaning the system automatically detects if your database has been tampered with or if the wrong password was used.
- **Master Key Derivation**: Uses **SHA-256** hashing. Your Master Password is never stored; instead, it is processed into a stable 32-byte key used only in memory (RAM).
- **Zero-Knowledge Storage**: Decryption happens exclusively in RAM. No plain-text data ever touches your hard drive.
- **Binary Persistence**: Data is written to `vault.bin` with restricted Linux/Unix permissions (`0600`), ensuring only your user account can read or write the file.

---

## 🚀 Step-by-Step Installation

### 1. Prerequisites
Ensure you have **Go 1.16+** installed on your system.
```bash
go version
```

### 2. Clone/Navigate to Project
```bash
cd your project file path
```

### 3. Build the Executable
Compile the source code into a single binary file.
```bash
go build -o secvault cmd/secvault/main.go
```

---

## 🛠️ Usage Guide

### Step 1: Initialize your Brankas
Create your encrypted database and set your Master Password.
```bash
./secvault init
```
> [!IMPORTANT]
> If you lose your Master Password, your data is **unrecoverable**. We do not have a "Forgot Password" feature by design.

### Trivial
If you want to know what can this project do, you can run this command:
```bash
./secvault
```
### Step 2: Add a Secret
Save a new account (e.g., Gmail, GitHub, etc.).
```bash
./secvault add
```
*Input is masked; you won't see characters as you type for maximum privacy.*

### Step 3: List your Accounts
View the names of all stored accounts.
```bash
./secvault list
```

### Step 4: Retrieve a Password
Fetch the password for a specific service.
```bash
./secvault get
```

### Step 5: Delete an Entry
Remove a secret you no longer need.
```bash
./secvault delete
```

---

## 🎨 Cool Factors
- **Shoulder Surfing Protection**: Integrated `golang.org/x/term` ensures your password doesn't appear on the terminal screen.
- **Instant Rejection**: If you enter the wrong Master Password, the system uses GCM authentication tags to reject access immediately without even attempting to parse the data.

---

## 📄 License
This project is for educational security purposes. Use it to keep your secrets safe and your terminal clean.
