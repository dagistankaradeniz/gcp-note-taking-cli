package client

// Mirrors app/models/note.py / app/models/folder.py / app/models/api_access.py
// in gcp-note-taking-backend. Field names are snake_case to match the wire
// contract exactly -- see that repo's AGENTS.md domain conventions.

type Note struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Body            map[string]any `json:"body"`
	FolderID        *string        `json:"folder_id"`
	Tags            []string       `json:"tags"`
	LinksTo         []string       `json:"links_to"`
	UserID          string         `json:"user_id"`
	Status          string         `json:"status"`
	Pinned          bool           `json:"pinned"`
	Locked          bool           `json:"locked"`
	NoteEncrypted   bool           `json:"note_encrypted"`
	LockSalt        *string        `json:"lock_salt"`
	LockIterations  *int           `json:"lock_iterations"`
	EditorMode      string         `json:"editor_mode"`
	SizeBytes       int            `json:"size_bytes"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
	TrashedAt       *string        `json:"trashed_at"`
	SharedCount     int            `json:"shared_count"`
	ExcludedFromAI  bool           `json:"excluded_from_ai"`
	VaultEncrypted  bool           `json:"vault_encrypted"`
	SensitiveLocked bool           `json:"sensitive_locked"`
	AttachmentCount int            `json:"attachment_count"`
}

type NoteListResponse struct {
	Notes   []Note `json:"notes"`
	Total   int    `json:"total"`
	HasMore bool   `json:"has_more"`
}

type NoteCreateRequest struct {
	Title      string         `json:"title"`
	Body       map[string]any `json:"body,omitempty"`
	FolderID   *string        `json:"folder_id,omitempty"`
	Tags       []string       `json:"tags,omitempty"`
	Pinned     bool           `json:"pinned,omitempty"`
	EditorMode string         `json:"editor_mode,omitempty"`
	// Zero-Knowledge accounts with the Knowledge Graph on only: the link
	// ids the client read from the body before encrypting it.
	LinksTo       []string `json:"links_to,omitempty"`
	CanvasLinksTo []string `json:"canvas_links_to,omitempty"`
}

// TagCount mirrors app.models.note.TagCount (GET /v1/tags/counts).
type TagCount struct {
	Name     string `json:"name"`
	Notes    int    `json:"notes"`
	Canvases int    `json:"canvases"`
}

type NoteUpdateRequest struct {
	Title          *string        `json:"title,omitempty"`
	Body           map[string]any `json:"body,omitempty"`
	FolderID       *string        `json:"folder_id,omitempty"`
	Tags           *[]string      `json:"tags,omitempty"`
	Pinned         *bool          `json:"pinned,omitempty"`
	ExcludedFromAI *bool          `json:"excluded_from_ai,omitempty"`
	// As in NoteCreateRequest.
	LinksTo       *[]string `json:"links_to,omitempty"`
	CanvasLinksTo *[]string `json:"canvas_links_to,omitempty"`
}

// NoteLockRequest matches app.models.note.NoteLockRequest exactly:
// verifier_hash/salt/iterations/encrypted_body are all computed
// client-side (see internal/notecrypto) -- the server never sees the
// password or plaintext body.
type NoteLockRequest struct {
	VerifierHash  string `json:"verifier_hash"`
	Salt          string `json:"salt"`
	Iterations    int    `json:"iterations"`
	EncryptedBody string `json:"encrypted_body,omitempty"`
	// Every existing version, encrypted with the same key. A version left
	// out is deleted: a locked note never keeps a plain version.
	EncryptedVersions []EncryptedNoteVersion `json:"encrypted_versions"`
}

// EncryptedNoteVersion is one version's body, encrypted with a note's lock key.
type EncryptedNoteVersion struct {
	ID            string `json:"id"`
	EncryptedBody string `json:"encrypted_body"`
}

// NoteVersionContentsResponse matches POST /v1/notes/{id}/versions/contents.
type NoteVersionContentsResponse struct {
	Versions []struct {
		ID   string         `json:"id"`
		Body map[string]any `json:"body"`
	} `json:"versions"`
}

// NoteUnlockRequest matches app.models.note.NoteUnlockRequest: exactly
// one of Password (legacy bcrypt-gated notes) or VerifierHash (current
// client-side encrypted notes) applies, depending on the note's
// NoteEncrypted flag.
type NoteUnlockRequest struct {
	Password     string `json:"password,omitempty"`
	VerifierHash string `json:"verifier_hash,omitempty"`
}

// NoteUnlockResponse matches app.models.note.NoteUnlockResponse: the
// legacy path returns Body directly (already plaintext server-side); the
// encrypted path returns Encrypted=true plus the still-opaque
// EncryptedBody/Salt/Iterations for the caller to decrypt locally.
type NoteUnlockResponse struct {
	Body          map[string]any `json:"body"`
	Encrypted     bool           `json:"encrypted"`
	EncryptedBody string         `json:"encrypted_body"`
	Salt          string         `json:"salt"`
	Iterations    int            `json:"iterations"`
}

type Folder struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Color       *string `json:"color"`
	ParentID    *string `json:"parent_id"`
	UserID      string  `json:"user_id"`
	Pinned      bool    `json:"pinned"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	SharedCount int     `json:"shared_count"`
	// Set when the notebook is a project.
	Project *Project `json:"project,omitempty"`
}

