DROP TABLE IF EXISTS tasks;


CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO tasks (title, description, completed) VALUES
('Изучить GO', 'Пройти базовый курс', 'true'),
('Написать REST API', 'Понять написанное', 'false'),
('Зарелизить приложение', 'Развернуть приложение', 'false');
