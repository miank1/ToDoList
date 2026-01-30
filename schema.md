# Todo Data Model and Database Schema

## Data Model

The `Todo` entity represents a todo item with the following fields:

- **ID**: Unique identifier (uint, primary key, auto-increment).
- **Title**: The title of the todo (string, not null).
- **Description**: Optional description (string).
- **Completed**: Boolean indicating completion status (bool, indexed for efficient queries).
- **CreatedAt**: Timestamp for creation (automatically managed by GORM).
- **UpdatedAt**: Timestamp for last update (automatically managed by GORM).

## Database Schema (SQLite)

Using GORM for ORM, the schema is auto-migrated. The equivalent SQL table structure is:

```sql
CREATE TABLE todos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Index on completed for fast filtering (e.g., get completed/incomplete todos)
CREATE INDEX idx_todos_completed ON todos(completed);
```

### Indexes
- **Primary Key Index**: Automatically created on `id` for fast lookups by ID.
- **Index on `completed`**: Allows efficient querying of todos by completion status (e.g., `WHERE completed = true`).

## Implementation Notes
- The schema uses SQLite for simplicity and portability.
- GORM handles migrations automatically via `db.AutoMigrate(&Todo{})`.
- Additional indexes can be added if needed (e.g., on `title` for search functionality).