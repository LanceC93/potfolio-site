DROP TABLE IF EXISTS post_softwares;
DROP TABLE IF EXISTS updates;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS softwares;

CREATE TABLE posts (
	id SERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	body TEXT,
	link TEXT,
	reflection TEXT,
	created_at TIMESTAMP DEFAULT now()
);

CREATE TABLE updates (
	id SERIAL PRIMARY KEY,
	post_id INT REFERENCES posts(id),
	body TEXT,
	updated_at TIMESTAMP DEFAULT now()
);

CREATE TABLE softwares (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	icon TEXT NOT NULL
);

CREATE TABLE post_softwares (
	post_id INT REFERENCES posts(id),
	software_id INT REFERENCES softwares(id),
	PRIMARY KEY(post_id, software_id)
);
