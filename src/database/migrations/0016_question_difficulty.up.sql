-- Fits the ETS 2024 FullTest-Grade exports (Tests 1-10): every question carries an automatic
-- difficulty estimate on a 1-6 scale and its exam question number, which Part 6 passages use as the
-- blank marker _______[n]. All new columns are nullable, so existing question INSERTs are unchanged.
-- The FG04 manifest keeps its own 1-10 learner level; this is the source-side difficulty for search
-- and assessment selection.

CREATE TABLE question_difficulty_levels (
    level          smallint PRIMARY KEY CHECK (level BETWEEN 1 AND 6),
    label_vi       varchar(100) NOT NULL CHECK (btrim(label_vi) <> ''),
    description_vi varchar(500) NOT NULL CHECK (btrim(description_vi) <> '')
);

-- Scale as defined by the export's study_guidance.difficulty_scale (identical in all ten tests).
INSERT INTO question_difficulty_levels (level, label_vi, description_vi) VALUES
    (1, 'Rất dễ', 'Kiến thức cơ bản, thông tin trực tiếp.'),
    (2, 'Dễ', 'Từ vựng hoặc cấu trúc quen thuộc, ít gây nhiễu.'),
    (3, 'Trung bình', 'Cần hiểu ngữ cảnh hoặc nhận biết cách diễn đạt lại.'),
    (4, 'Khá khó', 'Có yếu tố gây nhiễu hoặc cần kết hợp thông tin.'),
    (5, 'Khó', 'Cần suy luận, phân biệt sắc thái hoặc xử lý nhiều dữ kiện.'),
    (6, 'Rất khó', 'Kết hợp nhiều yếu tố khó, dễ nhầm lẫn hoặc tốn thời gian.');

ALTER TABLE questions
    ADD COLUMN source_number smallint CHECK (source_number BETWEEN 1 AND 200),
    ADD COLUMN difficulty_level smallint REFERENCES question_difficulty_levels (level) ON DELETE RESTRICT,
    ADD COLUMN difficulty_status text CHECK (difficulty_status IN ('automatic_estimate', 'reviewed')),
    -- A level always says whether it is an automatic estimate or a reviewed classification.
    ADD CONSTRAINT questions_difficulty_status_pair CHECK ((difficulty_level IS NULL) = (difficulty_status IS NULL)),
    -- One exam question number per lesson, so a Part 6 marker _______[n] resolves to one question.
    ADD CONSTRAINT questions_lesson_source_number_key UNIQUE (lesson_id, source_number);

CREATE INDEX questions_difficulty_idx ON questions (difficulty_level) WHERE difficulty_level IS NOT NULL;

-- Columns may only be appended to a view with CREATE OR REPLACE.
CREATE OR REPLACE VIEW question_classification AS
SELECT q.id AS question_id, q.lesson_id, l.toeic_part, l.skill, q.difficulty_level, q.difficulty_status
FROM questions q
JOIN lessons l ON l.id = q.lesson_id;
