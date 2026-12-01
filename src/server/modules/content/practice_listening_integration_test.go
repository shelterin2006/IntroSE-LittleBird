package content

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/testsupport"
)

func TestListeningApprovalUsesConfiguredPublicMediaOrigin(t *testing.T) {
	e := newTestEnv(t)
	lesson := seedListeningPracticeBank(t, e, 2, []int{5})
	group := &lesson.Groups[0]
	group.Resources[0].Body = "https://media-staging.shel.id.vn/practice/example/v1/full-item.mp3"
	storeListeningPracticeManifest(t, e, lesson)
	request := listeningApprovalRequest{ContentVersion: lesson.Version, GroupID: group.ID,
		GroupVersion: group.Version, ReviewRef: "reviewed full exercise and versioned public asset"}
	var validation *ValidationError
	if err := e.svc.approveListeningGroup(context.Background(), lesson.ID, request); !errors.As(err, &validation) || validation.Code != "INVALID_LISTENING_MEDIA" {
		t.Fatalf("unconfigured media origin was accepted: %v", err)
	}
	policy, err := NewAudioPolicy("https://media-staging.shel.id.vn")
	if err != nil {
		t.Fatal(err)
	}
	if err := NewService(e.pool, policy).approveListeningGroup(context.Background(), lesson.ID, request); err != nil {
		t.Fatalf("configured R2 public origin was rejected: %v", err)
	}
}

