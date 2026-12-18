package content

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/httpx"
)

type draftMediaCandidate struct {
	attempts.VersionRef
	Kind        attempts.ResourceKind `json:"kind"`
	Role        string                `json:"role"`
	Description string                `json:"description,omitempty"`
}

func registeredMediaRoleForPart(kind string, part int) (attempts.ResourceKind, string, bool) {
	switch kind {
	case "image":
		if part == 1 {
			return attempts.ResourcePhoto, "photo", true
		}
		if part == 3 || part == 4 {
			return attempts.ResourceGraphic, "graphic", true
		}
		return "", "", false
	case "audio":
		if part >= 1 && part <= 4 {
			return attempts.ResourceAudio, "audio", true
		}
		return "", "", false
	default:
		return "", "", false
	}
}

func registeredMediaDescription(reviewStatus, fallbackRole string) string {
	const prefix = "admin-registered:"
	if strings.HasPrefix(reviewStatus, prefix) {
		if desc := strings.TrimSpace(strings.TrimPrefix(reviewStatus, prefix)); desc != "" {
			return desc
		}
	}
	return "Uploaded " + fallbackRole
}

// loadPublishedDraftMedia returns stable, unprotected media references suitable for the target
// Part from both published lesson manifests and admin-registered media_assets rows.
func loadPublishedDraftMedia(ctx context.Context, tx pgx.Tx, part int) (map[attempts.VersionRef]attempts.Resource, error) {
	rows, err := tx.Query(ctx, `SELECT m.payload FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
 WHERE l.status='published' AND l.toeic_part=$1 ORDER BY l.id`, part)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[attempts.VersionRef]attempts.Resource{}
	conflicts := map[attempts.VersionRef]bool{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		l, err := persistence.DecodeLesson(raw)
		if err != nil {
			return nil, err
		}
		if !l.Published {
			continue
		}
		for _, g := range l.Groups {
			if g.ToeicPart != part {
				continue
			}
			for _, r := range g.Resources {
				if r.ID == "" || r.Version < 1 || !r.Available || r.Protected || r.Role == "" || r.Body == "" ||
					r.Review.Source == "" || r.Review.RightsBasis == "" || r.Review.EducationalRef == "" {
					continue
				}
				if conflicts[r.VersionRef] {
					continue
				}
				if old, ok := out[r.VersionRef]; ok && (old.Body != r.Body || old.Role != r.Role || old.Kind != r.Kind) {
					delete(out, r.VersionRef)
					conflicts[r.VersionRef] = true
					continue
				}
				out[r.VersionRef] = r
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := mergeRegisteredMediaAssets(ctx, tx, part, out, conflicts); err != nil {
		return nil, err
	}
	return out, nil
}

func mergeRegisteredMediaAssets(ctx context.Context, tx pgx.Tx, part int, out map[attempts.VersionRef]attempts.Resource, conflicts map[attempts.VersionRef]bool) error {
	if part < 1 || part > 4 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT id::text, kind, public_url, COALESCE(review_status, '')
		FROM media_assets ORDER BY created_at DESC, id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, kind, publicURL, reviewStatus string
		if err := rows.Scan(&id, &kind, &publicURL, &reviewStatus); err != nil {
			return err
		}
		resKind, role, ok := registeredMediaRoleForPart(kind, part)
		if !ok || strings.TrimSpace(publicURL) == "" {
			continue
		}
		ref := attempts.VersionRef{ID: id, Version: 1}
		if conflicts[ref] {
			continue
		}
		if _, exists := out[ref]; exists {
			continue
		}
		out[ref] = attempts.Resource{
			VersionRef:  ref,
			Kind:        resKind,
			Role:        role,
			AccessRef:   "/api/v1/attempts/{attemptId}/resources/" + id,
			Description: registeredMediaDescription(reviewStatus, role),
			Body:        publicURL,
			Available:   true,
			Review: attempts.ReviewRecord{
				Source:         "Admin-registered lesson media",
				RightsBasis:    "Administrator-uploaded course asset",
				EducationalRef: "admin-media-asset:" + id,
			},
		}
	}
	return rows.Err()
}

func (s *Service) draftMediaCandidates(ctx context.Context, id string) ([]draftMediaCandidate, error) {
	if !validID(id) {
		return nil, ErrNotFound
	}
	out := []draftMediaCandidate{}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		assets, err := loadPublishedDraftMedia(ctx, tx, lesson.ToeicPart)
		if err != nil {
			return err
		}
		for _, r := range assets {
			out = append(out, draftMediaCandidate{r.VersionRef, r.Kind, r.Role, r.Description})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].ID == out[j].ID {
				return out[i].Version < out[j].Version
			}
			return out[i].ID < out[j].ID
		})
		return nil
	})
	return out, err
}

