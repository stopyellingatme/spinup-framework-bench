// Command gonet is the Go control app of the framework benchmark (ADR 0042, issue #92).
// It uses net/http of the standard library and pgx. It has no framework.
// The session table design is the one of spinup (the scs pgxstore schema plus user_id).
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const (
	cookieName      = "session"
	sessionLifetime = 7 * 24 * time.Hour // the absolute lifetime of spinup
	minPassword     = 12
	maxPassword     = 512
	defaultLimit    = 50
	maxLimit        = 100
)

// The argon2id parameters of spinup (kit/auth/password.go): RFC 9106 second option.
const (
	argonMemory  = 64 * 1024 // KiB
	argonTime    = 3
	argonThreads = 4
	argonSaltLen = 16
	argonKeyLen  = 32
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email)
);
CREATE TABLE IF NOT EXISTS sessions (
    token text PRIMARY KEY,
    data bytea NOT NULL,
    expiry timestamptz NOT NULL,
    user_id bigint
);
CREATE INDEX IF NOT EXISTS sessions_expiry_idx ON sessions (expiry);
CREATE TABLE IF NOT EXISTS notes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS notes_user_id_id_idx ON notes (user_id, id);
`

type app struct {
	pool      *pgxpool.Pool
	dummyHash string
}

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "migrate":
		err = migrate()
	default:
		err = fmt.Errorf("unknown command %q\nTry: serve or migrate", cmd)
	}
	if err != nil {
		log.Fatalf("gonet: %v", err)
	}
}

func openPool(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL is not set\nTry: set DATABASE_URL to a postgres:// URL")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL: %w", err)
	}
	// The pool size comes from the descriptor. The app never reads the CPU count.
	if v := os.Getenv("DATABASE_MAX_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 40 {
			return nil, fmt.Errorf("DATABASE_MAX_CONNS %q is not a number from 1 to 40", v)
		}
		cfg.MaxConns = int32(n)
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

func migrate() error {
	ctx := context.Background()
	pool, err := openPool(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	for i := 0; ; i++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		if i >= 30 {
			return fmt.Errorf("the database does not answer: %w", err)
		}
		time.Sleep(time.Second)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	fmt.Println("migrate: done")
	return nil
}

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := openPool(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	a := &app{pool: pool, dummyHash: hashPassword("gonet dummy password")}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("GET /api/notes", a.listNotes)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(sctx)
}

// credentials is the JSON body of register and login.
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userOut struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]string{"error": msg})
}

func readCreds(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var c credentials
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		problem(w, http.StatusBadRequest, "the body is not a JSON object with email and password")
		return c, false
	}
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	return c, true
}

func (a *app) register(w http.ResponseWriter, r *http.Request) {
	c, ok := readCreds(w, r)
	if !ok {
		return
	}
	if n := utf8.RuneCountInString(c.Password); c.Email == "" || !strings.Contains(c.Email, "@") || n < minPassword || n > maxPassword {
		problem(w, http.StatusUnprocessableEntity, "the email or the password is not valid")
		return
	}
	var id int64
	err := a.pool.QueryRow(r.Context(), `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`, c.Email, hashPassword(c.Password)).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		problem(w, http.StatusConflict, "the email is already in use")
		return
	}
	if err != nil {
		log.Printf("register: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{"user": userOut{ID: id, Email: c.Email}})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	c, ok := readCreds(w, r)
	if !ok {
		return
	}
	if utf8.RuneCountInString(c.Password) > maxPassword {
		problem(w, http.StatusUnauthorized, "the email or the password is wrong")
		return
	}
	var id int64
	var hash string
	err := a.pool.QueryRow(r.Context(), `SELECT id, password_hash FROM users WHERE email = $1`, c.Email).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		verifyPassword(a.dummyHash, c.Password) // the same time as a real check
		problem(w, http.StatusUnauthorized, "the email or the password is wrong")
		return
	}
	if err != nil {
		log.Printf("login: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !verifyPassword(hash, c.Password) {
		problem(w, http.StatusUnauthorized, "the email or the password is wrong")
		return
	}
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	expiry := time.Now().Add(sessionLifetime)
	// The store holds the SHA-256 of the token, as scs does with HashTokenInStore.
	_, err = a.pool.Exec(r.Context(), `INSERT INTO sessions (token, data, expiry, user_id) VALUES ($1, $2, $3, $4)`, hashToken(token), []byte{}, expiry, id)
	if err != nil {
		log.Printf("login: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", Expires: expiry, MaxAge: int(sessionLifetime / time.Second), HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"user": userOut{ID: id, Email: c.Email}})
}

// note is one item of the list. The fields follow the neutral contract (ADR 0042, section 9.2).
type note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (a *app) listNotes(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		problem(w, http.StatusUnauthorized, "sign in first")
		return
	}
	var userID int64
	var email string
	// One query reads the session and its user, as the store of spinup does.
	err = a.pool.QueryRow(r.Context(),
		`SELECT s.user_id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = $1 AND current_timestamp < s.expiry`,
		hashToken(c.Value)).Scan(&userID, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		problem(w, http.StatusUnauthorized, "sign in first")
		return
	}
	if err != nil {
		log.Printf("session: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	limit := defaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxLimit {
			problem(w, http.StatusBadRequest, "limit must be a number from 1 to 100")
			return
		}
		limit = n
	}
	rows, err := a.pool.Query(r.Context(),
		`SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2`, userID, limit)
	if err != nil {
		log.Printf("notes: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[note])
	if err != nil {
		log.Printf("notes: %v", err)
		problem(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// hashPassword returns the argon2id PHC string of password with a random salt.
func hashPassword(password string) string {
	salt := make([]byte, argonSaltLen)
	_, _ = rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

// verifyPassword checks password against a PHC string of this app.
func verifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	if m != argonMemory || t != argonTime || p != argonThreads {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) != argonKeyLen {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, t, m, p, argonKeyLen)
	return subtle.ConstantTimeCompare(got, want) == 1
}