type FolderListResponse struct {
	Folders []Folder `json:"folders"`
	Total   int      `json:"total"`
}

type FolderCreateRequest struct {
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id,omitempty"`
	Color    *string `json:"color,omitempty"`
}

type FolderUpdateRequest struct {
	Name           *string `json:"name,omitempty"`
	ParentID       *string `json:"parent_id,omitempty"`
	Color          *string `json:"color,omitempty"`
	Pinned         *bool   `json:"pinned,omitempty"`
	ExcludedFromAI *bool   `json:"excluded_from_ai,omitempty"`
}

// Second Brain (Pro plan) -- backlinks/related/graph/stats. Mirrors the
// matching response models in app/models/note.py.

type NoteStatsResponse struct {
	TotalNotes     int            `json:"total_notes"`
	TotalSizeBytes int            `json:"total_size_bytes"`
	PinnedNotes    int            `json:"pinned_notes"`
	ByDay          map[string]int `json:"by_day"`
}

type NoteBacklinkResult struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

type NoteBacklinksResponse struct {
	Backlinks     []NoteBacklinkResult `json:"backlinks"`
	ZKUnavailable bool                 `json:"zk_unavailable"`
}

type NoteRelatedResult struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Type            string   `json:"type"`
	Score           float64  `json:"score"`
	SharedTags      []string `json:"shared_tags"`
	SharedLinkCount int      `json:"shared_link_count"`
}

type NoteRelatedResponse struct {
	Notes         []NoteRelatedResult `json:"notes"`
	ZKUnavailable bool                `json:"zk_unavailable"`
}

type NoteGraphNode struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Locked    bool     `json:"locked"`
	Type      string   `json:"type"`
	Tags      []string `json:"tags"`
	FolderID  *string  `json:"folder_id"`
	UpdatedAt *string  `json:"updated_at"`
}

type NoteGraphEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

type NoteGraphResponse struct {
	Nodes         []NoteGraphNode `json:"nodes"`
	Edges         []NoteGraphEdge `json:"edges"`
	ZKUnavailable bool            `json:"zk_unavailable"`
}

type NoteGraphGlobalResponse struct {
	Nodes         []NoteGraphNode `json:"nodes"`
	Edges         []NoteGraphEdge `json:"edges"`
	NextCursor    *string         `json:"next_cursor"`
	ZKUnavailable bool            `json:"zk_unavailable"`
}

type GraphAnalysisNode struct {
	ID          string  `json:"id"`
	CommunityID int     `json:"community_id"`
	Centrality  float64 `json:"centrality"`
	Type        string  `json:"type"`
}

type GraphAnalysisResponse struct {
	Nodes                  []GraphAnalysisNode `json:"nodes"`
	CommunityAlgo          string              `json:"community_algo"`
	CentralityAlgo         string              `json:"centrality_algo"`
	CentralityApproximated bool                `json:"centrality_approximated"`
	CommunityFallbackUsed  bool                `json:"community_fallback_used"`
	ZKUnavailable          bool                `json:"zk_unavailable"`
}

