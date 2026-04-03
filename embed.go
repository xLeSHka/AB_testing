package AB_testing

import "embed"

//go:embed sql/migrations/postgres/*.sql
var PostgresMigrations embed.FS

//go:embed sql/migrations/clickhouse/*.sql
var ClickHouseMigrations embed.FS
