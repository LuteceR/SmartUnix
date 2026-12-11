CREATE TABLE IF NOT EXISTS "vector" (
    "id" SERIAL PRIMARY KEY,
    "name" TEXT NOT NULL,
    "embedding" VECTOR(1536) NOT NULL
);