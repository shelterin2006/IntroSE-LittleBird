package postgres_test

import (
	"context"
	"errors"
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
	"littlebird/server/modules/world"
)

// mapByID finds one map in a learner's world state; the seeded catalogue also holds higher-level maps.
func mapByID(state world.State, id string) (world.Map, bool) {
	for _, item := range state.Maps {
		if item.ID == id {
			return item, true
		}
	}
	return world.Map{}, false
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
	if state.Level != 1 || !state.Maps[0].Unlocked || state.Maps[0].ID != "night-city" {
		t.Fatalf("world state=%+v", state)
	}
	for _, item := range state.Maps[1:] {
		if item.Unlocked || item.Zones != nil {
			t.Fatalf("a map above Lv1 is open at Lv1: %+v", item)
		}
	}
	if _, ok := mapByID(state, "draft-map"); ok {
		t.Fatalf("draft map listed: %+v", state)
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
	if testMap, ok := mapByID(advanced, "test-map"); err != nil || advanced.Level != 2 || !ok || !testMap.Unlocked {
		t.Fatalf("legacy EXP did not unlock map: %+v err=%v", advanced, err)
	}
	if zone, err := reloaded.Zone(ctx, "60000000-0000-4000-8000-0000000000a1", "test-map", "media-tower"); err != nil || zone.ToeicPart != 7 {
		t.Fatalf("all zones in the unlocked second map should be reachable: %+v err=%v", zone, err)
	}
	other, err := reloaded.Maps(ctx, "60000000-0000-4000-8000-0000000000b2")
	if testMap, _ := mapByID(other, "test-map"); err != nil || testMap.Unlocked {
		t.Fatalf("another learner inherited unlock: %+v err=%v", other, err)
	}
	if _, err := reloaded.Zone(ctx, "60000000-0000-4000-8000-0000000000b2", "test-map", "media-tower"); !errors.Is(err, world.ErrMapLocked) {
		t.Fatalf("another learner accessed a locked map: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks
		WHERE owner_id='60000000-0000-4000-8000-0000000000a1'`).Scan(&count); err != nil || count != 2 {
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
			if testMap, ok := mapByID(state, "test-map"); err != nil || !ok || !testMap.Unlocked {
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
