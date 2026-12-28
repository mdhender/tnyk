DROP TABLE occupant_sightings;
DROP TABLE exit_sightings;
DROP TABLE place_sightings;

CREATE TABLE report_sections (
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    location INTEGER NOT NULL,
    location_name TEXT NOT NULL,
    count INTEGER NOT NULL,
    species INTEGER NOT NULL,
    armor INTEGER NOT NULL,
    silver INTEGER NOT NULL,
    morale INTEGER NOT NULL,
    attitude INTEGER NOT NULL,
    lord INTEGER NOT NULL,
    loyalty INTEGER NOT NULL,
    is_player INTEGER NOT NULL,
    stack_parent INTEGER NOT NULL,
    garrison INTEGER NOT NULL,
    active_verb TEXT NOT NULL,
    remaining_days INTEGER NOT NULL,
    PRIMARY KEY (turn_no, player_id, entity_id)
) WITHOUT ROWID;

CREATE TABLE report_stack_children (
    turn_no INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    entity_id INTEGER NOT NULL,
    child_id INTEGER NOT NULL,
    PRIMARY KEY (turn_no, player_id, entity_id, child_id),
    FOREIGN KEY (turn_no, player_id, entity_id) REFERENCES report_sections ON DELETE CASCADE
) WITHOUT ROWID;

CREATE TABLE place_sightings (
    turn_no INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    observer_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    place_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    terrain INTEGER NOT NULL,
    population INTEGER NOT NULL,
    walls INTEGER NOT NULL,
    damage INTEGER NOT NULL,
    lord INTEGER NOT NULL,
    PRIMARY KEY (turn_no, player_id, observer_id, seq),
    UNIQUE (turn_no, player_id, seq),
    FOREIGN KEY (turn_no, player_id, observer_id, seq) REFERENCES report_lines ON DELETE CASCADE
) WITHOUT ROWID;
CREATE INDEX place_history ON place_sightings(player_id, place_id, turn_no DESC, seq DESC);

CREATE TABLE exit_sightings (
    turn_no INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    observer_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    place_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    direction INTEGER NOT NULL,
    name TEXT NOT NULL,
    terrain INTEGER NOT NULL,
    dest_id INTEGER NOT NULL,
    dest_name TEXT NOT NULL,
    travel_days INTEGER,
    PRIMARY KEY (turn_no, player_id, observer_id, seq, position),
    FOREIGN KEY (turn_no, player_id, observer_id, seq) REFERENCES place_sightings ON DELETE CASCADE
) WITHOUT ROWID;
CREATE INDEX exit_history ON exit_sightings(player_id, place_id, direction, turn_no DESC, seq DESC);

CREATE TABLE market_sightings (
    turn_no INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    observer_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    position INTEGER NOT NULL,
    commodity_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    side TEXT NOT NULL,
    price INTEGER NOT NULL,
    start_day INTEGER NOT NULL,
    end_day INTEGER NOT NULL,
    PRIMARY KEY (turn_no, player_id, observer_id, seq, position),
    FOREIGN KEY (turn_no, player_id, observer_id, seq) REFERENCES place_sightings ON DELETE CASCADE
) WITHOUT ROWID;

CREATE TABLE occupant_sightings (
    turn_no INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    observer_id INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    place_id INTEGER NOT NULL,
    entity_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    count INTEGER NOT NULL,
    species INTEGER NOT NULL,
    armor INTEGER NOT NULL,
    colors_visible INTEGER NOT NULL,
    lord INTEGER CHECK (colors_visible OR lord IS NULL),
    stack_parent INTEGER NOT NULL,
    PRIMARY KEY (turn_no, player_id, observer_id, seq, entity_id),
    FOREIGN KEY (turn_no, player_id, observer_id, seq) REFERENCES place_sightings ON DELETE CASCADE
) WITHOUT ROWID;
