package database

import (
	"testing"
	"testing/fstest"
)

// A Harbor database that ran the early 0160_source_flaresolverr step gets
// HolyArrs's own 160 onward when it opens, and the old column goes.
func TestHarborRetiredMigration(t *testing.T) {
	dir := t.TempDir()
	early := upTo(t, 159).(fstest.MapFS)
	early["0160_source_flaresolverr.sql"] = &fstest.MapFile{Data: []byte(`ALTER TABLE sources ADD COLUMN flaresolverr_url TEXT NOT NULL DEFAULT '';`)}
	old, err := Open(dir, Options{MainMigrations: early})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.main.db.Exec(`INSERT INTO sources(id,created_at,created_by,updated_at,updated_by,name,protocol,format,url,flaresolverr_url) VALUES(3,'a','{}','b','{}','Site','torrent','torznab','http://site','http://fs:8191')`); err != nil {
		t.Fatal(err)
	}
	_ = old.Close()

	s, err := Open(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ms, err := EmbeddedMigrations("migrations/main")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := version(s.Read()); err != nil || v != ms[len(ms)-1].Version {
		t.Fatalf("version %d %v, want %d", v, err, ms[len(ms)-1].Version)
	}
	var name string
	if err := s.Read().QueryRow(`SELECT name FROM schema_migrations WHERE version = 160`).Scan(&name); err != nil || name != "0160_plugin_download_types.sql" {
		t.Fatalf("160 is %q %v", name, err)
	}
	if err := s.Read().QueryRow(`SELECT name FROM sources WHERE id = 3`).Scan(&name); err != nil || name != "Site" {
		t.Fatalf("Source kept: %q %v", name, err)
	}
}
