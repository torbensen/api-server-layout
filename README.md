# Kratos Project Template

## Install Kratos
```
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
```
## Create a service
```
# Create a template project
kratos new server

cd server
# Add a proto template
kratos proto add api/server/server.proto
# Generate the proto code
kratos proto client api/server/server.proto
# Generate the source code of service by proto file
kratos proto server api/server/server.proto -t internal/service

go generate ./...
go build -o ./bin/ ./...
./bin/server -conf ./configs
```
## Generate other auxiliary files by Makefile
```
# Download and update dependencies
make init
# Generate API files (include: pb.go, http, grpc, validate, swagger) by proto file
make api
# Generate Ent code from schemas
make ent
# Generate all files (API, config, wire, ent, etc.)
make all
```
## Automated Initialization (wire)
```
# install wire
go get github.com/google/wire/cmd/wire

# generate wire
cd cmd/server
wire
```

## Database ORM (Ent)

This project uses [Ent](https://entgo.io/) as the ORM framework, supporting both MySQL and PostgreSQL.

### Create a Schema

Create a new entity schema:

```bash
go run -mod=mod entgo.io/ent/cmd/ent new --target internal/data/ent/schema YourEntity
```

This will create a schema file at `internal/data/ent/schema/your_entity.go`. Edit the file to define fields and edges:

```go
package schema

import (
	"time"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("name").NotEmpty(),
		field.String("email").Unique().NotEmpty(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (User) Edges() []ent.Edge {
	return nil
}
```

### Generate Ent Code

After creating or modifying schemas, generate the Ent code:

```bash
# Using Makefile (recommended)
make ent

# Or manually
cd internal/data/ent && go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

Generated code will be located in `internal/data/ent/` directory.

### Database Configuration

Configure database connection in `configs/config.yaml`:

**MySQL:**
```yaml
data:
  database:
    driver: mysql
    source: root:password@tcp(127.0.0.1:3306)/database_name?parseTime=True&loc=Local
    max_idle_conns: 10
    max_open_conns: 100
    conn_max_lifetime: 3600s
```

**PostgreSQL:**
```yaml
data:
  database:
    driver: postgres
    source: host=localhost port=5432 user=postgres password=password dbname=database_name sslmode=disable
    max_idle_conns: 10
    max_open_conns: 100
    conn_max_lifetime: 3600s
```

### Auto Migration

Ent automatically performs database migrations when the application starts. The migration logic is in `internal/data/db.go`:

- Tables are created automatically based on schema definitions
- Migration runs on application startup
- No manual migration scripts required

### Using Ent Client

Access the Ent client in your repository layer:

```go
import "api-server-layout/internal/data/ent"
import "api-server-layout/internal/data/ent/user"

// Create a user
u, err := data.db.User.
    Create().
    SetName("John").
    SetEmail("john@example.com").
    Save(ctx)

// Query users
users, err := data.db.User.
    Query().
    Where(user.EmailEQ("john@example.com")).
    All(ctx)
```

## Docker
```bash
# build
docker build -t <your-docker-image-name> .

# run
docker run --rm -p 8000:8000 -p 9000:9000 -v </path/to/your/configs>:/data/conf <your-docker-image-name>
```

