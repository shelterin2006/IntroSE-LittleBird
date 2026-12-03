# Deterministic Spaced Repetition Rules (`sm2-v1`)

**Feature**: `006-fg09-vocabulary-notebook` (FG09 UC-VOC-02, T07) | **Scheduler Version**: `sm2-v1` | **Date**: 2026-12-03

This document defines the exact deterministic SM-2 variant implemented in `src/server/modules/vocabulary/srs.go`. All scheduling calculations execute purely on the server with zero external AI calls.

---

## 1. Initial Card State (On Save)

When a learner saves a new vocabulary card (`learner_vocabulary`), PostgreSQL initializes:

| Field | Initial Value | Bounds / Type |
| --- | --- | --- |
| `state` | `'new'` | `IN ('new', 'learning', 'review', 'mastered')` |
| `ease_factor` | `2.50` | `numeric(4,2)`, floor `>= 1.30` (rounded to 2 decimal places) |
| `interval_days` | `0` | `integer >= 0` |
| `repetitions` | `0` | `integer >= 0` |
| `lapses` | `0` | `integer >= 0` |
| `due_at` | `now()` | `timestamptz` (immediately eligible for review) |
| `last_reviewed_at` | `NULL` | `timestamptz` |

---

## 2. Valid Recall Ratings

| Rating | Meaning |
| --- | --- |
| `again` | Forgot / could not recall; resets repetition streak and increments `lapses`. |
| `hard` | Recalled with significant difficulty; modest interval growth and ease penalty. |
| `good` | Recalled with normal effort; standard SM-2 interval progression. |
| `easy` | Recalled effortlessly; accelerated interval progression and ease bonus. |

Any rating outside `('again', 'hard', 'good', 'easy')` is rejected with `422 Unprocessable Entity`.

---

## 3. Deterministic Transition Rules (`sm2-v1`)

Given current card state `(state, ease_factor, interval_days, repetitions, lapses)` and review timestamp `now` (UTC):

### Helper Constants
- `MinEaseFactor = 1.30`
- `MasteredIntervalDays = 21`
- `MasteredMinRepetitions = 4`
- Rounding: `ease_factor` is clamped to `>= 1.30` and rounded to 2 decimal places (`math.Round(ef*100) / 100`).
- Due timestamp:
  - When `next_interval_days == 0` (rating = `again`): `next_due_at = now.Add(10 * time.Minute)` (short re-learning step; still `interval_days = 0` in DB).
  - When `next_interval_days >= 1`: `next_due_at = now.Add(time.Duration(next_interval_days) * 24 * time.Hour)`.

### Transitions by Rating

1. **`again`** (Lapse / Re-learn):
   - `repetitions = 0`
   - `lapses = prev.lapses + 1`
   - `ease_factor = max(1.30, round2(prev.ease_factor - 0.20))`
   - `interval_days = 0`
   - `state = 'learning'`
   - `due_at = now + 10 minutes`

2. **`hard`** (Difficult Recall):
   - `repetitions = prev.repetitions + 1`
   - `lapses = prev.lapses` (unchanged)
   - `ease_factor = max(1.30, round2(prev.ease_factor - 0.15))`
   - `interval_days`:
     - If `prev.repetitions == 0`: `1`
     - Else if `prev.repetitions == 1`: `3`
     - Else: `max(prev.interval_days + 1, int(math.Round(float64(prev.interval_days) * 1.2)))`
   - `state`:
     - If `interval_days >= 21 && repetitions >= 4`: `'mastered'`
     - Else if `repetitions >= 2`: `'review'`
     - Else: `'learning'`
   - `due_at = now + interval_days * 24h`

3. **`good`** (Standard Recall):
   - `repetitions = prev.repetitions + 1`
   - `lapses = prev.lapses` (unchanged)
   - `ease_factor = max(1.30, round2(prev.ease_factor))` (unchanged)
   - `interval_days`:
     - If `prev.repetitions == 0`: `1`
     - Else if `prev.repetitions == 1`: `6`
     - Else: `max(prev.interval_days + 1, int(math.Round(float64(prev.interval_days) * ease_factor)))`
   - `state`:
     - If `interval_days >= 21 && repetitions >= 4`: `'mastered'`
     - Else if `repetitions >= 2`: `'review'`
     - Else: `'learning'`
   - `due_at = now + interval_days * 24h`

4. **`easy`** (Effortless Recall):
   - `repetitions = prev.repetitions + 1`
   - `lapses = prev.lapses` (unchanged)
   - `ease_factor = max(1.30, round2(prev.ease_factor + 0.15))`
   - `interval_days`:
     - If `prev.repetitions == 0`: `4`
     - Else if `prev.repetitions == 1`: `10`
     - Else: `max(prev.interval_days + 1, int(math.Round(float64(prev.interval_days) * ease_factor * 1.3)))`
   - `state`:
     - If `interval_days >= 21 && repetitions >= 4`: `'mastered'`
     - Else: `'review'`
   - `due_at = now + interval_days * 24h`

---

## 4. Worked Examples (Starting from `new`: `ef=2.50, interval=0, reps=0, lapses=0`)

| Step | Rating | `state` | `ease_factor` | `interval_days` | `repetitions` | `lapses` | `due_at` offset |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `good` | `learning` | `2.50` | `1` | `1` | `0` | `+1 day` |
| 2 | `good` | `review` | `2.50` | `6` | `2` | `0` | `+6 days` |
| 3 | `good` | `review` | `2.50` | `15` | `3` | `0` | `+15 days` |
| 4 | `good` | `mastered` | `2.50` | `38` | `4` | `0` | `+38 days` |
| 5 | `again` | `learning` | `2.30` | `0` | `0` | `1` | `+10 min` |
| 6 | `hard` | `learning` | `2.15` | `1` | `1` | `1` | `+1 day` |
| 7 | `easy` | `review` | `2.30` | `10` | `2` | `1` | `+10 days` |

---

## 5. Idempotency & Soft-Delete Invariants

- Every review submission carries a client-generated UUID `reviewEventId` stored as `vocabulary_review_events.id`.
- Inside the transaction, after locking `learner_vocabulary` (`FOR UPDATE`), the server checks whether `vocabulary_review_events.id = reviewEventId` already exists for `(user_id, vocabulary_id)`.
  - If found: return the stored review result and current card schedule without recomputing or mutating `learner_vocabulary`.
  - If `reviewEventId` exists for a different user or card: reject with `409 Conflict` (`REVIEW_EVENT_CONFLICT`) so cross-card/cross-user replay cannot corrupt state.
- Soft-deleted cards (`deleted_at IS NOT NULL`) are excluded from `GET /api/v1/vocabulary/review-queue` and rejected with `404 Not Found` on `POST /api/v1/vocabulary/{vocabularyId}/review`, while existing `vocabulary_review_events` remain intact.
