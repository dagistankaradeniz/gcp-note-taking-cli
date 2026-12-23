package client

// Mirrors app/models/vault.py in gcp-note-taking-backend (served read-only
// by app/routers/v1_vault.py). Titles, bodies and canvas elements are
// ciphertext; the CLI decrypts them with the Vault key.

type VaultStatusResponse struct {
	IsSetup bool `json:"is_setup"`
	// Set while a deleted Vault can still be restored (in the app).
	DeletedUntil  *string `json:"deleted_until"`
	VaultFolderID *string `json:"vault_folder_id"`
	// The passphrase slot's KDF settings (VaultKdfParams).
	KdfAlgorithm  *string `json:"kdf_algorithm"`
	Salt          *string `json:"salt"`
	KdfIterations *int    `json:"kdf_iterations"`
	KdfMemoryKiB  *int    `json:"kdf_memory_kib"`
	KdfOps        *int    `json:"kdf_ops"`
}

type VaultUnlockRequest struct {
	VerifierHash string `json:"verifier_hash"`
}

type VaultUnlockResponse struct {
	VaultFolderID string `json:"vault_folder_id"`
	WrappedDek    string `json:"wrapped_dek"`
	WrappedDekIV  string `json:"wrapped_dek_iv"`
}

type VaultNote struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Body      map[string]any `json:"body"`
	Tags      []string       `json:"tags"`
	FolderID  *string        `json:"folder_id"`
	Pinned    bool           `json:"pinned"`
	SizeBytes int            `json:"size_bytes"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	// Set by the CLI when the note doesn't decrypt.
	Unreadable bool `json:"unreadable,omitempty"`
}

type VaultNoteListResponse struct {
	Notes []VaultNote `json:"notes"`
	Total int         `json:"total"`
}

type VaultCanvas struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Elements  *string `json:"elements"`
	FolderID  *string `json:"folder_id"`
	Pinned    bool    `json:"pinned"`
	SizeBytes int     `json:"size_bytes"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	// Set by the CLI when the canvas doesn't decrypt.
	Unreadable bool `json:"unreadable,omitempty"`
}

type VaultCanvasListResponse struct {
	Canvases []VaultCanvas `json:"canvases"`
	Total    int           `json:"total"`
}
