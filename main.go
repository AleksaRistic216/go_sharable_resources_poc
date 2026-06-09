package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"time"

	"sharingpoc/sharing"
)

// db is the active store. It is either an in-memory store or a Postgres-backed
// one, chosen at startup based on DATABASE_URL.
var db sharing.Store

//go:embed web/index.html
var webFS embed.FS

func main() {
	ctx := context.Background()

	// Postgres only. Default to the local container; override with DATABASE_URL.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/sharingpoc?sslmode=disable"
		log.Printf("DATABASE_URL not set; using default %s", dsn)
	}
	ps, err := sharing.NewPostgresStore(ctx, dsn)
	if err != nil {
		log.Fatalf("cannot connect to Postgres: %v\n"+
			"start it first:  ./scripts/db-up.sh && ./scripts/migrate.sh", err)
	}
	defer ps.Close()
	db = ps
	log.Printf("store: postgres (%s)", dsn)

	if err := seedDemo(ctx, time.Now().UTC()); err != nil {
		log.Fatalf("seed: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleIndex)
	mux.HandleFunc("GET /entities", handleListEntities)
	mux.HandleFunc("POST /shares", handleCreateShare)
	mux.HandleFunc("GET /s/{token}", handleResolve)
	mux.HandleFunc("GET /resources/{type}/{id}/shares", handleListShares)

	addr := ":8080"
	log.Printf("listening on http://localhost%s", addr)
	log.Printf("try:  curl http://localhost%s/s/<token>", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// seedDemo upserts the example entities, creates the four example shares the
// first time it runs against an empty store, then prints every current token.
func seedDemo(ctx context.Context, now time.Time) error {
	account := sharing.TradingAccount{ID: 25, Name: "Main Binance Account"}
	portfolio := sharing.Portfolio{ID: 25, Name: "Crypto Portfolio"}
	strategy := sharing.Strategy{ID: 25, Name: "Scalping Strategy"}
	entities := []sharing.Entity{account, portfolio, strategy}

	for _, e := range entities {
		if err := db.SaveEntity(ctx, e); err != nil {
			return err
		}
	}

	// Only create the demo shares once, so restarts (with Postgres) don't pile
	// up duplicates.
	existing, err := db.SharesFor(ctx, sharing.ResourceAccount, account.ID)
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		day := 24 * time.Hour
		demo := []sharing.SharedResource{
			sharing.CreateShare(account, 1*day, sharing.SharePublic, now),         // account #25
			sharing.CreateShare(account, 7*day, sharing.ShareOnlyRegistered, now), // account #25, different rules
			sharing.CreateShare(portfolio, 3*day, sharing.SharePublic, now),       // portfolio #25
			sharing.CreateShare(strategy, 30*day, sharing.ShareInviteOnly, now),   // strategy #25
		}
		for _, sh := range demo {
			if err := db.SaveShare(ctx, sh); err != nil {
				return err
			}
		}
	}

	fmt.Println("=== share tokens ===")
	for _, e := range entities {
		shares, err := db.SharesFor(ctx, e.ResourceType(), e.EntityID())
		if err != nil {
			return err
		}
		for _, sh := range shares {
			fmt.Printf("%-15s %s\n", string(sh.ResourceType)+":", sh.Token())
		}
	}
	fmt.Println("====================")
	return nil
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	page, err := webFS.ReadFile("web/index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "missing ui")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}

func handleListEntities(w http.ResponseWriter, r *http.Request) {
	entities, err := db.ListEntities(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, 0, len(entities))
	for _, e := range entities {
		out = append(out, map[string]any{
			"resourceType": e.ResourceType(),
			"id":           e.EntityID(),
			"name":         e.EntityName(),
		})
	}
	// Stable order so the UI list doesn't jump around between requests.
	sort.Slice(out, func(i, j int) bool {
		return out[i]["resourceType"].(sharing.ResourceType) < out[j]["resourceType"].(sharing.ResourceType)
	})
	writeJSON(w, http.StatusOK, out)
}

type createShareRequest struct {
	ResourceType    string `json:"resourceType"`
	ResourceID      int64  `json:"resourceId"`
	DurationSeconds int64  `json:"durationSeconds"`
	Type            string `json:"type"`
}

func handleCreateShare(w http.ResponseWriter, r *http.Request) {
	var req createShareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	// We only need the type+id to build a share; look the entity up so we
	// reject shares for things that don't exist.
	rt := sharing.ResourceType(req.ResourceType)
	probe := lookupEntity(rt, req.ResourceID)
	if probe == nil {
		writeError(w, http.StatusNotFound, "unknown resource")
		return
	}

	share := sharing.CreateShare(probe, time.Duration(req.DurationSeconds)*time.Second,
		sharing.ShareType(req.Type), time.Now().UTC())
	if err := db.SaveShare(r.Context(), share); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"token": share.Token(),
		"url":   "/s/" + share.Token(),
		"share": share,
	})
}

func handleResolve(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	resolved, err := db.Resolve(r.Context(), token, time.Now().UTC())
	if err != nil {
		writeError(w, statusForResolveErr(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"resourceType": resolved.Entity.ResourceType(),
		"id":           resolved.Entity.EntityID(),
		"name":         resolved.Entity.EntityName(),
		"shareType":    resolved.Share.Type,
		"expiresAtUtc": resolved.Share.ExpiresAtUtc,
	})
}

func handleListShares(w http.ResponseWriter, r *http.Request) {
	rt := sharing.ResourceType(r.PathValue("type"))
	var id int64
	if _, err := fmt.Sscan(r.PathValue("id"), &id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	shares, err := db.SharesFor(r.Context(), rt, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(shares), "shares": shares})
}

// lookupEntity reconstructs a probe Entity for a type+id. In a real system
// this would hit a repository; here we just return a typed value so
// CreateShare can read the type+id off it.
func lookupEntity(rt sharing.ResourceType, id int64) sharing.Entity {
	switch rt {
	case sharing.ResourceAccount:
		return sharing.TradingAccount{ID: id}
	case sharing.ResourcePortfolio:
		return sharing.Portfolio{ID: id}
	case sharing.ResourceStrategy:
		return sharing.Strategy{ID: id}
	default:
		return nil
	}
}

func statusForResolveErr(err error) int {
	switch err {
	case sharing.ErrShareExpired:
		return http.StatusGone
	case sharing.ErrShareNotFound, sharing.ErrEntityNotFound:
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
