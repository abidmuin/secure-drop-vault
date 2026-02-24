![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![UI Framework](https://img.shields.io/badge/UI-Bubble_Tea-EE6FF8?style=for-the-badge&logo=terminal&logoColor=white)
![Encryption](https://img.shields.io/badge/Security-AES--256--CBC-red?style=for-the-badge&logo=shield&logoColor=white)
![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)

# Technical Documentation: Secure Drop Vault

## 1. System Architecture

The application is built in [Go](https://github.com/golang/go "Golang") using the **Bubble Tea** framework, which implements the **Elm Architecture** (Model-View-Update).

- **Model:** Holds the application state (current screen, cursor position, form inputs, loaded vault data).
- **View:** Renders the TUI (Terminal User Interface) based on the current state using `lipgloss` for styling.
- **Update:** An event loop that listens for I/O (keystrokes) and transitions the state machine.

### State Machine Flow

The application operates on a strict state machine to prevent users from accessing forms out of order.

```mermaid
stateDiagram-v2
    [*] --> screenMenu
    screenMenu --> screenRegister : Select "Register"
    screenMenu --> screenStore : Select "Store"
    screenMenu --> screenRead : Select "Read"
    
    screenRegister --> screenResult : Submit Form
    screenStore --> screenResult : Submit Form
    screenRead --> screenResult : Submit Form
    
    screenMenu --> screenResult : Select "Tamper" or "Delete"
    
    screenResult --> screenMenu : Press "Enter"
    screenMenu --> [*] : Press 'q'
```

## 2. Data Storage Schema

All persistent data is stored locally in `vault.json`. The application currently supports a single user environment.

| **Field**        | **Type**        | **Description**                                        |
| ---------------- | --------------- | ------------------------------------------------------ |
| `username`       | String          | The registered user's identifier.                      |
| `salt`           | String (Base64) | A 16-byte cryptographically secure random value.       |
| `hash_mode`      | String          | The selected hashing algorithm (`SHA256` or `MD5`).    |
| `iv`             | String (Base64) | _Optional._ The 16-byte Initialization Vector for AES. |
| `ciphertext`     | String (Base64) | _Optional._ The encrypted note.                        |
| `integrity_hash` | String (Hex)    | _Optional._ Hash of the IV and Ciphertext.             |

## 3. Cryptographic Workflows

### A. User Registration

When a user registers, the system establishes their cryptographic baseline. Passwords are **never** stored on disk.

1. User inputs `Username`, `Password`, and `HashMode`.
2. System calls `crypto/rand` to generate a 16-byte secure random **Salt**.
3. `Username`, `Salt`, and `HashMode` are written to `vault.json`.    

### B. Store Encrypted Note (Encryption Pipeline)

When a user stores a note, the system derives an AES key and encrypts the payload.

```mermaid
flowchart TD
    subgraph Key Derivation
        P[User Password] --> KDF
        S[Stored Salt] --> KDF
        KDF["Hash: Salt || Password"] --> KEY[32-Byte AES Key]
    end

    subgraph Encryption
        N[Plaintext Note] --> PAD[PKCS#7 Padding]
        PAD --> AES
        IV[Generate 16-Byte Random IV] --> AES
        KEY --> AES[AES-256-CBC Encrypter]
        AES --> C[Ciphertext]
    end

    subgraph Integrity
        IV --> HASH["Hash: IV || Ciphertext"]
        C --> HASH
        HASH --> IH[Integrity Hash]
    end

    C -.-> V[(vault.json)]
    IV -.-> V
    IH -.-> V
```

**Step-by-Step:**

1. **Derive Key:** The system concatenates the Salt and Password, then hashes them based on the `HashMode`. (If MD5 is used, the 16-byte hash is duplicated to fulfill the 32-byte requirement for AES-256).
2. **Padding:** The plaintext note is padded to 16-byte blocks using PKCS#7.
3. **Encryption:** A new 16-byte IV is generated. The padded note is encrypted using AES-256 in Cipher Block Chaining (CBC) mode.
4. **Integrity Hash:** The IV and Ciphertext are concatenated and hashed to create the `IntegrityHash`.
5. The `iv`, `ciphertext`, and `integrity_hash` are saved to disk.

### C. Read Secure Note (Decryption Pipeline)

Reading a note prioritizes verification before decryption to prevent padding oracle attacks and expose tampering.

```mermaid
flowchart TD
    subgraph Data Retrieval
        V[(vault.json)] --> IV[Stored IV]
        V --> C[Stored Ciphertext]
        V --> SH[Stored Integrity Hash]
    end

    subgraph Integrity Check
        IV --> CH["Compute Hash: IV || Ciphertext"]
        C --> CH
        CH --> CMP{Calculated == Stored?}
        SH --> CMP
    end

    CMP -- No --> ERR[Abort: Show Tampering Alert]
    
    subgraph Decryption
        CMP -- Yes --> KDF
        P[User Password] --> KDF
        S[Stored Salt] --> KDF
        KDF[Derive Key] --> KEY[32-Byte AES Key]
        
        KEY --> AES[AES-256-CBC Decrypter]
        IV --> AES
        C --> AES
        
        AES --> UNPAD[PKCS#7 Unpad]
        UNPAD --> N[Display Plaintext Note]
    end
```

**Step-by-Step:**

1. **Integrity Check:** The system reads the stored IV and Ciphertext, concatenates them, and re-computes the hash.
2. **Compare:** If the computed hash does not perfectly match the stored `IntegrityHash`, the system halts and alerts the user of data tampering.
3. **Derive Key:** If integrity passes, the system derives the AES key using the inputted password and stored salt.
4. **Decrypt:** AES-256-CBC decrypts the ciphertext.
5. **Unpad:** PKCS#7 padding is validated and stripped.
6. The plaintext is displayed.

## 4. Utility Workflows

### Tamper Data

To verify the integrity check, this function forcefully corrupts the ciphertext in `vault.json`.

1. Loads `vault.json`.
2. Reads the `ciphertext` string.
3. Flips the first byte (e.g., if `'A'`, change to `'B'`).
4. Saves the modified JSON, causing all subsequent "Read Note" attempts to fail the Integrity Check.

### Delete User

This function acts as a total system wipe.

1. Calls `os.Remove("vault.json")`.
2. If successful, all user data, salts, IVs, and ciphertexts are permanently destroyed.