// RegisterDraftMedia validates an uploaded binary media file for a draft lesson, persists it
// through MediaStorage, and records/deduplicates its metadata in media_assets.
func (s *Service) RegisterDraftMedia(ctx context.Context, lessonID string, data []byte, role, description string) (draftMediaCandidate, error) {
	if !validID(lessonID) {
		return draftMediaCandidate{}, ErrNotFound
	}
	if s.media == nil {
		return draftMediaCandidate{}, ErrMediaUnavailable
	}
	var lesson Lesson
	if err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		lesson, err = lockDraft(ctx, tx, lessonID)
		return err
	}); err != nil {
		return draftMediaCandidate{}, err
	}

	validated, err := ValidateUploadedMedia(data, role, lesson.ToeicPart, description)
	if err != nil {
		return draftMediaCandidate{}, err
	}
	resKind, mappedRole, ok := registeredMediaRoleForPart(validated.Kind, lesson.ToeicPart)
	if !ok || mappedRole != validated.Role {
		return draftMediaCandidate{}, invalid(FieldErrors{"role": "Role does not match this TOEIC part and file type"})
	}

	storageName, bucket := s.media.StorageBackend()
	sourceRef := "admin-upload:" + storageName + ":" + bucket + ":" + validated.SHA256
	reviewStatus := "admin-registered"
	if validated.Description != "" {
		reviewStatus = "admin-registered: " + validated.Description
	}

	// Check for an existing deduplicated asset before uploading bytes again.
	var existingID, existingStatus string
	err = s.pool.QueryRow(ctx, `SELECT id::text, COALESCE(review_status, '') FROM media_assets WHERE source_ref = $1`, sourceRef).Scan(&existingID, &existingStatus)
	if err == nil && existingID != "" {
		return draftMediaCandidate{
			VersionRef:  attempts.VersionRef{ID: existingID, Version: 1},
			Kind:        resKind,
			Role:        mappedRole,
			Description: registeredMediaDescription(existingStatus, mappedRole),
		}, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return draftMediaCandidate{}, err
	}

	mediaID, err := newMediaUUID()
	if err != nil {
		return draftMediaCandidate{}, err
	}
	stored, err := s.media.PutObject(ctx, mediaID+validated.Extension, validated.MimeType, validated.SHA256, validated.Data)
	if err != nil {
		return draftMediaCandidate{}, ErrMediaUnavailable
	}

	var savedID, savedStatus string
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, lessonID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			INSERT INTO media_assets (id, storage, bucket, object_key, public_url, kind, mime_type, byte_size, sha256, width, height, source_ref, review_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			ON CONFLICT (source_ref) DO UPDATE SET updated_at = media_assets.updated_at
			RETURNING id::text, COALESCE(review_status, '')`,
			mediaID, stored.Storage, stored.Bucket, stored.ObjectKey, stored.PublicURL,
			validated.Kind, validated.MimeType, validated.ByteSize, validated.SHA256,
			validated.Width, validated.Height, sourceRef, reviewStatus,
		).Scan(&savedID, &savedStatus)
		return mapWriteError(err)
	})
	if err != nil {
		return draftMediaCandidate{}, err
	}
	return draftMediaCandidate{
		VersionRef:  attempts.VersionRef{ID: savedID, Version: 1},
		Kind:        resKind,
		Role:        mappedRole,
		Description: registeredMediaDescription(savedStatus, mappedRole),
	}, nil
}

func (h *handler) mediaCandidates(w http.ResponseWriter, r *http.Request) error {
	out, err := h.svc.draftMediaCandidates(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, 200, out)
	return nil
}

func (h *handler) registerMediaAsset(w http.ResponseWriter, r *http.Request) error {
	if h.svc.media == nil {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "New private media registration is unavailable. You can select existing media.", nil)
	}
	// Bound total multipart body to 24 MiB + 1 MiB multipart framing overhead.
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadedMediaBytes+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return httpx.NewError(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Uploaded media exceeds the 24 MiB limit.", FieldErrors{"file": "File must be at most 24 MiB"})
		}
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Upload media using multipart form data.", FieldErrors{"file": "Select an image or audio file"})
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some fields need attention.", FieldErrors{"file": "Select a non-empty image or audio file"})
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxUploadedMediaBytes+1))
	if err != nil {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Could not read uploaded file.", FieldErrors{"file": "Could not read uploaded file"})
	}
	if len(data) > MaxUploadedMediaBytes {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Uploaded media exceeds the 24 MiB limit.", FieldErrors{"file": "File must be at most 24 MiB"})
	}
	candidate, err := h.svc.RegisterDraftMedia(r.Context(), pathID(r), data, r.FormValue("role"), r.FormValue("description"))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusCreated, candidate)
	return nil
}
