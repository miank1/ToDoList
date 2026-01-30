# Todo List REST API

This is a simple REST API for managing a Todo List, implemented in Golang using the Gin framework.

## Functional Requirements

1. **Create Todo**: Allow users to create a new todo item with a title and description. The API should generate a unique ID for each todo.
2. **Read Todos**: Allow users to retrieve all todo items or a specific todo by ID.
3. **Update Todo**: Allow users to update an existing todo's title, description, and completion status.
4. **Delete Todo**: Allow users to delete a todo by ID.
5. **Mark as Completed**: Support marking a todo as completed or not via the update endpoint.

## Non-Functional Requirements

1. **Performance**: Response times should be under 100ms for typical operations.
2. **Data Format**: API should accept and return JSON.
3. **Concurrency**: Handle concurrent requests safely using mutexes for in-memory storage.
4. **Error Handling**: Provide appropriate HTTP status codes and error messages for invalid requests or not found resources.
5. **Portability**: The API should run on standard Go environments.

## API Endpoints

### 1. Create Todo
- **Method**: `POST`
- **URL**: `/todos`
- **Description**: Creates a new todo item.
- **Request Body**:
  ```json
  {
    "title": "string",
    "description": "string",
    "completed": false
  }
  ```
  - `title` (required): The title of the todo.
  - `description` (optional): Description of the todo.
  - `completed` (optional): Boolean indicating if the todo is completed. Defaults to `false`.
- **Response Body** (Success):
  ```json
  {
    "id": 1,
    "title": "Buy groceries",
    "description": "Milk, bread, eggs",
    "completed": false
  }
  ```
- **Status Codes**:
  - `201 Created`: Todo created successfully.
  - `400 Bad Request`: Invalid JSON or missing required fields (e.g., title).

### 2. Get All Todos
- **Method**: `GET`
- **URL**: `/todos`
- **Description**: Retrieves a list of todo items with optional filtering and pagination.
- **Query Parameters**:
  - `completed` (optional): Filter by completion status (`true` or `false`).
  - `limit` (optional): Number of items to return (default: 10, max: 100).
  - `offset` (optional): Number of items to skip (default: 0).
- **Request Body**: None
- **Response Body** (Success):
  ```json
  [
    {
      "id": 1,
      "title": "Buy groceries",
      "description": "Milk, bread, eggs",
      "completed": false
    },
    {
      "id": 2,
      "title": "Walk the dog",
      "description": "",
      "completed": true
    }
  ]
  ```
- **Status Codes**:
  - `200 OK`: Todos retrieved successfully.
  - `400 Bad Request`: Invalid query parameters.

### 3. Get Todo by ID
- **Method**: `GET`
- **URL**: `/todos/:id`
- **Description**: Retrieves a specific todo by its ID.
- **Request Body**: None
- **Response Body** (Success):
  ```json
  {
    "id": 1,
    "title": "Buy groceries",
    "description": "Milk, bread, eggs",
    "completed": false
  }
  ```
- **Status Codes**:
  - `200 OK`: Todo retrieved successfully.
  - `400 Bad Request`: Invalid ID format (non-integer).
  - `404 Not Found`: Todo with the given ID does not exist.

### 4. Update Todo
- **Method**: `PUT`
- **URL**: `/todos/:id`
- **Description**: Updates an existing todo by ID.
- **Request Body**:
  ```json
  {
    "title": "string",
    "description": "string",
    "completed": false
  }
  ```
  - All fields are optional; only provided fields will be updated.
- **Response Body** (Success):
  ```json
  {
    "id": 1,
    "title": "Updated title",
    "description": "Updated description",
    "completed": true
  }
  ```
- **Status Codes**:
  - `200 OK`: Todo updated successfully.
  - `400 Bad Request`: Invalid ID or JSON.
  - `404 Not Found`: Todo with the given ID does not exist.

### 5. Delete Todo
- **Method**: `DELETE`
- **URL**: `/todos/:id`
- **Description**: Deletes a todo by ID.
- **Request Body**: None
- **Response Body** (Success):
  ```json
  {
    "message": "Todo deleted"
  }
  ```
- **Status Codes**:
  - `200 OK`: Todo deleted successfully.
  - `400 Bad Request`: Invalid ID format.
  - `404 Not Found`: Todo with the given ID does not exist.

## Project Structure

This project follows an idiomatic Go structure with clear layering:

- `cmd/todolist/`: Main application entry point.
- `internal/todo/`: Todo domain logic, including models, handlers, service, and repository.
- `internal/database/`: Database connection and migration utilities.

## Configuration

The application supports the following environment variables:

