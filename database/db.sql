CREATE TABLE sqlite_sequence(name,seq);

CREATE TABLE IF NOT EXISTS "categories" (
    "id_category" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "content" text NOT NULL
);

CREATE TABLE IF NOT EXISTS "users" (
    "id_user" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "email" text NOT NULL,
    "password" text NOT NULL,
    "username" char(60) NOT NULL
);

CREATE TABLE IF NOT EXISTS "sessions" (
"token" text PRIMARY KEY NOT NULL,
"username" text NOT NULL, 
"expiry" timestamp NOT NULL
);

CREATE TABLE IF NOT EXISTS "post_categories" (
    "uuid_post_categories" text NOT NULL,
    "id_category" integer NOT NULL,
    FOREIGN KEY (uuid_post_categories) REFERENCES "posts" (uuid_post_categories),
    FOREIGN KEY (id_category) REFERENCES "categories" (id_category),
    PRIMARY KEY("uuid_post_categories", "id_category")
);

CREATE TABLE IF NOT EXISTS "comments" (
    "id_comment" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "id_post" integer NOT NULL,
    "id_user" integer NOT NULL,
    "comment_content" text NOT NULL,
    FOREIGN KEY (id_post) REFERENCES "posts" (id_post),
    FOREIGN KEY (id_user) REFERENCES "users" (id_user)
);

CREATE TABLE IF NOT EXISTS "posts" (
    "id_post" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "post_title" text NOT NULL,
    "post_content" text NOT NULL,
    "uuid_post_categories" text NOT NULL,
    "id_user" integer NOT NULL,
    "time" timestamp NOT NULL,
    FOREIGN KEY (uuid_post_categories) REFERENCES "categories" (id_category),
    FOREIGN KEY (id_user) REFERENCES "users" (id_user)
);

CREATE TABLE sqlite_stat1(tbl,idx,stat);

CREATE TABLE IF NOT EXISTS "post_likes" (
    "id_like" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "id_post" integer NOT NULL,
    "id_user" integer NOT NULL,
    "like_type" integer NOT NULL,
    FOREIGN KEY (id_post) REFERENCES "posts" (id_post),
    FOREIGN KEY (id_user) REFERENCES "users" (id_user),
    UNIQUE ("id_post", "id_user")
);

CREATE TABLE IF NOT EXISTS "comment_likes" (
    "id_like_dislike" integer PRIMARY KEY AUTOINCREMENT NOT NULL,
    "id_comment" integer NOT NULL,
    "id_user" integer NOT NULL,
    "like_type" integer NOT NULL,
    FOREIGN KEY (id_comment) REFERENCES "comments" (id_comment),
    FOREIGN KEY (id_user) REFERENCES "users" (id_user),
    UNIQUE ("id_comment", "id_user")
);