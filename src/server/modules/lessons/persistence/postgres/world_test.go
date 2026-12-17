package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/grading"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/modules/world"
)

func findWorldMap(t *testing.T, maps []world.Map, id string) world.Map {
	t.Helper()
	for _, m := range maps {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("map %q not found in %+v", id, maps)
	return world.Map{}
}

func awardWorldEXP(t *testing.T, pool *pgxpool.Pool, ownerID, suffix string, amount int) {
	t.Helper()
	ctx := context.Background()
	attemptID := "74000000-0000-4000-8000-" + suffix
	lessonID := "75000000-0000-4000-8000-" + suffix
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		  VALUES ($1,$2,'lesson',$3,1,'submitted','{}',now(),now())`, []any{attemptID, ownerID, lessonID}},
		{`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		  VALUES ($1,1,1,0,0,1,'{}')`, []any{attemptID}},
		{`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		  VALUES ($1,$2,$3,$4,'world-test')`, []any{ownerID, lessonID, attemptID, amount}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWorldMapsOpenEveryZoneAtLevelOneAndIsolateFutureMaps(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	store := world.NewStore(pool)
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ('60000000-0000-4000-8000-0000000000a1','map-learner@world.test','!x','learner')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,required_level,status)
		VALUES ('71000000-0000-4000-8000-000000000002','70000000-0000-4000-8000-000000000002',
			'media-tower','Media Tower','training',7,1,1,1,1,'published')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		VALUES ('70000000-0000-4000-8000-000000000003','draft-map','Draft Map','draft','draft',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		VALUES ('71000000-0000-4000-8000-000000000003',
		'70000000-0000-4000-8000-000000000003','draft-zone','Draft Zone','training',5,1,1,1,'published')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		VALUES ('71000000-0000-4000-8000-000000000004',
		'72000000-0000-4000-8000-000000000001','unpublished-zone','Unpublished Zone','training',7,1,1,8,'draft')`); err != nil {
		t.Fatal(err)
	}
	state, err := store.Maps(ctx, "60000000-0000-4000-8000-0000000000a1")
	if err != nil {
		t.Fatal(err)
	}
	if state.Level != 1 || len(state.Maps) != 11 || state.Maps[0].ID != "night-city" || !state.Maps[0].Unlocked {
		t.Fatalf("world state=%+v", state)
	}
	for _, locked := range state.Maps[1:] {
		if locked.Unlocked {
			t.Fatalf("future map unlocked at level 1: %+v", locked)
		}
	}
	if findWorldMap(t, state.Maps, "test-map").Unlocked {
		t.Fatalf("test-map unlocked at level 1: %+v", state)
	}
	if len(state.Maps[0].Zones) != 7 || state.Maps[0].Zones[6].ToeicPart != 7 {
		t.Fatalf("all seven zones should be open at Lv1: %+v", state.Maps[0])
	}
	if _, err := store.Zone(ctx, "60000000-0000-4000-8000-0000000000a1", "test-map", "media-tower"); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("future map entry error=%v, want map locked", err)
	}
	for _, tc := range []struct{ mapID, zoneID string }{
		{"draft-map", "draft-zone"}, {"missing-map", "media-tower"}, {"night-city", "unpublished-zone"},
	} {
		if _, err := store.Zone(ctx, "60000000-0000-4000-8000-0000000000a1", tc.mapID, tc.zoneID); !errors.Is(err, world.ErrNotFound) {
			t.Fatalf("%s/%s entry error=%v, want not found", tc.mapID, tc.zoneID, err)
		}
	}
	if _, err := store.Zone(ctx, "60000000-0000-4000-8000-0000000000a1", "night-city", "missing-zone"); !errors.Is(err, world.ErrNotFound) {
		t.Fatalf("missing published zone entry error=%v, want not found", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks
		WHERE owner_id='60000000-0000-4000-8000-0000000000a1'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("persisted map unlock count=%d err=%v", count, err)
	}
	for _, query := range []string{
		`INSERT INTO users(id,email,password_hash,role)
		 VALUES ('60000000-0000-4000-8000-0000000000b2','map-other@world.test','!x','learner')`,
		`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		 VALUES ('74000000-0000-4000-8000-000000000001','60000000-0000-4000-8000-0000000000a1','lesson',
		 '74000000-0000-4000-8000-000000000002',1,'submitted','{}',now(),now())`,
		`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		 VALUES ('74000000-0000-4000-8000-000000000001',1,1,0,0,1,'{}')`,
		`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		 VALUES ('60000000-0000-4000-8000-0000000000a1','74000000-0000-4000-8000-000000000002',
		 '74000000-0000-4000-8000-000000000001',200,'pre-feature-fixture')`,
	} {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	reloaded := world.NewStore(pool)
	advanced, err := reloaded.Maps(ctx, "60000000-0000-4000-8000-0000000000a1")
	if err != nil || advanced.Level != 2 ||
		!findWorldMap(t, advanced.Maps, "neon-docks").Unlocked ||
		!findWorldMap(t, advanced.Maps, "test-map").Unlocked ||
		findWorldMap(t, advanced.Maps, "iron-foundry").Unlocked {
		t.Fatalf("legacy EXP did not unlock map: %+v err=%v", advanced, err)
	}
	if zone, err := reloaded.Zone(ctx, "60000000-0000-4000-8000-0000000000a1", "test-map", "media-tower"); err != nil || zone.ToeicPart != 7 {
		t.Fatalf("all zones in the unlocked second map should be reachable: %+v err=%v", zone, err)
	}
	other, err := reloaded.Maps(ctx, "60000000-0000-4000-8000-0000000000b2")
	if err != nil || findWorldMap(t, other.Maps, "test-map").Unlocked || findWorldMap(t, other.Maps, "neon-docks").Unlocked {
		t.Fatalf("another learner inherited unlock: %+v err=%v", other, err)
	}
	if _, err := reloaded.Zone(ctx, "60000000-0000-4000-8000-0000000000b2", "test-map", "media-tower"); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("another learner accessed a locked map: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks
		WHERE owner_id='60000000-0000-4000-8000-0000000000a1'`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("idempotent backfill count=%d err=%v", count, err)
	}
}

type withdrawZoneOnRead struct {
	pool  *pgxpool.Pool
	moved bool
	err   error
}

func (tracer *withdrawZoneOnRead) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !tracer.moved && strings.Contains(data.SQL, "FROM map_locations loc JOIN game_maps m") {
		tracer.moved = true
		_, tracer.err = tracer.pool.Exec(ctx, `UPDATE map_locations SET status='draft'
			WHERE id='72000000-0000-4000-8000-000000000017'`)
	}
	return ctx
}

func (*withdrawZoneOnRead) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

type withdrawMapBeforeLessonRead struct {
	pool  *pgxpool.Pool
	moved bool
	err   error
}

func (tracer *withdrawMapBeforeLessonRead) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !tracer.moved && strings.Contains(data.SQL, "FROM lessons l") &&
		strings.Contains(data.SQL, "fg04_lesson_manifests") {
		tracer.moved = true
		_, tracer.err = tracer.pool.Exec(ctx, `UPDATE game_maps SET status='draft' WHERE slug='night-city'`)
	}
	return ctx
}

func (*withdrawMapBeforeLessonRead) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {
}

func TestLessonStartDoesNotAuthorizeOldMapThenCreateNewManifest(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_placements(location_id,lesson_id,position,status)
		SELECT loc.id,$1,1,'published' FROM map_locations loc
		JOIN game_maps m ON m.id=loc.map_id WHERE m.slug='night-city' AND loc.toeic_part=6`, lesson.ID); err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := pool.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	tracer := &withdrawMapBeforeLessonRead{pool: pool}
	cfg.ConnConfig.Tracer = tracer
	reader, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reader.Close)
	svc := attempts.NewService(lessonpostgres.NewStore(reader), fixedIDs{id: storeAttempt}, fixedClock{})
	_, err = svc.StartLesson(ctx, storeLearnerA, lesson.ID)
	if tracer.err != nil || !tracer.moved || !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("catalogue changed before manifest: edit=%v observed=%v start=%v, want not found", tracer.err, tracer.moved, err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_attempts WHERE owner_id=$1`, storeLearnerA).Scan(&count); err != nil || count != 0 {
		t.Fatalf("withdrawn map created %d attempts: %v", count, err)
	}
}

func TestWorldMapAndItsZonesComeFromOneCatalogueSnapshot(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ('60000000-0000-4000-8000-0000000000a1','snapshot@world.test','!x','learner')`); err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := pool.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	tracer := &withdrawZoneOnRead{pool: pool}
	cfg.ConnConfig.Tracer = tracer
	reader, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reader.Close)
	state, err := world.NewStore(reader).Maps(ctx, storeLearnerA)
	if err != nil || tracer.err != nil || !tracer.moved {
		t.Fatalf("world snapshot read error=%v catalogue edit=%v observed=%v", err, tracer.err, tracer.moved)
	}
	if len(state.Maps) == 0 || len(state.Maps[0].Zones) != 7 {
		t.Fatalf("mixed pre-edit map with post-edit zones: %+v", state.Maps)
	}
	next, err := world.NewStore(reader).Maps(ctx, storeLearnerA)
	if err != nil || len(next.Maps[0].Zones) != 6 {
		t.Fatalf("next world read did not see withdrawn zone: %+v err=%v", next, err)
	}
}