- `PORT`: Server port (default: 8080)
- `DATABASE_URL`: Database file path (default: todos.db)

## Running the API

1. Ensure Go is installed (version 1.21+).
2. Install dependencies: `go mod tidy`
3. Set environment variables if needed: `export PORT=3000`
4. Run: `go run cmd/todolist/main.go`
5. The API will start on the specified port.
6. To stop gracefully, send SIGINT (Ctrl+C) or SIGTERM.

## Logging

The application uses structured logging via Gin's built-in logger for HTTP requests and standard log package for application events.

## Example Usage

### Create a Todo
```
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy groceries", "description": "Milk, bread, eggs"}'
```

### Get All Todos
```
curl http://localhost:8080/todos
```

### Get Completed Todos with Pagination
```
curl "http://localhost:8080/todos?completed=true&limit=5&offset=0"
```

### Get a Specific Todo
```
curl http://localhost:8080/todos/1
```

### Update a Todo
```
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy groceries and fruits", "completed": true}'
```

### Delete a Todo
```
curl -X DELETE http://localhost:8080/todos/1
```

## Design

### Architecture
The API follows a clean architecture with clear separation of concerns using layered design:

- **Presentation Layer (Handlers)**: Handles HTTP requests/responses, JSON serialization, and status codes using Gin framework.
- **Business Logic Layer (Service)**: Contains validation, business rules, and orchestrates data access.
- **Data Access Layer (Repository)**: Abstracts database operations using `database/sql` for portability and control.
- **Infrastructure Layer (Database)**: Manages database connections and schema migrations.

This structure promotes testability, maintainability, and scalability. Dependencies flow inward, with interfaces used for decoupling.

### Technologies
- **Language**: Go 1.21 for concurrency, performance, and simplicity.
- **Web Framework**: Gin for fast HTTP routing and middleware.
- **Database**: SQLite with `database/sql` for lightweight, file-based storage.
- **ORM**: None; raw SQL for fine-grained control and minimal dependencies.

### Key Patterns
- **Dependency Injection**: Services and repositories are injected into handlers.
- **Error Handling**: Centralized in service layer with user-friendly messages.
- **Configuration**: Environment variables for flexibility.

## Tradeoffs

### Database Choice
- **SQLite**: Simple, zero-configuration, and portable. Ideal for demos/prototypes but not suitable for high-concurrency or distributed systems.
- **Tradeoff**: No built-in replication or advanced features; switching to PostgreSQL/MySQL would require minimal code changes due to `database/sql` abstraction.

### In-Memory Storage Alternative
- Initially used maps with mutexes for simplicity, but replaced with database for persistence.
- **Tradeoff**: Database adds overhead but enables data durability; in-memory could be faster for small datasets.

### Validation and Business Rules
- Custom validation in service layer avoids heavy libraries.
- **Tradeoff**: Manual implementation vs. using libraries like `go-playground/validator` for complex schemas.

### Pagination and Filtering
- Implemented in repository with SQL building.
- **Tradeoff**: Efficient for small datasets; for large ones, consider full-text search or indexing on more fields.

### Graceful Shutdown
- Uses Go's signal handling and context timeouts.
- **Tradeoff**: Adds complexity but ensures clean resource cleanup; overkill for simple apps.

### Logging
- Basic logging with `log` package and Gin middleware.
- **Tradeoff**: Sufficient for development; production might need structured logging (e.g., Zap) or log aggregation.

## Future Improvements

### Security
- Add authentication/authorization (e.g., JWT tokens).
- Implement rate limiting and CORS middleware.
- Sanitize inputs to prevent injection attacks.

### Performance
- Add caching (e.g., Redis) for frequent queries.
- Optimize database queries with indexes on search fields.
- Implement connection pooling for better concurrency.

### Scalability
- Migrate to a scalable database (e.g., PostgreSQL).
- Add horizontal scaling with load balancers.
- Implement background jobs for heavy operations.

### Features
- Add categories/tags for todos.
- Support bulk operations (e.g., delete multiple).
- Implement search with full-text indexing.
- Add versioning for API backward compatibility.

### Testing
- Write unit tests for services and repositories.
- Add integration tests with test database.
- Implement end-to-end tests with tools like Postman or Go's testing framework.

### Deployment
- Containerize with Docker.
- Add CI/CD pipelines (e.g., GitHub Actions).
- Deploy to cloud platforms (e.g., Heroku, AWS).
- Add health checks and metrics (e.g., Prometheus).

### Code Quality
- Add linting and formatting (e.g., golangci-lint).
- Implement code coverage reports.
- Refactor for better error handling and concurrency safety.

These improvements would evolve the API from a simple prototype to a production-ready service.