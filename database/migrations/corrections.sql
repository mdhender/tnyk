CREATE TABLE turn_runs (
    id INTEGER PRIMARY KEY,
    turn_no INTEGER NOT NULL REFERENCES turns,
    started_by INTEGER REFERENCES users,
    started_at DATETIME NOT NULL,
    completed_at DATETIME NOT NULL,
    discarded_by INTEGER REFERENCES users,
    discarded_at DATETIME
);
ALTER TABLE turns ADD COLUMN current_run_id INTEGER REFERENCES turn_runs;
ALTER TABLE turns ADD COLUMN stale INTEGER NOT NULL DEFAULT 0;
INSERT INTO turn_runs (turn_no, started_at, completed_at)
SELECT turn_no, run_at, run_at FROM turns WHERE run_at IS NOT NULL;
UPDATE turns SET current_run_id = (SELECT id FROM turn_runs WHERE turn_no = turns.turn_no)
WHERE run_at IS NOT NULL;

CREATE TABLE corrections (
    id INTEGER PRIMARY KEY,
    turn_no INTEGER NOT NULL REFERENCES turns,
    operation TEXT NOT NULL CHECK (operation IN ('insert','update','adjust','delete')),
    table_name TEXT NOT NULL CHECK (table_name IN ('unit_states','unit_skills','place_states','entity_attitudes')),
    keys TEXT NOT NULL CHECK (json_type(keys) = 'object'),
    data TEXT CHECK (json_type(data) = 'object'),
    expected TEXT CHECK (json_type(expected) = 'object'),
    reason TEXT NOT NULL CHECK (length(trim(reason)) > 0),
    created_by INTEGER NOT NULL REFERENCES users,
    created_at DATETIME NOT NULL,
    voided_by INTEGER REFERENCES users,
    voided_at DATETIME,
    void_reason TEXT,
    CHECK ((operation = 'delete') = (data IS NULL)),
    CHECK ((voided_at IS NULL) = (voided_by IS NULL) AND (voided_at IS NULL) = (void_reason IS NULL))
);
CREATE INDEX corrections_by_turn ON corrections(turn_no, id);
CREATE TABLE correction_applications (
    run_id INTEGER NOT NULL REFERENCES turn_runs,
    correction_id INTEGER NOT NULL REFERENCES corrections,
    effective_seq INTEGER NOT NULL CHECK (effective_seq > 0),
    applied_at DATETIME NOT NULL,
    before_data TEXT,
    after_data TEXT,
    PRIMARY KEY (run_id, correction_id)
) WITHOUT ROWID;

ALTER TABLE unit_states RENAME TO old_units;
CREATE TABLE unit_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    species INTEGER NOT NULL, count INTEGER NOT NULL, armor INTEGER NOT NULL,
    silver INTEGER NOT NULL, morale INTEGER NOT NULL, wounds INTEGER NOT NULL,
    captive_of INTEGER NOT NULL, is_player INTEGER NOT NULL, is_mercenary INTEGER NOT NULL,
    mercenary_salary INTEGER NOT NULL, contract_lunes INTEGER NOT NULL,
    is_illusion INTEGER NOT NULL, is_dead INTEGER NOT NULL,
    effective_seq INTEGER NOT NULL DEFAULT 0 CHECK (effective_seq >= 0),
    PRIMARY KEY(entity_id, turn_no, effective_seq)
) WITHOUT ROWID;
INSERT INTO unit_states SELECT *, 0 FROM old_units;
DROP TABLE old_units;

ALTER TABLE place_states RENAME TO old_places;
CREATE TABLE place_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    terrain INTEGER NOT NULL, population INTEGER NOT NULL, walls INTEGER NOT NULL,
    damage INTEGER NOT NULL, peasant_silver INTEGER NOT NULL,
    effective_seq INTEGER NOT NULL DEFAULT 0 CHECK (effective_seq >= 0),
    PRIMARY KEY(entity_id, turn_no, effective_seq)
) WITHOUT ROWID;
INSERT INTO place_states SELECT *, 0 FROM old_places;
DROP TABLE old_places;

ALTER TABLE unit_skills RENAME TO old_skills;
CREATE TABLE unit_skills (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    skill_id INTEGER NOT NULL, turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    level INTEGER NOT NULL,
    effective_seq INTEGER NOT NULL DEFAULT 0 CHECK (effective_seq >= 0),
    PRIMARY KEY(entity_id, skill_id, turn_no, effective_seq)
) WITHOUT ROWID;
INSERT INTO unit_skills SELECT *, 0 FROM old_skills;
DROP TABLE old_skills;

ALTER TABLE entity_attitudes RENAME TO old_attitudes;
CREATE TABLE entity_attitudes (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    target_id INTEGER NOT NULL, turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    attitude INTEGER NOT NULL,
    effective_seq INTEGER NOT NULL DEFAULT 0 CHECK (effective_seq >= 0),
    PRIMARY KEY(entity_id, target_id, turn_no, effective_seq)
) WITHOUT ROWID;
INSERT INTO entity_attitudes SELECT *, 0 FROM old_attitudes;
DROP TABLE old_attitudes;
