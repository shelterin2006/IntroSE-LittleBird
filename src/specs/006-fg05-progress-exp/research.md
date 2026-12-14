# Quyết định thiết kế FG05

| Quyết định v1 | Căn cứ và lựa chọn đã cân nhắc |
| --- | --- |
| Award **10, 20 or 30 EXP for the first completion per learner and lesson**, even for a zero score. Keep subsequent attempts in history. | `docs/analysis-and-design/story/story-and-world.md` §5.2 proposes +10 for lesson completion. Use that as the introductory tier. Do not award first-try/hint/read EXP because FG04 does not capture those events. |
| Dùng danh mục `attempts.LevelForExperience` cho cấp độ theo EXP, gồm Lv10 từ 7.500; không đồng nhất với năng lực TOEIC hay placement FG03. | `src/specs/004-fg04-lessons-validation/spec.md` mô tả 10 dải tích lũy. Điều kiện full mock ≥650 trong story §5.1 là đề xuất cho hành trình/chứng chỉ, chưa dùng làm điều kiện của trường cấp độ theo EXP trong API này. |
| Giữ kết quả lịch sử và độ chính xác trên tất cả các lượt đã chấm, kể cả lượt không thưởng. | `src/server/modules/lessons/persistence/postgres/progress.go` đã đọc `partResults`. Skill lấy tổng số đúng chia tổng số câu của các Part cùng kỹ năng; lấy trung bình các tỷ lệ Part sẽ làm sai trọng số. |
| Khóa duy nhất trong DB và cùng transaction với submit. | `attempts/submit.go` và `postgres/store.go` đã xử lý replay và khóa lượt. Khóa một lượt không chặn hai lượt khác nhau cùng nhận thưởng cho một lesson; kiểm tra trước rồi cộng ngoài transaction không đủ. |
| Backfill các lesson hoàn thành trước FG05 bằng cùng chính sách. | Không backfill sẽ tạo lịch sử hoàn thành nhưng EXP bằng 0 cho người học cũ. Lưu số điểm đã cấp để thay đổi chính sách sau này không tự đổi thưởng cũ. |

## Approved v1: tiered lesson completion EXP

| Lesson tier | Award | Example |
| --- | ---: | --- |
| Introductory | 10 EXP | Short lesson introducing a question format or skill |
| Standard | 20 EXP | Regular lesson practicing a skill across several questions |
| Advanced | 30 EXP | Longer or more demanding lesson using multiple passages or question groups |

Assign a tier to each lesson explicitly. TOEIC Part does not determine the tier, and a learner's
score does not change the completion award. Award once per learner and
lesson, including a zero score; replays, new attempts on the same lesson, and diagnostics do
not produce another completion award. Use the reward for the lesson version pinned to the
attempt, and keep the amount already awarded if the lesson is edited later.

For pre-FG05 completions, backfill 10 EXP per learner and lesson because the original content
versions did not record a reward tier. Attribute it to the earliest eligible result, using the
existing timestamp and ID tie-breaker. This would avoid assigning today's tier to a historical
attempt. An in-progress attempt created before FG05 also receives 10 EXP if it earns an award.
At 10/20/30 EXP, lessons alone take 250–750 unique completions to reach 7,500 EXP;
check the catalog size before treating level 10 as reachable from lessons alone.

## Extension decisions (proposed policy `study-v1`)

| Decision | Rationale | Alternative considered |
| --- | --- | --- |
| Give a saved-question milestone between questions; award spendable/profile EXP only on first lesson completion. | `attempts/save.go` allows replacing an answer. The milestone counts distinct saved question IDs, including after reload. It cannot reveal correctness. After submit, use stored item feedback and ledger amount. | Grading on each save would disclose keys through retries. Paying EXP per click would change the approved economy. |
| Display progress at three scales: player level, Listening/Reading totals and seven Part chips. | `ProfilePage.tsx` already renders chips and diagnostic skill rows. `world/sectors.ts` maps Optic Scan, Reflex Reply, Crosstalk Decoder and Signal Filter to Listening; Syntax Patch, Gap Filler and Deep Read to Reading. | Treating sentence completion as Writing or a diagnostic stage as player rank would imply a measurement we do not have. |
| Use daily minutes to limit the number of options, latest placement to identify weak skills, and recent practice to identify specific weak Parts. | `profile/onboarding.go` exposes goals and latest submitted placement. The cumulative summary mixes lesson and diagnostic counts; a separate lesson-only window avoids counting placement twice. | No catalog durations, target-score bands or motivation tags exist. Do not promise an activity fits the time budget or predicts an exam score. No external AI needed. |

### Deterministic selection

1. From all learner-startable published lessons with valid FG04 manifests, take one candidate per lesson ID. Exclude archived/unavailable content even if previously attempted. Determine action: `resume` if the owner has an active attempt (use the existing summary selection), else `start` if never submitted, else `review` (new attempt).
2. Take the owner's latest 10 submitted **lesson** results ordered by `(submitted_at DESC, id DESC)`. Sum correct and total counts by Part; include unanswered in total. Retries on distinct attempts count, and results remain evidence after the source lesson is archived. Zero denominator means unknown. Read weak skills from the latest submitted diagnostic independently; skipped/missing placement means no such signal unless a submitted result exists.
3. Sort first by action (`resume`, `start`, `review`), then by Part priority: (a) observed ratio strictly below 60%, (b) unobserved Part in a placement weak skill, (c) other unobserved Part, (d) observed ratio at least 60%. Within (a) or (d), lower exact ratio first (cross-multiply counts). Remaining ties: Part number ascending, then lesson UUID ascending. Practice therefore supersedes broad placement for a measured Part. Do not label unknown as weak.
4. Return the first **1** option for `dailyStudyMinutes < 15` or no goals, **2** for 15–29, **3** for 30 or more, bounded by available candidates. These are choices, not a daily quota. Target score/date/motivation remain profile context; they do not imply content difficulty. Recompute on read after committed changes. No eligible lessons means an empty successful list, not a fabricated activity.