// Attachments -- read-only in v1 (list/download only, see
// app/routers/v1_attachments.py's module docstring for why there's no
// upload here yet). Mirrors app/models/attachment.py.

type Attachment struct {
	ID                string  `json:"id"`
	NoteID            string  `json:"note_id"`
	OriginalFilename  string  `json:"original_filename"`
	MimeType          string  `json:"mime_type"`
	SizeBytes         int     `json:"size_bytes"`
	Status            string  `json:"status"`
	UploadedAt        *string `json:"uploaded_at"`
	CreatedAt         string  `json:"created_at"`
	ZKEncrypted       bool    `json:"zk_encrypted"`
	LockEncrypted     bool    `json:"lock_encrypted"`
	EncryptedMetadata *string `json:"encrypted_metadata"`
	WrappedFileDek    *string `json:"wrapped_file_dek"`
	WrappedFileDekIV  *string `json:"wrapped_file_dek_iv"`
	ZkUnreadable      bool    `json:"zk_unreadable,omitempty"`
}

// CanvasImageDownload mirrors the backend's CanvasImageDownloadResponse
// (app/models/attachment.py): one uploaded canvas image and a short-lived
// signed link to its bytes (still encrypted for an encrypted canvas).
type CanvasImageDownload struct {
	ID                string  `json:"id"`
	CanvasID          string  `json:"canvas_id"`
	MimeType          string  `json:"mime_type"`
	SizeBytes         int     `json:"size_bytes"`
	Status            string  `json:"status"`
	CreatedAt         string  `json:"created_at"`
	ZKEncrypted       bool    `json:"zk_encrypted"`
	LockEncrypted     bool    `json:"lock_encrypted"`
	EncryptedMetadata *string `json:"encrypted_metadata"`
	WrappedFileDek    *string `json:"wrapped_file_dek"`
	WrappedFileDekIV  *string `json:"wrapped_file_dek_iv"`
	DownloadURL       string  `json:"download_url"`
	ExpiresIn         int     `json:"expires_in"`
}

type AttachmentListResponse struct {
	Attachments []Attachment `json:"attachments"`
	// An encrypted note's sealed attachment manifest ({id: sha256}) and
	// its version; see cmd/note_attachment_manifest.go.
	Manifest        *string `json:"manifest"`
	ManifestVersion int     `json:"manifest_version"`
}

type AttachmentDownloadResponse struct {
	DownloadURL string `json:"download_url"`
	ExpiresIn   int    `json:"expires_in"`
}

// Shared notes -- mirrors app/models/shared_note.py.

type SharedNoteResponse struct {
	ID            string         `json:"id"`
	NoteID        string         `json:"note_id"`
	Title         string         `json:"title"`
	Body          map[string]any `json:"body"`
	Tags          []string       `json:"tags"`
	Locked        bool           `json:"locked"`
	EditorMode    string         `json:"editor_mode"`
	SizeBytes     int            `json:"size_bytes"`
	SharedByEmail string         `json:"shared_by_email"`
	SharedByName  *string        `json:"shared_by_name"`
	SharedAt      string         `json:"shared_at"`
	NoteCreatedAt string         `json:"note_created_at"`
	NoteUpdatedAt string         `json:"note_updated_at"`
}

type SharedNoteListResponse struct {
	Notes []SharedNoteResponse `json:"notes"`
	Total int                  `json:"total"`
}

type SharedRecipient struct {
	RecipientUID   string  `json:"recipient_uid"`
	RecipientEmail string  `json:"recipient_email"`
	RecipientName  *string `json:"recipient_name"`
	SharedAt       string  `json:"shared_at"`
	SharedID       string  `json:"shared_id"`
	ShareMode      string  `json:"share_mode"`
	ExpiresAt      *string `json:"expires_at"`
	Viewed         *bool   `json:"viewed"`
}

type SharedRecipientListResponse struct {
	Recipients []SharedRecipient `json:"recipients"`
	Total      int               `json:"total"`
}

type StatusResponse struct {
	Authenticated  bool     `json:"authenticated"`
	Scopes         []string `json:"scopes"`
	CredentialType string   `json:"credential_type"`
	Email          string   `json:"email,omitempty"`
	Plan           string   `json:"plan,omitempty"`
}