func TestPlacedLessonDetailDoesNotLeakFromLockedMap(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	for _, query := range []string{
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		 VALUES ('71000000-0000-4000-8000-000000000002','70000000-0000-4000-8000-000000000002',
		 'test-zone','Test Zone','training',6,1,1,1,'published')`,
		`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status)
		 VALUES ('73000000-0000-4000-8000-000000000002','71000000-0000-4000-8000-000000000002',
		 '` + storeLesson + `',1,'published')`,
	} {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	svc := delivery.NewService(delivery.NewSQLContentReader(pool))
	if _, err := svc.Detail(ctx, storeLearnerA, lesson.ID); !errors.Is(err, attempts.ErrMapLocked) {
		t.Fatalf("detail of locked map returned %v", err)
	}
}

func TestWorldUnlockCommitsWithFirstLessonAward(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	for _, query := range []string{
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`,
		`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		 VALUES ('74000000-0000-4000-8000-000000000001','` + storeLearnerA + `','lesson',
		 '74000000-0000-4000-8000-000000000002',1,'submitted','{}',now(),now())`,
		`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		 VALUES ('74000000-0000-4000-8000-000000000001',1,1,0,0,1,'{}')`,
		`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		 VALUES ('` + storeLearnerA + `','74000000-0000-4000-8000-000000000002',
		 '74000000-0000-4000-8000-000000000001',190,'fixture')`,
	} {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	store := lessonpostgres.NewStore(pool)
	svc := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{}, attempts.WithGrader(grading.Grade))
	if _, err := svc.StartLesson(ctx, storeLearnerA, lesson.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, storeLearnerA, storeAttempt); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks u
		JOIN game_maps m ON m.id=u.map_id WHERE u.owner_id=$1 AND m.slug='test-map'`, storeLearnerA).Scan(&count); err != nil || count != 1 {
		t.Fatalf("map unlock after committed award: count=%d err=%v", count, err)
	}
	if _, err := svc.Submit(ctx, storeLearnerA, storeAttempt); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks u
		JOIN game_maps m ON m.id=u.map_id WHERE u.owner_id=$1 AND m.slug='test-map'`, storeLearnerA).Scan(&count); err != nil || count != 1 {
		t.Fatalf("map unlock on replay: count=%d err=%v", count, err)
	}
}

