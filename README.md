# Go Prototype Blockchain
A minimalist, lightweight blockchain prototype built from scratch in Go

## Core Features
- **Cryptographic Hashing:** Every block computes a distinct SHA-256 digital fingerprint using its payload data, timestamp, and preceding hash link.
- **Data Immutability:** Blocks are linked sequentially; tampering with any previous block breaks the hash sequence chain entirely.
- **Automated Seeding:** Initializes automatically with a secure, hardcoded Genesis Block as the foundation.