func TestListeningPracticeKeepsEverySourceQuestion(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	practiceExec(t, e, `UPDATE game_maps SET status='published' WHERE id=$1`, practiceTestMap)
	practiceExec(t, e, `UPDATE practice_map_policies SET alpha_hundredths=5000 WHERE map_id=$1`, practiceTestMap)
	seedPracticeLearnerEXP(t, e, 200)
	for _, tc := range []struct {
		part, score int
		ratings     []int
	}{
		{1, 20000, []int{4}},
		{2, 25000, []int{5}},
		{3, 35000, []int{2, 3, 2}},
		{4, 30000, []int{1, 2, 3}},
	} {
		t.Run(fmt.Sprintf("Part%d", tc.part), func(t *testing.T) {
			location := fmt.Sprintf("41000000-0000-4000-8000-%012d", tc.part)
			practiceExec(t, e, `INSERT INTO map_locations (id,map_id,slug,title,kind,toeic_part,x,y,position,status)
				VALUES ($1,$2,$3,$3,'training',$4,0,0,$5,'published')`, location, practiceTestMap, fmt.Sprintf("listening-%d", tc.part), tc.part, tc.part+1)
			practiceExec(t, e, `INSERT INTO practice_set_blueprints (location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
				VALUES ($1,2,'listening',1,'Listening practice',ARRAY['main-idea'],$2,$2,true)`, location, len(tc.ratings))
			lesson := seedListeningPracticeBank(t, e, tc.part, tc.ratings)
			group := lesson.Groups[0]
			body := `{"targetLevel":2,"setKey":"listening"}`
			generatePath := "/api/v1/admin/map-locations/" + location + "/practice-sets"
			e.expect(e.admin(http.MethodPost, generatePath, body), 422, "NO_MATCHING_SET", nil)
			proof := fmt.Sprintf(`{"contentVersion":1,"groupId":%q,"groupVersion":1,"listeningCompletenessRef":"full-original-exercise"}`, group.ID)
			e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+lesson.ID+"/practice-listening-approval", proof), 200, "", nil)
			response := e.admin(http.MethodPost, generatePath, body)
			var draft practiceDraft
			e.expect(response, 201, "", &draft)
			if len(draft.Groups) != 1 || draft.ItemCount != len(tc.ratings) || draft.DifficultyHundredths != tc.score {
				t.Fatalf("unexpected generated draft: %+v", draft)
			}
			for i, ref := range draft.Groups[0].Questions {
				if ref != group.Questions[len(tc.ratings)-1-i].VersionRef {
					t.Fatalf("question %d is out of original position order: %+v", i, draft.Groups[0].Questions)
				}
			}
			if !bytes.Contains(response.Raw, []byte(`"listeningCompletenessRef":"full-original-exercise"`)) {
				t.Fatalf("review evidence missing: %s", response.Raw)
			}
			for _, forbidden := range []string{"correctOptionId", "transcript", "listeningDigest", "/media/fixtures/"} {
				if bytes.Contains(response.Raw, []byte(forbidden)) {
					t.Fatalf("protected data (%s) in response: %s", forbidden, response.Raw)
				}
			}
			path := "/api/v1/admin/practice-sets/" + draft.RevisionID
			e.expect(e.admin(http.MethodPost, path+"/review", "{}"), 200, "", nil)

			// A same-version edit to protected source data must invalidate the completeness review.
			original := group.Questions[0].Transcript
			lesson.Groups[0].Questions[0].Transcript = "same-version replacement"
			storeListeningPracticeManifest(t, e, lesson)
			e.expect(e.admin(http.MethodPost, generatePath, body), 422, "NO_MATCHING_SET", nil)
			e.expect(e.admin(http.MethodPost, path+"/publish", "{}"), 409, "PRACTICE_SET_STALE", nil)
			lesson.Groups[0].Questions[0].Transcript = original
			storeListeningPracticeManifest(t, e, lesson)
			practiceExec(t, e, `UPDATE practice_bank_groups SET active=false WHERE lesson_id=$1`, lesson.ID)
			e.expect(e.admin(http.MethodPost, path+"/publish", "{}"), 409, "PRACTICE_SET_STALE", nil)
			practiceExec(t, e, `UPDATE practice_bank_groups SET active=true WHERE lesson_id=$1`, lesson.ID)
			if tc.part == 3 {
				var digest []byte
				if err := e.pool.QueryRow(context.Background(), `SELECT source_digests FROM practice_set_revisions WHERE id=$1`, draft.RevisionID).Scan(&digest); err != nil {
					t.Fatal(err)
				}
				practiceExec(t, e, `UPDATE practice_set_revisions SET source_digests='{}' WHERE id=$1`, draft.RevisionID)
				e.expect(e.admin(http.MethodPost, path+"/publish", "{}"), 409, "PRACTICE_SET_STALE", nil)
				practiceExec(t, e, `UPDATE practice_set_revisions SET source_digests=$2 WHERE id=$1`, draft.RevisionID, digest)
			}
			var binding practiceBinding
			e.expect(e.admin(http.MethodPost, path+"/publish", "{}"), 200, "", &binding)
			var payload []byte
			if err := e.pool.QueryRow(context.Background(), `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, binding.LessonID).Scan(&payload); err != nil {
				t.Fatal(err)
			}
			published, err := persistence.DecodeLesson(payload)
			if err != nil || len(published.Groups) != 1 {
				t.Fatalf("published manifest = %+v, %v", published, err)
			}
			got := published.Groups[0]
			if len(got.Questions) != len(tc.ratings) || len(got.Resources) != len(group.Resources) {
				t.Fatalf("published partial group: %+v", got)
			}
			for i, q := range got.Questions {
				if q.Position != i+1 || !slices.Equal(q.ResourceRefs, group.Questions[0].ResourceRefs) {
					t.Fatalf("published question lost order or resources: %+v", q)
				}
			}
			ctx := context.Background()
			service := attempts.NewService(lessonpostgres.NewStore(e.pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{})
			started, err := service.StartPractice(ctx, testLearnerID, location, binding.PlacementID)
			if err != nil || len(started.Manifest.Groups) != 1 || len(started.Manifest.Groups[0].Questions) != len(tc.ratings) {
				t.Fatalf("start lost part of the listening group: %v, %+v", err, started.Manifest.Target)
			}
			resumed, err := service.Read(ctx, testLearnerID, started.ID)
			if err != nil || resumed.Manifest.Practice == nil || len(resumed.Manifest.Groups[0].Questions) != len(tc.ratings) {
				t.Fatalf("resume lost part of the listening group: %v, %+v", err, resumed.Manifest.Target)
			}
			for _, resource := range group.Resources {
				served, err := service.ReadResource(ctx, testLearnerID, started.ID, resource.VersionRef)
				if err != nil || served.Body != resource.Body {
					t.Fatalf("approved shared media version unavailable: %v", err)
				}
			}
			if len(tc.ratings) > 1 {
				practiceExec(t, e, `UPDATE questions SET difficulty_level=NULL,difficulty_status=NULL WHERE id=$1`, group.Questions[0].ID)
				e.expect(e.admin(http.MethodPost, generatePath, body), 422, "NO_MATCHING_SET", nil)
			}
		})
	}
}

func seedListeningPracticeBank(t *testing.T, e *testEnv, part int, ratings []int) attempts.Lesson {
	t.Helper()
	ctx := context.Background()
	lesson := attempts.Lesson{Title: "Original listening bank", Published: true}
	if err := e.pool.QueryRow(ctx, `INSERT INTO lessons (slug,title,toeic_part,skill,status,created_by,published_at)
		VALUES ($1,$2,$3,'listening','published',$4,now()) RETURNING id::text,version`,
		fmt.Sprintf("listening-bank-%d", part), lesson.Title, part, testAdminID).Scan(&lesson.ID, &lesson.Version); err != nil {
		t.Fatal(err)
	}
	group := testsupport.PracticeGroup(part)
	group.ID = fmt.Sprintf("4200000%d-0000-4000-8000-000000000001", part)
	var refs []attempts.VersionRef
	for i := range group.Resources {
		resource := &group.Resources[i]
		resource.ID = fmt.Sprintf("4200000%d-0000-4000-8000-%012d", part, i+2)
		resource.AccessRef = "/api/v1/attempts/{attemptId}/resources/" + resource.ID
		resource.Body = fmt.Sprintf("/media/fixtures/original/v1/%s", resource.ID)
		refs = append(refs, resource.VersionRef)
	}
	for i := range group.Questions {
		q := &group.Questions[i]
		q.GroupID, q.ResourceRefs = group.ID, refs
		if err := e.pool.QueryRow(ctx, `INSERT INTO questions (lesson_id,prompt,position,explanation,difficulty_level,difficulty_status)
			VALUES ($1,'Fixture',$2,'Fixture',$3,'reviewed') RETURNING id::text`,
			lesson.ID, i+1, ratings[i]).Scan(&q.ID); err != nil {
			t.Fatal(err)
		}
		for j := range q.Options {
			option := &q.Options[j]
			if err := e.pool.QueryRow(ctx, `INSERT INTO question_options (question_id,label,text) VALUES ($1,$2,$3) RETURNING id::text`,
				q.ID, option.Label, option.Text).Scan(&option.ID); err != nil {
				t.Fatal(err)
			}
		}
		q.CorrectOptionID = q.Options[0].ID
		practiceExec(t, e, `INSERT INTO answer_keys(question_id,correct_option_id) VALUES ($1,$2)`, q.ID, q.CorrectOptionID)
	}
	slices.Reverse(group.Questions)
	lesson.Groups = []attempts.Group{group}
	storeListeningPracticeManifest(t, e, lesson)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id,content_version,group_id,group_version,review_ref,rights_basis)
		VALUES ($1,1,$2,1,'curated curriculum','project-authored')`, lesson.ID, group.ID)
	return lesson
}

func storeListeningPracticeManifest(t *testing.T, e *testEnv, lesson attempts.Lesson) {
	t.Helper()
	payload, err := persistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	practiceExec(t, e, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,1,$2)
		ON CONFLICT (lesson_id) DO UPDATE SET payload=excluded.payload`, lesson.ID, payload)
}