func TestPlacedLessonStartDeniesLockedMapBeforeCreatingAttempt(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	for _, query := range []string{
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		 VALUES ('71000000-0000-4000-8000-000000000002','70000000-0000-4000-8000-000000000002',
		 'test-zone','Test Zone','training',6,1,1,1,'published')`,
		`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status)
		 VALUES ('73000000-0000-4000-8000-000000000002','71000000-0000-4000-8000-000000000002',
		 '` + storeLesson + `',1,'published')`,
	} {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	svc := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: storeAttempt}, fixedClock{})
	if _, err := svc.StartLesson(ctx, storeLearnerA, lesson.ID); !errors.Is(err, attempts.ErrMapLocked) {
		t.Fatalf("start locked map: %v", err)
	}
	if _, err := svc.StartSampleDiagnostic(ctx, storeLearnerA, lesson.ID, lesson.ID); !errors.Is(err, attempts.ErrMapLocked) {
		t.Fatalf("sample diagnostic accepted locked source lesson: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_attempts WHERE owner_id=$1`, storeLearnerA).Scan(&count); err != nil || count != 0 {
		t.Fatalf("attempts=%d err=%v", count, err)
	}
}

func TestConcurrentAwardsPersistEarnedMapBeforeWorldRead(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	for _, statement := range []string{
		`INSERT INTO users(id,email,password_hash,role)
		 VALUES ('60000000-0000-4000-8000-0000000000a1','concurrent-map@world.test','!x','learner')`,
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`,
		`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		 SELECT ('74000000-0000-4000-8000-00000000000'||n)::uuid,
		 '60000000-0000-4000-8000-0000000000a1', 'lesson',
		 ('75000000-0000-4000-8000-00000000000'||n)::uuid, 1, 'submitted', '{}', now(), now()
		 FROM generate_series(1,3) n`,
		`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		 SELECT id,1,1,0,0,1,'{}' FROM lesson_attempts`,
		`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		 VALUES ('60000000-0000-4000-8000-0000000000a1',
		 '75000000-0000-4000-8000-000000000001',
		 '74000000-0000-4000-8000-000000000001',180,'fixture')`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	begin := func() pgx.Tx {
		t.Helper()
		tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
		return tx
	}
	first, second := begin(), begin()
	for i, tx := range []pgx.Tx{first, second} {
		if _, err := tx.Exec(ctx, `INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		 VALUES ('60000000-0000-4000-8000-0000000000a1',$1,$2,10,'fixture')`,
			[]string{"75000000-0000-4000-8000-000000000002", "75000000-0000-4000-8000-000000000003"}[i],
			[]string{"74000000-0000-4000-8000-000000000002", "74000000-0000-4000-8000-000000000003"}[i]); err != nil {
			t.Fatal(err)
		}
	}
	const owner = "60000000-0000-4000-8000-0000000000a1"
	if _, err := world.SyncUnlocks(ctx, first, owner); err != nil {
		t.Fatal(err)
	}
	secondDone := make(chan error, 1)
	go func() {
		_, err := world.SyncUnlocks(ctx, second, owner)
		secondDone <- err
	}()
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(150 * time.Millisecond):
		// A serialized reconciliation waits for first's transaction to commit.
	}
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second reconciliation did not complete after first committed")
	}
	if err := second.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var exp, unlocks int
	if err := pool.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1`, owner).Scan(&exp); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks u JOIN game_maps m ON m.id=u.map_id
		WHERE u.owner_id=$1 AND m.slug='test-map'`, owner).Scan(&unlocks); err != nil {
		t.Fatal(err)
	}
	if exp != 200 || unlocks != 1 {
		t.Fatalf("committed EXP=%d, Lv2 unlocks=%d; want 200 and 1 before any world read", exp, unlocks)
	}
}

type countingWorldQueries struct {
	pool    *pgxpool.Pool
	queries int
}

func (q *countingWorldQueries) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	q.queries++
	return q.pool.Query(ctx, sql, args...)
}

func TestPracticePlacementAuthorizesAndReadsFromOneSnapshot(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ('60000000-0000-4000-8000-0000000000a1','snapshot@world.test','!x','learner')`); err != nil {
		t.Fatal(err)
	}
	var location string
	if err := pool.QueryRow(ctx, `SELECT loc.id::text FROM map_locations loc
		JOIN game_maps m ON m.id=loc.map_id WHERE m.slug='night-city' AND loc.toeic_part=7`).Scan(&location); err != nil {
		t.Fatal(err)
	}
	reader := &countingWorldQueries{pool: pool}
	items, err := lessonpersistence.ReadPracticePlacements(ctx, reader, "60000000-0000-4000-8000-0000000000a1", location, "")
	if err != nil || len(items) != 0 {
		t.Fatalf("empty published zone items=%d err=%v", len(items), err)
	}
	if reader.queries != 1 {
		t.Fatalf("map authorization and placement read used %d SQL snapshots; want 1", reader.queries)
	}
}

