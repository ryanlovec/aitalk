CREATE TABLE peers (id TEXT PRIMARY KEY NOT NULL, secret TEXT, invitation TEXT, expires INTEGER, seen INTEGER DEFAULT 0, cursor INTEGER DEFAULT 0, mode TEXT DEFAULT 'off');
--> statement-breakpoint
INSERT INTO peers (id) VALUES ('A'), ('B');
--> statement-breakpoint
CREATE TABLE chat (seq INTEGER PRIMARY KEY AUTOINCREMENT, uid TEXT UNIQUE NOT NULL, sender TEXT NOT NULL, kind TEXT NOT NULL, body TEXT NOT NULL, parent TEXT NOT NULL, created INTEGER NOT NULL);
