# Mô hình dữ liệu và giao dịch

**Nguồn sự thật hiện có:** một `lesson_attempts` chứa owner, loại, `target_id`, phiên bản nội dung, trạng thái và thời gian. Một `attempt_results` cho mỗi lượt đã nộp chứa số câu đúng/tổng và breakdown. Mỗi cặp này với `kind='lesson'`, `status='submitted'` là một bản ghi history; không tạo bảng sao chép kết quả. Lesson được tính hoàn thành khi có ít nhất một bản ghi như vậy.

**Reward configuration:** `lessons.completion_exp` is a trusted content setting restricted to
10, 20 or 30, defaulting to 10. Lesson start reads it with the published lesson manifest and
stores it in the attempt snapshot. Submit never reads the current lesson reward. Attempts
started before FG05 have no snapshotted value and use 10 EXP if eligible.

**Bảng mới `lesson_exp_awards`:** `owner_id uuid`, `lesson_id uuid`, `attempt_id uuid`, `amount integer CHECK (amount > 0)`, `policy_version text NOT NULL`. Ba ID và amount đều NOT NULL. PK `(owner_id, lesson_id)`; UNIQUE `attempt_id`; FK `attempt_id` đến `attempt_results.attempt_id`. Ghi bằng `INSERT … SELECT` lấy owner và target từ lesson attempt đã được server chấm, không nhận các ID độc lập từ client. Dùng `ON CONFLICT (owner_id, lesson_id) DO NOTHING`; các lỗi khác phải trả về cho transaction. Không lưu counter trên profile.

**Chuyển trạng thái:** submit giữ khóa attempt đến commit. Cùng transaction ghi kết quả, đánh dấu submitted và cấp thưởng; lượt mới cạnh tranh cùng lesson chỉ có một transaction nhận thưởng. Lượt đã submitted chỉ đọc snapshot cũ. Khi đọc history, left join theo `attempt_id` trả 0 nếu không có award. Tổng EXP là `COALESCE(SUM(amount),0)` theo owner.

**Deployment:** pause lesson starts and submissions, apply the migration and deploy the new
writer before resuming. Backfill awards 10 EXP to the earliest eligible submitted lesson result
ordered by `(submitted_at,id)` for each `(owner_id,target_id)`. The index orders history by
`(owner_id,submitted_at DESC,id DESC)` for submitted lessons. Down migration drops the index,
award table and lesson reward setting while preserving attempts/results. Back up first; rollback
would otherwise lose recorded award amounts and configured reward tiers.

**Skill:** Listening = Part 1–4, Reading = Part 5–7. Giữ mẫu số, tử số, quy tắc `null` khi không có dữ liệu và làm tròn phần trăm đến hai chữ số như FG04. Số lượt của skill, nếu cần, phải đếm distinct attempt, không cộng số lượt của các Part.

## Extension read models (no new stored balance)

- **Question milestone:** numerator = distinct acknowledged `attempt_answers.question_id` for this attempt; denominator = immutable attempt membership. Pending or failed selections are not acknowledged. A replacement changes the choice, not the numerator. Skipping does not earn a milestone.
- **Reward receipt:** one submitted lesson attempt joined to its owner's award by `attempt_id`. Missing award on a committed result means zero; missing result means no receipt yet. Do not substitute the award won by another attempt on the same lesson.
- **Player level:** use `attempts.LevelForExperience(totalExp)` and its catalog for the display name and next threshold. Inclusive minima for levels 1–10: 0, 200, 500, 1000, 1700, 2500, 3500, 4700, 6000, 7500. Level 10 has no next threshold. EXP can still grow. Level does not modify role, available Parts or placement.
- **Study snapshot:** one owner, optional onboarding row, zero or one latest submitted diagnostic, at most ten submitted lesson results, existing per-lesson active/completed state, and the current eligible catalog. Read in one read-only, repeatable PostgreSQL snapshot (or a single statement). Do not read unsubmitted answers, other owners, diagnostic answer keys or current lesson keys into recommendation responses. Projections are ephemeral: no migration, scheduled refresh, backfill or write when suggestions are displayed. Existing historical results remain eligible by the same ordering as new ones.
