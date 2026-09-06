// NOTE on module name: the Shared Keywords, Variables & Contracts
// Reference (section 11) specifies "module medapati-cloud" so every
// service can `import "medapati-cloud/pkg/events"`. This repo is
// checked out as a standalone, single-service repository (its own
// go.mod, own Dockerfile, own CI) rather than a subdirectory of one
// monorepo module, so it cannot literally share that module path
// without also vendoring pkg/events (owned by Core, not provided to
// this squad) or colliding with the other squads' own go.mod files
// if/when they're joined via go.work. Left as "workflow-service"
// here; renaming to "medapati-cloud" only makes sense once this
// repo is actually merged into the real monorepo alongside pkg/events.
module workflow-service

go 1.22

require (
	github.com/go-chi/chi/v5 v5.0.12
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.5.5
	github.com/nats-io/nats.go v1.34.1
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20231201235250-de7065d80cb9 // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/klauspost/compress v1.17.2 // indirect
	github.com/nats-io/nkeys v0.4.7 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	golang.org/x/crypto v0.21.0 // indirect
	golang.org/x/sync v0.6.0 // indirect
	golang.org/x/sys v0.18.0 // indirect
	golang.org/x/text v0.14.0 // indirect
)
require github.com/medapati-cloud/medapati-cloud v0.0.0

replace github.com/medapati-cloud/medapati-cloud => ../..
