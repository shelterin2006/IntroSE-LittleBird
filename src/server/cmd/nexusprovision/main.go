// nexusprovision audits existing published content. It performs no writes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/database"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/profile/nexus"
)

const stagingDatabase = "littlebird_staging"

type selection struct {
	Role              string                `json:"role"`
	VerifiedPool      []string              `json:"verifiedPool"`
	VerifiedMedia     []attempts.VersionRef `json:"verifiedMedia"`
	InventoryComplete bool                  `json:"inventoryComplete"`
}

func parseSelection(input io.Reader) (selection, error) {
	var approved selection
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&approved); err != nil || decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(approved.Role) == "" {
		return selection{}, errors.New("invalid approved selection manifest")
	}
	seen := map[string]bool{}
	for _, id := range approved.VerifiedPool {
		var uuid pgtype.UUID
		if uuid.Scan(id) != nil || !uuid.Valid || seen[id] {
			return selection{}, errors.New("expected distinct verified pool question IDs")
		}
		seen[id] = true
	}
	if len(seen) != 0 && len(seen) != 30 {
		return selection{}, errors.New("the independently verified pool must contain 30 original question IDs")
	}
	for _, item := range approved.VerifiedMedia {
		var uuid pgtype.UUID
		if uuid.Scan(item.ID) != nil || !uuid.Valid || item.Version < 1 {
			return selection{}, errors.New("invalid verified media identity or version")
		}
	}
	return approved, nil
}

func buildInventory(groups []attempts.Group, approved selection) nexus.Inventory {
	out := nexus.Inventory{Complete: approved.InventoryComplete, VerifiedPool: map[string]bool{}}
	verified := map[attempts.VersionRef]bool{}
	present := map[string]bool{}
	for _, resource := range approved.VerifiedMedia {
		verified[resource] = true
	}
	for _, group := range groups {
		complete := true
		for _, q := range group.Questions {
			present[q.ID] = true
		}
		for _, resource := range group.Resources {
			if !resource.Protected && resource.Kind != attempts.ResourceDocument && (!resource.Available || !verified[resource.VersionRef]) {
				complete = false
				out.Complete = false
			}
		}
		if complete {
			out.Groups = append(out.Groups, group)
		}
	}
	for _, id := range approved.VerifiedPool {
		if present[id] {
			out.VerifiedPool[id] = true
		} else {
			out.Complete = false
		}
	}
	return out
}

func inspect(ctx context.Context, tx pgx.Tx, approved selection) (nexus.ProvisionPlan, error) {
	var name, role string
	if err := tx.QueryRow(ctx, "SELECT current_database(), current_user").Scan(&name, &role); err != nil || name != stagingDatabase || role != approved.Role {
		return nexus.ProvisionPlan{}, errors.New("authorized database or role differs from the selection manifest")
	}
	names, err := fs.Glob(database.Migrations, "migrations/*.up.sql")
	if err != nil {
		return nexus.ProvisionPlan{}, err
	}
	versions := make([]string, 0, len(names))
	for _, filename := range names {
		versions = append(versions, strings.TrimSuffix(path.Base(filename), ".up.sql"))
	}
	ledger, err := tx.Query(ctx, "SELECT version FROM public.schema_migrations ORDER BY version COLLATE \"C\"")
	if err != nil {
		return nexus.ProvisionPlan{}, errors.New("approved migration ledger is unavailable")
	}
	applied, err := pgx.CollectRows(ledger, pgx.RowTo[string])
	if err != nil || !slices.Equal(versions, applied) {
		return nexus.ProvisionPlan{}, errors.New("migration ledger differs from the approved inventory")
	}
	rows, err := tx.Query(ctx, `SELECT m.payload FROM public.lessons l
JOIN public.fg04_lesson_manifests m ON m.lesson_id=l.id WHERE l.status='published' ORDER BY l.id`)
	if err != nil {
		return nexus.ProvisionPlan{}, errors.New("published lesson inventory is unavailable")
	}
	defer rows.Close()
	var groups []attempts.Group
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nexus.ProvisionPlan{}, errors.New("unable to read the published lesson inventory")
		}
		lesson, err := persistence.DecodeLesson(payload)
		if err != nil || !lesson.Published {
			return nexus.ProvisionPlan{}, errors.New("published lesson manifest could not be verified")
		}
		groups = append(groups, lesson.Groups...)
	}
	if err := rows.Err(); err != nil {
		return nexus.ProvisionPlan{}, errors.New("published lesson inventory is incomplete")
	}
	current, err := nexus.CurrentManifest(ctx, tx, false)
	if errors.Is(err, attempts.ErrNotFound) {
		return nexus.PlanProvisioning(buildInventory(groups, approved), nil)
	}
	if err != nil {
		return nexus.ProvisionPlan{}, errors.New("current NEXUS publication could not be verified")
	}
	return nexus.PlanProvisioning(buildInventory(groups, approved), &current)
}

func run(args []string, databaseURL string, output io.Writer) error {
	if len(args) == 0 || (args[0] != "audit" && args[0] != "dry-run") {
		return errors.New("expected audit or dry-run")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	filename := flags.String("selection", "", "verified staging provenance manifest")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || *filename == "" {
		return errors.New("provide --selection with an approved provenance manifest")
	}
	file, err := os.Open(*filename)
	if err != nil {
		return errors.New("unable to open selection manifest")
	}
	defer file.Close()
	approved, err := parseSelection(io.LimitReader(file, 1<<20))
	if err != nil {
		return err
	}
	if databaseURL == "" {
		return errors.New("authorized DATABASE_URL is required")
	}
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil || cfg.ConnConfig.Database != stagingDatabase || cfg.ConnConfig.User != approved.Role {
		return errors.New("DATABASE_URL must select the approved staging database and audit role")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "public"
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	conn, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return errors.New("unable to open the authorized audit connection")
	}
	defer conn.Close()
	var report nexus.ProvisionPlan
	err = pgx.BeginTxFunc(ctx, conn, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var inspectErr error
		report, inspectErr = inspect(ctx, tx, approved)
		return inspectErr
	})
	if err != nil {
		return errors.New("read-only staging audit failed; verify identity, ledger and inventory")
	}
	return json.NewEncoder(output).Encode(report)
}

func main() {
	if err := run(os.Args[1:], os.Getenv("DATABASE_URL"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