// Zero-Knowledge bootstrap -- read-only mirrors of app/models/zk.py's
// ZkStatusResponse/ZkUnlockRequest/ZkUnlockResponse, reached through the
// new /v1/zk endpoints (see app/routers/v1_zk.py). The CLI is decrypt-only
// (see internal/zkcrypto) -- these fields are only ever the KDF params and
// wrapped key material the server already treats as non-secret once a
// caller is authenticated as the account owner.

type ZkStatusResponse struct {
	SecurityTier              string  `json:"security_tier"`
	KdfAlgorithm              *string `json:"kdf_algorithm"`
	Salt                      *string `json:"salt"`
	KdfIterations             *int    `json:"kdf_iterations"`
	KdfMemoryKiB              *int    `json:"kdf_memory_kib"`
	KdfOps                    *int    `json:"kdf_ops"`
	HasPendingCredentialReset bool    `json:"has_pending_credential_reset"`
	ZkGraphOptIn              bool    `json:"zk_graph_opt_in"`
}

type ZkUnlockRequest struct {
	VerifierHash string `json:"verifier_hash"`
}

type ZkUnlockResponse struct {
	WrappedDek   string `json:"wrapped_dek"`
	WrappedDekIV string `json:"wrapped_dek_iv"`
}

// Device Authorization Grant (RFC 8628) -- app/models/api_access.py.

type DeviceCodeRequest struct {
	ClientID string   `json:"client_id"`
	Scope    []string `json:"scope"`
}

type DeviceCodeResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// DeviceTokenRequest polls for a login (DeviceCode) or, with
// grant_type=refresh_token, swaps a refresh token for a new pair.
type DeviceTokenRequest struct {
	GrantType    string `json:"grant_type"`
	DeviceCode   string `json:"device_code,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ClientID     string `json:"client_id"`
}

// OAuthTokenResponse: the access token lasts ExpiresIn seconds (an hour);
// RefreshToken gets the next one and works once.
type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// Organizations (read-only in v1 -- see app/routers/v1_organizations.py's
// module docstring for why there's no write endpoint yet). Mirrors
// app/models/organization.py's OrganizationSummary/OrganizationDetail/
// OrgMemberSummary/SeatAllocation/OrgAlert.

type SeatAllocation struct {
	Free int `json:"free"`
	Plus int `json:"plus"`
	Pro  int `json:"pro"`
}

type OrgAlert struct {
	Type          string `json:"type"`
	Severity      string `json:"severity"`
	DaysRemaining int    `json:"days_remaining"`
}

type OrgMember struct {
	UID              string  `json:"uid"`
	Email            string  `json:"email"`
	DisplayName      *string `json:"display_name"`
	OrgRole          string  `json:"org_role"`
	OrgJoinedAt      *string `json:"org_joined_at"`
	SubscriptionPlan string  `json:"subscription_plan"`
}

type Organization struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	PlanTier        string         `json:"plan_tier"`
	SeatCount       int            `json:"seat_count"`
	SeatAllocations SeatAllocation `json:"seat_allocations"`
	MemberCount     int            `json:"member_count"`
	Frozen          bool           `json:"frozen"`
	FrozenAt        *string        `json:"frozen_at"`
	CreatedAt       *string        `json:"created_at"`
	Members         []OrgMember    `json:"members"`
	SsoStatus       string         `json:"sso_status"`
	Alerts          []OrgAlert     `json:"alerts"`
}

// SearchResponse mirrors GET /v1/search (v1_search.py).
type SearchResponse struct {
	Results  []SearchResult `json:"results"`
	Searched []string       `json:"searched"`
	HasMore  bool           `json:"has_more"`
}

// SearchResult is one match. DueAt and Completed are set on tasks only.
type SearchResult struct {
	Kind      string   `json:"kind"`
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Snippet   *string  `json:"snippet"`
	Tags      []string `json:"tags"`
	UpdatedAt string   `json:"updated_at"`
	DueAt     *string  `json:"due_at"`
	Completed *bool    `json:"completed"`
}

// LookupResponse mirrors GET /v1/lookup/{id} (v1_lookup.py). Title is nil
// on a Zero-Knowledge account.
type LookupResponse struct {
	Kind  string  `json:"kind"`
	ID    string  `json:"id"`
	Title *string `json:"title"`
}
