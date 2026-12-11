package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/modules/profile"
	"littlebird/server/modules/profile/nexus"
	"littlebird/server/modules/world"
)

func TestNexusCandidatesAndAuditRequireCurrentOwnedSource(t *testing.T) {
	pool := apiDatabase(t)
	ctx := context.Background()
	passThrough := func(next http.Handler) http.Handler { return next }
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, passThrough, nil, content.AudioPolicy{}, nil, nil, nil)
	email := "source-admin@example.test"
	session := registerAndLogin(t, handler, email, "Source admin")
	if _, err := pool.Exec(ctx, "UPDATE users SET role='admin' WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	var lessonID, otherLesson, questionID string
	for slug, id := range map[string]*string{"nexus-source": &lessonID, "other-source": &otherLesson} {
		if err := pool.QueryRow(ctx, `INSERT INTO lessons(slug,title,toeic_part,skill,created_by,status,published_at)
VALUES ($1,'Fixture',3,'listening',(SELECT id FROM users WHERE email=$2),'published',now()) RETURNING id::text`, slug, email).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO questions(lesson_id,prompt,position,explanation)
VALUES ($1,'Fixture',1,'Fixture') RETURNING id::text`, lessonID).Scan(&questionID); err != nil {
		t.Fatal(err)
	}
	group := testsupport.ExpandedLesson().Groups[2]
	group.ID = lessonID
	for i := range group.Questions {
		group.Questions[i].GroupID = group.ID
	}
	group.Questions[0].ID = questionID
	group.Questions[0].Version = 7
	group.Questions[1].Level = 0
	payload, err := persistence.EncodeLesson(attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: lessonID, Version: 1}, Published: true, Groups: []attempts.Group{group},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)", lessonID, payload); err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		sources, _, err := nexus.PublishedSourceGroups(ctx, pool, 0, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, source := range sources {
			count += len(source.Questions)
		}
		if count != want {
			t.Fatalf("audit source candidates: got %d, want %d", count, want)
		}
		response := apiRequest(handler, "GET", "/api/v1/admin/assessments/nexus/forms/candidates?part=3", "", "", session)
		var envelope struct {
			Data struct {
				Groups []struct {
					QuestionIDs     []string
					QuestionVersion int
					Level           int
				}
			}
		}
		if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &envelope) != nil || len(envelope.Data.Groups) != want {
			t.Fatalf("candidate response: %d %s", response.Code, response.Body.String())
		}
		if want == 1 {
			got := envelope.Data.Groups[0]
			if len(got.QuestionIDs) != 1 || got.QuestionIDs[0] != questionID || got.QuestionVersion != 7 || got.Level != 6 {
				t.Fatalf("candidate lacks selected question metadata: %+v", got)
			}
		}
	}
	check(1)
	for _, step := range []struct {
		query string
		args  []any
		want  int
	}{
		{"UPDATE fg04_lesson_manifests SET content_version=2 WHERE lesson_id=$1", []any{lessonID}, 0},
		{"UPDATE fg04_lesson_manifests SET content_version=1 WHERE lesson_id=$1", []any{lessonID}, 1},
		{"UPDATE questions SET lesson_id=$1 WHERE id=$2", []any{otherLesson, questionID}, 0},
		{"UPDATE questions SET lesson_id=$1 WHERE id=$2", []any{lessonID, questionID}, 1},
		{"DELETE FROM questions WHERE id=$1", []any{questionID}, 0},
	} {
		if _, err := pool.Exec(ctx, step.query, step.args...); err != nil {
			t.Fatal(err)
		}
		check(step.want)
	}
}

func TestPlacedPublicationAndSectorAccess(t *testing.T) {
	pool := apiDatabase(t)
	ctx := context.Background()
	var admin, mapID, location, wrongLocation string
	for _, step := range []struct {
		dst   *string
		query string
		args  []any
	}{
		{&admin, "INSERT INTO users(email,password_hash,role) VALUES ('place-admin@example.test','fixture','admin') RETURNING id::text", nil},
		{&mapID, "INSERT INTO game_maps(slug,title,asset_key,status) VALUES ('alpha','Alpha','fixture','published') RETURNING id::text", nil},
	} {
		if err := pool.QueryRow(ctx, step.query, step.args...).Scan(step.dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, "INSERT INTO map_locations(map_id,slug,title,kind,toeic_part,x,y,position,status) VALUES ($1,'reading','Reading','training',5,0,0,1,'published') RETURNING id::text", mapID).Scan(&location); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "INSERT INTO map_locations(map_id,slug,title,kind,toeic_part,x,y,position,status) VALUES ($1,'listening','Listening','training',2,0,0,2,'published') RETURNING id::text", mapID).Scan(&wrongLocation); err != nil {
		t.Fatal(err)
	}
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	compiler := content.NewService(pool, audio)
	lesson, err := compiler.CreateLesson(ctx, admin, content.LessonCreate{Slug: "placed-teaching", Title: "Teaching", ToeicPart: 5, Skill: "reading"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compiler.SaveTeaching(ctx, lesson.ID, "", content.TeachingWrite{Kind: "grammar", Title: "Notes", Body: "Study notes", Position: 1}); err != nil {
		t.Fatal(err)
	}
	d, err := compiler.DraftDefinition(ctx, lesson.ID)
	if err != nil || d.Composition != "teaching" {
		t.Fatalf("draft: %+v %v", d, err)
	}
	pub := func(loc string) error {
		_, err := compiler.PublishRevision(ctx, lesson.ID, content.PublicationRevision{
			BaseRevision: d.Revision, Authorize: func(context.Context, pgx.Tx) error { return nil },
			Place: func(ctx context.Context, tx pgx.Tx, l content.Lesson) error {
				return world.PlacePublishedLesson(ctx, tx, l.ID, mapID, loc, l.ToeicPart)
			},
		})
		return err
	}
	if err := pub(wrongLocation); !errors.Is(err, world.ErrStalePlacement) {
		t.Fatalf("wrong Part: %v", err)
	}
	if err := pub(location); err != nil {
		t.Fatal(err)
	}
	maps, err := world.Maps(ctx, pool, 5)
	found := false
	for _, item := range maps {
		for _, loc := range item.Locations {
			found = found || loc.ID == location
		}
	}
	if err != nil || !found {
		t.Fatalf("maps: %+v %v", maps, err)
	}
	activities, err := world.SectorActivities(ctx, pool, "", 5, "")
	if err != nil || len(activities) != 1 || activities[0].Kind != "teaching" {
		t.Fatalf("activities: %+v %v", activities, err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, "", 5, location); err != nil || len(scoped) != 1 || scoped[0] != activities[0] {
		t.Fatalf("placed activity missing from its zone: %+v %v", scoped, err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, "", 5, wrongLocation); err != nil || len(scoped) != 0 {
		t.Fatalf("activity shown in a different zone: %+v %v", scoped, err)
	}
	// A placement on a higher-level map is listed only for a learner who has unlocked that map.
	if _, err := pool.Exec(ctx, "UPDATE game_maps SET required_level=4 WHERE id=$1", mapID); err != nil {
		t.Fatal(err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, admin, 5, location); err != nil || len(scoped) != 0 {
		t.Fatalf("locked map placement listed: %+v %v", scoped, err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO learner_map_unlocks(owner_id,map_id) VALUES ($1,$2)", admin, mapID); err != nil {
		t.Fatal(err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, admin, 5, location); err != nil || len(scoped) != 1 || scoped[0] != activities[0] {
		t.Fatalf("unlocked map placement missing: %+v %v", scoped, err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, "", 5, location); err != nil || len(scoped) != 0 {
		t.Fatalf("placement on a Lv4 map listed without a learner: %+v %v", scoped, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE game_maps SET required_level=1 WHERE id=$1", mapID); err != nil {
		t.Fatal(err)
	}
	legacy, err := compiler.CreateLesson(ctx, admin, content.LessonCreate{Slug: "unplaced-teaching", Title: "Published study notes", ToeicPart: 5, Skill: "reading"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compiler.SaveTeaching(ctx, legacy.ID, "", content.TeachingWrite{Kind: "grammar", Title: "Notes", Body: "Unplaced notes", Position: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := compiler.Publish(ctx, legacy.ID); err != nil {
		t.Fatal(err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, "", 5, location); err != nil || len(scoped) != 2 ||
		scoped[0] != activities[0] || scoped[1].LessonID != legacy.ID || scoped[1].PlacementID != "" {
		t.Fatalf("expected a placed activity and a separately identified unplaced lesson: %+v %v", scoped, err)
	}
	if scoped, err := world.SectorActivities(ctx, pool, "", 5, wrongLocation); err != nil || len(scoped) != 0 {
		t.Fatalf("unplaced Part 5 lesson leaked into a Part 2 zone: %+v %v", scoped, err)
	}
	if err := world.AuthorizeLesson(ctx, pool, lesson.ID, activities[0].PlacementID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE map_locations SET status='archived' WHERE id=$1", location); err != nil {
		t.Fatal(err)
	}
	if err := world.AuthorizeLesson(ctx, pool, lesson.ID, "", false); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("archived placement fell back: %v", err)
	}
}

func TestNexusFormExpectedCurrentAndImmutableSnapshot(t *testing.T) {
	pool := apiDatabase(t)
	ctx := context.Background()
	var actor, lessonID string
	if err := pool.QueryRow(ctx, "INSERT INTO users(email,password_hash,role) VALUES ('form-admin@example.test','fixture','admin') RETURNING id::text").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO lessons(slug,title,toeic_part,skill,created_by,status,published_at) VALUES ('form-fixture','Fixture',5,'reading',$1,'published',now()) RETURNING id::text`, actor).Scan(&lessonID); err != nil {
		t.Fatal(err)
	}
	source := testsupport.ExpandedLesson().Groups
	indices := []int{0, 0, 1, 1, 2, 4, 5, 5, 6, 7}
	groups := make([]attempts.Group, 0, len(indices))
	sourceGroups := make([]attempts.Group, 0, len(indices))
	levels := []attempts.QuestionLevel{2, 2, 3, 3, 6, 6, 4, 4, 4, 5}
	position := 0
	for slot, idx := range indices {
		g := source[idx]
		g.ID = fmt.Sprintf("d6764120-17b1-4a77-8e89-%012x", slot+1)
		g.Resources = append([]attempts.Resource(nil), g.Resources...)
		refs := map[attempts.VersionRef]attempts.VersionRef{}
		for i := range g.Resources {
			previous := g.Resources[i].VersionRef
			g.Resources[i].ID = fmt.Sprintf("d6764120-17b1-4a77-9e89-%012x", (slot+1)*100+i+1)
			refs[previous] = g.Resources[i].VersionRef
		}
		g.Questions = append([]attempts.Question(nil), g.Questions...)
		for j := range g.Questions {
			q := &g.Questions[j]
			position++
			if err := pool.QueryRow(ctx, "INSERT INTO questions(lesson_id,prompt,position,explanation) VALUES ($1,'fixture',$2,'fixture') RETURNING id::text", lessonID, position).Scan(&q.ID); err != nil {
				t.Fatal(err)
			}
			q.GroupID = g.ID
			q.ResourceRefs = append([]attempts.VersionRef(nil), q.ResourceRefs...)
			for i, ref := range q.ResourceRefs {
				q.ResourceRefs[i] = refs[ref]
			}
			q.Level = levels[slot]
		}
		sourceGroups = append(sourceGroups, g)
		sourceRef := g.VersionRef
		question := g.Questions[0]
		g.VersionRef = question.VersionRef
		g.SourceGroup = &sourceRef
		g.Convention = attempts.ConventionSubset
		question.GroupID = g.ID
		question.Position = 1
		g.Questions = []attempts.Question{question}
		groups = append(groups, g)
	}
	payload, err := persistence.EncodeLesson(attempts.Lesson{VersionRef: attempts.VersionRef{ID: lessonID, Version: 1}, Published: true, Groups: sourceGroups})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)", lessonID, payload); err != nil {
		t.Fatal(err)
	}
	s := nexus.NewFormStore(pool)
	allow := func(context.Context, pgx.Tx) error { return nil }
	first, err := s.CreateDraft(ctx, actor, "First form", nil, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateDraft(ctx, actor, "Replacement", nil, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || second.Version != first.Version+1 {
		t.Fatal("missing distinct revision identity")
	}
	if _, err := s.Publish(ctx, first.ID, first.Draft.Revision, nil, allow); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, second.ID, second.Draft.Revision, nil, allow); !errors.Is(err, nexus.ErrStaleForm) {
		t.Fatalf("expected stale form: %v", err)
	}
	service := attempts.NewService(lessonpostgres.NewStore(pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{},
		attempts.WithGrader(grading.Grade), attempts.WithDiagnosticExtension(attempts.NewFoundationDiagnosticAdapter()))
	pinned, err := service.StartPreparedDiagnostic(ctx, actor, first.VersionRef)
	if err != nil || pinned.Manifest.Target != first.VersionRef {
		t.Fatalf("pin current form: %+v %v", pinned.Manifest.Target, err)
	}

	var before, after string
	if err := pool.QueryRow(ctx, "SELECT content_hash FROM assessment_manifests WHERE form_id=$1", first.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	next, err := s.UpdateDraft(ctx, second.ID, second.Title, second.Draft.Revision, true, &first.VersionRef, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, next.ID, next.Draft.Revision, &first.VersionRef, allow); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartPreparedDiagnostic(ctx, actor, first.VersionRef); !errors.Is(err, attempts.ErrStalePreparation) {
		t.Fatalf("stale start %v", err)
	}
	grade, err := service.Submit(ctx, actor, pinned.ID)
	if err != nil || grade.TotalCount != 10 || grade.UnansweredCount != 10 {
		t.Fatalf("pinned grade: %+v %v", grade, err)
	}
	var placed int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM diagnostic_results WHERE attempt_id=$1", pinned.ID).Scan(&placed); err != nil || placed != 1 {
		t.Fatalf("placement not written: %d %v", placed, err)
	}

	summary, err := progress.Load(ctx, lessonpostgres.NewStore(pool), actor)
	if err != nil || !summary.NexusCompleted || len(summary.Parts) != 7 {
		t.Fatalf("archived NEXUS with zero correct should count as complete: %+v %v", summary, err)
	}
	for _, part := range summary.Parts {
		if !part.ChipInstalled || part.CorrectCount != 0 {
			t.Fatalf("expected installed chip with unchanged score: %+v", part)
		}
	}

	var status string
	if err := pool.QueryRow(ctx, "SELECT f.status,m.content_hash FROM assessment_forms f JOIN assessment_manifests m ON m.form_id=f.id WHERE f.id=$1", first.ID).Scan(&status, &after); err != nil || status != "archived" || before != after {
		t.Fatalf("old snapshot: %s %v", status, err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM assessment_question_refs WHERE form_id=$1", next.ID).Scan(&count); err != nil || count != 10 {
		t.Fatalf("projection: %d %v", count, err)
	}

	revised := []attempts.Group{sourceGroups[0], sourceGroups[9]}
	if _, err := s.CreateDraft(ctx, actor, "Short legacy replacement", &next.VersionRef, revised, allow); !errors.Is(err, nexus.ErrInsufficientCoverage) {
		t.Fatalf("replacement bypassed the ten-question policy: %v", err)
	}
	draft, err := s.CreateDraft(ctx, actor, "Source drift", &next.VersionRef, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateDraft(ctx, draft.ID, "Short legacy update", draft.Draft.Revision, false, nil, revised, allow); !errors.Is(err, nexus.ErrInsufficientCoverage) {
		t.Fatalf("legacy subset overwrote a draft: %v", err)
	}
	// Keep the source versions fixed and change the actual progression level.
	if _, err := pool.Exec(ctx, `UPDATE fg04_lesson_manifests
  SET payload=jsonb_set(payload,'{lesson,groups,0,questions,0,level}','3')
  WHERE lesson_id=$1`, lessonID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, draft.ID, draft.Draft.Revision, &next.VersionRef, allow); !errors.Is(err, nexus.ErrStaleForm) {
		t.Fatalf("published a source with changed progression level: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE fg04_lesson_manifests SET payload=$2 WHERE lesson_id=$1", lessonID, payload); err != nil {
		t.Fatal(err)
	}
	currentBeforeRace, err := nexus.CurrentManifest(ctx, pool, false)
	if err != nil || currentBeforeRace.Target != next.VersionRef {
		t.Fatalf("source conflicts changed current form: %+v %v", currentBeforeRace.Target, err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO profiles(user_id,display_name) VALUES ($1,'Form tester')", actor); err != nil {
		t.Fatal(err)
	}
	legacy := attempts.Manifest{Target: attempts.VersionRef{ID: "d1000000-0000-4000-8000-000000000001", Version: 1},
		Kind: attempts.AttemptDiagnostic, PlaybackPolicy: attempts.PlaybackRestricted, Groups: revised}
	legacyPayload, err := persistence.EncodeManifest(legacy)
	if err != nil {
		t.Fatal(err)
	}
	var legacyID string
	if err := pool.QueryRow(ctx, `INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at)
 VALUES (gen_random_uuid(),$1,'diagnostic',$2,1,'in_progress',$3,now()) RETURNING id::text`, actor, legacy.Target.ID, legacyPayload).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(ctx, actor, legacyID); err != nil {
		t.Fatal(err)
	}
	overview, err := profile.NewService(pool).ReadOverview(ctx, actor)
	if err != nil || overview.Diagnostic.AttemptID != legacyID || overview.NexusDiagnostic.AttemptID != pinned.ID ||
		overview.NexusDiagnostic.TotalCount != 10 || overview.NexusDiagnostic.CorrectCount != 0 {
		t.Fatalf("legacy result hid archived NEXUS: %+v %v", overview, err)
	}
	left, err := s.CreateDraft(ctx, actor, "Left", &next.VersionRef, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	right, err := s.CreateDraft(ctx, actor, "Right", &next.VersionRef, groups, allow)
	if err != nil {
		t.Fatal(err)
	}
	type publication struct {
		id  string
		err error
	}
	start := make(chan struct{})
	outcomes := make(chan publication, 2)
	for _, draft := range []nexus.FormRevision{left, right} {
		go func(draft nexus.FormRevision) {
			<-start
			_, err := s.Publish(ctx, draft.ID, draft.Draft.Revision, &next.VersionRef, allow)
			outcomes <- publication{draft.ID, err}
		}(draft)
	}
	close(start)
	winner, loser := <-outcomes, <-outcomes
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || !errors.Is(loser.err, nexus.ErrStaleForm) {
		t.Fatalf("expected one successful publication and one conflict: %v / %v", winner.err, loser.err)
	}
	if err := pool.QueryRow(ctx, "SELECT status FROM assessment_forms WHERE id=$1", loser.id).Scan(&status); err != nil || status != "draft" {
		t.Fatalf("losing revision must remain a draft: %s %v", status, err)
	}
	current, err := nexus.CurrentManifest(ctx, pool, false)
	if err != nil || current.Target.ID != winner.id || len(current.Groups) != 10 || current.Groups[0].ID != groups[0].ID {
		t.Fatalf("winning snapshot: %+v %v", current.Target, err)
	}
}
