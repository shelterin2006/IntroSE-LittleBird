# Staging media and NEXUS contracts

## Staging media

- Lesson, practice-set and NEXUS preflights retain their existing routes and authorization. Each learner-visible R2 descriptor returns an app-relative URL under its own preflight route at `/media/{resourceID}`. The query identifies the target, target version and resource version, and carries the lesson placement or NEXUS form when applicable. Development fixture URLs remain same-origin.
- Each media GET rechecks learner access and current activity membership. Missing versions return `422`, stale targets return `409`, and unavailable resource memberships return `404`. Only the exact published image or audio from the configured R2 origin can be fetched. Protected resources remain on the attempt delivery path. The API accepts resource identifiers and versions and resolves the upstream URL from the published manifest.
- A valid response is a full `200` with the advertised MIME, `Content-Length`, `X-Content-Type-Options: nosniff` and `Cache-Control: private, no-store`. The Go reader rejects redirects, incomplete responses and oversized assets. Upstream failures return `503 MEDIA_UNAVAILABLE`. R2 CORS headers are unnecessary for the server fetch.

## Admin selection and publication

- `POST /api/v1/admin/assessments/nexus/forms` and the existing draft update accept an explicit subset selection. Use the original source group `id`, `version`, `toeicPart`, `format` and ordered `resources` from the admin candidates endpoint. Set `questionIds` to the selected original ID only and set `questionVersion` to its positive version from the reviewed source manifest. Include that field on all ten selections. The server resolves the question, answer key and resources against the latest published source manifest. Validate media and source provenance before publishing. Existing full-group forms remain readable.
- Require administrator role and the existing origin check. Reject mismatched Part or difficulty, absent or unpublished source, duplicate IDs, missing context, and a source version that changed since review. Revalidate in the publication transaction. The first draft uses `expectedCurrent: null` only after checking there is no current form.
- Publish an approved draft via `POST /api/v1/admin/assessments/nexus/forms/{id}/publish` with the exact returned `draftRevision` and the expected current form. A losing concurrent publish returns a conflict and preserves the draft. Existing attempts remain pinned.

## Learner preparation and completion

- `GET /api/v1/diagnostics/nexus/preflight` returns the current published default and `questionCount: 10` after the new form is published. Resource descriptors are scoped to required media. Responses omit answer keys, explanations and protected transcript data before the configured disclosure point.
- The existing prepared start route validates the form ID/version and captures the immutable selection. Answer operations accept only the ten original question IDs in that attempt. Submit uses existing grading and persists the actual ten-item result before reporting completion. Repeat submit returns the same result and grants no additional award.
- Add server-owned `nexusCompleted` and `parts[].chipInstalled` to `GET /api/v1/progress/me`. A persisted real NEXUS submission sets all seven flags. No client can set either field. Part accuracy can remain `null` and visible as unassessed even when the chip is installed. Preserve the response's existing scoring and EXP fields.
- Refresh progress when navigating from the submitted result and on a fresh session. Profile and Sector show the same state. Lesson prepare and start retain current placement and map-level authorization. Eligible Night City lessons are available in all seven Parts for the completed learner regardless of score.
