# Staging media and NEXUS contracts

## Staging media

- For existing learner-visible media, `GET` to `https://media-staging.shel.id.vn` with `Origin: https://staging-littlebird.shel.id.vn` returns `200`, the advertised MIME, a complete nonempty response that can be decoded, and a matching `Access-Control-Allow-Origin`. Apply the same check to an uncached and a subsequently cached response.
- `GET /api/v1/lessons/{id}/preflight` and the existing zone practice preflight retain their current routes, version guards and authorization. Protected resources retain authenticated delivery. Staging changes stay within the existing bucket and custom domain.

## Admin selection and publication

- `POST /api/v1/admin/assessments/nexus/forms` and the existing draft update accept an explicit subset selection. Use the original source group `id`, `version`, `toeicPart`, `format` and ordered `resources` from the admin candidates endpoint. Set `questionIds` to the selected original ID only and set `questionVersion` to its positive version from the reviewed source manifest. Include that field on all ten selections. The server resolves the question, answer key and resources against the latest published source manifest. Validate media and source provenance before publishing. Existing full-group forms remain readable.
- Require administrator role and the existing origin check. Reject mismatched Part or difficulty, absent or unpublished source, duplicate IDs, missing context, and a source version that changed since review. Revalidate in the publication transaction. The first draft uses `expectedCurrent: null` only after checking there is no current form.
- Publish an approved draft via `POST /api/v1/admin/assessments/nexus/forms/{id}/publish` with the exact returned `draftRevision` and the expected current form. A losing concurrent publish returns a conflict and preserves the draft. Existing attempts remain pinned.

## Learner preparation and completion

- `GET /api/v1/diagnostics/nexus/preflight` returns the current published default and `questionCount: 10` after the new form is published. Resource descriptors are scoped to required media. Responses omit answer keys, explanations and protected transcript data before the configured disclosure point.
- The existing prepared start route validates the form ID/version and captures the immutable selection. Answer operations accept only the ten original question IDs in that attempt. Submit uses existing grading and persists the actual ten-item result before reporting completion. Repeat submit returns the same result and grants no additional award.
- Add server-owned `nexusCompleted` and `parts[].chipInstalled` to `GET /api/v1/progress/me`. A persisted real NEXUS submission sets all seven flags. No client can set either field. Part accuracy can remain `null` and visible as unassessed even when the chip is installed. Preserve the response's existing scoring and EXP fields.
- Refresh progress when navigating from the submitted result and on a fresh session. Profile and Sector show the same state. Lesson prepare and start retain current placement and map-level authorization. Eligible Night City lessons are available in all seven Parts for the completed learner regardless of score.
