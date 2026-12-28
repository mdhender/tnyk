CREATE TABLE turns (
    turn_no INTEGER PRIMARY KEY CHECK (turn_no >= 0),
    run_at DATETIME,
    released_at DATETIME,
    CHECK (released_at IS NULL OR run_at IS NOT NULL)
);
CREATE UNIQUE INDEX one_open_turn ON turns ((1)) WHERE released_at IS NULL;

CREATE TABLE game_settings (
    turn_no INTEGER PRIMARY KEY REFERENCES turns ON DELETE CASCADE,
    rng_seed INTEGER NOT NULL,
    capital_id INTEGER NOT NULL,
    next_entity_id INTEGER NOT NULL
) WITHOUT ROWID;

CREATE TABLE entities (
    id INTEGER PRIMARY KEY,
    kind TEXT NOT NULL,
    created_turn INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE
);

CREATE TABLE entity_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    name TEXT NOT NULL,
    location INTEGER NOT NULL,
    lord INTEGER NOT NULL,
    loyalty INTEGER NOT NULL,
    default_attitude INTEGER NOT NULL,
    garrison INTEGER NOT NULL,
    stack_parent INTEGER NOT NULL,
    is_active INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE entity_attitudes (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    target_id INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    attitude INTEGER NOT NULL,
    PRIMARY KEY (entity_id, target_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE unit_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    species INTEGER NOT NULL,
    count INTEGER NOT NULL,
    armor INTEGER NOT NULL,
    silver INTEGER NOT NULL,
    morale INTEGER NOT NULL,
    wounds INTEGER NOT NULL,
    captive_of INTEGER NOT NULL,
    is_player INTEGER NOT NULL,
    is_mercenary INTEGER NOT NULL,
    mercenary_salary INTEGER NOT NULL,
    contract_lunes INTEGER NOT NULL,
    is_illusion INTEGER NOT NULL,
    is_dead INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE unit_skills (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    skill_id INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    level INTEGER NOT NULL,
    PRIMARY KEY (entity_id, skill_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE place_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    terrain INTEGER NOT NULL,
    population INTEGER NOT NULL,
    walls INTEGER NOT NULL,
    damage INTEGER NOT NULL,
    peasant_silver INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE place_exits (
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    direction INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    position INTEGER NOT NULL,
    name TEXT NOT NULL,
    terrain INTEGER NOT NULL,
    dest_id INTEGER NOT NULL,
    is_sublocation INTEGER NOT NULL,
    base_days INTEGER NOT NULL,
    is_active INTEGER NOT NULL,
    PRIMARY KEY (place_id, direction, turn_no)
) WITHOUT ROWID;

CREATE TABLE market_entries (
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    position INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    commodity_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    side TEXT NOT NULL,
    price INTEGER NOT NULL,
    start_day INTEGER NOT NULL,
    end_day INTEGER NOT NULL,
    is_active INTEGER NOT NULL,
    PRIMARY KEY (place_id, position, turn_no)
) WITHOUT ROWID;

CREATE TABLE vehicle_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    travel_days INTEGER NOT NULL,
    capacity INTEGER NOT NULL,
    silver INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE thing_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    commodity_id INTEGER NOT NULL,
    count INTEGER NOT NULL,
    travel_days INTEGER NOT NULL,
    portable INTEGER NOT NULL,
    silver INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE event_states (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    remaining_lunes INTEGER NOT NULL,
    target_id INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE visited_places (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    PRIMARY KEY (entity_id, place_id, turn_no),
    UNIQUE (entity_id, place_id)
) WITHOUT ROWID;

CREATE TABLE order_queue (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    position INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    command INTEGER,
    verb TEXT NOT NULL,
    p0 INTEGER NOT NULL, p1 INTEGER NOT NULL, p2 INTEGER NOT NULL, p3 INTEGER NOT NULL,
    raw TEXT NOT NULL,
    PRIMARY KEY (entity_id, position, turn_no)
) WITHOUT ROWID;

CREATE TABLE active_orders (
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    command INTEGER,
    verb TEXT NOT NULL,
    p0 INTEGER NOT NULL, p1 INTEGER NOT NULL, p2 INTEGER NOT NULL, p3 INTEGER NOT NULL,
    raw TEXT NOT NULL,
    remaining_days INTEGER NOT NULL,
    total_days INTEGER NOT NULL,
    started_turn INTEGER NOT NULL,
    started_day INTEGER NOT NULL,
    PRIMARY KEY (entity_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE player_accounts (
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    user_id INTEGER REFERENCES users,
    PRIMARY KEY (player_id, turn_no)
) WITHOUT ROWID;

CREATE TABLE order_files (
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    orders TEXT NOT NULL,
    submitted_by INTEGER NOT NULL REFERENCES users,
    submitted_at DATETIME NOT NULL,
    PRIMARY KEY (turn_no, player_id)
) WITHOUT ROWID;

CREATE TABLE character_designs (
    id INTEGER PRIMARY KEY,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users,
    entity_id INTEGER,
    name TEXT NOT NULL,
    armor INTEGER NOT NULL,
    attitude INTEGER NOT NULL,
    start_location TEXT NOT NULL,
    location_id INTEGER,
    description TEXT NOT NULL,
    rumors TEXT NOT NULL
);

CREATE TABLE character_design_skills (
    design_id INTEGER NOT NULL REFERENCES character_designs ON DELETE CASCADE,
    skill_id INTEGER NOT NULL,
    level INTEGER NOT NULL,
    PRIMARY KEY (design_id, skill_id)
) WITHOUT ROWID;

CREATE TABLE place_sightings (
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    observer_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    name TEXT NOT NULL,
    terrain INTEGER NOT NULL,
    population INTEGER NOT NULL,
    walls INTEGER NOT NULL,
    damage INTEGER NOT NULL,
    lord INTEGER NOT NULL,
    PRIMARY KEY (player_id, place_id, turn_no, observer_id)
) WITHOUT ROWID;

CREATE TABLE exit_sightings (
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    direction INTEGER NOT NULL,
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    name TEXT NOT NULL,
    terrain INTEGER NOT NULL,
    dest_id INTEGER NOT NULL,
    dest_name TEXT NOT NULL,
    travel_days INTEGER,
    PRIMARY KEY (player_id, place_id, direction, turn_no)
) WITHOUT ROWID;

CREATE TABLE occupant_sightings (
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    observer_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    place_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    count INTEGER,
    species INTEGER,
    armor INTEGER,
    colors_visible INTEGER NOT NULL,
    lord INTEGER,
    stack_parent INTEGER,
    PRIMARY KEY (turn_no, player_id, observer_id, place_id, entity_id)
) WITHOUT ROWID;

CREATE TABLE report_lines (
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    player_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    entity_id INTEGER NOT NULL REFERENCES entities ON DELETE CASCADE,
    seq INTEGER NOT NULL,
    day INTEGER NOT NULL,
    text TEXT NOT NULL,
    PRIMARY KEY (turn_no, player_id, entity_id, seq)
) WITHOUT ROWID;

CREATE TABLE engine_log_lines (
    turn_no INTEGER NOT NULL REFERENCES turns ON DELETE CASCADE,
    seq INTEGER NOT NULL,
    text TEXT NOT NULL,
    PRIMARY KEY (turn_no, seq)
) WITHOUT ROWID;
