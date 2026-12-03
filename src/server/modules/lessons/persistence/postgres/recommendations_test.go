package postgres_test

import (
	"context"
	"fmt"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
)

func TestRecommendationInputsSeparateAttemptsFromPublishedCandidates(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE lessons SET status='archived' WHERE id=$1`, storeLesson)
	exec(`INSERT INTO profiles (user_id,display_name) VALUES ($1,'Learner') ON CONFLICT DO NOTHING`, storeLearnerA)
	exec(`INSERT INTO onboarding (user_id,target_score,daily_minutes,learning_motivation) VALUES ($1,650,30,'graduation')`, storeLearnerA)
	group := &lesson.Groups[0]
	group.ToeicPart, group.Format, group.Resources = 5, attempts.FormatSentenceCompletion, nil
	group.Questions = group.Questions[:1]
	for i := range group.Questions {
		q := &group.Questions[i]
		q.ToeicPart, q.Format, q.ResourceRefs = 5, group.Format, nil
		q.Options = append(q.Options, attempts.Option{ID: "c", Label: "C", Text: "was"}, attempts.Option{ID: "d", Label: "D", Text: "were"})
	}
	for i := 1; i <= 22; i++ {
		lesson.ID = fmt.Sprintf("61000000-0000-4000-8000-%012d", i+100)
		payload, err := persistence.EncodeLesson(lesson)
		if err != nil {
			t.Fatal(err)
		}
		if i == 22 {
			payload = []byte(`{}`)
		}
		exec(`INSERT INTO lessons (id,slug,title,toeic_part,skill,status,version,created_by) VALUES ($1,$2,$3,5,'reading','published',3,$4)`, lesson.ID, fmt.Sprintf("study-%d", i), lesson.Title, storeAdmin)
		exec(`INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,3,$2)`, lesson.ID, payload)
	}
	const lastValid = "61000000-0000-4000-8000-000000000121"
	for _, query := range []string{
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('70000000-0000-4000-8000-000000000002','test-map','Test Map','test-map','published',2)`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		 VALUES ('71000000-0000-4000-8000-000000000002','70000000-0000-4000-8000-000000000002',
		 'test-zone','Test Zone','training',5,1,1,1,'published')`,
		`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status)
		 VALUES ('73000000-0000-4000-8000-000000000002','71000000-0000-4000-8000-000000000002',
		 '` + lastValid + `',1,'published')`,
		`INSERT INTO learner_map_unlocks(owner_id,map_id)
		 VALUES ('` + storeLearnerA + `','70000000-0000-4000-8000-000000000002')`,
	} {
		exec(query)
	}
	exec(`INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at)
		VALUES ($1,$2,'lesson',$3,3,'in_progress','{}',now())`, storeAttempt, storeLearnerA, lastValid)
	exec(`WITH seeded AS (
		INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		SELECT ('66000000-0000-4000-8000-' || lpad(n::text,12,'0'))::uuid, $1,
			CASE WHEN n>=112 THEN 'diagnostic' ELSE 'lesson' END, $2, 3,'submitted','{}',now(),now()
		FROM generate_series(101,113) n RETURNING id,kind
	), graded AS (
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		SELECT id,1,1,0,0,1,
			jsonb_build_object('partResults',jsonb_build_array(jsonb_build_object('assessmentStatus','assessed',
			'toeicPart',CASE WHEN right(id::text,3)='101' OR kind='diagnostic' THEN 2 ELSE 5 END,
			'totalCount',1,'correctCount',0)))
		FROM seeded RETURNING attempt_id
	)
	INSERT INTO diagnostic_results (attempt_id,starting_stage,weak_skills,scoring_version)
	SELECT g.attempt_id,'foundation',CASE WHEN right(g.attempt_id::text,3)='113' THEN '["reading"]'::jsonb ELSE '["listening"]'::jsonb END,'foundation-v1'
	FROM graded g JOIN seeded s ON s.id=g.attempt_id WHERE s.kind='diagnostic'`, storeLearnerA, storeLesson)
	store := postgres.NewStore(pool)
	input, err := store.RecommendationInputs(ctx, storeLearnerA)
	if err != nil || input.DailyMinutes != 30 || len(input.Candidates) != 21 || len(input.Practice) != 1 ||
		input.Practice[0].ToeicPart != 5 || input.Practice[0].TotalCount != 10 || input.Practice[0].CorrectCount != 0 ||
		len(input.WeakSkills) != 1 || input.WeakSkills[0] != "reading" {
		t.Fatalf("owner inputs: %+v, %v", input, err)
	}
	items := progress.RankStudy(input).Items
	if len(items) != 3 || items[0].LessonID != lastValid || items[0].AttemptID == nil || *items[0].AttemptID != storeAttempt {
		t.Fatalf("owned suggestions: %+v", items)
	}
	other, err := store.RecommendationInputs(ctx, storeLearnerB)
	if err != nil || other.DailyMinutes != 0 || len(other.Practice)+len(other.WeakSkills)+len(other.Lessons) != 0 ||
		len(other.Candidates) != 20 {
		t.Fatalf("other learner received private evidence: %+v, %v", other, err)
	}
	for _, candidate := range other.Candidates {
		if candidate.ID == lastValid {
			t.Fatalf("locked placed lesson offered to other learner: %+v", candidate)
		}
	}
}
