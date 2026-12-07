ALTER TABLE class_subjects
ADD COLUMN teacher_id TEXT
REFERENCES teachers(id)
ON DELETE SET NULL;

CREATE INDEX idx_class_subjects_teacher_id
ON class_subjects(teacher_id);