-- +goose Up
CREATE TABLE project_stages (
    code text PRIMARY KEY,
    name text NOT NULL,
    position smallint NOT NULL UNIQUE
);

INSERT INTO project_stages (code, name, position) VALUES
    ('idea', 'Идея', 1),
    ('validation', 'Проверка гипотез', 2),
    ('prototype', 'Прототип', 3),
    ('pilot', 'Пилот', 4),
    ('scaling', 'Масштабирование', 5);

-- +goose Down
DROP TABLE project_stages;
