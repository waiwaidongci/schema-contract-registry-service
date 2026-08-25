CREATE TABLE IF NOT EXISTS namespaces (id text PRIMARY KEY, name text NOT NULL UNIQUE, description text NOT NULL DEFAULT '', created_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS schemas (id text PRIMARY KEY, namespace_name text NOT NULL REFERENCES namespaces(name), name text NOT NULL, schema_type text NOT NULL, compatibility text NOT NULL, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL, UNIQUE(namespace_name,name));
CREATE TABLE IF NOT EXISTS schema_versions (id text PRIMARY KEY, schema_id text NOT NULL REFERENCES schemas(id), version integer NOT NULL, definition jsonb NOT NULL, status text NOT NULL, created_at timestamptz NOT NULL, published_at timestamptz, UNIQUE(schema_id,version));
CREATE TABLE IF NOT EXISTS schema_references (version_id text NOT NULL REFERENCES schema_versions(id), namespace_name text NOT NULL, schema_name text NOT NULL, version integer NOT NULL, PRIMARY KEY(version_id,namespace_name,schema_name,version));
CREATE INDEX IF NOT EXISTS idx_schema_versions_status ON schema_versions(status);
CREATE INDEX IF NOT EXISTS idx_schema_versions_schema ON schema_versions(schema_id,version);