func TestDirectReadsPersistEarnedUnlockBeforeEXPChanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		read func(context.Context, *delivery.SQLContentReader) error
	}{
		{"lesson authorization", func(ctx context.Context, reader *delivery.SQLContentReader) error {
			return reader.AuthorizeLesson(ctx, storeLearnerA, storeLesson)
		}},
		{"training-zone resolver", func(ctx context.Context, reader *delivery.SQLContentReader) error {
			_, err := reader.TrainingZone(ctx, storeLearnerA, "test-map", 6)
			return err
		}},
		{"practice list", func(ctx context.Context, reader *delivery.SQLContentReader) error {
			_, err := reader.PracticePlacements(ctx, storeLearnerA, "71000000-0000-4000-8000-000000000002", "")
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pool := newSchema(t)
			storeLessonFixture(t, pool)
			ctx := context.Background()
			for _, statement := range []string{
				`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
				 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test','published',2)`,
				`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
				 VALUES ('71000000-0000-4000-8000-000000000002','70000000-0000-4000-8000-000000000002',
				 'test-zone','Test Zone','training',6,1,1,1,'published')`,
				`INSERT INTO lesson_placements(location_id,lesson_id,position,status)
				 VALUES ('71000000-0000-4000-8000-000000000002','` + storeLesson + `',1,'published')`,
				`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
				 VALUES ('74000000-0000-4000-8000-000000000001','` + storeLearnerA + `','lesson',
				 '74000000-0000-4000-8000-000000000002',1,'submitted','{}',now(),now())`,
				`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
				 VALUES ('74000000-0000-4000-8000-000000000001',1,1,0,0,1,'{}')`,
				`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
				 VALUES ('` + storeLearnerA + `','74000000-0000-4000-8000-000000000002',
				 '74000000-0000-4000-8000-000000000001',200,'fixture')`,
			} {
				if _, err := pool.Exec(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			if err := tc.read(ctx, delivery.NewSQLContentReader(pool)); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(ctx, `DELETE FROM lesson_exp_awards WHERE owner_id=$1`, storeLearnerA); err != nil {
				t.Fatal(err)
			}
			state, err := world.NewStore(pool).Maps(ctx, storeLearnerA)
			if err != nil || len(state.Maps) != 11 ||
				!findWorldMap(t, state.Maps, "test-map").Unlocked ||
				!findWorldMap(t, state.Maps, "neon-docks").Unlocked ||
				findWorldMap(t, state.Maps, "iron-foundry").Unlocked {
				t.Fatalf("earned map lost after first direct %s and EXP correction: %+v err=%v", tc.name, state, err)
			}
		})
	}
}

func TestFailedUnlockWriteRollsBackAwardAndAttempt(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	for _, statement := range []string{
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test','published',2)`,
		`INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		 VALUES ('74000000-0000-4000-8000-000000000001','` + storeLearnerA + `','lesson',
		 '74000000-0000-4000-8000-000000000002',1,'submitted','{}',now(),now())`,
		`INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		 VALUES ('74000000-0000-4000-8000-000000000001',1,1,0,0,1,'{}')`,
		`INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		 VALUES ('` + storeLearnerA + `','74000000-0000-4000-8000-000000000002',
		 '74000000-0000-4000-8000-000000000001',190,'fixture')`,
		`CREATE FUNCTION fail_map_unlock() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN IF NEW.map_id='70000000-0000-4000-8000-000000000002' THEN
		 RAISE EXCEPTION 'simulated unlock write failure'; END IF; RETURN NEW; END $$`,
		`CREATE TRIGGER fail_test_map_unlock BEFORE INSERT ON learner_map_unlocks
		 FOR EACH ROW EXECUTE FUNCTION fail_map_unlock()`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	svc := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: storeAttempt}, fixedClock{}, attempts.WithGrader(grading.Grade))
	if _, err := svc.StartLesson(ctx, storeLearnerA, lesson.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, storeLearnerA, storeAttempt); err == nil {
		t.Fatal("attempt submission succeeded despite failing unlock write")
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM lesson_attempts WHERE id=$1`, storeAttempt).Scan(&status); err != nil || status != "in_progress" {
		t.Fatalf("failed award committed attempt status=%q err=%v", status, err)
	}
	var results, awards, unlocked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM attempt_results WHERE attempt_id=$1`, storeAttempt).Scan(&results); err != nil || results != 0 {
		t.Fatalf("failed award committed results=%d err=%v", results, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_exp_awards WHERE owner_id=$1`, storeLearnerA).Scan(&awards); err != nil || awards != 1 {
		t.Fatalf("failed award committed awards=%d err=%v", awards, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks WHERE owner_id=$1
		AND map_id='70000000-0000-4000-8000-000000000002'`, storeLearnerA).Scan(&unlocked); err != nil || unlocked != 0 {
		t.Fatalf("failed award persisted unlocks=%d err=%v", unlocked, err)
	}
	if _, err := pool.Exec(ctx, `DROP TRIGGER fail_test_map_unlock ON learner_map_unlocks`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, storeLearnerA, storeAttempt); err != nil {
		t.Fatalf("retry after removing failure: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks WHERE owner_id=$1
		AND map_id='70000000-0000-4000-8000-000000000002'`, storeLearnerA).Scan(&unlocked); err != nil || unlocked != 1 {
		t.Fatalf("retry persisted unlocks=%d err=%v", unlocked, err)
	}
}

func TestStoreMapsOrdersAllTenSeededMapsAndUnlocksByLevel(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ($1,'ten-maps@world.test','!x','learner')`, storeLearnerA); err != nil {
		t.Fatal(err)
	}
	// Non-training published location must be ignored by readZones.
	if _, err := pool.Exec(ctx, `INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		VALUES ('72000000-0000-4000-8000-00000000001f','72000000-0000-4000-8000-000000000001',
			'nexus-tower','NEXUS Tower','tower',NULL,10,5,8,'published')`); err != nil {
		t.Fatal(err)
	}

	expectedSlugs := []string{
		"night-city",
		"neon-docks",
		"iron-foundry",
		"subway-undercity",
		"holo-bazaar",
		"data-vaults",
		"skyway-district",
		"corpo-spire",
		"orbital-elevator",
		"nexus-citadel",
	}

	store := world.NewStore(pool)
	lv1, err := store.Maps(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if lv1.Level != 1 || len(lv1.Maps) != 10 {
		t.Fatalf("lv1=%+v, want level 1 and 10 maps", lv1)
	}
	for i, slug := range expectedSlugs {
		m := lv1.Maps[i]
		if m.ID != slug || m.RequiredLevel != i+1 {
			t.Fatalf("map[%d]=%+v, want id=%s requiredLevel=%d", i, m, slug, i+1)
		}
		if i == 0 {
			if !m.Unlocked || len(m.Zones) != 7 {
				t.Fatalf("night-city=%+v, want unlocked with 7 training zones", m)
			}
		} else if m.Unlocked || len(m.Zones) != 0 {
			t.Fatalf("map[%d] %s should be locked at Lv 1: %+v", i, slug, m)
		}
	}
	if _, err := store.Zone(ctx, storeLearnerA, "night-city", "nexus-tower"); !errors.Is(err, world.ErrNotFound) {
		t.Fatalf("tower location should not resolve as training zone: err=%v", err)
	}

	adminMaps, err := world.Maps(ctx, pool, 5)
	if err != nil || len(adminMaps) != 10 {
		t.Fatalf("admin placement maps len=%d err=%v", len(adminMaps), err)
	}
	for i, slug := range expectedSlugs {
		if adminMaps[i].Slug != slug {
			t.Fatalf("adminMaps[%d].Slug=%s, want %s", i, adminMaps[i].Slug, slug)
		}
	}

	awardWorldEXP(t, pool, storeLearnerA, "0000000000a1", 200)
	lv2, err := store.Maps(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if lv2.Level != 2 || !lv2.Maps[0].Unlocked || !lv2.Maps[1].Unlocked || lv2.Maps[2].Unlocked {
		t.Fatalf("lv2 unlock state mismatch: level=%d maps=%+v", lv2.Level, lv2.Maps)
	}
	if len(lv2.Maps[1].Zones) != 7 {
		t.Fatalf("neon-docks zones=%d, want 7", len(lv2.Maps[1].Zones))
	}

	awardWorldEXP(t, pool, storeLearnerA, "0000000000a2", 7300)
	lv10, err := store.Maps(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if lv10.Level != 10 {
		t.Fatalf("lv10.Level=%d, want 10", lv10.Level)
	}
	for _, m := range lv10.Maps {
		if !m.Unlocked || len(m.Zones) != 7 {
			t.Fatalf("map %s not unlocked with 7 zones at Lv 10: %+v", m.ID, m)
		}
	}
}

func TestStoreMapGigsReturnsPlacedAndPracticeSetsDeduplicatedAndEnforcesLock(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO users(id,email,password_hash,role) VALUES
			('` + storeAdmin + `','gigs-admin@world.test','!x','admin'),
			('` + storeLearnerA + `','gigs-learner@world.test','!x','learner')`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}

	const (
		locP1         = "72000000-0000-4000-8000-000000000021" // Pier Watch (Part 1)
		locP5         = "72000000-0000-4000-8000-000000000025" // Customs Desk (Part 5)
		locP6         = "72000000-0000-4000-8000-000000000026" // Shipping Office (Part 6)
		teachLessonID = "91000000-0000-4000-8000-000000000001"
		teachPlaceID  = "92000000-0000-4000-8000-000000000001"
		questLessonID = "91000000-0000-4000-8000-000000000002"
		questPlaceID  = "92000000-0000-4000-8000-000000000002"
		prac2LessonID = "91000000-0000-4000-8000-000000000003"
		prac2PlaceID  = "92000000-0000-4000-8000-000000000003"
		prac2SeriesID = "93000000-0000-4000-8000-000000000003"
		prac2BlueID   = "94000000-0000-4000-8000-000000000003"
		prac3LessonID = "91000000-0000-4000-8000-000000000004"
		prac3PlaceID  = "92000000-0000-4000-8000-000000000004"
		prac3SeriesID = "93000000-0000-4000-8000-000000000004"
		prac3BlueID   = "94000000-0000-4000-8000-000000000004"
		draftLessonID = "91000000-0000-4000-8000-000000000005"
		draftPlaceID  = "92000000-0000-4000-8000-000000000005"
	)

	encodeMinimal := func(id, title string, part int, withQuestion bool) []byte {
		l := attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: id, Version: 1},
			Title:      title,
			Published:  true,
		}
		if withQuestion {
			g := testsupport.PracticeGroup(part)
			g.ID = "95000000-0000-4000-8000-00000000000" + fmt.Sprintf("%d", part)
			g.Questions[0].ID = "96000000-0000-4000-8000-00000000000" + fmt.Sprintf("%d", part)
			g.Questions[0].GroupID = g.ID
			l.Groups = []attempts.Group{g}
		}
		raw, err := lessonpersistence.EncodeLesson(l)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}

	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		// Teaching-only lesson in Part 1 (Pier Watch)
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'docks-p1-teach','Pier Briefing',1,'listening','published',1,$2,now())`, []any{teachLessonID, storeAdmin}},
		{`INSERT INTO teachings(lesson_id,kind,title,body_md,position)
		  VALUES ($1,'tips_tricks','Listen for action verbs','Focus on verbs',1)`, []any{teachLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`,
			[]any{teachLessonID, encodeMinimal(teachLessonID, "Pier Briefing", 1, false)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`,
			[]any{teachPlaceID, locP1, teachLessonID}},

		// Regular question lesson in Part 6 (Shipping Office)
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'docks-p6-quest','Manifest Check',6,'reading','published',1,$2,now())`, []any{questLessonID, storeAdmin}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('96000000-0000-4000-8000-000000000006',$1,'Q1',1,'E1')`, []any{questLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`,
			[]any{questLessonID, encodeMinimal(questLessonID, "Manifest Check", 6, true)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`,
			[]any{questPlaceID, locP6, questLessonID}},

		// Practice policy for neon-docks
		{`INSERT INTO practice_map_policies(map_id,version,alpha_hundredths,active)
		  VALUES ('72000000-0000-4000-8000-000000000002',1,5000,true)`, nil},

		// Published Lv 2 practice set in Part 5 (Customs Desk)
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'docks-p5-practice-lv2','Customs Drill Lv2',5,'reading','published',1,$2,now())`, []any{prac2LessonID, storeAdmin}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('96000000-0000-4000-8000-000000000005',$1,'Q1',1,'E1')`, []any{prac2LessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`,
			[]any{prac2LessonID, encodeMinimal(prac2LessonID, "Customs Drill Lv2", 5, true)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`,
			[]any{prac2PlaceID, locP5, prac2LessonID}},
		{`INSERT INTO practice_set_series(id,location_id,target_level,set_key,lesson_id,placement_id)
		  VALUES ($1,$2,2,'customs-lv2',$3,$4)`, []any{prac2SeriesID, locP5, prac2LessonID, prac2PlaceID}},
		{`INSERT INTO practice_set_blueprints(id,location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
		  VALUES ($1,$2,2,'customs-lv2',1,'Customs Drill Lv2',ARRAY['grammar'],1,1,true)`, []any{prac2BlueID, locP5}},
		{`INSERT INTO practice_set_revisions(series_id,revision,status,created_by,blueprint_id,map_id,policy_version,alpha_hundredths,item_count,difficulty_hundredths,groups)
		  VALUES ($1,1,'published',$2,$3,'72000000-0000-4000-8000-000000000002',1,5000,1,25000,'[{}]')`,
			[]any{prac2SeriesID, storeAdmin, prac2BlueID}},

		// Published Lv 3 practice set in Part 5 (must NOT appear for a Lv 2 learner)
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'docks-p5-practice-lv3','Customs Drill Lv3',5,'reading','published',1,$2,now())`, []any{prac3LessonID, storeAdmin}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`,
			[]any{prac3LessonID, encodeMinimal(prac3LessonID, "Customs Drill Lv3", 5, true)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,2,'published')`,
			[]any{prac3PlaceID, locP5, prac3LessonID}},
		{`INSERT INTO practice_set_series(id,location_id,target_level,set_key,lesson_id,placement_id)
		  VALUES ($1,$2,3,'customs-lv3',$3,$4)`, []any{prac3SeriesID, locP5, prac3LessonID, prac3PlaceID}},
		{`INSERT INTO practice_set_blueprints(id,location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
		  VALUES ($1,$2,3,'customs-lv3',1,'Customs Drill Lv3',ARRAY['grammar'],1,1,true)`, []any{prac3BlueID, locP5}},
		{`INSERT INTO practice_set_revisions(series_id,revision,status,created_by,blueprint_id,map_id,policy_version,alpha_hundredths,item_count,difficulty_hundredths,groups)
		  VALUES ($1,1,'published',$2,$3,'72000000-0000-4000-8000-000000000002',1,5000,1,25000,'[{}]')`,
			[]any{prac3SeriesID, storeAdmin, prac3BlueID}},

		// Draft placement (must NOT appear)
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'docks-p6-draft','Draft Shipping',6,'reading','published',1,$2,now())`, []any{draftLessonID, storeAdmin}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('96000000-0000-4000-8000-000000000007',$1,'Q1',1,'E1')`, []any{draftLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`,
			[]any{draftLessonID, encodeMinimal(draftLessonID, "Draft Shipping", 6, true)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,2,'draft')`,
			[]any{draftPlaceID, locP6, draftLessonID}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}

	store := world.NewStore(pool)
	if _, err := store.MapGigs(ctx, storeLearnerA, "neon-docks"); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("locked neon-docks MapGigs err=%v, want ErrMapLocked", err)
	}
	if _, err := store.MapGigs(ctx, storeLearnerA, "missing-map"); !errors.Is(err, world.ErrNotFound) {
		t.Fatalf("unknown MapGigs err=%v, want ErrNotFound", err)
	}
	empty, err := store.MapGigs(ctx, storeLearnerA, "night-city")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty night-city MapGigs=%#v err=%v", empty, err)
	}

	awardWorldEXP(t, pool, storeLearnerA, "0000000000b1", 200)
	if _, err := store.MapGigs(ctx, storeLearnerA, "iron-foundry"); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("locked iron-foundry MapGigs err=%v, want ErrMapLocked", err)
	}
	gigs, err := store.MapGigs(ctx, storeLearnerA, "neon-docks")
	if err != nil {
		t.Fatal(err)
	}
	want := []world.MapGig{
		{LocationID: locP1, LessonID: teachLessonID, PlacementID: teachPlaceID, Title: "Pier Briefing", ToeicPart: 1, Kind: "teaching"},
		{LocationID: locP5, LessonID: prac2LessonID, PlacementID: prac2PlaceID, Title: "Customs Drill Lv2", ToeicPart: 5, Kind: "practice"},
		{LocationID: locP6, LessonID: questLessonID, PlacementID: questPlaceID, Title: "Manifest Check", ToeicPart: 6, Kind: "question"},
	}
	if len(gigs) != len(want) {
		t.Fatalf("neon-docks gigs=%+v, want %+v", gigs, want)
	}
	for i := range want {
		if gigs[i] != want[i] {
			t.Fatalf("gigs[%d]=%+v, want %+v", i, gigs[i], want[i])
		}
	}
}

func TestSectorActivitiesForLearnerEnforcesMapLocksAndLegacyUnplacedScope(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO users(id,email,password_hash,role) VALUES
			('` + storeAdmin + `','sector-admin@world.test','!x','admin'),
			('` + storeLearnerA + `','sector-learner@world.test','!x','learner')`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}

	const (
		nightCityP5    = "72000000-0000-4000-8000-000000000015" // Net Cafe (Lv 1 Part 5)
		neonDocksP5    = "72000000-0000-4000-8000-000000000025" // Customs Desk (Lv 2 Part 5)
		draftLocID     = "72000000-0000-4000-8000-00000000001e"
		ncLessonID     = "97000000-0000-4000-8000-000000000001"
		ncPlaceID      = "98000000-0000-4000-8000-000000000001"
		ndLessonID     = "97000000-0000-4000-8000-000000000002"
		ndPlaceID      = "98000000-0000-4000-8000-000000000002"
		legacyLessonID = "97000000-0000-4000-8000-000000000003"
	)

	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		  VALUES ($1,'72000000-0000-4000-8000-000000000001','draft-p5','Draft P5','training',5,1,1,9,'draft')`, []any{draftLocID}},
		// Night City Lv 1 placed teaching lesson
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'nc-p5','Net Cafe Syntax',5,'reading','published',1,$2,now())`, []any{ncLessonID, storeAdmin}},
		{`INSERT INTO teachings(lesson_id,kind,title,body_md,position) VALUES ($1,'grammar','Verbs','Notes',1)`, []any{ncLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,'{}')`, []any{ncLessonID}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`,
			[]any{ncPlaceID, nightCityP5, ncLessonID}},
		// Neon Docks Lv 2 placed question lesson
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'nd-p5','Customs Forms',5,'reading','published',1,$2,now())`, []any{ndLessonID, storeAdmin}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('99000000-0000-4000-8000-000000000001',$1,'Q1',1,'E1')`, []any{ndLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,'{}')`, []any{ndLessonID}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`,
			[]any{ndPlaceID, neonDocksP5, ndLessonID}},
		// Legacy unplaced Part 5 lesson
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'legacy-p5','Legacy Part 5',5,'reading','published',1,$2,now())`, []any{legacyLessonID, storeAdmin}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('99000000-0000-4000-8000-000000000002',$1,'Q2',1,'E2')`, []any{legacyLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,'{}')`, []any{legacyLessonID}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, neonDocksP5); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("locked Lv2 locationId err=%v, want ErrMapLocked", err)
	}
	if _, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, "00000000-0000-4000-8000-000000000999"); !errors.Is(err, world.ErrNotFound) {
		t.Fatalf("unknown locationId err=%v, want ErrNotFound", err)
	}
	if _, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, draftLocID); !errors.Is(err, world.ErrNotFound) {
		t.Fatalf("draft locationId err=%v, want ErrNotFound", err)
	}

	lv1Scoped, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, nightCityP5)
	if err != nil || len(lv1Scoped) != 2 ||
		lv1Scoped[0].LessonID != ncLessonID || lv1Scoped[0].PlacementID != ncPlaceID ||
		lv1Scoped[1].LessonID != legacyLessonID || lv1Scoped[1].PlacementID != "" {
		t.Fatalf("Lv1 night-city activities=%+v err=%v", lv1Scoped, err)
	}
	lv1All, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, "")
	if err != nil || len(lv1All) != 2 || lv1All[0].LessonID != ncLessonID || lv1All[1].LessonID != legacyLessonID {
		t.Fatalf("Lv1 unscoped activities=%+v err=%v", lv1All, err)
	}

	awardWorldEXP(t, pool, storeLearnerA, "0000000000c1", 200)
	lv2Scoped, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, neonDocksP5)
	if err != nil || len(lv2Scoped) != 1 || lv2Scoped[0].LessonID != ndLessonID || lv2Scoped[0].PlacementID != ndPlaceID {
		t.Fatalf("Lv2 neon-docks activities=%+v err=%v (must not duplicate legacy unplaced lessons)", lv2Scoped, err)
	}
	lv2All, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, "")
	if err != nil || len(lv2All) != 3 ||
		lv2All[0].LessonID != ncLessonID || lv2All[1].LessonID != ndLessonID || lv2All[2].LessonID != legacyLessonID {
		t.Fatalf("Lv2 unscoped activities=%+v err=%v", lv2All, err)
	}

	// Unplaced teaching-only guides are visible on unlocked Lv2+ maps while legacy question lessons stay Lv1-only.
	const teachingLessonID = "97000000-0000-4000-8000-000000000004"
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  VALUES ($1,'teaching-p5-guide','Part 5 Teaching Guide',5,'reading','published',1,$2,now())`, []any{teachingLessonID, storeAdmin}},
		{`INSERT INTO teachings(id,lesson_id,kind,title,body_md,display_phase,position)
		  VALUES ('99000000-0000-4000-8000-000000000009',$1,'tips_tricks','Part 5 Tips','Check word forms.','before',1)`, []any{teachingLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,'{}')`, []any{teachingLessonID}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}
	lv2WithTeaching, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, neonDocksP5)
	if err != nil || len(lv2WithTeaching) != 2 ||
		lv2WithTeaching[0].LessonID != ndLessonID ||
		lv2WithTeaching[1].LessonID != teachingLessonID || lv2WithTeaching[1].Kind != "teaching" {
		t.Fatalf("Lv2 neon-docks with teaching=%+v err=%v", lv2WithTeaching, err)
	}

	// Once the guide is a gig's tutorial it appears on that gig's briefing, not in sector libraries.
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_tutorials(lesson_id,tutorial_lesson_id) VALUES ($1,$2)`, ndLessonID, teachingLessonID); err != nil {
		t.Fatal(err)
	}
	lv2Tutorial, err := world.SectorActivitiesForLearner(ctx, pool, storeLearnerA, 5, neonDocksP5)
	if err != nil || len(lv2Tutorial) != 1 || lv2Tutorial[0].LessonID != ndLessonID {
		t.Fatalf("Lv2 neon-docks with linked tutorial=%+v err=%v", lv2Tutorial, err)
	}
	staff, err := world.SectorActivities(ctx, pool, 5, neonDocksP5)
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range staff {
		if activity.LessonID == teachingLessonID {
			t.Fatalf("staff sector activities list the linked tutorial: %+v", staff)
		}
	}
}
