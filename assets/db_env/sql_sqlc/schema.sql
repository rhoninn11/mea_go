

CREATE TYPE TASK_STATUS
    AS ENUM (
        'none',
        'taken',
        'failed',
        'succes'
        );

CREATE TABLE tasks (
    id          SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    state       TASK_STATUS NOT NULL DEFAULT 'none',
    error       TEXT DEFAULT NULL,
    worker      Text DEFAULT NULL   
);
